package session

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

const (
	stillThereInterval = 15 * time.Second

	codeNotOffered = "not-offered"
	codeFailed     = "failed"
)

func Serve(ctx context.Context, conn *transport.Conn, source FolderSource) error {
	for {
		s, err := conn.AcceptStream(ctx)
		if err != nil {
			return err
		}
		go serveStream(s, source)
	}
}

func serveStream(s transport.Stream, source FolderSource) {
	defer s.Close()
	frame, err := protocol.ReadFrame(s)
	if err != nil {
		return
	}
	ServeFrame(s, frame, source)
}

func ServeFrame(s transport.Stream, frame protocol.Frame, source FolderSource) {
	s = transport.Timed(context.Background(), s, requestTimeout)
	if err := answer(s, frame, source); err != nil {
		slog.Warn("a request from another device was not answered", "request", frame.Type, "error", err)
		_ = protocol.WriteMessage(s, protocol.TypeError, protocol.ErrorMsg{Code: codeFailed})
	}
}

func answer(s transport.Stream, frame protocol.Frame, source FolderSource) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("session: %v", r)
		}
	}()
	switch frame.Type {
	case protocol.TypeFolderSummary:
		var req protocol.FolderSummary
		if err := protocol.Decode(frame, &req); err != nil {
			return err
		}
		folder, ok, err := awaitFolder(s, req.FolderID, source, stillThereInterval)
		if err != nil {
			return err
		}
		if !ok {
			RefuseFolder(s)
			return nil
		}
		return sendIndex(s, folder)
	case protocol.TypeBlockRequest:
		var req protocol.BlockRequest
		if err := protocol.Decode(frame, &req); err != nil {
			return err
		}
		folder, ok := source(req.FolderID)
		if !ok {
			RefuseFolder(s)
			return nil
		}
		return sendBlocks(s, folder, req)
	}
	return nil
}

func RefuseFolder(s transport.Stream) {
	_ = protocol.WriteMessage(s, protocol.TypeError, protocol.ErrorMsg{Code: codeNotOffered})
}
