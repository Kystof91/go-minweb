package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouter_Get(t *testing.T) {
	r := NewRouter()
	var gotPath string
	r.GetFunc("/foo", func(w http.ResponseWriter, req *http.Request) {
		gotPath = req.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/foo", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", rec.Code)
	}
	if gotPath != "/foo" {
		t.Errorf("got path %q, want /foo", gotPath)
	}
}

func TestRouter_MethodMismatch(t *testing.T) {
	r := NewRouter()
	r.GetFunc("/foo", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/foo", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("POST /foo: got status %d, want 404", rec.Code)
	}
}

func TestRouter_Param(t *testing.T) {
	r := NewRouter()
	var gotID string
	r.GetFunc("/users/:id", func(w http.ResponseWriter, req *http.Request) {
		gotID = Param(req, "id")
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", rec.Code)
	}
	if gotID != "42" {
		t.Errorf("Param id = %q, want 42", gotID)
	}
}

func TestRouter_NotFound(t *testing.T) {
	r := NewRouter()
	r.GetFunc("/foo", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/bar", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("got status %d, want 404", rec.Code)
	}
}

func TestRouter_RoutePrefix(t *testing.T) {
	r := NewRouter()
	var gotID string
	r.Route("/api", func(r *Router) {
		r.GetFunc("/users/:id", func(w http.ResponseWriter, req *http.Request) {
			gotID = Param(req, "id")
			w.WriteHeader(http.StatusOK)
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/users/99", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", rec.Code)
	}
	if gotID != "99" {
		t.Errorf("Param id = %q, want 99", gotID)
	}
}

func TestRouter_OrderFirstWins(t *testing.T) {
	r := NewRouter()
	var hit string
	r.GetFunc("/users/me", func(w http.ResponseWriter, _ *http.Request) {
		hit = "me"
		w.WriteHeader(http.StatusOK)
	})
	r.GetFunc("/users/:id", func(w http.ResponseWriter, req *http.Request) {
		hit = "id:" + Param(req, "id")
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if hit != "me" {
		t.Errorf("first route should win: got hit %q", hit)
	}

	req = httptest.NewRequest(http.MethodGet, "/users/123", nil)
	rec = httptest.NewRecorder()
	hit = ""
	r.ServeHTTP(rec, req)
	if hit != "id:123" {
		t.Errorf("param route: got hit %q", hit)
	}
}

func TestRouter_Root(t *testing.T) {
	r := NewRouter()
	r.GetFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("root"))
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != "root" {
		t.Errorf("GET /: status=%d body=%q", rec.Code, rec.Body.String())
	}
}
