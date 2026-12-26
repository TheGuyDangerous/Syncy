package daemon

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (d *Daemon) mayRead(peer core.DeviceID, folderID string) bool {
	f, err := d.engine.GetFolder(folderID)
	return err == nil && f.Sends() && d.trusted(peer)
}

func (d *Daemon) serveFolder(s transport.Stream, peer core.DeviceID, frame protocol.Frame, files *sharedFiles) {
	var req struct {
		FolderID string `json:"folder_id"`
	}
	err := protocol.Decode(frame, &req)
	allowed := func() bool { return d.mayRead(peer, req.FolderID) }
	if err != nil || !allowed() {
		session.RefuseFolder(s)
		return
	}
	source := func(string) (session.Folder, bool) {
		folder, err := files.folder(req.FolderID, frame.Type == protocol.TypeFolderSummary)
		return folder, err == nil
	}
	session.ServeFrame(checkedStream{Stream: s, allowed: allowed}, frame, source)
}
