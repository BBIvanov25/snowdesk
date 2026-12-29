package main

import (
	_ "embed"
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"snowdesk/snow"
)

var (
	user                             = windows.NewLazySystemDLL("user32.dll")
	gdi                              = windows.NewLazySystemDLL("gdi32.dll")
	dwm                              = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
	defProc                          = user.NewProc("DefWindowProcW")
	getCursor                        = user.NewProc("GetCursorPos")
	setPos                           = user.NewProc("SetWindowPos")
	show                             = user.NewProc("ShowWindow")
	update                           = user.NewProc("UpdateLayeredWindow")
	metrics                          = user.NewProc("GetSystemMetrics")
	enumWindows                      = user.NewProc("EnumWindows")
	enumCallback                     = windows.NewCallback(visitWindow)
	visible                          = user.NewProc("IsWindowVisible")
	iconic                           = user.NewProc("IsIconic")
	style                            = user.NewProc("GetWindowLongW")
	className                        = user.NewProc("GetClassNameW")
	getRect                          = user.NewProc("GetWindowRect")
	overlay, catcher, taskbarCreated uintptr
	sim                              *snow.Sim
	list                             []snow.Window
	taskbar                          snow.Rect
	paused, dragging                 bool
	lastMouse                        point
	surface                          canvas
	dc, bitmap, oldBitmap            uintptr
	dots                             = make([]float32, 1<<16)
	tris                             = make([]float32, 1<<20)
	lastFrame, lastScan, lastScreen  time.Time
)

//go:embed packaging/icon-256.png
var iconPNG []byte

type point struct{ X, Y int32 }
type rect struct{ left, top, right, bottom int32 }
type wndClass struct {
	style                              uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
}
type message struct {
	hwnd      uintptr
	id        uint32
	w, l      uintptr
	timestamp uint32
	pos       point
	private   uint32
}

func wide(s string) *uint16 { return windows.StringToUTF16Ptr(s) }
func alert(err error) {
	user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(err.Error()))), uintptr(unsafe.Pointer(wide("SnowDesk"))), 0x10)
}

func main() {
	runtime.LockOSThread()
	if err := run(); err != nil {
		alert(err)
	}
}

const frameMessage = 0x8002

var frameTicker *time.Ticker
var framePending atomic.Bool

// WM_TIMER cannot schedule the sub-10 ms interval needed for 120 FPS.
// Keep at most one frame queued when the UI thread falls behind.
func scheduleFrames(hwnd uintptr, ticks <-chan time.Time, done <-chan struct{}) {
	post := user.NewProc("PostMessageW")
	for {
		select {
		case <-done:
			return
		case <-ticks:
			if framePending.CompareAndSwap(false, true) {
				if ok, _, _ := post.Call(hwnd, frameMessage, 0, 0); ok == 0 {
					framePending.Store(false)
				}
			}
		}
	}
}

func run() error {
	user.NewProc("SetProcessDPIAware").Call()
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	name := wide("SnowDeskOverlay")
	if existing, _, _ := user.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(name)), 0); existing != 0 {
		return nil
	}
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	wc := wndClass{proc: windows.NewCallback(windowProc), instance: instance, name: name, cursor: cursor}
	if ok, _, err := user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
		return err
	}
	create := func(extra uintptr) (uintptr, error) {
		// Layered, topmost tool windows that never take keyboard focus.
		h, _, err := user.NewProc("CreateWindowExW").Call(0x08080088|extra, uintptr(unsafe.Pointer(name)), 0, 0x80000000, 0, 0, 1, 1, 0, 0, instance, 0)
		if h == 0 {
			return 0, err
		}
		return h, nil
	}
	var err error
	overlay, err = create(0x20) // WS_EX_TRANSPARENT passes clicks through the snow.
	if err != nil {
		return err
	}
	catcher, err = create(0)
	if err != nil {
		return err
	}
	user.NewProc("SetLayeredWindowAttributes").Call(catcher, 0, 1, 2)
	dc, _, err = gdi.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return err
	}
	defer gdi.NewProc("DeleteDC").Call(dc)
	defer releaseBitmap()
	loadSettings()
	if err = resize(); err != nil {
		return err
	}
	taskbarCreated, _, _ = user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	tray.icon, _, _ = user.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&iconPNG[0])), uintptr(len(iconPNG)), 1, 0x30000, 32, 32, 0)
	if tray.icon == 0 {
		tray.icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	}
	if !notify(0) {
		return fmt.Errorf("Could not add the SnowDesk notification icon")
	}
	defer notify(2)
	frameTicker = time.NewTicker(time.Second / time.Duration(cfg.FPS))
	defer frameTicker.Stop()
	done := make(chan struct{})
	defer close(done)
	go scheduleFrames(overlay, frameTicker.C, done)
	var msg message
	get, dispatch := user.NewProc("GetMessageW"), user.NewProc("DispatchMessageW")
	for {
		r, _, err := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) < 0 {
			return err
		}
		if r == 0 {
			return nil
		}
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func releaseBitmap() {
	if bitmap != 0 {
		gdi.NewProc("SelectObject").Call(dc, oldBitmap)
		gdi.NewProc("DeleteObject").Call(bitmap)
		bitmap = 0
	}
}

