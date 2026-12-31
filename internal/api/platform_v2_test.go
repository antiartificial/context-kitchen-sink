package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/antiartificial/context-kitchen-sink/internal/seed"
	"github.com/antiartificial/contextdb/pkg/client"
)

func TestPlatformV2Endpoints(t *testing.T) {
	db := client.MustOpen(client.Options{VectorDimensions: 128})
	defer db.Close()
	if err := seed.SeedAll(db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	router := NewRouter(db, "secret")

	// Login to get session cookie.
	loginBody, _ := json.Marshal(map[string]string{"password": "secret"})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBody))
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status %d: %s", loginRec.Code, loginRec.Body.String())
	}
	cookies := loginRec.Result().Cookies()

	doReq := func(method, path string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Platform status reports v2.0.0 & v1.7.0.
	rec := doReq(http.MethodGet, "/api/platform/status", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "v1.7.0") {
		t.Fatalf("status failed %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Branch quorum demo blocks below quorum then promotes at quorum=2.
	rec = doReq(http.MethodPost, "/api/platform/branch-quorum-demo", map[string]any{"quorum": 2})
	if rec.Code != http.StatusOK {
		t.Fatalf("branch-quorum-demo failed %d: %s", rec.Code, rec.Body.String())
	}
	var qResp struct {
		Blocked struct {
			Promoted bool `json:"promoted"`
		} `json:"blocked_before_quorum"`
		Promoted struct {
			Promoted bool `json:"promoted"`
		} `json:"promoted_result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &qResp); err != nil {
		t.Fatalf("decode quorum resp: %v", err)
	}
	if qResp.Blocked.Promoted || !qResp.Promoted.Promoted {
		t.Fatalf("unexpected quorum outcome: %+v", qResp)
	}

	// 3. Cross-namespace virtual view returns layered results.
	rec = doReq(http.MethodPost, "/api/platform/virtual-view", map[string]any{"text": "Drug efficacy", "top_k": 5})
	if rec.Code != http.StatusOK {
		t.Fatalf("virtual-view failed %d: %s", rec.Code, rec.Body.String())
	}

	// 4. Governance policy redacts PII on write.
	rec = doReq(http.MethodPost, "/api/platform/governance-policy", map[string]any{
		"content":   "Contact alice@example.com immediately",
		"source_id": "compliance-bot",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("governance-policy failed %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "[REDACTED_EMAIL]") {
		t.Fatalf("expected PII redaction in stored node: %s", rec.Body.String())
	}

	// 5. Audit chain verification succeeds.
	rec = doReq(http.MethodGet, "/api/platform/audit-verify", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("audit-verify failed %d: %s", rec.Code, rec.Body.String())
	}
}
