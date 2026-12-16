//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// Windows COM / IFileOpenDialog constants (ShObjIdl_core.h)
const (
	coinitApartmentThreaded = 0x2
	coinitDisableOLE1DDE    = 0x4
	clsctxAll               = 0x17

	fosNoChangeDir      = 0x00000008
	fosPickFolders      = 0x00000020
	fosForceFileSystem  = 0x00000040
	fosAllowMultiSelect = 0x00000200
	fosPathMustExist    = 0x00000800

	sigdnFileSysPath = 0x80058000
	hrErrorCancelled = 0x800704C7
	hrSFalse         = 0x00000001

	dpiAwarenessPerMonitorV2 = ^uintptr(3) // (DPI_AWARENESS_CONTEXT)-4
	asfwAny                  = ^uintptr(0) // ASFW_ANY (-1)
)

type comGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	// {DC1C5A9C-E88A-4DDE-A5A1-60F82A20AEF7}
	clsidFileOpenDialog = comGUID{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	// {D57C7288-D4AD-4768-BE02-9D969532D960}
	iidIFileOpenDialog = comGUID{0xD57C7288, 0xD4AD, 0x4768, [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}

	folderPickerOpen atomic.Bool
)

type comObject struct {
	vtbl *[32]uintptr
}

func comRelease(obj *comObject) {
	if obj != nil && obj.vtbl != nil {
		syscall.SyscallN(obj.vtbl[2], uintptr(unsafe.Pointer(obj)))
	}
}

// selectUploadFolders runs the native STA IFileOpenDialog inside an isolated
// child process (`--pick-folders`). Even if Windows Explorer shell extensions
// misbehave on dialog close/cancel, the main Wails/WebView2 process is 100%
// insulated from crashes or spurious WM_CLOSE exits.
func selectUploadFolders(ctx context.Context) ([]string, error) {
	if !folderPickerOpen.CompareAndSwap(false, true) {
		return []string{}, nil
	}
	defer folderPickerOpen.Store(false)

	exe, err := os.Executable()
	if err != nil {
		return []string{}, fmt.Errorf("无法定位目录选择程序：%w", err)
	}

	// Grant the helper child process permission to bring its native dialog to the foreground.
	user32 := syscall.NewLazyDLL("user32.dll")
	if proc := user32.NewProc("AllowSetForegroundWindow"); proc.Find() == nil {
		proc.Call(asfwAny)
	}

	cmd := exec.CommandContext(ctx, exe, "--pick-folders")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return []string{}, nil
		}
		errMsg := string(bytes.TrimSpace(stderr.Bytes()))
		if errMsg != "" {
			return []string{}, fmt.Errorf("打开目录选择器失败：%s", errMsg)
		}
		// Helper exited abnormally with no stderr (e.g. third-party shell extension crash after cancel).
		return []string{}, fmt.Errorf("目录选择窗口异常退出（主程序不受影响），请重试")
	}

	raw := bytes.TrimSpace(stdout.Bytes())
	if len(raw) == 0 {
		return []string{}, nil
	}
	var paths []string
	if err := json.Unmarshal(raw, &paths); err != nil {
		return []string{}, fmt.Errorf("解析所选目录失败：%w", err)
	}
	if paths == nil {
		paths = []string{}
	}
	return paths, nil
}

// runFolderPickerHelper executes inside the `--pick-folders` helper process.
func runFolderPickerHelper() error {
	paths, err := pickFoldersNativeSTA()
	if err != nil {
		return err
	}
	if paths == nil {
		paths = []string{}
	}
	return json.NewEncoder(os.Stdout).Encode(paths)
}

