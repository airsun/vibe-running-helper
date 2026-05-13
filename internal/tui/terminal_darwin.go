//go:build darwin

package tui

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

type terminalDimensions struct {
	width  int
	height int
}

type winsize struct {
	row    uint16
	col    uint16
	xpixel uint16
	ypixel uint16
}

func terminalSize(file *os.File) (terminalDimensions, error) {
	var size winsize
	if err := ioctl(file.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size))); err != nil {
		return terminalDimensions{}, err
	}
	if size.col == 0 || size.row == 0 {
		return terminalDimensions{}, errors.New("terminal size unavailable")
	}
	return terminalDimensions{width: int(size.col), height: int(size.row)}, nil
}

func isCharacterDevice(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func ioctl(fd uintptr, request uint, arg uintptr) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, fd, uintptr(request), arg, 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
