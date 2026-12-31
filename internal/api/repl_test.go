package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/antiartificial/context-kitchen-sink/internal/seed"
	"github.com/antiartificial/contextdb/pkg/client"
)

func TestReplExecuteFiltersAndTokenBudgets(t *testing.T) {
	db := client.MustOpen(client.Options{VectorDimensions: 128})
	defer db.Close()
	if err := seed.SeedAll(db); err != nil {
		t.Fatalf("seed failed: %v", err)
	}
	router := NewRouter(db, "secret")

	// Log in to get a session cookie.
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader([]byte(`{"password":"secret"}`)))
	loginW := httptest.NewRecorder()
	router.ServeHTTP(loginW, loginReq)
	if loginW.Code != http.StatusOK {
		t.Fatalf("login status = %d: %s", loginW.Code, loginW.Body.String())
	}
	cookies := loginW.Result().Cookies()

	// 1. Platform status reports v1.0.0.
	statusReq := httptest.NewRequest(http.MethodGet, "/api/platform/status", nil)
	for _, c := range cookies {
		statusReq.AddCookie(c)
	}
	statusW := httptest.NewRecorder()
	router.ServeHTTP(statusW, statusReq)
	if statusW.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", statusW.Code, statusW.Body.String())
	}
	var statusResp map[string]any
	if err := json.Unmarshal(statusW.Body.Bytes(), &statusResp); err != nil {
		t.Fatal(err)
	}
	if statusResp["contextdb_version"] != "v1.7.0" {
		t.Fatalf("expected contextdb_version v1.7.0, got %v", statusResp["contextdb_version"])
	}

	// 2. REPL CQL counterfactual query with max_tokens enforces both EXCLUDE SOURCES and budget.
	body := `{"query":"FIND \"efficacy\" EXCLUDE SOURCES \"study:withdrawn-2023\" LIMIT 5","syntax":"cql","namespace":"auditor","mode":"belief_system","max_tokens":45}`
	replReq := httptest.NewRequest(http.MethodPost, "/api/repl/execute", bytes.NewReader([]byte(body)))
	for _, c := range cookies {
		replReq.AddCookie(c)
	}
	replW := httptest.NewRecorder()
	router.ServeHTTP(replW, replReq)
	if replW.Code != http.StatusOK {
		t.Fatalf("repl = %d: %s", replW.Code, replW.Body.String())
	}
	var replResp struct {
		Error       *string `json:"error"`
		TokenBudget int     `json:"token_budget"`
		TokensUsed  int     `json:"tokens_used"`
		Results     []struct {
			SourceID string `json:"source_id"`
		} `json:"results"`
	}
	if err := json.Unmarshal(replW.Body.Bytes(), &replResp); err != nil {
		t.Fatal(err)
	}
	if replResp.Error != nil {
		t.Fatalf("unexpected repl error: %s", *replResp.Error)
	}
	if replResp.TokenBudget != 45 || replResp.TokensUsed > 45 {
		t.Fatalf("unexpected token accounting: budget=%d used=%d", replResp.TokenBudget, replResp.TokensUsed)
	}
	if len(replResp.Results) == 0 {
		t.Fatalf("expected non-empty budgeted results")
	}
	for _, r := range replResp.Results {
		if r.SourceID == "study:withdrawn-2023" {
			t.Fatalf("excluded source leaked into REPL results")
		}
	}

	// 3. System budgeted-retrieve endpoint returns valid envelope.
	bReq := httptest.NewRequest(http.MethodPost, "/api/platform/budgeted-retrieve", bytes.NewReader([]byte(`{"max_tokens":50}`)))
	for _, c := range cookies {
		bReq.AddCookie(c)
	}
	bW := httptest.NewRecorder()
	router.ServeHTTP(bW, bReq)
	if bW.Code != http.StatusOK {
		t.Fatalf("budgeted-retrieve = %d: %s", bW.Code, bW.Body.String())
	}
}
