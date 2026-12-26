package session

import (
	"fmt"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

const shortLimit = 300 * time.Millisecond

func silentAbout(share FolderSource, quiet func(protocol.Frame) bool) func(transport.Stream, protocol.Frame) {
	return func(s transport.Stream, frame protocol.Frame) {
		if !quiet(frame) {
			ServeFrame(s, frame, share)
			_ = s.Close()
		}
	}
}

func TestSilentPeerEndsTheRequest(t *testing.T) {
	for _, quietType := range []protocol.MessageType{protocol.TypeFolderSummary, protocol.TypeBlockRequest} {
		src, dst := t.TempDir(), t.TempDir()
		for i := range 30 {
			writeFile(t, src, fmt.Sprintf("%02d.txt", i), fmt.Appendf(nil, "file %d", i))
		}
		conn := connectToFrames(t, silentAbout(share(t, src), func(f protocol.Frame) bool { return f.Type == quietType }))
		start := time.Now()
		_, err := Pull(testContext(t), conn, "f", dst, scanDir(t, dst), WithTimeout(shortLimit))
		if took := time.Since(start); err == nil || took > 5*time.Second {
			t.Errorf("silence on %s: err %v after %s", quietType, err, took)
		}
		assertNoLeftovers(t, dst)
	}
}

func TestSilenceAboutOneFileDoesNotStopTheOthers(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		writeFile(t, src, name, []byte(name))
	}
	conn := connectToFrames(t, silentAbout(share(t, src), func(f protocol.Frame) bool {
		var req protocol.BlockRequest
		return protocol.Decode(f, &req) == nil && req.Path == "b.txt"
	}))
	stats, err := Pull(testContext(t), conn, "f", dst, scanDir(t, dst), WithTimeout(shortLimit))
	if err != nil {
		t.Fatal(err)
	}
	assertSameFile(t, src, dst, "a.txt")
	assertSameFile(t, src, dst, "c.txt")
	if len(stats.Failed) != 1 || stats.Failed["b.txt"] == "" {
		t.Errorf("failed = %v, want b.txt", stats.Failed)
	}
}
