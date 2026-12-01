package main

import (
	"github.com/ncruces/zenity"
	"os"
	"syscall"
	"unsafe"
)

func folderDialogOwner() []zenity.Option {
	user := syscall.NewLazyDLL("user32.dll")
	hwnd, _, _ := user.NewProc("GetForegroundWindow").Call()
	var pid uint32
	user.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if hwnd != 0 && int(pid) == os.Getpid() {
		return []zenity.Option{zenity.Attach(hwnd)}
	}
	return nil
}
