package api

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"cert-chain/internal/core"
)

func TestAPIKey(t *testing.T) {
	chain, err := core.NewChain(nil)
	if err != nil {
		t.Fatal(err)
	}
	ok := func(core.TxType, string) error { return nil }

	cases := []struct {
		server, client string
		want           int
	}{
		{"rahasia", "rahasia", 200},
		{"rahasia", "salah", 401},
		{"rahasia", "", 401},
		{"", "", 401},
	}
	for _, path := range []string{"/issue", "/revoke"} {
		for _, c := range cases {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			file, err := form.CreateFormFile("file", "ijazah.txt")
			if err != nil {
				t.Fatal(err)
			}
			file.Write([]byte("isi"))
			form.Close()

			req := httptest.NewRequest(http.MethodPost, path, &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			req.Header.Set("X-API-Key", c.client)
			res := httptest.NewRecorder()
			New(chain, ok, c.server).ServeHTTP(res, req)
			if res.Code != c.want {
				t.Fatalf("%s server=%q client=%q: %d", path, c.server, c.client, res.Code)
			}
		}
	}
}
