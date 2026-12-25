package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	h := New(nil, nil, "")
	for path, text := range map[string]string{"/": "Verifikasi", "/admin": "Terbitkan"} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != 200 || !strings.Contains(res.Body.String(), text) {
			t.Fatalf("%s: %d", path, res.Code)
		}
	}
}
