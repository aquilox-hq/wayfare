package extensions

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// pathHolds says whether a folder is on the user's own PATH.
func pathHolds(folder string) (bool, error) {
	missing := false
	_, err := changePath(func(list string) (string, bool) {
		_, missing = withFolder(list, folder)
		return list, false
	})
	return err == nil && !missing, err
}

// addToPath puts a folder on the user's own PATH, not the computer's, so it
// needs no administrator. A terminal opened afterwards has it.
func addToPath(folder string) (changed bool, err error) {
	return changePath(func(list string) (string, bool) { return withFolder(list, folder) })
}

func removeFromPath(folder string) error {
	_, err := changePath(func(list string) (string, bool) {
		left := withoutFolder(list, folder)
		return left, left != list
	})
	return err
}

func changePath(change func(string) (string, bool)) (changed bool, err error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false, fmt.Errorf("could not open the user's PATH: %w", err)
	}
	defer key.Close()
	// The text is read as it is written, with names such as %USERPROFILE% left
	// in, and is written back as the same kind of value, or they would stop
	// working.
	list, kind, err := registry.Key.GetStringValue(key, "Path")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return false, fmt.Errorf("could not read the user's PATH: %w", err)
	}
	next, changed := change(list)
	if !changed {
		return false, nil
	}
	if kind == registry.SZ {
		err = key.SetStringValue("Path", next)
	} else {
		err = key.SetExpandStringValue("Path", next)
	}
	if err != nil {
		return false, fmt.Errorf("could not change the user's PATH: %w", err)
	}
	announce()
	return true, nil
}

// announce tells the running programs that the environment changed, so that a
// terminal opened from the desktop has the new PATH without signing out. One
// that does not answer is not waited for, and a failure only means that the
// user signs out first.
func announce() {
	const (
		broadcast     = 0xffff // HWND_BROADCAST
		settingChange = 0x001a // WM_SETTINGCHANGE
		abortIfHung   = 0x0002 // SMTO_ABORTIFHUNG
		waitMillis    = 1000
	)
	what, err := windows.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	send := windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")
	_, _, _ = send.Call(broadcast, settingChange, 0, uintptr(unsafe.Pointer(what)), abortIfHung, waitMillis, 0)
}
