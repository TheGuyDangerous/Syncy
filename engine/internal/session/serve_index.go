package session

import (
	"io"
	"maps"
	"slices"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

const (
	indexMessageSize = 1 << 20
	maxEntrySize     = protocol.MaxFrameSize - 2*indexMessageSize
	entryBaseSize    = 256
	entryBlockSize   = 160
	escapedByteSize  = 6
)

func awaitFolder(w io.Writer, id string, source FolderSource, every time.Duration) (Folder, bool, error) {
	type result struct {
		folder Folder
		ok     bool
	}
	found := make(chan result, 1)
	go func() {
		folder, ok := source(id)
		found <- result{folder, ok}
	}()
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case r := <-found:
			return r.folder, r.ok, nil
		case <-tick.C:
			if err := protocol.WriteMessage(w, protocol.TypeIndexUpdate, protocol.IndexUpdate{FolderID: id}); err != nil {
				return Folder{}, false, err
			}
		}
	}
}

func sendIndex(w io.Writer, folder Folder) error {
	msg := protocol.IndexUpdate{FolderID: folder.ID}
	size := 0
	makeRoom := func(n int) error {
		size += n
		if size <= indexMessageSize || size == n {
			return nil
		}
		err := protocol.WriteMessage(w, protocol.TypeIndexUpdate, msg)
		msg = protocol.IndexUpdate{FolderID: folder.ID}
		size = n
		return err
	}
	unsent := slices.Collect(maps.Keys(folder.Index.Failed))
	for _, path := range slices.Sorted(maps.Keys(folder.Index.Files)) {
		fi := folder.Index.Files[path]
		n := entryBaseSize + escapedByteSize*len(path) + entryBlockSize*len(fi.Blocks)
		if n > maxEntrySize {
			unsent = append(unsent, path)
			continue
		}
		if err := makeRoom(n); err != nil {
			return err
		}
		msg.Files = append(msg.Files, fileMeta(fi))
	}
	for _, path := range unsent {
		if err := makeRoom(entryBaseSize + escapedByteSize*len(path)); err != nil {
			return err
		}
		msg.Unsent = append(msg.Unsent, path)
	}
	for _, path := range slices.Sorted(maps.Keys(folder.Index.Waiting)) {
		if err := makeRoom(entryBaseSize + escapedByteSize*len(path)); err != nil {
			return err
		}
		msg.Waiting = append(msg.Waiting, path)
	}
	msg.Final = true
	return protocol.WriteMessage(w, protocol.TypeIndexUpdate, msg)
}

func fileMeta(fi scanner.FileInfo) protocol.FileMeta {
	return protocol.FileMeta{
		Path:    fi.Path,
		Size:    fi.Size,
		ModUnix: fi.ModTime.Unix(),
		Mode:    uint32(fi.Mode),
		Hash:    fi.Hash,
		Blocks:  fi.Blocks,
	}
}
