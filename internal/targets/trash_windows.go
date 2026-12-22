//go:build windows && !386

package targets

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// CanTrash reports whether Clean can move items to the Recycle Bin.
const CanTrash = true

var procSHFileOperationW = windows.NewLazySystemDLL("shell32.dll").NewProc("SHFileOperationW")

// shFileOpStruct mirrors SHFILEOPSTRUCTW; shellapi.h packs it to 1 byte only on 32-bit, hence !386.
type shFileOpStruct struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

const (
	foDelete           = 0x3
	fofSilent          = 0x4
	fofNoConfirmation  = 0x10
	fofAllowUndo       = 0x40
	fofNoErrorUI       = 0x400
	fofWantNukeWarning = 0x4000 // ask before deleting permanently if the item is too big for the bin
)

func trash(abs string) error {
	from, err := windows.UTF16FromString(abs)
	if err != nil {
		return err
	}
	from = append(from, 0) // pFrom is a double-NUL-terminated list
	op := shFileOpStruct{wFunc: foDelete, pFrom: &from[0], fFlags: fofAllowUndo | fofNoConfirmation | fofSilent | fofNoErrorUI | fofWantNukeWarning}
	if r, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op))); r != 0 {
		return fmt.Errorf("recycle %s: SHFileOperation error 0x%x", abs, r)
	}
	if op.fAnyOperationsAborted != 0 {
		return fmt.Errorf("recycle %s: cancelled", abs)
	}
	return nil
}
