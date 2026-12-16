package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runwatch/internal/domain"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestReadOnlyFleet(t *testing.T) {
	now := time.Now()
	stubPC := &stub{snap: domain.Snapshot{At: now, Runners: []domain.Runner{{Name: "shared", Dir: "secretFolder", Service: "secretService", Repo: "example/app", State: domain.ServiceRunning}}}}
	peer := httptest.NewServer(New(stubPC, "test", fstest.MapFS{}, nil))
	defer peer.Close()
	u, _ := url.Parse(peer.URL)
	port, _ := strconv.Atoi(u.Port())
	home := httptest.NewServer(NewFleet(stubPC, "test", fstest.MapFS{}, nil, map[string]int{"second": port}))
	defer home.Close()
	check := func(stale bool) {
		t.Helper()
		_, body := get(t, home.URL+"/api/fleet")
		var hosts []domain.FleetHost
		if err := json.Unmarshal([]byte(body), &hosts); err != nil || len(hosts) != 2 || hosts[1].Stale != stale || len(hosts[1].Runners) != 1 || hosts[1].Local || !hosts[0].Local || strings.Contains(body, "secret") {
			t.Fatal(err, body)
		}
	}
	check(false)
	peer.Close()
	check(true)
	_, body := get(t, home.URL+"/api/fleet/local")
	if strings.Contains(body, "second") || strings.Contains(body, "secret") {
		t.Fatal(body)
	}
}
func TestPeerRejectsRedirectsAndMalformedSnapshots(t *testing.T) {
	for _, code := range []int{200, 302, 503} {
		p := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/fleet/local" {
				t.Error("followed redirect")
			}
			w.Header().Set("Location", "/other")
			w.WriteHeader(code)
		}))
		u, _ := url.Parse(p.URL)
		port, _ := strconv.Atoi(u.Port())
		if _, err := readPeer(t.Context(), port); err == nil {
			t.Error("accepted", code)
		}
		p.Close()
	}
}
