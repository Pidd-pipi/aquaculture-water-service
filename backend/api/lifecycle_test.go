package api

import (
	"encoding/json"
	"example.com/aquaculture-water-service/domain"
	"example.com/aquaculture-water-service/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func lifecycleRouter() http.Handler {
	return NewRouter(store.New(), fstest.MapFS{"index.html": {Data: []byte("ponds")}})
}

func postIntervention(t *testing.T, server *httptest.Server, pondID, action string) int {
	t.Helper()
	resp, err := http.Post(server.URL+"/api/ponds/"+pondID+"/interventions", "application/json", strings.NewReader(`{"action":"`+action+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func pondState(t *testing.T, server *httptest.Server, pondID string) string {
	t.Helper()
	resp, err := http.Get(server.URL + "/api/ponds")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body struct {
		Ponds []domain.Pond `json:"ponds"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	for _, p := range body.Ponds {
		if p.ID == pondID {
			return p.WaterState
		}
	}
	t.Fatalf("pond %s not found", pondID)
	return ""
}

func TestInterveneAdvanceAttentionToRecovery(t *testing.T) {
	server := httptest.NewServer(lifecycleRouter())
	defer server.Close()
	if code := postIntervention(t, server, "pond-01", "aerate"); code != 200 {
		t.Fatalf("aerate status = %d, want 200", code)
	}
	if got := pondState(t, server, "pond-01"); got != "recovery" {
		t.Fatalf("pond-01 state = %q, want recovery", got)
	}
}

func TestInterveneExchangeAttentionRejected(t *testing.T) {
	server := httptest.NewServer(lifecycleRouter())
	defer server.Close()
	if code := postIntervention(t, server, "pond-01", "exchange"); code != 409 {
		t.Fatalf("exchange on attention status = %d, want 409", code)
	}
	if got := pondState(t, server, "pond-01"); got != "attention" {
		t.Fatalf("pond-01 state changed to %q", got)
	}
}

func TestInterveneExchangeRecoveryToStable(t *testing.T) {
	server := httptest.NewServer(lifecycleRouter())
	defer server.Close()
	if code := postIntervention(t, server, "pond-01", "aerate"); code != 200 {
		t.Fatalf("aerate status = %d, want 200", code)
	}
	if code := postIntervention(t, server, "pond-01", "exchange"); code != 200 {
		t.Fatalf("exchange status = %d, want 200", code)
	}
	if got := pondState(t, server, "pond-01"); got != "stable" {
		t.Fatalf("pond-01 state = %q, want stable", got)
	}
}

func TestInterveneIsolateMovesToAttention(t *testing.T) {
	server := httptest.NewServer(lifecycleRouter())
	defer server.Close()
	if code := postIntervention(t, server, "pond-01", "aerate"); code != 200 {
		t.Fatalf("aerate status = %d, want 200", code)
	}
	if code := postIntervention(t, server, "pond-01", "isolate"); code != 200 {
		t.Fatalf("isolate status = %d, want 200", code)
	}
	if got := pondState(t, server, "pond-01"); got != "attention" {
		t.Fatalf("pond-01 state = %q, want attention", got)
	}
}
