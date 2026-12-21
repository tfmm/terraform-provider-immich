package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBulkAssets(t *testing.T) {
	var method, path, body string
	respond := `[{"assetId":"a1","success":true}]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write([]byte(respond))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "k")
	ctx := context.Background()

	if err := c.AddSharedLinkAssets(ctx, "L", []string{"a1"}); err != nil {
		t.Fatal(err)
	}
	if method != "PUT" || path != "/shared-links/L/assets" || body != `{"assetIds":["a1"]}` {
		t.Errorf("unexpected request %s %s %s", method, path, body)
	}

	if err := c.RemoveTagAssets(ctx, "T", []string{"a1"}); err != nil {
		t.Fatal(err)
	}
	if method != "DELETE" || path != "/tags/T/assets" || body != `{"ids":["a1"]}` {
		t.Errorf("unexpected request %s %s %s", method, path, body)
	}

	respond = `[{"id":"a1","success":false,"error":"duplicate"}]`
	if err := c.AddTagAssets(ctx, "T", []string{"a1"}); err != nil {
		t.Errorf("duplicate on add should be ignored: %v", err)
	}
	respond = `[{"id":"a1","success":false,"error":"not_found"}]`
	if err := c.RemoveTagAssets(ctx, "T", []string{"a1"}); err != nil {
		t.Errorf("not_found on remove should be ignored: %v", err)
	}
	if err := c.AddTagAssets(ctx, "T", []string{"a1"}); err == nil {
		t.Error("not_found on add should fail")
	}
	respond = `[{"assetId":"a1","success":false,"error":"no_permission"}]`
	if err := c.AddSharedLinkAssets(ctx, "L", []string{"a1"}); err == nil {
		t.Error("no_permission should fail")
	}
}
