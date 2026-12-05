package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeAnswerer struct {
	answer string
	err    error
	calls  int
}

func (f *fakeAnswerer) Answer(_ context.Context, _ string) (string, error) {
	f.calls++
	return f.answer, f.err
}

func post(t *testing.T, a Answerer, body string) (int, map[string]string) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ask", strings.NewReader(body))
	newServer(a).ServeHTTP(rec, req)
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestAskOK(t *testing.T) {
	status, out := post(t, &fakeAnswerer{answer: "Cloud Run é…"}, `{"question":"O que é Cloud Run?"}`)
	if status != http.StatusOK || out["answer"] != "Cloud Run é…" {
		t.Fatalf("status = %d out = %v", status, out)
	}
}

func TestAskEmpty(t *testing.T) {
	a := &fakeAnswerer{answer: "x"}
	status, out := post(t, a, `{"question":""}`)
	if status != http.StatusBadRequest || out["error"] != "a pergunta não pode ser vazia" {
		t.Fatalf("status = %d out = %v", status, out)
	}
	if a.calls != 0 {
		t.Fatalf("answerer called %d times", a.calls)
	}
}

func TestAskQuota(t *testing.T) {
	status, out := post(t, &fakeAnswerer{err: errQuota}, `{"question":"oi"}`)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
	if out["error"] != "cota do Gemini esgotada no seu projeto, tente de novo em instantes" {
		t.Fatalf("error = %q", out["error"])
	}
}

func TestAskOtherError(t *testing.T) {
	status, out := post(t, &fakeAnswerer{err: errors.New("boom")}, `{"question":"oi"}`)
	if status != http.StatusInternalServerError || out["error"] != "erro ao gerar resposta" {
		t.Fatalf("status = %d out = %v", status, out)
	}
}

func TestAskWrongMethod(t *testing.T) {
	rec := httptest.NewRecorder()
	newServer(&fakeAnswerer{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ask", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	newServer(&fakeAnswerer{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}

func TestIsQuotaError(t *testing.T) {
	cases := map[string]bool{
		"Error 429, Message: Resource exhausted": true,
		"rpc error: RESOURCE_EXHAUSTED":          true,
		"Error 400, Message: bad request":        false,
	}
	for msg, want := range cases {
		if got := isQuotaError(errors.New(msg)); got != want {
			t.Errorf("isQuotaError(%q) = %v, want %v", msg, got, want)
		}
	}
}
