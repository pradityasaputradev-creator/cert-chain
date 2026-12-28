package api

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"cert-chain/internal/core"
)

func post(t *testing.T, submit func(core.TxType, string) error) (string, string) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	file, err := form.CreateFormFile("file", "ijazah.txt")
	if err != nil {
		t.Fatal(err)
	}
	file.Write([]byte("Budi, 12345, Informatika"))
	form.Close()
	req := httptest.NewRequest("POST", "/issue", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("X-API-Key", "k")
	res := httptest.NewRecorder()
	chain, err := core.NewChain(nil)
	if err != nil {
		t.Fatal(err)
	}
	New(chain, submit, "k").ServeHTTP(res, req)
	lines := strings.Fields(res.Body.String())
	return lines[1], lines[len(lines)-1]
}

func TestSaltPerCertificate(t *testing.T) {
	ok := func(core.TxType, string) error { return nil }
	hash1, code1 := post(t, ok)
	hash2, code2 := post(t, ok)
	if hash1 == hash2 || code1 == code2 || len(code1) != 32 {
		t.Fatalf("file sama harus dapat salt dan hash berbeda: %s %s", hash1, hash2)
	}
}
