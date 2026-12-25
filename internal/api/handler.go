package api

import (
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

// New membuat API. submit menjalankan konsensus untuk satu transaksi.
func New(chain *core.Chain, submit func(core.TxType, string) error, apiKey string) http.Handler {
	mux := http.NewServeMux()

	handle := func(txType core.TxType, done string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// Kalau apiKey belum diatur, semua permintaan ditolak.
			got := []byte(r.Header.Get("X-API-Key"))
			if apiKey == "" || subtle.ConstantTimeCompare(got, []byte(apiKey)) != 1 {
				http.Error(w, "API key salah atau belum diisi", http.StatusUnauthorized)
				return
			}
			hash, err := fileHash(w, r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := submit(txType, hash); err != nil {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			fmt.Fprintln(w, done, hash)
		}
	}
	html := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Frame-Options", "DENY")
			io.WriteString(w, body)
		}
	}
	mux.HandleFunc("GET /{$}", html(page))
	mux.HandleFunc("GET /admin", html(adminPage))
	mux.HandleFunc("POST /issue", handle(core.TxIssue, "diterbitkan:"))
	mux.HandleFunc("POST /revoke", handle(core.TxRevoke, "dicabut:"))

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		hash, err := fileHash(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintln(w, chain.Status(hash))
	})

	return mux
}

// fileHash membaca file upload (maks 5 MB) lalu menghitung hash-nya.
func fileHash(w http.ResponseWriter, r *http.Request) (string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	file, _, err := r.FormFile("file")
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}
	return crypto.Hash(data), nil
}
