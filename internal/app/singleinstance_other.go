//go:build !linux

package app

// canFindOtherCopy says whether a second copy of the app can find the first, which
// macOS and Windows always let it.
func canFindOtherCopy() bool { return true }
