package main

// Small Windows helpers: a message box and the "start at login" Run entry. Only the standard library.

import (
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	advapi32         = syscall.NewLazyDLL("advapi32.dll")
	procMessageBox   = user32.NewProc("MessageBoxW")
	procRegCreateKey = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValue  = advapi32.NewProc("RegSetValueExW")
	procRegDelValue  = advapi32.NewProc("RegDeleteValueW")
)

const (
	runKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "Horali"
	mbIconInfo  = 0x40
	mbIconError = 0x10
)

func messageBox(text string, icon uintptr) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("Horali")
	procMessageBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), icon)
}

func openRunKey() (syscall.Handle, error) {
	var h syscall.Handle
	k, _ := syscall.UTF16PtrFromString(runKey)
	r, _, _ := procRegCreateKey.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(k)), 0, 0, 0,
		uintptr(syscall.KEY_SET_VALUE), 0, uintptr(unsafe.Pointer(&h)), 0)
	if r != 0 {
		return 0, syscall.Errno(r)
	}
	return h, nil
}

// setRunEntry makes Windows start the program at login (HKCU, so no admin rights).
func setRunEntry(command string) error {
	h, err := openRunKey()
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(h)
	name, _ := syscall.UTF16PtrFromString(runValue)
	data, _ := syscall.UTF16FromString(command)
	r, _, _ := procRegSetValue.Call(uintptr(h), uintptr(unsafe.Pointer(name)), 0, uintptr(syscall.REG_SZ),
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func removeRunEntry() error {
	h, err := openRunKey()
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(h)
	name, _ := syscall.UTF16PtrFromString(runValue)
	r, _, _ := procRegDelValue.Call(uintptr(h), uintptr(unsafe.Pointer(name)))
	if r != 0 && syscall.Errno(r) != syscall.ERROR_FILE_NOT_FOUND {
		return syscall.Errno(r)
	}
	return nil
}
