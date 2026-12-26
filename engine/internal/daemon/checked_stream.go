package daemon

import (
	"errors"

	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

var errAccessEnded = errors.New("daemon: the device may no longer read this folder")

type checkedStream struct {
	transport.Stream
	allowed func() bool
}

func (c checkedStream) Write(p []byte) (int, error) {
	if !c.allowed() {
		transport.Abort(c.Stream)
		return 0, errAccessEnded
	}
	return c.Stream.Write(p)
}
