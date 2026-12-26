package session

import (
	"context"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func RequestFolderList(ctx context.Context, conn *transport.Conn) ([]protocol.SharedFolder, error) {
	s, err := ask(ctx, conn, requestTimeout, protocol.TypeFolderListRequest, nil)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	frame, err := readAnswer(s, protocol.TypeFolderListResponse)
	if err != nil {
		return nil, err
	}
	var resp protocol.FolderListResponse
	err = protocol.Decode(frame, &resp)
	return resp.Folders, err
}
