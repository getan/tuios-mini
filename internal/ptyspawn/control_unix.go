//go:build !windows && !js

package ptyspawn

type controller interface {
	Control(fn func(fd uintptr)) error
}

// ControlMaster runs fn with the master descriptor of p, and reports false
// when p has none. The descriptor stays open for as long as fn runs, even
// against a concurrent Close, which lets a reader block on it.
//
// It never calls Fd: on an *os.File that switches the descriptor to blocking
// mode for good, and a reader that relies on readiness must not find that
// state changed under it.
func ControlMaster(p any, fn func(fd int)) bool {
	c, ok := p.(controller)
	if !ok {
		return false
	}
	ran := false
	err := c.Control(func(fd uintptr) {
		ran = true
		fn(int(fd))
	})
	return err == nil && ran
}
