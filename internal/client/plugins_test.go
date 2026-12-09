package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetPlugins(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && r.URL.Path == "/plugins" {
			_, _ = w.Write([]byte(`[{"id":"p-1","name":"core","title":"Core","version":"1.0.0","methods":[{"key":"core#a","name":"a","title":"A","description":"d","types":["AssetV1"]}]}]`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	plugins, err := NewClient(server.URL, "token").GetPlugins(context.Background())
	if err != nil || len(plugins) != 1 || len(plugins[0].Methods) != 1 || plugins[0].Methods[0].Key != "core#a" {
		t.Fatalf("GetPlugins failed: %v %+v", err, plugins)
	}
}
