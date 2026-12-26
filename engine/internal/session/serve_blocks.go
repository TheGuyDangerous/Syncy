package session

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
)

var (
	errNotListed = errors.New("this part is not in the file list")
	errNotFile   = errors.New("something that is not a file has this name")
)

func sendBlocks(w io.Writer, folder Folder, req protocol.BlockRequest) error {
	fi, ok := folder.Index.Files[req.Path]
	if !ok || !fsafe.Syncable(req.Path) {
		return errNotListed
	}
	offered := make(map[chunker.Chunk]bool, len(fi.Blocks))
	for _, b := range fi.Blocks {
		offered[b] = true
	}
	root, err := os.OpenRoot(folder.Dir)
	if err != nil {
		return err
	}
	defer root.Close()
	f, err := openFile(root, req.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, ref := range req.Blocks {
		if !offered[chunker.Chunk(ref)] {
			return errNotListed
		}
		data, err := readBlock(f, ref.Offset, ref.Length)
		if err != nil {
			return fmt.Errorf("%s changed since the last look: %w", req.Path, err)
		}
		if err := protocol.WriteBlockData(w, ref.Hash, data); err != nil {
			return err
		}
	}
	return nil
}

func openFile(root *os.Root, rel string) (*os.File, error) {
	info, err := fsafe.Lstat(root, rel)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errNotFile
	}
	return root.Open(rel)
}

func readBlock(f *os.File, offset int64, length int) ([]byte, error) {
	data := make([]byte, length)
	_, err := f.ReadAt(data, offset)
	return data, err
}
