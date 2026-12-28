package main

import (
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestCanvas(t *testing.T) {
	c := canvas{4, 4, make([]uint32, 16)}
	c.draw([]float32{.5, .5, 2, .5, 1, 0, 0, .5}, nil)
	if c.pixels[0] != 0x80800000 || c.pixels[15] != 0 {
		t.Fatalf("dot: %x", c.pixels)
	}
	c.draw(nil, []float32{0, 0, 0, 0, 1, 1, 4, 0, 0, 0, 1, 1, 0, 4, 0, 0, 1, 1})
	if c.pixels[0] != 0xff0000ff || c.pixels[15] != 0 {
		t.Fatalf("triangle: %x", c.pixels)
	}
	c.draw(nil, nil)
	if c.pixels[0] != 0 {
		t.Fatal("previous frame remains")
	}
}

// Run explicitly on an interactive Windows desktop with SnowDesk closed.
func TestDesktop(t *testing.T) {
	if os.Getenv("SNOWDESK_DESKTOP_TEST") != "1" {
		t.Skip("requires interactive desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	go func() {
		time.Sleep(2 * time.Second)
		name := wide("SnowDeskOverlay")
		var h uintptr
		for {
			next, _, _ := user.NewProc("FindWindowExW").Call(0, h, uintptr(unsafe.Pointer(name)), 0)
			if next == 0 {
				return
			}
			h = next
			var pid uint32
			user.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
			if pid == uint32(os.Getpid()) {
				user.NewProc("PostMessageW").Call(h, 0x10, 0, 0)
				return
			}
		}
	}()
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if paused || lastFrame.IsZero() || sim.Fullscreen() {
		t.Fatal("overlay did not render, check for another instance or fullscreen app")
	}
}
