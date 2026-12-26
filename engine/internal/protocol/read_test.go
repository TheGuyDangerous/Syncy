package protocol

import (
	"bytes"
	"errors"
	"io"
	"runtime"
	"testing"
)

func TestReadFrameTakesMemoryOnlyForDataThatArrives(t *testing.T) {
	header := []byte{byte(TypeBlockData), 0, 1, 0, 0, 0}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := ReadFrame(bytes.NewReader(append(header, "few bytes"...)))
	runtime.ReadMemStats(&after)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("err = %v, want unexpected EOF", err)
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 1<<20 {
		t.Errorf("a 16 MiB announcement with 9 bytes took %d bytes", used)
	}
}

func TestReadFrameWithoutPayloadIsNotACleanEnd(t *testing.T) {
	_, err := ReadFrame(bytes.NewReader([]byte{byte(TypeIndexUpdate), 0, 0, 0, 0, 5}))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("err = %v, want unexpected EOF", err)
	}
}

func TestReadFrameReturnsLargePayloads(t *testing.T) {
	for _, n := range []int{0, 1, firstRead - 1, firstRead, firstRead + 1, 5*firstRead + 7} {
		want := bytes.Repeat([]byte("syncy"), n/5+1)[:n]
		var buf bytes.Buffer
		if err := WriteFrame(&buf, TypeBlockData, want); err != nil {
			t.Fatal(err)
		}
		frame, err := ReadFrame(&buf)
		if err != nil || !bytes.Equal(frame.Payload, want) {
			t.Errorf("%d bytes: err %v, got %d bytes", n, err, len(frame.Payload))
		}
		if cap(frame.Payload) != n {
			t.Errorf("%d bytes keep %d bytes of memory", n, cap(frame.Payload))
		}
	}
}
