package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

type widgetPoint struct{ X, Y int32 }
type widgetRect struct{ Left, Top, Right, Bottom int32 }

// Restore the position in physical desktop coordinates, including monitors left
// of the primary display. A disconnected monitor falls back to the nearest one.
func positionAlertWidget(title string) func() {
	user := syscall.NewLazyDLL("user32.dll")
	name, _ := syscall.UTF16PtrFromString(title)
	hwnd, _, _ := user.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(name)))
	// Wails creates an application window. Set its taskbar style before the
	// first WindowShow, while keeping the widget independent of the main window.
	const exStyleIndex = ^uintptr(19) // GWL_EXSTYLE
	style, _, _ := user.NewProc("GetWindowLongW").Call(hwnd, exStyleIndex)
	user.NewProc("SetWindowLongW").Call(hwnd, exStyleIndex, (style&^0x40000)|0x80)
	user.NewProc("SetWindowPos").Call(hwnd, 0, 0, 0, 0, 0, 0x37) // refresh frame without moving, sizing or activating
	getRect := user.NewProc("GetWindowRect")
	var rect widgetRect
	if ok, _, _ := getRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return func() {}
	}
	w, h := rect.Right-rect.Left, rect.Bottom-rect.Top
	path := filepath.Join(filepath.Dir(windowGeometryPath()), "alert-widget-position.json")
	var saved widgetPoint
	data, err := os.ReadFile(path)
	restored := err == nil && json.Unmarshal(data, &saved) == nil
	target := widgetRect{}
	if restored {
		target = widgetRect{saved.X, saved.Y, saved.X + w, saved.Y + h}
	}
	moveWidgetIntoWorkArea(hwnd, target, saved, restored, w, h)

	previous := clipAlertWidget(hwnd, widgetShape{})
	button := user.NewProc("GetAsyncKeyState")
	return func() {
		previous = clipAlertWidget(hwnd, previous)
		if pressed, _, _ := button.Call(1); pressed&0x8000 != 0 {
			return
		}
		if ok, _, _ := getRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
			return
		}
		position := widgetPoint{rect.Left, rect.Top}
		if saved == position {
			return
		}
		data, err := json.Marshal(position)
		if err == nil && os.WriteFile(path, data, 0600) == nil {
			saved = position
		}
	}
}

func clampAlertWidget(title string) {
	user := syscall.NewLazyDLL("user32.dll")
	name, _ := syscall.UTF16PtrFromString(title)
	hwnd, _, _ := user.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(name)))
	var r widgetRect
	if ok, _, _ := user.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&r))); ok != 0 {
		moveWidgetIntoWorkArea(hwnd, r, widgetPoint{r.Left, r.Top}, true, r.Right-r.Left, r.Bottom-r.Top)
		clipAlertWidget(hwnd, widgetShape{})
	}
}
func moveWidgetIntoWorkArea(hwnd uintptr, target widgetRect, position widgetPoint, restored bool, w, h int32) {
	user := syscall.NewLazyDLL("user32.dll")
	monitor, _, _ := user.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&target)), 2)
	var info struct {
		Size         uint32
		Bounds, Work widgetRect
		Flags        uint32
	}
	info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := user.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
		area := info.Work
		if !restored {
			position = widgetPoint{area.Right - w - 20, area.Bottom - h - 20}
		}
		position.X = max(area.Left, min(position.X, area.Right-w))
		position.Y = max(area.Top, min(position.Y, area.Bottom-h))
		user.NewProc("SetWindowPos").Call(hwnd, ^uintptr(0), uintptr(position.X), uintptr(position.Y), 0, 0, 0x11)
	}
}

type widgetShape struct{ width, height, dpi uintptr }

var (
	widgetUser         = syscall.NewLazyDLL("user32.dll")
	widgetGDI          = syscall.NewLazyDLL("gdi32.dll")
	widgetGetRect      = widgetUser.NewProc("GetWindowRect")
	widgetGetDPI       = widgetUser.NewProc("GetDpiForWindow")
	widgetSetRegion    = widgetUser.NewProc("SetWindowRgn")
	widgetRoundRegion  = widgetGDI.NewProc("CreateRoundRectRgn")
	widgetDeleteObject = widgetGDI.NewProc("DeleteObject")
)

// Match the native backing surface to the CSS outline in widget/index.html.
func clipAlertWidget(hwnd uintptr, previous widgetShape) widgetShape {
	var rect widgetRect
	if ok, _, _ := widgetGetRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 || rect.Right <= rect.Left || rect.Bottom <= rect.Top {
		return previous
	}
	dpi := uintptr(96)
	if widgetGetDPI.Find() == nil {
		if current, _, _ := widgetGetDPI.Call(hwnd); current != 0 {
			dpi = current
		}
	}
	shape := widgetShape{uintptr(rect.Right - rect.Left), uintptr(rect.Bottom - rect.Top), dpi}
	if shape == previous {
		return previous
	}
	radius := uintptr(12)
	switch {
	case shape.width*96 <= 310*dpi:
		radius = 9
	case shape.width*96 >= 410*dpi:
		radius = 15
	}
	diameter := (2*radius*dpi + 48) / 96
	region, _, _ := widgetRoundRegion.Call(0, 0, shape.width+1, shape.height+1, diameter, diameter)
	if region == 0 {
		return previous
	}
	if ok, _, _ := widgetSetRegion.Call(hwnd, region, 1); ok == 0 {
		widgetDeleteObject.Call(region)
		return previous
	}
	// Windows owns the region after SetWindowRgn succeeds.
	return shape
}
