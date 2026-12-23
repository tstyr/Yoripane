package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const startupKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func startup(command string, enable bool) error {
	k, _, e := registry.CreateKey(registry.CURRENT_USER, startupKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	old, _, err := k.GetStringValue("Yoripane")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	if old != "" && old != command {
		return errors.New("another Yoripane installation owns this startup entry")
	}
	if enable {
		return k.SetStringValue("Yoripane", command)
	}
	if old == command {
		return k.DeleteValue("Yoripane")
	}
	return nil
}
func startsWithWindows(command string) bool {
	k, e := registry.OpenKey(registry.CURRENT_USER, startupKey, registry.QUERY_VALUE)
	if e != nil {
		return false
	}
	defer k.Close()
	v, _, e := k.GetStringValue("Yoripane")
	return e == nil && command == v
}
func openPanel(url string) {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: false}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}

type winClass struct {
	Size, Style                        uint32
	Callback                           uintptr
	ClassBytes, WindowBytes            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type winMessage struct {
	Window         uintptr
	ID             uint32
	WParam, LParam uintptr
	Time           uint32
	Point          pixel
	Private        uint32
}
type trayData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                windows.GUID
	Balloon             uintptr
}

func wide(v string) *uint16 { p, _ := windows.UTF16PtrFromString(v); return p }

//go:uintptrescapes
func winCall(name string, a ...uintptr) uintptr { v, _, _ := user.NewProc(name).Call(a...); return v }

var shellNotify = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")

// Keep the message pump on its owner thread. The icon is removed on every normal exit.
func tray(ctx context.Context, stop context.CancelFunc, url, command string, h *host, ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const callbackID = 0x8041
	taskbar := uint32(winCall("RegisterWindowMessageW", uintptr(unsafe.Pointer(wide("TaskbarCreated")))))
	var data trayData
	notify := func(action uintptr) bool {
		ok, _, _ := shellNotify.Call(action, uintptr(unsafe.Pointer(&data)))
		return ok != 0
	}
	menu := func(hwnd uintptr) {
		m := winCall("CreatePopupMenu")
		if m == 0 {
			return
		}
		defer winCall("DestroyMenu", m)
		item := func(id, flags uintptr, title string) {
			winCall("AppendMenuW", m, flags, id, uintptr(unsafe.Pointer(wide(title))))
		}
		item(1, 0, "Open Yoripane")
		item(2, 0, "Disconnect")
		item(0, 0x800, "")
		var check uintptr
		if startsWithWindows(command) {
			check = 8
		}
		item(3, check, "Start at sign-in")
		item(4, 0, "Quit Yoripane")
		var pt pixel
		winCall("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
		winCall("SetForegroundWindow", hwnd)
		selected := winCall("TrackPopupMenu", m, 0x102, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
		winCall("PostMessageW", hwnd, 0, 0, 0)
		switch selected {
		case 1:
			openPanel(url)
		case 2:
			go h.disconnect()
		case 3:
			if e := startup(command, check == 0); e != nil {
				winCall("MessageBoxW", hwnd, uintptr(unsafe.Pointer(wide(e.Error()))), uintptr(unsafe.Pointer(wide("Yoripane"))), 0x10)
			}
		case 4:
			stop()
		}
	}
	proc := windows.NewCallback(func(hwnd uintptr, id uint32, w, l uintptr) uintptr {
		switch id {
		case callbackID:
			switch uint32(l) & 0xffff {
			case 0x202:
				go openPanel(url)
			case 0x205, 0x7b:
				menu(hwnd)
			}
			return 0
		case 0x10, 0x16:
			stop()
			winCall("PostQuitMessage", 0)
			return 0
		case taskbar:
			if data.Window != 0 {
				notify(0)
			}
			return 0
		}
		return winCall("DefWindowProcW", hwnd, uintptr(id), w, l)
	})
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cls := winClass{Instance: instance, Callback: proc, Name: wide("YoripaneResident")}
	cls.Size = uint32(unsafe.Sizeof(cls))
	if winCall("RegisterClassExW", uintptr(unsafe.Pointer(&cls))) == 0 {
		ready <- errors.New("tray registration failed")
		return
	}
	hwnd := winCall("CreateWindowExW", 0, uintptr(unsafe.Pointer(cls.Name)), 0, 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		ready <- errors.New("tray window failed")
		return
	}
	defer winCall("DestroyWindow", hwnd)
	data = trayData{Window: hwnd, ID: 1, Flags: 7, Callback: callbackID, Icon: winCall("LoadIconW", 0, 32512)}
	if b, err := assets.ReadFile("web/icon-192.png"); err == nil && len(b) > 0 {
		icon := winCall("CreateIconFromResourceEx", uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 1, 0x00030000, 32, 32, 0)
		runtime.KeepAlive(b)
		if icon != 0 {
			data.Icon = icon
			defer winCall("DestroyIcon", icon)
		}
	}
	data.Size = uint32(unsafe.Sizeof(data))
	tip, _ := windows.UTF16FromString("Yoripane · Open controls / right-click for options")
	copy(data.Tip[:], tip)
	// Explorer may still be starting at sign-in.
	added := notify(0)
	for attempt := 0; attempt < 15 && !added; attempt++ {
		select {
		case <-ctx.Done():
			ready <- ctx.Err()
			return
		case <-time.After(time.Second):
			added = notify(0)
		}
	}
	if !added {
		ready <- fmt.Errorf("cannot add notification icon")
		return
	}
	defer notify(2)
	ready <- nil
	go func() { <-ctx.Done(); winCall("PostMessageW", hwnd, 0x10, 0, 0) }()
	var msg winMessage
	for int32(winCall("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)) > 0 {
		winCall("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		winCall("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	stop()
}

func startupCommand(args ...string) string {
	exe, _ := os.Executable()
	return windows.ComposeCommandLine(append([]string{exe, "-resident", "-no-open"}, args...))
}
