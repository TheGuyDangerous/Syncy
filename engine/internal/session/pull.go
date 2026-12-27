package session

import (
	"context"
	"errors"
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
		config:   config{timeout: requestTimeout, progress: silent{}},
		ctx:      ctx,
		conn:     conn,
		folderID: folderID,
		local:    local,
		blocks:   buildBlockIndex(local),
		swept:    map[string]bool{},
		stats:    newStats(local),
	}
	for _, opt := range opts {
		opt(&p.config)
	}

	root, err := os.OpenRoot(destDir)
	if err != nil {
		return p.stats, err
	}
	defer root.Close()
	p.root = root

	remote, err := requestIndex(ctx, conn, p.timeout, protocol.FolderSummary{FolderID: folderID, Between: p.between})
	if err != nil {
		return p.stats, err
	}
	for _, path := range remote.Unsent {
		p.stats.Failed[path] = "the other device could not read it"
	}
	for _, path := range remote.Waiting {
		p.stats.Waiting[path] = true
	}
	p.progress.Planned(p.outstanding(remote.Files))
	err = p.pullAll(remote.Files)
	return p.stats, err
}

func (p *puller) usable(rf protocol.FileMeta) bool {
	if p.local.Unknown(rf.Path) {
		return !rf.Deleted && p.local.Gave(rf.Path, rf.Hash)
	}
	return !rf.Deleted && !p.leftUntilTheRound(rf.Path)
}

func (p *puller) leftUntilTheRound(path string) bool {
	_, here := p.local.Files[path]
	_, before := p.agreed[path]
	return p.between && before && !here
}

func (p *puller) pullAll(files []protocol.FileMeta) error {
	timeouts := 0
	for _, rf := range files {
		if !p.usable(rf) {
			continue
		}
		agreed, err := p.pull(rf)
		if err == nil {
			p.stats.Agreed[rf.Path] = agreed
			timeouts = 0
			continue
		}
		if errors.Is(err, ErrNotPermitted) || errors.Is(err, ErrNotOffered) {
			return err
		}
		p.stats.Failed[rf.Path] = fsafe.Reason(err)
		if timeout, ok := errors.AsType[net.Error](err); ok && timeout.Timeout() {
			timeouts++
		} else {
			timeouts = 0
		}
		if p.ctx.Err() != nil || p.conn.Lost() || timeouts == maxSilentRequests {
			return err
		}
	}
	return nil
}
