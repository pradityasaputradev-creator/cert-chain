package api

import (
	"crypto/ecdsa"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

func New(chain *core.Chain, key *ecdsa.PrivateKey) http.Handler {
	var mu sync.Mutex
	mux := http.NewServeMux()

	mux.HandleFunc("POST /issue", func(w http.ResponseWriter, r *http.Request) {
		hash, err := fileHash(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()

		tx := core.Transaction{Type: core.TxIssue, CertHash: hash, Timestamp: time.Now().Unix()}
		if err := tx.Sign(key); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		last := chain.Last()
		block, err := core.NewBlock(last.Index+1, last.Hash, []core.Transaction{tx})
		if err == nil {
			err = chain.AddBlock(block)
		}
		if err != nil {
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
