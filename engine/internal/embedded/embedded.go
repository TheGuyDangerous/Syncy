package embedded

import (
	"context"
	"errors"
	"net"
	"os"
	"sync"

	"github.com/TheGuyDangerous/Syncy/engine/internal/daemon"
)

type Options struct {
	DataDir    string `json:"data_dir"`
	DeviceName string `json:"device_name"`
	Token      string `json:"token"`
	ListenAddr string `json:"listen_addr"`
}

type engine struct {
	options Options
	api     string
	cancel  context.CancelFunc
	ended   chan struct{}
}

var (
	mu      sync.Mutex
	running *engine
)

func Start(options Options) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if running != nil {
		if running.options == options && running.alive() {
			return running.api, nil
		}
		running.stop()
		running = nil
	}
	started, err := start(options)
	if err != nil {
		return "", err
	}
	running = started
	return running.api, nil
}

func start(options Options) (*engine, error) {
	if options.DataDir == "" || options.Token == "" {
		return nil, errors.New("embedded: the engine needs a data folder and a token")
	}
	if err := os.Setenv("TMPDIR", options.DataDir); err != nil {
		return nil, err
	}
	ready := make(chan string, 1)
	d, err := daemon.New(daemon.Config{
		DataDir:    options.DataDir,
		DeviceName: options.DeviceName,
		Token:      options.Token,
		ListenAddr: options.ListenAddr,
		APIAddr:    "127.0.0.1:0",
		Ready:      func(api net.Addr) { ready <- api.String() },
	})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	e := &engine{options: options, cancel: cancel, ended: make(chan struct{})}
	go func() {
		defer close(e.ended)
		err = errors.Join(d.Run(ctx), d.Close())
	}()
	select {
	case e.api = <-ready:
		return e, nil
	case <-e.ended:
		cancel()
		return nil, err
	}
}

func (e *engine) alive() bool {
	select {
	case <-e.ended:
		return false
	default:
		return true
	}
}

func (e *engine) stop() {
	e.cancel()
	<-e.ended
}
