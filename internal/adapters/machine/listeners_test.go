package machine

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"runwatch/internal/domain"
	"runwatch/internal/fakegh"
)

func TestListenerDiscovery(t *testing.T) {
	root := t.TempDir()
	f, err := fakegh.New(root).AddRunner("example/app", "custom")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	read := func(context.Context) ([]byte, error) { calls++; return json.Marshal([]listener{{Dir: f.Dir, PID: 63}}) }
	m := &Machine{Listeners: cachedListeners(read, time.Minute)}
	for range 2 {
		rows, err := m.Runners(t.Context())
		if err != nil || len(rows) != 1 || rows[0].PID != 63 || rows[0].Service != "" || rows[0].State != domain.ServiceRunning {
			t.Fatal(rows, err)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	cached := cachedListeners(func(ctx context.Context) ([]byte, error) {
		if calls > 1 {
			return nil, errors.New("offline")
		}
		return read(ctx)
	}, 0)
	first, err := cached(t.Context())
	if err != nil || len(first) != 1 {
		t.Fatal(first, err)
	}
	fallback, err := cached(t.Context())
	if err == nil || len(fallback) != 1 || fallback[0].PID != 0 || first[0].PID != 63 {
		t.Fatal(first, fallback, err)
	}
	m.Listeners = cachedListeners(func(context.Context) ([]byte, error) { return []byte("invalid"), nil }, 0)
	if _, err := m.Runners(t.Context()); err == nil {
		t.Fatal("bad data")
	}
	m.Listeners = cachedListeners(func(context.Context) ([]byte, error) { return nil, errors.New("offline") }, 0)
	if _, err := m.Runners(t.Context()); err == nil {
		t.Fatal("missing failure")
	}
}
