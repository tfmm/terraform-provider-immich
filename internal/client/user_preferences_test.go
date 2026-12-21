package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserPreferencesRoundTrip(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/admin/users/u1/preferences" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if r.Method == http.MethodGet || r.Method == http.MethodPatch {
			b, _ := io.ReadAll(r.Body)
			gotBody = string(b)
			_, _ = w.Write([]byte(`{"memories":{"enabled":false,"duration":5},"albums":{"defaultAssetOrder":"desc"}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "k")
	prefs, err := c.UpdateUserPreferences(context.Background(), "u1", UserPreferences{"memories": {"enabled": false}})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody != `{"memories":{"enabled":false}}` {
		t.Errorf("unexpected body %s", gotBody)
	}
	if prefs["memories"]["duration"].(float64) != 5 || prefs["albums"]["defaultAssetOrder"] != "desc" {
		t.Errorf("unexpected prefs %v", prefs)
	}

	if _, err := c.GetUserPreferences(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
}
