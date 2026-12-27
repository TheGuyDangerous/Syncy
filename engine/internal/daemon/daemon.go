package daemon

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/api"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/discovery"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fswatch"
	"github.com/TheGuyDangerous/Syncy/engine/internal/history"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/logfile"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/nat"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/syncengine"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

const (
	contactInterval      = 30 * time.Second
	untrustedIdleTimeout = 15 * time.Second
	exitLimit            = 2 * time.Second
)

type Config struct {
	DataDir    string
	ListenAddr string
	APIAddr    string
	Log        *logfile.File
	Token      string
	DeviceName string
	Ready      func(api net.Addr)
}

type Daemon struct {
	cfg    Config
	id     *identity.Identity
	store  *metadata.Store
	engine *syncengine.Engine
	record *history.Recorder
	token  string

	strangerLimit time.Duration

	interval  time.Duration
	peers     *peerTable
	search    func(ctx context.Context, deviceID string, port int, every time.Duration) <-chan discovery.Peer
	mapPort   func(ctx context.Context, port int) (nat.Mapping, error)
	pulling   sync.Map
	openWatch func(dir string) (*fswatch.Watcher, error)
	audience  audience
	arrived   chan core.DeviceID

	epMu     sync.Mutex
	listenIP net.IP
	port     int
	external string
}

func DefaultDataDir() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "syncy"), err
}

func New(cfg Config) (*Daemon, error) {
	if cfg.DataDir == "" {
		dir, err := DefaultDataDir()
		if err != nil {
			return nil, err
		}
		cfg.DataDir = dir
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":22067"
	}
	if cfg.APIAddr == "" {
		cfg.APIAddr = "127.0.0.1:22068"
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}

	id, err := identity.LoadOrCreate(filepath.Join(cfg.DataDir, "device.key"))
	if err != nil {
		return nil, err
	}
	store, err := metadata.Open(filepath.Join(cfg.DataDir, "syncy.db"))
	if err != nil {
		return nil, err
	}
	token := cfg.Token
	if token == "" {
		if token, err = loadOrCreateToken(filepath.Join(cfg.DataDir, "api-token")); err != nil {
			_ = store.Close()
			return nil, err
		}
	}
	engine := syncengine.New(id, store)
	engine.SetDeviceName(cfg.DeviceName)
	record := history.New(store)
	engine.Activity().SetRecorder(record.Record)

	return &Daemon{
		cfg:    cfg,
		id:     id,
		store:  store,
		engine: engine,
		record: record,
		token:  token,

		strangerLimit: untrustedIdleTimeout,

		interval:  contactInterval,
		peers:     newPeerTable(),
		search:    discovery.Watch,
		mapPort:   nat.Map,
		openWatch: fswatch.New,
		arrived:   make(chan core.DeviceID),
	}, nil
}

func (d *Daemon) Engine() *syncengine.Engine { return d.engine }
func (d *Daemon) DeviceID() core.DeviceID    { return d.id.ID() }
func (d *Daemon) Token() string              { return d.token }
func (d *Daemon) DataDir() string            { return d.cfg.DataDir }
func (d *Daemon) Close() error               { return d.store.Close() }

