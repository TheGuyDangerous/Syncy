package session

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
)

type answerStream struct{ bytes.Buffer }

func (*answerStream) Close() error                     { return nil }
func (*answerStream) SetReadDeadline(time.Time) error  { return nil }
func (*answerStream) SetWriteDeadline(time.Time) error { return nil }

func TestUnknownFolderIsRefused(t *testing.T) {
	for _, typ := range []protocol.MessageType{protocol.TypeFolderSummary, protocol.TypeBlockRequest} {
		var s answerStream
		frame := protocol.Frame{Type: typ, Payload: []byte(`{"folder_id":"other"}`)}
		ServeFrame(&s, frame, SingleFolder(Folder{ID: "f"}))
		got, err := protocol.ReadFrame(&s)
		if err != nil || got.Type != protocol.TypeError {
			t.Errorf("%s answered with %s and %v, want an error message", typ, got.Type, err)
		}
		if rest, _ := io.ReadAll(&s); len(rest) != 0 {
			t.Errorf("%s: %d bytes after the refusal", typ, len(rest))
		}
	}
}
