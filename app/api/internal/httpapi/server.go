// Package httpapi は ipplan の計算をHTTP（JSON）で画面に渡す層。
package httpapi

import (
	"encoding/json"
	"net/http"

	"harness-sample/app/api/internal/ipplan"
)

// SubnetInfo は GET /api/subnet の返り値。
type SubnetInfo struct {
	CIDR        string `json:"cidr"`
	Network     string `json:"network"`
	Broadcast   string `json:"broadcast"`
	FirstUsable string `json:"firstUsable"`
	LastUsable  string `json:"lastUsable"`
	UsableCount int64  `json:"usableCount"`
}

type errorBody struct {
	Error string `json:"error"`
}

// NewHandler はAPIと（staticDir が空でなければ）画面のファイルを返す http.Handler を作る。
func NewHandler(staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/subnet", subnet)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	if staticDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(staticDir)))
	}
	return mux
}

func subnet(w http.ResponseWriter, r *http.Request) {
	s, err := ipplan.ParseSubnet(r.URL.Query().Get("cidr"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, SubnetInfo{
		CIDR:        s.String(),
		Network:     s.Network.String(),
		Broadcast:   s.Broadcast().String(),
		FirstUsable: s.FirstUsable().String(),
		LastUsable:  s.LastUsable().String(),
		UsableCount: s.UsableCount(),
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
