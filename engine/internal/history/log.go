package history

import (
	"log/slog"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

func logEntry(e metadata.HistoryEntry) {
	switch e.Kind {
	case metadata.HistorySync:
		slog.Info("sync finished", "folder", e.Folder, "device", e.Device, "files", e.Files)
	case metadata.HistoryConflict:
		slog.Warn("both versions of a file were kept", "folder", e.Folder, "device", e.Device, "copy", e.Path)
	case metadata.HistoryRestored:
		slog.Info("an earlier version was put back", "folder", e.Folder, "file", e.Path)
	case metadata.HistoryError:
		logError(e)
	}
}

func logError(e metadata.HistoryEntry) {
	switch {
	case e.Folder == "":
		slog.Error("other devices cannot connect to this one", "error", e.Error)
	case e.Device == "":
		slog.Error("the folder cannot be synced", "folder", e.Folder, "error", e.Error)
	default:
		slog.Error("sync failed", "folder", e.Folder, "device", e.Device, "error", e.Error)
	}
}

func logDevice(name string, ev activity.Event) {
	if ev.Error != "" {
		slog.Info("device cannot be reached", "device", name, "error", ev.Error)
		return
	}
	slog.Info("device connected", "device", name)
}
