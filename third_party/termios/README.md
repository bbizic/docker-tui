# AIX window-size compatibility

This directory contains the runtime source of
`github.com/charmbracelet/x/termios` **v0.1.1**, with its original MIT license.
Upstream tests are excluded; all copied runtime files are unchanged.

The only addition is `winsize_aix.go`. Ultraviolet includes AIX in its Unix
renderer, but termios v0.1.1 excludes AIX from `GetWinsize`, preventing builds.
The addition delegates window-size reads to `golang.org/x/sys/unix` using
the platform's `TIOCGWINSZ` constant. It does not provide the
rest of termios's configuration API on AIX, which the renderer does not need.

Only AIX builds use the local replacement in `aix.work`. Remove this directory and the
replacement when an upstream release provides the missing AIX operations.
Recheck the Unix build matrix after changing either terminal dependency.
Cross-compilation checks this adapter; native AIX behavior is not yet tested.
