package app

import "testing"

func TestDoesNotLookForAnotherCopyWithoutABus(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nowhere/bus")
	if canFindOtherCopy() {
		t.Error("found a bus that is not there")
	}
}
