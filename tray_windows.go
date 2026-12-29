package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"snowdesk/snow"
)

const trayMessage = 0x8001

var tray struct {
	size               uint32
	hwnd               uintptr
	id, flags, message uint32
	icon               uintptr
	tip                [128]uint16
	state, stateMask   uint32
	info               [256]uint16
	version            uint32
	infoTitle          [64]uint16
	infoFlags          uint32
	guid               [16]byte
	balloonIcon        uintptr
}
var trayTitle string

func title() string { return "SnowDesk  " + snow.CountdownTitle(time.Now()) }
func notify(action uintptr) bool {
	tray.size = uint32(unsafe.Sizeof(tray))
	tray.hwnd = overlay
	tray.id, tray.flags, tray.message = 1, 7, trayMessage
	trayTitle = title()
	copy(tray.tip[:], windows.StringToUTF16(trayTitle))
	ok, _, _ := windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW").Call(action, uintptr(unsafe.Pointer(&tray)))
	return ok != 0
}

var cfg = struct {
	snow.Settings
	Opacity byte
	FPS     int
}{snow.DefaultSettings(), 255, 30}
var settingsFile string

func loadSettings() {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	settingsFile = filepath.Join(dir, "SnowDesk", "settings.json")
	data, err := os.ReadFile(settingsFile)
	temp := cfg
	temp.FPS = 30
	if err == nil && json.Unmarshal(data, &temp) == nil && temp.Opacity > 0 {
		if temp.FPS != 60 && temp.FPS != 120 {
			temp.FPS = 30
		}
		cfg = temp
	}
}
func save() {
	sim.Configure(cfg.Settings)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(settingsFile), 0700)
	}
	if err == nil {
		err = os.WriteFile(settingsFile, data, 0600)
	}
	if err != nil {
		alert(err)
	}
}

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`

func startup() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("SnowDesk")
	return err == nil
}
func toggleStartup(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		return k.DeleteValue("SnowDesk")
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue("SnowDesk", `"`+path+`"`)
}

func setFPS(fps int) {
	cfg.FPS = fps
	if !paused {
		frameTicker.Reset(time.Second / time.Duration(fps))
	}
	save()
}

func menu() {
	popup := func() uintptr { h, _, _ := user.NewProc("CreatePopupMenu").Call(); return h }
	root := popup()
	defer user.NewProc("DestroyMenu").Call(root)
	var actions []func()
	appendItem := func(h, flags, id uintptr, label string) {
		user.NewProc("AppendMenuW").Call(h, flags, id, uintptr(unsafe.Pointer(wide(label))))
	}
	add := func(h uintptr, label string, checked bool, action func()) {
		actions = append(actions, action)
		var flags uintptr
		if checked {
			flags = 8
		}
		appendItem(h, flags, uintptr(len(actions)), label)
	}
	sub := func(label string) uintptr { h := popup(); appendItem(root, 16, h, label); return h }
	appendItem(root, 1, 0, title())
	choices := func(label string, labels []string, values []float64, target *float64) {
		h := sub(label)
		for i, v := range values {
			add(h, labels[i], *target == v, func() { *target = v; save() })
		}
	}
	choices("Snow amount", []string{"Light", "Normal", "Heavy", "Blizzard"}, []float64{.4, 1, 2.5, 5}, &cfg.Amount)
	choices("Flake size", []string{"Small", "Normal", "Large"}, []float64{.7, 1, 1.6}, &cfg.Size)
	opacity := sub("Opacity")
	for i, v := range []byte{102, 179, 255} {
		add(opacity, []string{"40%", "70%", "100%"}[i], cfg.Opacity == v, func() { cfg.Opacity = v; save() })
	}
	rates := sub("Frame rate")
	for _, fps := range []int{30, 60, 120} {
		add(rates, fmt.Sprintf("%d FPS", fps), cfg.FPS == fps, func() { setFPS(fps) })
	}
	add(root, "Pile up on windows", cfg.Piles, func() { cfg.Piles = !cfg.Piles; save() })
	decor := sub("Decorations")
	for _, option := range []struct {
		name  string
		value *bool
	}{
		{"Christmas lights", &cfg.Lights}, {"Icicles", &cfg.Icicles}, {"Wind gusts", &cfg.Wind}, {"Cursor sparkles", &cfg.Sparkles}, {"Frosted corners", &cfg.Frost}, {"Shooting stars", &cfg.Stars}, {"Fireflies", &cfg.Fireflies}, {"Falling leaves", &cfg.Leaves}, {"Candles", &cfg.Candles},
	} {
		add(decor, option.name, *option.value, func() { *option.value = !*option.value; save() })
	}
	appendItem(root, 0x800, 0, "")
	enabled := startup()
	add(root, "Start at sign-in", enabled, func() {
		if err := toggleStartup(!enabled); err != nil {
			alert(err)
		}
	})
	add(root, "Pause", paused, func() {
		paused = !paused
		if paused {
			frameTicker.Stop()
			hide()
		} else {
			frameTicker.Reset(time.Second / time.Duration(cfg.FPS))
		}
	})
	add(root, "Quit SnowDesk", false, func() { user.NewProc("PostQuitMessage").Call(0) })
	p := mouse()
	user.NewProc("SetForegroundWindow").Call(overlay)
	id, _, _ := user.NewProc("TrackPopupMenu").Call(root, 0x102, uintptr(p.X), uintptr(p.Y), 0, overlay, 0)
	user.NewProc("PostMessageW").Call(overlay, 0, 0, 0)
	if id > 0 && id <= uintptr(len(actions)) {
		actions[id-1]()
	}
}
