package fswatch

import (
	"errors"

	"golang.org/x/sys/windows"
)

const (
	bufferSize = 64 << 10
	interest   = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME |
		windows.FILE_NOTIFY_CHANGE_LAST_WRITE | windows.FILE_NOTIFY_CHANGE_SIZE
)

type reader struct {
	dir  windows.Handle
	stop windows.Handle
	ov   windows.Overlapped
	buf  []byte
}

func newReader(dir windows.Handle) (*reader, error) {
	done, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return nil, err
	}
	stop, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return nil, errors.Join(err, windows.CloseHandle(done))
	}
	return &reader{dir: dir, stop: stop, ov: windows.Overlapped{HEvent: done}, buf: make([]byte, bufferSize)}, nil
}

func (r *reader) start() error {
	return windows.ReadDirectoryChanges(r.dir, &r.buf[0], uint32(len(r.buf)), true, interest, nil, &r.ov, 0)
}

func (r *reader) wait() (found []byte, stopped bool, err error) {
	which, err := windows.WaitForMultipleObjects([]windows.Handle{r.ov.HEvent, r.stop}, false, windows.INFINITE)
	if err != nil || which != windows.WAIT_OBJECT_0 {
		_ = windows.CancelIoEx(r.dir, &r.ov)
		stopped = err == nil
	}
	var size uint32
	if failed := windows.GetOverlappedResult(r.dir, &r.ov, &size, true); failed != nil {
		return nil, stopped, errors.Join(err, failed)
	}
	return r.buf[:size], stopped, err
}

func (r *reader) close() {
	for _, h := range []windows.Handle{r.dir, r.stop, r.ov.HEvent} {
		_ = windows.CloseHandle(h)
	}
}
