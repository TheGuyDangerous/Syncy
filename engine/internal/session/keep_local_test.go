package session

import (
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func TestPullKeepsFilesThatChangedSinceTheScan(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, src, "edited.txt", []byte("remote edit"))
	writeFile(t, src, "new.txt", []byte("remote new"))
	writeFile(t, src, "equal.txt", []byte("the same on both"))
	writeFile(t, dst, "edited.txt", []byte("before"))
	local := scanDir(t, dst)
	writeFile(t, dst, "edited.txt", []byte("typed during the sync"))
	writeFile(t, dst, "new.txt", []byte("made during the sync"))
	writeFile(t, dst, "equal.txt", []byte("the same on both"))

	stats, err := Pull(testContext(t), connectTo(t, share(t, src)), "f", dst, local)
	if err != nil {
		t.Fatal(err)
	}
	if got := readFileAt(t, filepath.Join(dst, "edited.txt")); got != "typed during the sync" {
		t.Errorf("edited.txt = %q", got)
	}
	if got := readFileAt(t, filepath.Join(dst, "new.txt")); got != "made during the sync" {
		t.Errorf("new.txt = %q", got)
	}
	if len(stats.Failed) != 2 || len(stats.Same) != 1 || stats.Same["equal.txt"].IsZero() {
		t.Errorf("failed %v, same %v", stats.Failed, stats.Same)
	}
}

func TestTwoTransfersOfOneFileNeverMix(t *testing.T) {
	dst := t.TempDir()
	local := scanDir(t, dst)
	slowSrc, fastSrc := t.TempDir(), t.TempDir()
	writeFile(t, slowSrc, "movie.bin", deterministicBytes(300*1024, 1))
	writeFile(t, fastSrc, "movie.bin", deterministicBytes(200*1024, 2))

	slowShare := share(t, slowSrc)
	started, goOn := make(chan struct{}), make(chan struct{})
	slow := connectToFrames(t, func(s transport.Stream, frame protocol.Frame) {
		defer s.Close()
		if frame.Type != protocol.TypeBlockRequest {
			ServeFrame(s, frame, slowShare)
			return
		}
		var req protocol.BlockRequest
		_ = protocol.Decode(frame, &req)
		folder, _ := slowShare("f")
		first, rest := req, req
		first.Blocks, rest.Blocks = req.Blocks[:1], req.Blocks[1:]
		_ = sendBlocks(s, folder, first)
		close(started)
		<-goOn
		_ = sendBlocks(s, folder, rest)
	})

	type outcome struct {
		stats Stats
		err   error
	}
	done := make(chan outcome, 1)
	go func() {
		stats, err := Pull(testContext(t), slow, "f", dst, local)
		done <- outcome{stats, err}
	}()
	<-started
	if _, err := Pull(testContext(t), connectTo(t, share(t, fastSrc)), "f", dst, local); err != nil {
		t.Fatal(err)
	}
	close(goOn)
	late := <-done
	if late.err != nil || late.stats.Failed["movie.bin"] == "" || len(late.stats.Same) != 0 {
		t.Errorf("the later transfer gave %+v, err %v", late.stats, late.err)
	}
	assertSameFile(t, fastSrc, dst, "movie.bin")
	assertNoLeftovers(t, dst)
}
