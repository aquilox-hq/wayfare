package app

import "github.com/godbus/dbus/v5"

// canFindOtherCopy says whether a second copy of the app can find the first. On
// Linux they meet on the session's D-Bus, which a small window manager or a
// container may not have. Wails would then stop the app as it starts, so there it is
// not asked to look: two copies are better than none.
func canFindOtherCopy() bool {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	_ = bus.Close() // It was only a question.
	return true
}
