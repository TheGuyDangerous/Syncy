package daemon

import (
	"context"
	"testing"
)

func rounds(t *testing.T, ctx context.Context, n int, a, b *folderDevice) {
	t.Helper()
	for range n {
		a.syncFrom(t, ctx, b)
		b.syncFrom(t, ctx, a)
	}
}

func (d *folderDevice) syncFrom(t *testing.T, ctx context.Context, other *folderDevice) {
	t.Helper()
	for range 3 {
		if d.syncWithAddr(ctx, other.DeviceID(), other.addr) {
			return
		}
	}
	t.Fatal("devices should reach each other")
}
