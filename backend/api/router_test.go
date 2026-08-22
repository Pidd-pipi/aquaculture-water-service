package api

import (
	"example.com/aquaculture-water-service/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func routerForTest() http.Handler {
	return NewRouter(store.New(), fstest.MapFS{"index.html": {Data: []byte("ponds")}, "app.js": {Data: []byte("fetch('/api/ponds')")}})
}

func TestPondCollectionAndStaticPage(t *testing.T) {
	server := httptest.NewServer(routerForTest())
	defer server.Close()
	for _, path := range []string{"/healthz", "/api/ponds", "/", "/app.js"} {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != 200 {
			t.Fatalf("%s: got %d", path, response.StatusCode)
		}
		response.Body.Close()
	}
}

func TestInterventionRejectsBadAndAcceptsGood(t *testing.T) {
	server := httptest.NewServer(routerForTest())
	defer server.Close()
	bad, _ := http.Post(server.URL+"/api/ponds/pond-01/interventions", "application/json", strings.NewReader(`{"action":""}`))
	if bad.StatusCode != 400 {
		t.Fatalf("bad status: %d", bad.StatusCode)
	}
	bad.Body.Close()
	good, _ := http.Post(server.URL+"/api/ponds/pond-01/interventions", "application/json", strings.NewReader(`{"action":"aerate"}`))
	if good.StatusCode != 200 {
		t.Fatalf("good status: %d", good.StatusCode)
	}
	good.Body.Close()
}
