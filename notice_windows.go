package main

import (
	"fmt"
	"log"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var consoleWindow = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")

// fatal also reaches people who start the installed app from its shortcut.
// That build has no console, so a plain log line would look like nothing happened.
func fatal(v ...any) {
	message := fmt.Sprint(v...)
	log.Print(message)
	if w, _, _ := consoleWindow.Call(); w == 0 {
		winCall("MessageBoxW", 0, uintptr(unsafe.Pointer(wide(message))), uintptr(unsafe.Pointer(wide("Yoripane を開始できません"))), 0x10010)
	}
	os.Exit(1)
}
