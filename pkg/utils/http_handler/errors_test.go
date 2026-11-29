package http_handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
)

func TestErrorStatus(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"plain error", errors.New("boom"), http.StatusInternalServerError},
		{"missing document", storageTY.ErrNoDocuments, http.StatusNotFound},
		{"wrapped missing document", fmt.Errorf("load: %w", storageTY.ErrNoDocuments), http.StatusNotFound},
		{"bad request", BadRequest(errors.New("x")), http.StatusBadRequest},
		{"forbidden", Forbidden(errors.New("x")), http.StatusForbidden},
		{"not found", NotFound(errors.New("x")), http.StatusNotFound},
		{"conflict", Conflict(errors.New("x")), http.StatusConflict},
		{"explicit status wins over missing document", Forbidden(storageTY.ErrNoDocuments), http.StatusForbidden},
		{"status survives wrapping", fmt.Errorf("ctx: %w", Conflict(errors.New("x"))), http.StatusConflict},
	}
	for _, tc := range cases {
		if got := ErrorStatus(tc.err); got != tc.want {
			t.Errorf("%s: ErrorStatus = %d, want %d", tc.name, got, tc.want)
		}
	}
	if WithStatus(http.StatusBadRequest, nil) != nil {
		t.Error("WithStatus(nil) must stay nil")
	}
	inner := errors.New("inner")
	if wrapped := BadRequest(inner); wrapped.Error() != "inner" || !errors.Is(wrapped, inner) {
		t.Errorf("BadRequest must keep the message and unwrap: %v", wrapped)
	}
}

func TestUpdateDataStatus(t *testing.T) {
	run := func(body string, updateFn func() error) int {
		r := httptest.NewRequest(http.MethodDelete, "/api/user", strings.NewReader(body))
		w := httptest.NewRecorder()
		ids := []string{}
		UpdateData(w, r, &ids, func(f []storageTY.Filter, p *storageTY.Pagination, d []byte) (interface{}, error) {
			return "ok", updateFn()
		})
		return w.Code
	}
	ok := func() error { return nil }
	if got := run(`["a"]`, ok); got != http.StatusOK {
		t.Errorf("success: %d", got)
	}
	if got := run(`not json`, ok); got != http.StatusBadRequest {
		t.Errorf("malformed body: %d, want 400", got)
	}
	if got := run(`["a"]`, func() error { return Forbidden(errors.New("no")) }); got != http.StatusForbidden {
		t.Errorf("forbidden: %d, want 403", got)
	}
	if got := run(`["a"]`, func() error { return storageTY.ErrNoDocuments }); got != http.StatusNotFound {
		t.Errorf("missing: %d, want 404", got)
	}
	if got := run(`["a"]`, func() error { return errors.New("db down") }); got != http.StatusInternalServerError {
		t.Errorf("internal: %d, want 500", got)
	}
}

func TestLoadEntityMalformedIsBadRequest(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/gateway", strings.NewReader(`{"id":`))
	w := httptest.NewRecorder()
	entity := map[string]interface{}{}
	err := LoadEntity(w, r, &entity)
	if ErrorStatus(err) != http.StatusBadRequest {
		t.Fatalf("LoadEntity malformed: err=%v status=%d, want 400", err, ErrorStatus(err))
	}
}
