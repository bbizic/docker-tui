//go:build aix

package termios

import "golang.org/x/sys/unix"

// GetWinsize supplies the AIX operation required by Ultraviolet's Unix renderer.
func GetWinsize(fd int) (*unix.Winsize, error) {
	return unix.IoctlGetWinsize(fd, unix.TIOCGWINSZ)
}