func pickFoldersNativeSTA() ([]string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	user32 := syscall.NewLazyDLL("user32.dll")
	if proc := user32.NewProc("SetProcessDpiAwarenessContext"); proc.Find() == nil {
		proc.Call(dpiAwarenessPerMonitorV2)
	}

	ole32 := syscall.NewLazyDLL("ole32.dll")
	coInitEx := ole32.NewProc("CoInitializeEx")
	coUninit := ole32.NewProc("CoUninitialize")
	coCreateInst := ole32.NewProc("CoCreateInstance")
	coTaskMemFree := ole32.NewProc("CoTaskMemFree")

	hr, _, _ := coInitEx.Call(0, coinitApartmentThreaded|coinitDisableOLE1DDE)
	hr32 := uint32(hr)
	if hr32 != 0 && hr32 != hrSFalse {
		return nil, fmt.Errorf("CoInitializeEx(STA) failed: 0x%08x", hr32)
	}
	defer coUninit.Call()

	var dialog *comObject
	hr, _, _ = coCreateInst.Call(
		uintptr(unsafe.Pointer(&clsidFileOpenDialog)),
		0,
		clsctxAll,
		uintptr(unsafe.Pointer(&iidIFileOpenDialog)),
		uintptr(unsafe.Pointer(&dialog)),
	)
	if int32(uint32(hr)) < 0 || dialog == nil {
		return nil, fmt.Errorf("CoCreateInstance(IFileOpenDialog) failed: 0x%08x", uint32(hr))
	}
	defer comRelease(dialog)

	// IFileDialog::GetOptions (vtable[10]) & SetOptions (vtable[9])
	var opts uint32
	hr, _, _ = syscall.SyscallN(dialog.vtbl[10], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&opts)))
	if int32(uint32(hr)) < 0 {
		return nil, fmt.Errorf("IFileOpenDialog::GetOptions failed: 0x%08x", uint32(hr))
	}
	opts |= fosPickFolders | fosAllowMultiSelect | fosForceFileSystem | fosNoChangeDir | fosPathMustExist
	hr, _, _ = syscall.SyscallN(dialog.vtbl[9], uintptr(unsafe.Pointer(dialog)), uintptr(opts))
	if int32(uint32(hr)) < 0 {
		return nil, fmt.Errorf("IFileOpenDialog::SetOptions failed: 0x%08x", uint32(hr))
	}

	// IFileDialog::SetTitle (vtable[17])
	if titlePtr, err := syscall.UTF16PtrFromString("选择上传目录（可多选）"); err == nil {
		syscall.SyscallN(dialog.vtbl[17], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(titlePtr)))
	}

	// IModalWindow::Show (vtable[3]) with hwndOwner = 0 (isolated helper process)
	hr, _, _ = syscall.SyscallN(dialog.vtbl[3], uintptr(unsafe.Pointer(dialog)), 0)
	hr32 = uint32(hr)
	if hr32 == hrErrorCancelled {
		return []string{}, nil
	}
	if int32(hr32) < 0 {
		return nil, fmt.Errorf("IFileOpenDialog::Show failed: 0x%08x", hr32)
	}

	// IFileOpenDialog::GetResults (vtable[27]) -> IShellItemArray
	var results *comObject
	hr, _, _ = syscall.SyscallN(dialog.vtbl[27], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&results)))
	if int32(uint32(hr)) < 0 || results == nil {
		return nil, fmt.Errorf("IFileOpenDialog::GetResults failed: 0x%08x", uint32(hr))
	}
	defer comRelease(results)

	// IShellItemArray::GetCount (vtable[7])
	var count uint32
	hr, _, _ = syscall.SyscallN(results.vtbl[7], uintptr(unsafe.Pointer(results)), uintptr(unsafe.Pointer(&count)))
	if int32(uint32(hr)) < 0 {
		return nil, fmt.Errorf("IShellItemArray::GetCount failed: 0x%08x", uint32(hr))
	}
	if count == 0 {
		return []string{}, nil
	}

	paths := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		var item *comObject
		// IShellItemArray::GetItemAt (vtable[8])
		hr, _, _ = syscall.SyscallN(results.vtbl[8], uintptr(unsafe.Pointer(results)), uintptr(i), uintptr(unsafe.Pointer(&item)))
		if int32(uint32(hr)) < 0 || item == nil {
			continue
		}
		var namePtr *uint16
		// IShellItem::GetDisplayName (vtable[5])
		hr, _, _ = syscall.SyscallN(item.vtbl[5], uintptr(unsafe.Pointer(item)), sigdnFileSysPath, uintptr(unsafe.Pointer(&namePtr)))
		comRelease(item)
		if int32(uint32(hr)) >= 0 && namePtr != nil {
			paths = append(paths, utf16PtrToString(namePtr))
			coTaskMemFree.Call(uintptr(unsafe.Pointer(namePtr)))
		}
	}
	return paths, nil
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	const maxChars = 32768
	s := unsafe.Slice(p, maxChars)
	for i, v := range s {
		if v == 0 {
			return syscall.UTF16ToString(s[:i])
		}
	}
	return syscall.UTF16ToString(s)
}
