package inventory

import "os"

func currentPID() int {
	return os.Getpid()
}
