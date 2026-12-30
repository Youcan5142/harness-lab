package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func get(t *testing.T, h http.Handler, url string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func TestSmokeHealth(t *testing.T) {
	rec := get(t, NewHandler(""), "/api/health")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("health: %d %s", rec.Code, rec.Body)
	}
}

func TestSubnetReturnsInfo(t *testing.T) {
	rec := get(t, NewHandler(""), "/api/subnet?cidr=192.168.10.7/24")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %s", ct)
	}
	var got SubnetInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := SubnetInfo{CIDR: "192.168.10.0/24", Network: "192.168.10.0", Broadcast: "192.168.10.255",
		FirstUsable: "192.168.10.1", LastUsable: "192.168.10.254", UsableCount: 254}
	if got != want {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestSubnetRejectsBadInput(t *testing.T) {
	rec := get(t, NewHandler(""), "/api/subnet?cidr=nope")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "nope") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestServesStaticFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>hi</h1>"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := get(t, NewHandler(dir), "/")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "hi") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if rec := get(t, NewHandler(""), "/"); rec.Code != http.StatusNotFound {
		t.Errorf("静的ファイルなしなら 404: %d", rec.Code)
	}
}
