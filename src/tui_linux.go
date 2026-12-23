package main

import (
	"io"
	"os"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

func termSize() (cols, rows int, ok bool) {
	w, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil || w.Col == 0 || w.Row == 0 {
		return 0, 0, false
	}
	return int(w.Col), int(w.Row), true
}

// rawMode : une touche à la fois, sans écho. Ctrl+C arrive comme une touche,
// pour que le terminal soit toujours remis en état.
func rawMode() (func(), error) {
	fd := int(os.Stdin.Fd())
	old, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return nil, err
	}
	raw := *old
	raw.Lflag &^= unix.ICANON | unix.ECHO | unix.ISIG
	raw.Cc[unix.VMIN], raw.Cc[unix.VTIME] = 1, 0
	if err := unix.IoctlSetTermios(fd, unix.TCSETS, &raw); err != nil {
		return nil, err
	}
	return func() { _ = unix.IoctlSetTermios(fd, unix.TCSETS, old) }, nil
}

var pendingKeys []byte

func readKey(wait time.Duration) (keyPress, error) {
	if len(pendingKeys) == 0 {
		fds := []unix.PollFd{{Fd: int32(os.Stdin.Fd()), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, int(wait/time.Millisecond))
		if err == unix.EINTR || (err == nil && n == 0) {
			return keyPress{}, nil
		}
		if err != nil {
			return keyPress{}, err
		}
		buf := make([]byte, 64)
		n, err = unix.Read(int(os.Stdin.Fd()), buf)
		if n <= 0 {
			if err == nil {
				err = io.EOF
			}
			return keyPress{}, err
		}
		pendingKeys = buf[:n]
	}
	k, used := parseKey(pendingKeys)
	pendingKeys = pendingKeys[used:]
	return k, nil
}

// parseKey lit la première touche d'une suite d'octets du terminal.
func parseKey(b []byte) (keyPress, int) {
	if b[0] == 0x1b {
		if len(b) == 1 {
			return keyPress{code: keyBack}, 1
		}
		if b[1] != '[' && b[1] != 'O' {
			return keyPress{code: keyBack}, 1
		}
		end := 2
		for end < len(b) && (b[end] < 0x40 || b[end] > 0x7e) {
			end++
		}
		if end == len(b) {
			return keyPress{}, len(b)
		}
		code := map[string]int{"A": keyUp, "B": keyDown, "H": keyHome, "F": keyEnd, "1~": keyHome, "4~": keyEnd, "5~": keyPageUp, "6~": keyPageDown}[string(b[2:end+1])]
		return keyPress{code: code}, end + 1
	}
	switch b[0] {
	case '\r', '\n':
		return keyPress{code: keyEnter}, 1
	case 3, 4: // Ctrl+C, Ctrl+D
		return keyPress{code: keyBack}, 1
	}
	r, n := utf8.DecodeRune(b)
	return keyPress{code: keyChar, r: r}, n
}
