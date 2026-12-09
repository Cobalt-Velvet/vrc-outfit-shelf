package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequireLogin(t *testing.T) {
	srv := &server{}
	req := httptest.NewRequest("POST", "/assets", nil)
	rec := httptest.NewRecorder()

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		called = true
	})

	testhandler := srv.requireLogin(next)
	testhandler.ServeHTTP(rec, req)

	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	wantLocation := "/signin"
	if rec.Result().Header.Get("Location") != wantLocation {
		t.Errorf("location = %v, want %v", rec.Result().Header.Get("Location"), wantLocation)
	}

	if called {
		t.Errorf("next called")
	}

}

func TestLimitBody(t *testing.T) {
	h := limitBody(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, err := io.ReadAll(req.Body)
		var tooMuch *http.MaxBytesError
		if errors.As(err, &tooMuch) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		name string
		size int
		want int
	}{
		{"at limit", 64 << 10, http.StatusOK},
		{"over limit", 64<<10 + 1, http.StatusRequestEntityTooLarge},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("a", c.size)))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != c.want {
				t.Errorf("status = %v, want %v", rec.Code, c.want)
			}
		})
	}
}
