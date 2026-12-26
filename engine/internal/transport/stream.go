package transport

import (
	"context"
	"io"
	"time"

	"github.com/quic-go/quic-go"
)

const writePiece = 64 << 10

type Stream interface {
	io.Reader
	io.Writer
	io.Closer
	SetReadDeadline(time.Time) error
	SetWriteDeadline(time.Time) error
}

type stream struct {
	*quic.Stream
}

func (s stream) Close() error {
	s.CancelRead(0)
	_ = s.Stream.Close()
	return nil
}

type timedStream struct {
	Stream
	ctx   context.Context
	limit time.Duration
}

func Timed(ctx context.Context, s Stream, limit time.Duration) Stream {
	return &timedStream{Stream: s, ctx: ctx, limit: limit}
}

func (t *timedStream) Read(p []byte) (int, error) {
	if err := t.arm(t.SetReadDeadline); err != nil {
		return 0, err
	}
	return t.Stream.Read(p)
}

func (t *timedStream) Write(p []byte) (int, error) {
	written := 0
	for {
		if err := t.arm(t.SetWriteDeadline); err != nil {
			return written, err
		}
		piece := p[written:min(len(p), written+writePiece)]
		n, err := t.Stream.Write(piece)
		written += n
		if err != nil || written == len(p) {
			return written, err
		}
	}
}

func (t *timedStream) arm(set func(time.Time) error) error {
	if err := t.ctx.Err(); err != nil {
		return err
	}
	deadline := time.Now().Add(t.limit)
	if end, ok := t.ctx.Deadline(); ok && end.Before(deadline) {
		deadline = end
	}
	return set(deadline)
}
