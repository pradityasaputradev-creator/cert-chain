package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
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
			r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
			// Kalau apiKey belum diatur, semua permintaan ditolak.
			got := []byte(r.Header.Get("X-API-Key"))
			if apiKey == "" || subtle.ConstantTimeCompare(got, []byte(apiKey)) != 1 {
				http.Error(w, "API key salah atau belum diisi", http.StatusUnauthorized)
				return
			}
			hash, err := fileHash(w, r, r.FormValue("kode"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			// Terbitkan tanpa kode: buat salt acak baru untuk ijazah ini.
			code := r.FormValue("kode")
			info := ""
			if txType == core.TxIssue {
				if code == "" {
					salt := make([]byte, 16)
					if _, err := rand.Read(salt); err != nil {
						http.Error(w, "gagal membuat salt", http.StatusInternalServerError)
						return
					}
					code = hex.EncodeToString(salt)
					if hash, err = fileHash(w, r, code); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
				}
				info = "\nkode verifikasi: " + code
			}
			if err := submit(txType, hash); err != nil {
				http.Error(w, err.Error()+info, http.StatusConflict)
				return
			}
			fmt.Fprintln(w, done, hash+info)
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
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
		hash, err := fileHash(w, r, r.FormValue("kode"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintln(w, chain.Status(hash))
	})

	return mux
}

// fileHash membaca file upload (maks 5 MB) lalu menghitung hash-nya.
// Dengan kode, dipakai HMAC supaya isi ijazah tidak bisa ditebak dari hash.
// Tanpa kode, SHA-256 biasa (ijazah yang terbit sebelum ada salt).
func fileHash(w http.ResponseWriter, r *http.Request, code string) (string, error) {
	file, _, err := r.FormFile("file")
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}
	if code == "" {
		return crypto.Hash(data), nil
	}
	mac := hmac.New(sha256.New, []byte(code))
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil)), nil
}
