package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeAgent struct {
	answer string
	err    error
	calls  int
}

func (f *fakeAgent) Ask(_ context.Context, _ string) (string, error) {
	f.calls++
	return f.answer, f.err
}

type fakeHistory struct {
	saved   []Entry
	list    []Entry
	saveErr error
}

func (f *fakeHistory) Save(_ context.Context, e Entry) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = append(f.saved, e)
	return nil
}

func (f *fakeHistory) List(_ context.Context, _ int) ([]Entry, error) {
	return f.list, nil
}

func do(t *testing.T, agent AgentClient, history HistoryStore, method, path, body string) (int, map[string]any, []byte) {
	t.Helper()
	app := newApp(agent, history)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	var obj map[string]any
	_ = json.Unmarshal(raw, &obj)
	return resp.StatusCode, obj, raw
}

func TestAskReturnsAnswer(t *testing.T) {
	agent := &fakeAgent{answer: "olá"}
	history := &fakeHistory{}
	status, body, _ := do(t, agent, history, http.MethodPost, "/ask", `{"question":"oi?"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if body["answer"] != "olá" || body["question"] != "oi?" {
		t.Fatalf("body = %v", body)
	}
	if len(history.saved) != 1 || history.saved[0].Answer != "olá" {
		t.Fatalf("history.saved = %v", history.saved)
	}
}

func TestAskRejectsEmptyQuestion(t *testing.T) {
	agent := &fakeAgent{answer: "x"}
	status, body, _ := do(t, agent, &fakeHistory{}, http.MethodPost, "/ask", `{"question":"  "}`)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
	if body["error"] != "a pergunta não pode ser vazia" {
		t.Fatalf("error = %v", body["error"])
	}
	if agent.calls != 0 {
		t.Fatalf("agent called %d times, want 0", agent.calls)
	}
}

func TestAskRejectsInvalidJSON(t *testing.T) {
	agent := &fakeAgent{answer: "x"}
	status, _, _ := do(t, agent, &fakeHistory{}, http.MethodPost, "/ask", `not json`)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
	if agent.calls != 0 {
		t.Fatalf("agent called %d times, want 0", agent.calls)
	}
}

func TestAskAgentFailure(t *testing.T) {
	agent := &fakeAgent{err: errors.New("boom")}
	status, body, _ := do(t, agent, &fakeHistory{}, http.MethodPost, "/ask", `{"question":"oi?"}`)
	if status != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", status)
	}
	if body["error"] != "o agente não respondeu, tente novamente" {
		t.Fatalf("error = %v", body["error"])
	}
}

func TestAskHistoryFailureStillAnswers(t *testing.T) {
	agent := &fakeAgent{answer: "olá"}
	history := &fakeHistory{saveErr: errors.New("firestore fora")}
	status, body, _ := do(t, agent, history, http.MethodPost, "/ask", `{"question":"oi?"}`)
	if status != http.StatusOK || body["answer"] != "olá" {
		t.Fatalf("status = %d body = %v", status, body)
	}
}

func TestHistoryLists(t *testing.T) {
	now := time.Now()
	history := &fakeHistory{list: []Entry{
		{Question: "a", Answer: "1", CreatedAt: now},
		{Question: "b", Answer: "2", CreatedAt: now},
	}}
	status, _, raw := do(t, &fakeAgent{}, history, http.MethodGet, "/history", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	var entries []map[string]any
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("decode: %v (%s)", err, raw)
	}
	if len(entries) != 2 || entries[0]["question"] != "a" || entries[0]["createdAt"] == nil {
		t.Fatalf("entries = %v", entries)
	}
}

func TestHealth(t *testing.T) {
	status, body, _ := do(t, &fakeAgent{}, &fakeHistory{}, http.MethodGet, "/", "")
	if status != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("status = %d body = %v", status, body)
	}
}

func TestHTTPAgentClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ask" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		_ = json.NewEncoder(w).Encode(map[string]string{"answer": "eco: " + in["question"]})
	}))
	defer srv.Close()

	c := &httpAgentClient{baseURL: srv.URL, client: srv.Client()}
	got, err := c.Ask(context.Background(), "oi")
	if err != nil || got != "eco: oi" {
		t.Fatalf("got %q, err %v", got, err)
	}
}

func TestHTTPAgentClientNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := &httpAgentClient{baseURL: srv.URL, client: srv.Client()}
	if _, err := c.Ask(context.Background(), "oi"); err == nil {
		t.Fatal("want error on 503")
	}
}

func TestAskAgentErrorMessagePassedThrough(t *testing.T) {
	agent := &fakeAgent{err: &agentError{status: 503, message: "cota do Gemini esgotada no seu projeto, tente de novo em instantes"}}
	status, body, _ := do(t, agent, &fakeHistory{}, http.MethodPost, "/ask", `{"question":"oi?"}`)
	if status != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", status)
	}
	if body["error"] != "cota do Gemini esgotada no seu projeto, tente de novo em instantes" {
		t.Fatalf("error = %v", body["error"])
	}
}

func TestHTTPAgentClientCarriesAgentMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"cota esgotada"}`))
	}))
	defer srv.Close()

	c := &httpAgentClient{baseURL: srv.URL, client: srv.Client()}
	_, err := c.Ask(context.Background(), "oi")
	var ae *agentError
	if !errors.As(err, &ae) || ae.message != "cota esgotada" || ae.status != 503 {
		t.Fatalf("err = %#v", err)
	}
}
