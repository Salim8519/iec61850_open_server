//go:build windows

package creds

import (
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// System is Windows Credential Manager: generic entries kept for this Windows user on this PC
// (CRED_PERSIST_LOCAL_MACHINE), never roamed to other PCs.
func System() Store { return manager{} }

var (
	advapi32   = windows.NewLazySystemDLL("advapi32.dll")
	credRead   = advapi32.NewProc("CredReadW")
	credWrite  = advapi32.NewProc("CredWriteW")
	credDelete = advapi32.NewProc("CredDeleteW")
	credFree   = advapi32.NewProc("CredFree")
)

const (
	credTypeGeneric         = 1
	credPersistLocalMachine = 2
)

// credential is CREDENTIALW.
type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        windows.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

type manager struct{}

func (manager) Available() bool { return credRead.Find() == nil }

func (manager) Get(name string) (string, bool, error) {
	target, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return "", false, err
	}
	var found *credential
	ok, _, callErr := credRead.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, 0, uintptr(unsafe.Pointer(&found)))
	if ok == 0 {
		if errors.Is(callErr, windows.ERROR_NOT_FOUND) {
			return "", false, nil
		}
		return "", false, callErr
	}
	defer credFree.Call(uintptr(unsafe.Pointer(found)))
	blob := unsafe.Slice(found.CredentialBlob, found.CredentialBlobSize)
	return string(blob), true, nil
}

func (manager) Put(name, user, secret string) error {
	if len(secret) > MaxSecret {
		return ErrTooLong
	}
	target, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	userName, err := windows.UTF16PtrFromString(user)
	if err != nil {
		return err
	}
	comment, _ := windows.UTF16PtrFromString("ScadaBench Terminal sign-in")
	blob := []byte(secret)
	entry := credential{Type: credTypeGeneric, TargetName: target, Comment: comment, Persist: credPersistLocalMachine,
		UserName: userName, CredentialBlobSize: uint32(len(blob))}
	if len(blob) > 0 {
		entry.CredentialBlob = &blob[0]
	}
	ok, _, callErr := credWrite.Call(uintptr(unsafe.Pointer(&entry)), 0)
	runtime.KeepAlive(entry)
	clear(blob)
	runtime.KeepAlive(blob)
	if ok == 0 {
		return callErr
	}
	return nil
}

func (manager) Delete(name string) error {
	target, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	ok, _, callErr := credDelete.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, 0)
	if ok == 0 && !errors.Is(callErr, windows.ERROR_NOT_FOUND) {
		return callErr
	}
	return nil
}
