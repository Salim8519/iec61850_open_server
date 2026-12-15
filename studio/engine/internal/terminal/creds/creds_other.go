//go:build !windows

package creds

// System is this PC's store: none outside Windows, so nothing is remembered and every
// password is asked for.
func System() Store { return none{} }
