package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/antiartificial/contextdb/pkg/advanced"
	"github.com/antiartificial/contextdb/pkg/client"
	"github.com/google/uuid"
)

type platformFeature struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Surface     string `json:"surface"`
}

func (s *Server) handlePlatformStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"playground":        "context-kitchen-sink v3.0.0",
		"contextdb_version": "v3.0.1",
		"updated_at":        time.Now().UTC(),
		"summary":           "Interactive v3.0.0 playground running on ContextDB v3.0.1: scenarios, multi-source credibility, contradictions, agent memory, auditor epistemics, Pipe/CQL DSL with token-budgeted retrieval, multi-agent quorum branches, weighted cross-namespace virtual views, episodic-to-semantic sleep consolidation, canonical entity alias resolution with GDPR entity erasure, structured document chunking with citation spans, declarative governance policies with PII redaction, and SHA-256 hash-chained audit verification.",
		"features": []platformFeature{
			{"Scenario explorer", "live", "Side-by-side examples for temporal knowledge, source trust, contradictions, provenance, erasure, and gaps.", "Scenarios"},
			{"Newsroom credibility", "live", "Multi-source claim writes, validation/refutation, source trust, and conflict surfacing.", "Newsroom"},
			{"Agent memory", "live", "Memory decay, recency, utility scoring, and noise resistance examples.", "Agent Memory"},
			{"Auditor epistemics", "live", "Narratives, canonical provenance chains, belief diff, knowledge gaps, calibration, retraction, GDPR erasure, and active learning.", "Auditor"},
			{"DSL REPL + Token Budgets", "live", "Pipe and CQL parsing, WHERE predicate filtering, counterfactual EXCLUDE SOURCES, and RetrieveBudgeted max_tokens packing.", "DSL REPL"},
			{"Sleep consolidation", "live", "Clusters related episodic observations into durable semantic summary nodes linked via derived_from edges.", "System"},
			{"Canonical entity aliases & erasure", "live", "Resolves surface aliases to canonical entity IDs on write and expands GDPR right-to-erasure across every registered alias.", "System"},
			{"Document chunking & citations", "live", "Chunks multi-section Markdown documents into graph-linked nodes carrying byte-offset, page, and section provenance spans.", "System"},
			{"Multi-agent branch quorum", "live", "Staged memory branch writes, deduplicated agent endorsements, quorum-gated promotion, and review queue escalation.", "System"},
			{"Cross-namespace virtual views", "live", "Weighted layered retrieval across auditor, newsroom, and agent namespaces with fingerprint deduplication and token budgets.", "System"},
			{"Governance policy & PII redaction", "live", "Declarative namespace TTL, source allow-lists, ABAC tags, and automatic ingest-time PII redaction.", "System"},
			{"Tamper-evident audit chain", "live", "SHA-256 hash-chained audit log verification across write, feedback, consolidation, and branch promotion events.", "System"},
			{"Token-budgeted retrieval", "live", "Packs ranked claims into an explicit token budget with tokens_used, omitted_count, and counting_method accounting.", "System"},
			{"Acquisition dry-run & receipts", "live", "Connector-specific dry-run preview with SSRF-protected outbound validation, receipts, and retry guidance.", "System"},
			{"Explain-rank", "live", "Compares two seeded auditor claims with weighted score-factor deltas and graph support evidence.", "System"},
			{"MCP 2025-03-26, CLI shell & Admin UI v3", "external", "Native MCP server (Tools, Resources, Prompts), interactive contextdb shell REPL, and Svelte 5 Admin UI with live SSE streams on port 7702.", "contextdb"},
			{"Scaled Mode, Tenant Quotas & KMS", "external", "Multi-node Postgres LISTEN/NOTIFY event bus, lag-aware read replicas, HTTP vector adapter, per-tenant QPS/storage quotas, OIDC/JWKS, and Cloud KMS.", "contextdb"},
		},
	})
}

