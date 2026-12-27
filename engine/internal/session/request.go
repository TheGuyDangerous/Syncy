package session

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

var (
	ErrNotOffered = errors.New("the other device does not offer this folder")
	errNoAnswer   = errors.New("the other device did not send it")
	errDamaged    = errors.New("the content that arrived does not match the file list")
)

func ask(ctx context.Context, conn *transport.Conn, limit time.Duration, typ protocol.MessageType, msg any) (transport.Stream, error) {
	openCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	s, err := conn.OpenStream(openCtx)
	if err != nil {
		return nil, err
	}
	s = transport.Timed(ctx, s, limit)
	if err := protocol.WriteMessage(s, typ, msg); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

func readAnswer(s transport.Stream, want protocol.MessageType) (protocol.Frame, error) {
	frame, err := protocol.ReadFrame(s)
	if errors.Is(err, io.EOF) {
		return frame, errNoAnswer
	}
	if err != nil || frame.Type == want {
		return frame, err
	}
	if frame.Type == protocol.TypeError {
		var msg protocol.ErrorMsg
		if protocol.Decode(frame, &msg) == nil && msg.Code == codeNotOffered {
			return frame, ErrNotOffered
		}
		return frame, errNoAnswer
	}
	return frame, fmt.Errorf("session: got %s instead of %s", frame.Type, want)
}

func requestIndex(ctx context.Context, conn *transport.Conn, limit time.Duration, folderID string) (index protocol.IndexUpdate, err error) {
	s, err := ask(ctx, conn, limit, protocol.TypeFolderSummary, protocol.FolderSummary{FolderID: folderID})
	if err != nil {
		return index, err
	}
	defer s.Close()
	for !index.Final {
		frame, err := readAnswer(s, protocol.TypeIndexUpdate)
		if err != nil {
			return index, err
		}
		var part protocol.IndexUpdate
		if err := protocol.Decode(frame, &part); err != nil {
			return index, err
		}
		index.Files = append(index.Files, part.Files...)
		index.Unsent = append(index.Unsent, part.Unsent...)
		index.Waiting = append(index.Waiting, part.Waiting...)
		index.Final = part.Final
	}
	return index, nil
}

func requestBlocks(ctx context.Context, conn *transport.Conn, limit time.Duration, req protocol.BlockRequest, got func(protocol.BlockRef, []byte) error) error {
	s, err := ask(ctx, conn, limit, protocol.TypeBlockRequest, req)
	if err != nil {
		return err
	}
	defer s.Close()
	for _, ref := range req.Blocks {
		frame, err := readAnswer(s, protocol.TypeBlockData)
		if err != nil {
			return err
		}
		_, data, err := protocol.ParseBlockData(frame.Payload)
		if err != nil {
			return err
		}
		if hashing.OfBytes(data) != ref.Hash {
			return errDamaged
		}
		if err := got(ref, data); err != nil {
			return err
		}
	}
	return nil
}
