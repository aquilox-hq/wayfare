package engine

// Unsent is why a request could not be made, so that nothing was sent.
type Unsent struct {
	// Reason says it without the address, a path or a value, so that it can be in
	// a log that others read. Error says it in full.
	Reason string
	Err    error
}

func (u *Unsent) Error() string { return u.Err.Error() }

// Unwrap gives the full error.
func (u *Unsent) Unwrap() error { return u.Err }
