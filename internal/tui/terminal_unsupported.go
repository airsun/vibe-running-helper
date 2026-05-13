//go:build !darwin

package tui

import (
	"errors"
	"os"
)

type terminalDimensions struct {
	width  int
	height int
}

func terminalSize(file *os.File) (terminalDimensions, error) {
	return terminalDimensions{}, errors.New("terminal size is unavailable")
}

func isCharacterDevice(file *os.File) bool {
	return false
}
