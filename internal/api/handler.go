package api

import (
	"fmt"
	"io"
	"net/http"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

// New membuat API. issue menjalankan konsensus untuk satu hash ijazah.
func New(chain *core.Chain, issue func(certHash string) error) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /issue", func(w http.ResponseWriter, r *http.Request) {
		hash, err := fileHash(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := issue(hash); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		fmt.Fprintln(w, "diterbitkan:", hash)
	})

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
