package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"

	"runwatch/internal/domain"
)

// Only local TCP ports are configurable. An SSH tunnel can terminate on
// another machine's loopback listener. Never forward cookies or redirects.
func readPeer(ctx context.Context, port int) (domain.FleetHost, error) {
	var h domain.FleetHost
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/api/fleet/local", port), nil)
	if err != nil {
		return h, err
	}
	client := http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return h, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return h, fmt.Errorf("peer status %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return h, err
	}
	if err = json.Unmarshal(b, &h); err != nil || h.Runners == nil || h.At.IsZero() || h.Stale || time.Since(h.At) > time.Minute || time.Until(h.At) > time.Minute {
		return h, errors.New("invalid or expired runner snapshot")
	}
	return h, nil
}

type peer struct {
	name string
	port int
	mu   sync.Mutex
	last domain.FleetHost
}

func (p *peer) read(ctx context.Context) domain.FleetHost {
	p.mu.Lock()
	defer p.mu.Unlock()
	h, err := readPeer(ctx, p.port)
	if err == nil {
		h.Name, h.Local = p.name, false
		p.last = h
		return h
	}
	old := p.last
	old.Name, old.Stale = p.name, true
	return old
}

// The local endpoint is never recursive, even with peers on both machines.
func (s *server) mountFleet(mux *http.ServeMux, ports map[string]int) {
	var peers []*peer
	for name, port := range ports {
		peers = append(peers, &peer{name: name, port: port})
	}
	sort.Slice(peers, func(i, j int) bool { return peers[i].name < peers[j].name })
	local := func() domain.FleetHost {
		h := domain.ProjectFleet(s.core.Snapshot())
		h.Name, h.Local = "This PC", true
		return h
	}
	mux.HandleFunc("GET /api/fleet/local", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, local()) })
	mux.HandleFunc("GET /api/fleet", func(w http.ResponseWriter, r *http.Request) {
		hosts := make([]domain.FleetHost, len(peers)+1)
		var wg sync.WaitGroup
		for i, p := range peers {
			wg.Go(func() { hosts[i+1] = p.read(r.Context()) })
		}
		wg.Wait()
		hosts[0] = local()
		reply(w, http.StatusOK, hosts)
	})
}
