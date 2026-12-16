//go:build !windows

package filedialog

// Only Windows has the Open and Save windows; the page then keeps the browser's chooser.
func available() bool { return false }

func open(Options) ([]string, error) { return nil, ErrUnavailable }

func save(Options) (string, error) { return "", ErrUnavailable }
