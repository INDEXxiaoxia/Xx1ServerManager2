package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"runtime"
	"unsafe"
)

var wininet = windows.NewLazySystemDLL("wininet.dll")
var inetQuery = wininet.NewProc("InternetQueryOptionW")
var inetSet = wininet.NewProc("InternetSetOptionW")
var globalFree = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalFree")

func claimUserProxy() (func(), error) {
	name, _ := windows.UTF16PtrFromString("Local\\Xx1ServerManager2.TunnelProxy")
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if h != 0 {
			windows.CloseHandle(h)
		}
		if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return nil, errors.New("另一个软件实例正在管理系统代理")
		}
		return nil, err
	}
	return func() { windows.CloseHandle(h) }, nil
}

// INTERNET_PER_CONN_OPTIONW contains a union large enough for a FILETIME.
type inetOption struct {
	Key   uint32
	Value [8 / unsafe.Sizeof(uintptr(0))]uintptr
}
type inetList struct {
	Size          uint32
	Connection    *uint16
	Count, Failed uint32
	Options       *inetOption
}

func proxyList(opts *[2]inetOption) inetList {
	return inetList{Size: uint32(unsafe.Sizeof(inetList{})), Count: 2, Options: &opts[0]}
}
func platformReadProxy() (proxySettings, error) {
	opts := [2]inetOption{{Key: 10}, {Key: 4}} // FLAGS_UI includes automatic discovery; older Windows uses FLAGS.
	list := proxyList(&opts)
	size := list.Size
	query := func() (uintptr, error) {
		ok, _, err := inetQuery.Call(0, 75, uintptr(unsafe.Pointer(&list)), uintptr(unsafe.Pointer(&size)))
		return ok, err
	}
	if ok, _ := query(); ok == 0 {
		opts[0].Key = 1
		size = list.Size
		if ok, err := query(); ok == 0 {
			return proxySettings{}, err
		}
	}
	result := proxySettings{Flags: uint32(opts[0].Value[0])}
	if ptr := opts[1].Value[0]; ptr != 0 {
		address := *(**uint16)(unsafe.Pointer(&opts[1].Value[0]))
		result.URL = windows.UTF16PtrToString(address)
		globalFree.Call(ptr)
	}
	runtime.KeepAlive(opts)
	return result, nil
}
func platformWriteProxy(value proxySettings) error {
	url, err := windows.UTF16PtrFromString(value.URL)
	if err != nil {
		return err
	}
	var pin runtime.Pinner
	pin.Pin(url)
	defer pin.Unpin()
	opts := [2]inetOption{{Key: 1}, {Key: 4}}
	opts[0].Value[0] = uintptr(value.Flags)
	opts[1].Value[0] = uintptr(unsafe.Pointer(url))
	list := proxyList(&opts)
	ok, _, err := inetSet.Call(0, 75, uintptr(unsafe.Pointer(&list)), uintptr(list.Size))
	runtime.KeepAlive(opts)
	if ok == 0 {
		return err
	}
	for _, option := range []uintptr{39, 37} {
		if ok, _, err = inetSet.Call(0, option, 0, 0); ok == 0 {
			return err
		}
	}
	return nil
}
