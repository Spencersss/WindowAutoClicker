package main

import (
	"syscall"
	"unsafe"
)

const (
	instanceMutexName  = `Local\SpencerClicker.SingleInstance`
	errorAlreadyExists = 183
	mbIconWarning      = 0x00000030
)

var (
	instanceKernel32          = syscall.NewLazyDLL("kernel32.dll")
	instanceUser32            = syscall.NewLazyDLL("user32.dll")
	procCreateInstanceMutex   = instanceKernel32.NewProc("CreateMutexW")
	procCloseInstanceHandle   = instanceKernel32.NewProc("CloseHandle")
	procFindInstanceWindow    = instanceUser32.NewProc("FindWindowW")
	procRestoreInstanceWindow = instanceUser32.NewProc("ShowWindow")
	procFocusInstanceWindow   = instanceUser32.NewProc("SetForegroundWindow")
)

var instanceMutex uintptr

func acquireSingleInstance() bool {
	handle, _, callErr := procCreateInstanceMutex.Call(0, 0, uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(instanceMutexName))))
	if handle == 0 {
		messageBox(0, "Spencer Clicker could not check whether another instance is running.", appName, mbIconWarning)
		return false
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		procCloseInstanceHandle.Call(handle)
		return false
	}
	instanceMutex = handle
	return true
}

func showExistingInstance() {
	hwnd, _, _ := procFindInstanceWindow.Call(uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(mainClassName))), 0)
	if hwnd != 0 {
		procRestoreInstanceWindow.Call(hwnd, swRestore)
		procFocusInstanceWindow.Call(hwnd)
	}
	messageBox(hwnd, "Spencer Clicker is already running.", appName, mbIconWarning)
}

func releaseSingleInstance() {
	if instanceMutex != 0 {
		procCloseInstanceHandle.Call(instanceMutex)
		instanceMutex = 0
	}
}
