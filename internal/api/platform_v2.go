package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/antiartificial/contextdb/pkg/advanced"
	"github.com/antiartificial/contextdb/pkg/client"
)

func (s *Server) handlePlatformBranchQuorumDemo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		Claim  string `json:"claim"`
		Quorum int    `json:"quorum"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Claim == "" {
		req.Claim = "Phase III trial telemetry confirms stable efficacy across regional cohorts"
	}
	if req.Quorum <= 0 {
		req.Quorum = 2
	}

	branchID := fmt.Sprintf("demo-%d", time.Now().UnixNano()%100000)
	base := s.db.Namespace("auditor", advanced.ModeBeliefSystem)
	branch := base.Branch(branchID)

	staged, err := branch.Write(ctx, client.WriteRequest{
		Content:    req.Claim,
		SourceID:   "agent-analyst",
		Labels:     []string{"Claim", "BranchDemo"},
		Confidence: 0.88,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	e1, err := branch.Endorse(ctx, "agent-analyst", "initial telemetry verification")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	blocked, err := branch.Promote(ctx, client.BranchPromoteOptions{
		RequiredQuorum:        req.Quorum,
		QueueBlockedForReview: true,
		Actor:                 "agent-analyst",
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	e2, err := branch.Endorse(ctx, "agent-reviewer", "peer review approved")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	promoted, err := branch.Promote(ctx, client.BranchPromoteOptions{
		RequiredQuorum: req.Quorum,
		Actor:          "agent-reviewer",
		Reason:         "quorum satisfied in playground demo",
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"branch_id":             branchID,
		"staged_write":          staged,
		"after_first_endorse":   e1,
		"blocked_before_quorum": blocked,
		"after_second_endorse":  e2,
		"promoted_result":       promoted,
	})
}

func (s *Server) handlePlatformVirtualView(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		Text      string `json:"text"`
		TopK      int    `json:"top_k"`
		MaxTokens int    `json:"max_tokens"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Text == "" {
		req.Text = "Drug efficacy policy deployment"
	}
	if req.TopK <= 0 {
		req.TopK = 6
	}

	view := s.db.View(
		client.ViewLayer{Namespace: "auditor", Weight: 1.5, Mode: advanced.ModeBeliefSystem},
		client.ViewLayer{Namespace: "newsroom", Weight: 1.1, Mode: advanced.ModeBeliefSystem},
		client.ViewLayer{Namespace: "agent", Weight: 0.9, Mode: advanced.ModeAgentMemory},
	)
	if req.MaxTokens > 0 {
		budgeted, err := view.RetrieveBudgeted(ctx, client.RetrieveRequest{
			Text:      req.Text,
			TopK:      req.TopK,
			MaxTokens: req.MaxTokens,
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, budgeted)
		return
	}

	results, err := view.Retrieve(ctx, client.RetrieveRequest{
		Text: req.Text,
		TopK: req.TopK,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"layers":  []string{"auditor (1.5x)", "newsroom (1.1x)", "agent (0.9x)"},
		"count":   len(results),
		"results": results,
	})
}

func (s *Server) handlePlatformGovernancePolicy(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		Content  string `json:"content"`
		SourceID string `json:"source_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Content == "" {
		req.Content = "Escalation note for alice@example.com (phone 555-123-4567): review protocol compliance"
	}
	if req.SourceID == "" {
		req.SourceID = "compliance-bot"
	}

	ns := s.db.Namespace("policy-demo", advanced.ModeBeliefSystem)
	saved, err := ns.SetGovernancePolicy(ctx, client.GovernancePolicy{
		DefaultTTLSeconds: 86400,
		RedactPII:         true,
		AllowedSources:    []string{"compliance-bot", "auditor-verified"},
		RequiredTags:      []string{"Claim"},
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	wr, err := ns.Write(ctx, client.WriteRequest{
		Content:    req.Content,
		SourceID:   req.SourceID,
		Labels:     []string{"Claim", "PolicyDemo"},
		Confidence: 0.9,
		SkipDedup:  true,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	node, _ := ns.GetNode(ctx, wr.NodeID)
	writeJSON(w, http.StatusOK, map[string]any{
		"policy":        saved,
		"write_result":  wr,
		"stored_node":   node,
		"original_text": req.Content,
	})
}

func (s *Server) handlePlatformAuditVerify(w http.ResponseWriter, r *http.Request) {
	ns := s.db.Namespace("auditor", advanced.ModeBeliefSystem)
	report, err := ns.VerifyAuditChain(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, report)
}
