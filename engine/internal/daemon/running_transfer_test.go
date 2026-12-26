package daemon

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
)

func TestRunningTransferEndsWhenAccessEnds(t *testing.T) {
	const wanted = 256
	content := strings.Repeat("x", 64<<10)
	block := protocol.BlockRef{Length: len(content), Hash: hashing.OfString(content)}
	request := protocol.BlockRequest{FolderID: "f", Path: "big.txt"}
	for range wanted {
		request.Blocks = append(request.Blocks, block)
	}
	cases := map[string]func(t *testing.T, a, b *folderDevice){
		"paused":         func(t *testing.T, a, _ *folderDevice) { a.share(t, core.SendReceive, true) },
		"receive only":   func(t *testing.T, a, _ *folderDevice) { a.share(t, core.ReceiveOnly, false) },
		"removed friend": func(t *testing.T, a, b *folderDevice) { a.trust(t, b, false) },
	}
	for name, end := range cases {
		t.Run(name, func(t *testing.T) {
			ctx := testContext(t)
			a, b := newFolderPair(t, ctx)
			a.write(t, "big.txt", content)
			s := ask(t, ctx, b.connect(t, ctx, a), protocol.TypeBlockRequest, request)
			if got := answer(t, s); got.Type != protocol.TypeBlockData {
				t.Fatalf("first answer = %s, want %s", got.Type, protocol.TypeBlockData)
			}
			end(t, a, b)
			received := 1
			var err error
			for err == nil && received < wanted {
				if _, err = protocol.ReadFrame(s); err == nil {
					received++
				}
			}
			if err == nil || errors.Is(err, io.EOF) {
				t.Fatalf("got %d of %d blocks and %v, want a broken off transfer", received, wanted, err)
			}
		})
	}
}
