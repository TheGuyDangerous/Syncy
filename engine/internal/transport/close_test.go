package transport

import (
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
)

func TestCloseAlsoEndsConnectionsThatNobodyAccepted(t *testing.T) {
	id, err := identity.Generate()
	if err != nil {
		t.Fatal(err)
	}
	ln, err := Listen(id, "127.0.0.1:0", nil)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := Dial(testContext(t), id, ln.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	time.Sleep(100 * time.Millisecond)
	_ = ln.Close()
	for deadline := time.Now().Add(5 * time.Second); !conn.Lost(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the other side still waits for an answer")
		}
	}
}