func resize() error {
	w, _, _ := metrics.Call(0)
	h, _, _ := metrics.Call(1)
	if surface.w == int(w) && surface.h == int(h) {
		return nil
	}
	releaseBitmap()
	// BITMAPINFOHEADER with negative height for top-down rows.
	info := [11]uint32{40, uint32(w), -uint32(h), 32<<16 | 1}
	var bits *uint32
	var err error
	bitmap, _, err = gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return err
	}
	oldBitmap, _, _ = gdi.NewProc("SelectObject").Call(dc, bitmap)
	surface = canvas{int(w), int(h), unsafe.Slice(bits, int(w*h))}
	if sim == nil {
		sim = snow.New(float64(w), float64(h), uint64(time.Now().UnixNano()))
		sim.Configure(cfg.Settings)
	} else {
		sim.W, sim.H = float64(w), float64(h)
	}
	return nil
}

func mouse() point {
	var p point
	getCursor.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

func windowProc(h, m, w, l uintptr) uintptr {
	switch m {
	case frameMessage:
		framePending.Store(false)
		if !paused {
			if err := tick(); err != nil {
				paused = true
				frameTicker.Stop()
				hide()
				alert(err)
			}
		}
	case trayMessage:
		if l == 0x205 || l == 0x202 {
			menu()
		}
	case 0x201: // WM_LBUTTONDOWN
		if h == catcher {
			lastMouse = mouse()
			dragging = true
			user.NewProc("SetCapture").Call(h)
		}
	case 0x200:
		if dragging {
			p := mouse()
			sim.DragCandles(float64(p.X-lastMouse.X), float64(p.Y-lastMouse.Y))
			lastMouse = p
		}
	case 0x202, 0x215: // button up or capture lost
		if dragging {
			dragging = false
			user.NewProc("ReleaseCapture").Call()
			cfg.CandleCorner = sim.DropCandles()
			save()
		}
	case 0x10:
		user.NewProc("PostQuitMessage").Call(0)
	default:
		if taskbarCreated != 0 && m == taskbarCreated && h == overlay {
			notify(0)
			return 0
		}
		result, _, _ := defProc.Call(h, m, w, l)
		return result
	}
	return 0
}

func hide() { show.Call(overlay, 0); show.Call(catcher, 0) }

func tick() error {
	now := time.Now()
	if now.Sub(lastScreen) >= time.Second {
		if err := resize(); err != nil {
			return err
		}
		lastScreen = now
		if title() != trayTitle {
			notify(1)
		}
	}
	if now.Sub(lastScan) >= 50*time.Millisecond || sim.Sliding() {
		scan(now.Sub(lastScan).Seconds())
		lastScan = now
	}
	p := mouse()
	sim.Step(min(.05, now.Sub(lastFrame).Seconds()), snow.Point{X: float64(p.X), Y: float64(p.Y)})
	lastFrame = now
	if sim.Fullscreen() {
		hide()
		return nil
	}
	nd, nt := sim.Fill(dots, tris)
	surface.draw(dots[:nd], tris[:nt])
	origin, size := point{}, point{int32(surface.w), int32(surface.h)}
	alpha := [4]byte{0, 0, cfg.Opacity, 1}
	ok, _, err := update.Call(overlay, 0, uintptr(unsafe.Pointer(&origin)), uintptr(unsafe.Pointer(&size)), dc, uintptr(unsafe.Pointer(&origin)), 0, uintptr(unsafe.Pointer(&alpha)), 2)
	if ok == 0 {
		return err
	}
	show.Call(overlay, 8)
	if r, ok := sim.CandleRect(); ok {
		setPos.Call(catcher, ^uintptr(0), uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(r.H), 0x50)
	} else {
		show.Call(catcher, 0)
	}
	return nil
}

func skipWindow(class string, ws, ex uintptr) bool {
	switch class {
	case "Progman", "WorkerW", "Shell_SecondaryTrayWnd", "tooltips_class32", "#32768", "ComboLBox", "SysShadow":
		return true
	}
	const (
		toolWindow = 0x80
		noActivate = 0x08000000
		popup      = 0x80000000
		caption    = 0x00c00000
		thickFrame = 0x00040000
		appWindow  = 0x40000
	)
	// Browsers also use their regular window class for transient popups.
	return ex&(toolWindow|noActivate) != 0 ||
		(ws&popup != 0 && ws&caption != caption && ws&thickFrame == 0 && ex&appWindow == 0)
}

// EnumWindows visits top-level windows in stacking order.
func visitWindow(h, _ uintptr) uintptr {
	if h == overlay || h == catcher {
		return 1
	}
	if v, _, _ := visible.Call(h); v == 0 {
		return 1
	}
	if v, _, _ := iconic.Call(h); v != 0 {
		return 1
	}
	var name [64]uint16
	className.Call(h, uintptr(unsafe.Pointer(&name)), 64)
	class := windows.UTF16ToString(name[:])
	if class != "Shell_TrayWnd" {
		ex, _, _ := style.Call(h, ^uintptr(19)) // GWL_EXSTYLE
		ws, _, _ := style.Call(h, ^uintptr(15)) // GWL_STYLE
		if skipWindow(class, ws, ex) {
			return 1
		}
	}
	var cloaked uint32
	dwm.Call(h, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
	if cloaked != 0 {
		return 1
	}
	var r rect
	if hr, _, _ := dwm.Call(h, 9, uintptr(unsafe.Pointer(&r)), 16); hr != 0 {
		if ok, _, _ := getRect.Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 {
			return 1
		}
	}
	if r.right <= 0 || r.bottom <= 0 || int(r.left) >= surface.w || int(r.top) >= surface.h {
		return 1
	}
	b := snow.Rect{X: float64(r.left), Y: float64(r.top), W: float64(r.right - r.left), H: float64(r.bottom - r.top)}
	if class == "Shell_TrayWnd" {
		if b.W > b.H && r.top > 0 && int(r.top) < surface.h-3 {
			taskbar = b
		}
	} else if b.W >= 80 && b.H >= 40 {
		list = append(list, snow.Window{ID: uint32(h), Bounds: b})
	}
	return 1
}

func scan(dt float64) {
	list = list[:0]
	taskbar = snow.Rect{}
	enumWindows.Call(enumCallback, 0)
	seen := make(map[uint32]bool, len(list))
	foreground, _, _ := user.NewProc("GetForegroundWindow").Call()
	sim.DockGone = false
	for _, w := range list {
		seen[w.ID] = true
		b := w.Bounds
		if w.ID == uint32(foreground) && b.X <= 0 && b.Y <= 0 && b.X+b.W >= sim.W && b.Y+b.H >= sim.H {
			sim.DockGone = true
		}
	}
	for _, id := range sim.PileIDs() {
		if id != snow.DockID && !seen[id] {
			if exists, _, _ := user.NewProc("IsWindow").Call(uintptr(id)); exists != 0 {
				list = append(list, snow.Window{ID: id, Hidden: true})
			}
		}
	}
	sim.SetWindows(list, taskbar, min(dt, .25))
}