func (d *Daemon) Run(ctx context.Context) error {
	d.engine.SetEndpointSource(d.endpoints)

	apiLn, err := net.Listen("tcp", d.cfg.APIAddr)
	if err != nil {
		return fmt.Errorf("daemon: control API cannot bind %s: %w", d.cfg.APIAddr, err)
	}
	go d.record.Run(ctx)
	defer d.record.Flush()
	ln, err := transport.Listen(d.id, d.cfg.ListenAddr, d.authorize)
	d.engine.Activity().SyncPort(d.cfg.ListenAddr, err)

	control := api.New(d.engine, d.token, filepath.Join(d.cfg.DataDir, "ai.json"))
	control.Log = d.cfg.Log
	httpSrv := &http.Server{
		Handler:     control,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	go func() { _ = httpSrv.Serve(apiLn) }()
	if d.cfg.Ready != nil {
		d.cfg.Ready(apiLn.Addr())
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	if err != nil {
		<-ctx.Done()
		return nil
	}
	defer ln.Close()
	d.setListenAddr(ln.Addr())
	d.engine.SetSyncer(func(folderID string) []core.DeviceID { return d.syncNow(ctx, folderID) })

	var running sync.WaitGroup
	running.Go(func() { d.acceptLoop(ctx, ln) })
	running.Go(d.engine.MarkFolders)
	running.Go(func() { d.watchFolders(ctx) })
	running.Go(func() { d.keepPortMapped(ctx) })
	running.Go(func() { (&contacts{Daemon: d}).run(ctx) })

	<-ctx.Done()
	waitAtMost(exitLimit, &running)
	return nil
}

func waitAtMost(limit time.Duration, running *sync.WaitGroup) {
	done := make(chan struct{})
	go func() {
		running.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(limit):
	}
}

func (d *Daemon) authorize(peerID core.DeviceID, _ *x509.Certificate) error {
	if peerID == "" {
		return errors.New("daemon: peer has no device identity")
	}
	return nil
}

func (d *Daemon) trusted(id core.DeviceID) bool {
	dev, err := d.store.GetDevice(id)
	return err == nil && dev.Trusted
}

func (d *Daemon) acceptLoop(ctx context.Context, ln *transport.Listener) {
	var open sync.WaitGroup
	defer open.Wait()
	for {
		conn, err := ln.Accept(ctx)
		if err != nil {
			if ctx.Err() == nil {
				d.engine.Activity().SyncPort(d.cfg.ListenAddr, err)
			}
			return
		}
		open.Go(func() { d.serveConn(ctx, conn) })
	}
}

func (d *Daemon) serveConn(ctx context.Context, conn *transport.Conn) {
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()
	if d.trusted(conn.Peer()) {
		d.peers.reached(conn.Peer())
		d.serveTrusted(ctx, conn)
		return
	}
	d.serveUntrusted(ctx, conn)
}

func (d *Daemon) serveTrusted(ctx context.Context, conn *transport.Conn) {
	files := newSharedFiles(d.engine)
	defer d.audience.join(conn)()
	defer d.keepSeen(ctx, conn.Peer())()
	for {
		s, err := conn.AcceptStream(ctx)
		if err != nil {
			return
		}
		go d.serveTrustedStream(ctx, s, conn.Peer(), files)
	}
}

func (d *Daemon) serveTrustedStream(ctx context.Context, s transport.Stream, peer core.DeviceID, files *sharedFiles) {
	defer s.Close()
	frame, err := protocol.ReadFrame(s)
	if err != nil {
		return
	}
	if !d.trusted(peer) {
		d.answerUntrusted(ctx, s, peer, frame)
		return
	}
	switch frame.Type {
	case protocol.TypeFriendRequest:
		var req protocol.FriendRequest
		if protocol.Decode(frame, &req) != nil || req.FromID != string(peer) {
			return
		}
		d.engine.RefreshFriend(peer, req.FromName, req.Endpoints)
		_ = protocol.WriteMessage(s, protocol.TypeFriendResponse, d.engine.Greeting())
	case protocol.TypeFriendResponse:
		var resp protocol.FriendResponse
		if protocol.Decode(frame, &resp) != nil {
			return
		}
		d.engine.RefreshFriend(peer, "", resp.Endpoints)
		_ = protocol.WriteMessage(s, protocol.TypeFriendResponse, d.engine.Greeting())
		d.arrive(ctx, peer)
	case protocol.TypeFolderListRequest:
		if shared, err := files.list(); err == nil {
			_ = protocol.WriteMessage(s, protocol.TypeFolderListResponse, protocol.FolderListResponse{Folders: shared})
		}
	default:
		d.serveFolder(s, peer, frame, files)
	}
}

func (d *Daemon) serveUntrusted(ctx context.Context, conn *transport.Conn) {
	wait, cancel := context.WithTimeout(ctx, d.strangerLimit)
	defer cancel()
	s, err := conn.AcceptStream(wait)
	if err != nil {
		return
	}
	defer s.Close()
	setStreamDeadline(s, d.strangerLimit)
	frame, err := protocol.ReadFrame(s)
	if err != nil {
		return
	}
	d.answerUntrusted(ctx, s, conn.Peer(), frame)
}

func (d *Daemon) answerUntrusted(ctx context.Context, s transport.Stream, peer core.DeviceID, frame protocol.Frame) {
	switch frame.Type {
	case protocol.TypeFriendRequest:
		var req protocol.FriendRequest
		if protocol.Decode(frame, &req) != nil || req.FromID != string(peer) {
			d.replyUntrusted(s, protocol.TypeError, protocol.ErrorMsg{
				Code: "bad-request", Message: "friend request does not match the connection identity",
			})
			return
		}
		if err := d.engine.RecordFriendRequest(peer, req.FromName, req.Endpoints); err != nil {
			d.replyUntrusted(s, protocol.TypeError, protocol.ErrorMsg{
				Code: "internal", Message: "could not record the friend request",
			})
			return
		}
		d.replyUntrusted(s, protocol.TypeAck, protocol.Ack{Marker: "pending"})
	case protocol.TypeFriendResponse:
		var resp protocol.FriendResponse
		if protocol.Decode(frame, &resp) != nil {
			return
		}
		if resp.Accepted && d.engine.ApplyFriendResponse(peer, resp.Name, resp.Endpoints) {
			slog.Info("friend request accepted by peer", "device", peer)
			d.replyUntrusted(s, protocol.TypeAck, protocol.Ack{Marker: "trusted"})
			d.peers.reached(peer)
			d.arrive(ctx, peer)
			return
		}
		d.replyUntrusted(s, protocol.TypeError, protocol.ErrorMsg{
			Code: "unexpected", Message: "no outgoing friend request for this device",
		})
	default:
		d.replyUntrusted(s, protocol.TypeError, protocol.ErrorMsg{
			Code: "untrusted", Message: "this device is not trusted; only friend requests are accepted",
		})
	}
}

func (d *Daemon) replyUntrusted(s transport.Stream, typ protocol.MessageType, msg any) {
	if protocol.WriteMessage(s, typ, msg) != nil {
		return
	}
	setStreamDeadline(s, d.strangerLimit)
	_, _ = io.Copy(io.Discard, s)
}

func setStreamDeadline(s transport.Stream, timeout time.Duration) {
	if dl, ok := s.(interface{ SetReadDeadline(time.Time) error }); ok {
		_ = dl.SetReadDeadline(time.Now().Add(timeout))
	}
}

func loadOrCreateToken(path string) (string, error) {
	if data, err := os.ReadFile(path); err == nil {
		return strings.TrimSpace(string(data)), nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	token, err := api.GenerateToken()
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(token), 0o600); err != nil {
		return "", err
	}
	return token, nil
}