func (s *Server) handlePlatformBudgetedRetrieve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Namespace string `json:"namespace"`
		Text      string `json:"text"`
		MaxTokens int    `json:"max_tokens"`
		TopK      int    `json:"top_k"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Namespace == "" {
		req.Namespace = "auditor"
	}
	if req.Text == "" {
		req.Text = "Drug X efficacy adverse events dosage"
	}
	if req.MaxTokens <= 0 {
		req.MaxTokens = 60
	}
	if req.TopK <= 0 {
		req.TopK = 10
	}

	ns := s.db.Namespace(req.Namespace, advanced.ModeBeliefSystem)
	envelope, err := ns.RetrieveBudgeted(r.Context(), client.RetrieveRequest{
		Text:      req.Text,
		TopK:      req.TopK,
		MaxTokens: req.MaxTokens,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope)
}

func (s *Server) handlePlatformAcquisitionPreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Budget           int      `json:"budget"`
		MaxGaps          int      `json:"max_gaps"`
		MaxResults       int      `json:"max_results"`
		AllowedSourceIDs []string `json:"allowed_source_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.Budget <= 0 {
		req.Budget = 3
	}
	if req.MaxGaps <= 0 {
		req.MaxGaps = 3
	}
	if req.MaxResults <= 0 {
		req.MaxResults = 3
	}
	if len(req.AllowedSourceIDs) == 0 {
		req.AllowedSourceIDs = []string{"playground/auditor"}
	}

	ns := s.db.Namespace("auditor", advanced.ModeBeliefSystem)
	plan, err := ns.AcquisitionExecutionPreview(r.Context(), client.AcquisitionExecutionRequest{
		AcquisitionPlanRequest: client.AcquisitionPlanRequest{
			Budget:  req.Budget,
			MaxGaps: req.MaxGaps,
		},
		MaxResults:       req.MaxResults,
		AllowedSourceIDs: req.AllowedSourceIDs,
		Connectors: []client.AcquisitionConnector{{
			ID:               "playground-search-preview",
			Type:             "search",
			Endpoint:         "https://search.example.internal/contextdb",
			AllowedSourceIDs: req.AllowedSourceIDs,
			DefaultLabels:    []string{"acquired", "playground"},
		}},
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handlePlatformAcquisitionReceipts(w http.ResponseWriter, r *http.Request) {
	ns := s.db.Namespace("auditor", advanced.ModeBeliefSystem)
	receipts, err := ns.AcquisitionExecutionReceipts(r.Context(), time.Time{})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	candidates, err := ns.AcquisitionRetryCandidates(r.Context(), time.Time{})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	recommendations, err := ns.AcquisitionRetryRecommendations(r.Context(), time.Time{}, time.Now())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"receipts":        receipts,
		"candidates":      candidates,
		"recommendations": recommendations,
	})
}

func (s *Server) handlePlatformExplainRank(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	graph, _, _, _ := s.db.Stores()
	nodes, err := graph.ValidAt(ctx, "auditor", time.Now(), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(nodes) < 2 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "need at least two auditor nodes"})
		return
	}

	var req struct {
		NodeID      string `json:"node_id"`
		OtherNodeID string `json:"other_node_id"`
		Text        string `json:"text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	left := nodes[0].ID
	right := nodes[1].ID
	if req.NodeID != "" {
		id, err := uuid.Parse(req.NodeID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid node_id"})
			return
		}
		left = id
	}
	if req.OtherNodeID != "" {
		id, err := uuid.Parse(req.OtherNodeID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid other_node_id"})
			return
		}
		right = id
	}
	if req.Text == "" {
		req.Text = "Which claim is better supported by reliable evidence?"
	}

	ns := s.db.Namespace("auditor", advanced.ModeBeliefSystem)
	explanation, err := ns.ExplainRank(ctx, client.ExplainRankRequest{
		NodeID:      left,
		OtherNodeID: right,
		Text:        req.Text,
		MaxDepth:    2,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, explanation)
}
