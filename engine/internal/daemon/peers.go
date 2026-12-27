package daemon

import (
	"slices"
	"sync"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

const (
	forgetAfterRounds = 3
	longestPause      = 3
)

type peer struct {
	addrs    []string
	unseen   int
	failures int
	pause    int
	busy     bool
	renewed  bool
	recalled chan struct{}
	again    bool
	missed   bool
}

func (p *peer) renew() { p.failures, p.pause, p.renewed = 0, 0, true }

type peerTable struct {
	mu    sync.Mutex
	known map[core.DeviceID]*peer
}

func newPeerTable() *peerTable { return &peerTable{known: make(map[core.DeviceID]*peer)} }

func (t *peerTable) with(id core.DeviceID, change func(p *peer)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.known[id] == nil {
		t.known[id] = &peer{}
	}
	change(t.known[id])
}

func (t *peerTable) found(id core.DeviceID, addrs []string) (news bool) {
	sorted := slices.Sorted(slices.Values(addrs))
	t.with(id, func(p *peer) {
		p.unseen = 0
		if news = !slices.Equal(p.addrs, sorted); news {
			p.addrs = sorted
			p.renew()
		}
	})
	return news
}

func (t *peerTable) reached(id core.DeviceID) { t.with(id, (*peer).renew) }

func (t *peerTable) addresses(id core.DeviceID) (addrs []string) {
	t.with(id, func(p *peer) { addrs = slices.Clone(p.addrs) })
	return addrs
}

func (t *peerTable) begin(id core.DeviceID) (free bool) {
	t.with(id, func(p *peer) {
		if free = !p.busy && p.pause == 0; free {
			p.busy, p.renewed, p.again, p.missed = true, false, false, false
			p.recalled = make(chan struct{})
		} else if p.busy {
			p.missed = true
		}
	})
	return free
}

func (t *peerTable) recalled(id core.DeviceID) (recalled <-chan struct{}) {
	t.with(id, func(p *peer) { recalled = p.recalled })
	return recalled
}

func (t *peerTable) recallAll() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, p := range t.known {
		if p.busy && !p.again {
			p.again = true
			close(p.recalled)
		}
	}
}

func (t *peerTable) end(id core.DeviceID, reached bool) (again bool) {
	t.with(id, func(p *peer) {
		p.busy, again = false, p.again || p.missed
		switch {
		case reached:
			p.failures = 0
		case !p.renewed:
			p.failures = min(p.failures+1, longestPause)
			p.pause = 1 << p.failures
		}
	})
	return again
}

func (t *peerTable) nextRound() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, p := range t.known {
		p.pause = max(p.pause-1, 0)
		if p.unseen++; p.unseen > forgetAfterRounds {
			p.addrs = nil
		}
	}
}

func (t *peerTable) forgetAddresses() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, p := range t.known {
		p.addrs = nil
	}
}
