package session

import (
	"context"
	"errors"
	"maps"
	"net"
	"os"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

const maxSilentRequests = 3

type puller struct {
	config
	ctx      context.Context
	conn     *transport.Conn
	folderID string
	root     *os.Root
	local    *scanner.Index
	blocks   map[hashing.Hash]blockLoc
	swept    map[string]bool
	stats    Stats
}

func Pull(ctx context.Context, conn *transport.Conn, folderID, destDir string, local *scanner.Index, opts ...Option) (Stats, error) {
	p := &puller{
		config:   config{timeout: requestTimeout},
		ctx:      ctx,
		conn:     conn,
		folderID: folderID,
		local:    local,
		blocks:   buildBlockIndex(local),
		swept:    map[string]bool{},
		stats:    Stats{Same: map[string]hashing.Hash{}, Seen: map[string]hashing.Hash{}, Failed: map[string]string{}, Skipped: local.Skipped},
	}
	for _, opt := range opts {
		opt(&p.config)
	}
	maps.Copy(p.stats.Failed, local.Failed)

	root, err := os.OpenRoot(destDir)
	if err != nil {
		return p.stats, err
	}
	defer root.Close()
	p.root = root

	remote, err := requestIndex(ctx, conn, p.timeout, folderID)
	if err != nil {
		return p.stats, err
	}
	for _, path := range remote.Unsent {
		p.stats.Failed[path] = "the other device could not read it"
	}
	err = p.pullAll(remote.Files)
	return p.stats, err
}

func (p *puller) pullAll(files []protocol.FileMeta) error {
	silent := 0
	for _, rf := range files {
		if rf.Deleted || p.local.Unknown(rf.Path) {
			continue
		}
		err := p.pull(rf)
		if err == nil {
			p.stats.Seen[rf.Path] = rf.Hash
			silent = 0
			continue
		}
		if errors.Is(err, ErrNotPermitted) {
			return err
		}
		p.stats.Failed[rf.Path] = fsafe.Reason(err)
		if timeout, ok := errors.AsType[net.Error](err); ok && timeout.Timeout() {
			silent++
		} else {
			silent = 0
		}
		if p.ctx.Err() != nil || p.conn.Closed() || silent == maxSilentRequests {
			return err
		}
	}
	return nil
}
