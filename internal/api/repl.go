package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/antiartificial/context-kitchen-sink/internal/seed"
	"github.com/antiartificial/contextdb/pkg/advanced"
	"github.com/antiartificial/contextdb/pkg/client"
)

// parseMode converts a mode string to a NamespaceMode constant
func parseMode(s string) advanced.NamespaceMode {
	switch s {
	case "belief_system":
		return advanced.ModeBeliefSystem
	case "agent_memory":
		return advanced.ModeAgentMemory
	case "procedural":
		return advanced.ModeProcedural
	default:
		return advanced.ModeGeneral
	}
}

// handleReplExecute handles POST /api/repl/execute
func (s *Server) handleReplExecute(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		Query     string `json:"query"`
		Syntax    string `json:"syntax"`
		Namespace string `json:"namespace"`
		Mode      string `json:"mode"`
		MaxTokens int    `json:"max_tokens,omitempty"`
	}

	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	if req.Syntax != "" && req.Syntax != "pipe" && req.Syntax != "cql" {
		writeError(w, http.StatusBadRequest, "syntax must be 'pipe' or 'cql'")
		return
	}

	if req.Namespace == "" {
		req.Namespace = "repl"
	}
	if req.Mode == "" {
		req.Mode = "general"
	}

	startTime := time.Now()

	var query *advanced.Query
	var parseErr error
	switch req.Syntax {
	case "pipe":
		query, parseErr = advanced.ParsePipe(req.Query)
	case "cql":
		query, parseErr = advanced.ParseCQL(req.Query)
	default:
		query, parseErr = advanced.ParseQuery(req.Query)
	}

	parseTime := time.Since(startTime)

	if parseErr != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"query":           req.Query,
			"syntax":          req.Syntax,
			"ast":             nil,
			"results":         nil,
			"error":           parseErr.Error(),
			"parse_time_us":   parseTime.Microseconds(),
			"execute_time_us": int64(0),
			"total_results":   0,
		})
		return
	}

	retrieveReq := advanced.ToRetrieveRequest(query)
	if len(query.Predicates) > 0 && retrieveReq.TopK > 0 && retrieveReq.TopK < 50 {
		retrieveReq.TopK = 50
	}

	namespace := req.Namespace
	if query.Namespace != "" {
		namespace = query.Namespace
	}

	mode := parseMode(req.Mode)
	ns := s.db.Namespace(namespace, mode)

	executeStart := time.Now()
	var results []client.Result
	var err error
	var tokenBudget, tokensUsed, omittedCount int
	var countingMethod string
	var truncated bool

	if req.MaxTokens > 0 {
		retrieveReq.MaxTokens = req.MaxTokens
		var budgeted *client.BudgetedRetrieveResult
		budgeted, err = ns.RetrieveBudgeted(ctx, retrieveReq)
		if err == nil && budgeted != nil {
			results = advanced.FilterClientResults(budgeted.Results, query)
			tokenBudget = budgeted.TokenBudget
			tokensUsed = budgeted.TokensUsed
			countingMethod = budgeted.CountingMethod
			omittedCount = budgeted.OmittedCount
			truncated = budgeted.Truncated
		}
	} else {
		results, err = ns.Retrieve(ctx, retrieveReq)
		if err == nil {
			results = advanced.FilterClientResults(results, query)
		}
	}

	if err == nil && len(results) == 0 && query.SearchText != "" {
		fallback := textFallbackSearch(ctx, s, namespace, query, retrieveReq)
		results = advanced.FilterClientResults(fallback, query)
		if req.MaxTokens > 0 {
			results, tokensUsed, omittedCount, truncated = applyFallbackTokenBudget(results, req.MaxTokens)
			tokenBudget = req.MaxTokens
			countingMethod = "char4_heuristic"
		}
	}
	if query.Limit > 0 && len(results) > query.Limit {
		results = results[:query.Limit]
	}
	executeTime := time.Since(executeStart)

	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"query":           req.Query,
			"syntax":          req.Syntax,
			"ast":             query,
			"results":         nil,
			"error":           err.Error(),
			"parse_time_us":   parseTime.Microseconds(),
			"execute_time_us": executeTime.Microseconds(),
			"total_results":   0,
		})
		return
	}

	type scoreBreakdownResponse struct {
		Similarity float64 `json:"similarity"`
		Confidence float64 `json:"confidence"`
		Recency    float64 `json:"recency"`
		Utility    float64 `json:"utility"`
	}
	type resultResponse struct {
		ID              string                 `json:"id"`
		Content         string                 `json:"content"`
		Labels          []string               `json:"labels"`
		Confidence      float64                `json:"confidence"`
		Score           float64                `json:"score"`
		SimilarityScore float64                `json:"similarity_score"`
		ConfidenceScore float64                `json:"confidence_score"`
		RecencyScore    float64                `json:"recency_score"`
		UtilityScore    float64                `json:"utility_score"`
		ScoreBreakdown  scoreBreakdownResponse `json:"score_breakdown"`
		RetrievalSource string                 `json:"retrieval_source"`
		SourceID        string                 `json:"source_id"`
		ValidFrom       time.Time              `json:"valid_from"`
	}

	responseResults := make([]resultResponse, 0, len(results))
	for _, result := range results {
		sourceID := ""
		if sid, ok := result.Node.Properties["source_id"].(string); ok {
			sourceID = sid
		}

		responseResults = append(responseResults, resultResponse{
			ID:              result.Node.ID.String(),
			Content:         advanced.NodeText(result.Node),
			Labels:          result.Node.Labels,
			Confidence:      result.Node.Confidence,
			Score:           result.Score,
			SimilarityScore: result.SimilarityScore,
			ConfidenceScore: result.ConfidenceScore,
			RecencyScore:    result.RecencyScore,
			UtilityScore:    result.UtilityScore,
			ScoreBreakdown: scoreBreakdownResponse{
				Similarity: result.Breakdown.Similarity,
				Confidence: result.Breakdown.Confidence,
				Recency:    result.Breakdown.Recency,
				Utility:    result.Breakdown.Utility,
			},
			RetrievalSource: result.RetrievalSource,
			SourceID:        sourceID,
			ValidFrom:       result.Node.ValidFrom,
		})
	}

	resp := map[string]any{
		"query":           req.Query,
		"syntax":          req.Syntax,
		"ast":             query,
		"results":         responseResults,
		"error":           nil,
		"parse_time_us":   parseTime.Microseconds(),
		"execute_time_us": executeTime.Microseconds(),
		"total_results":   len(results),
	}
	if tokenBudget > 0 {
		resp["token_budget"] = tokenBudget
		resp["tokens_used"] = tokensUsed
		resp["counting_method"] = countingMethod
		resp["omitted_count"] = omittedCount
		resp["truncated"] = truncated
	}
	writeJSON(w, http.StatusOK, resp)
}

func applyFallbackTokenBudget(results []client.Result, budget int) ([]client.Result, int, int, bool) {
	packed := make([]client.Result, 0, len(results))
	used := 0
	omitted := 0
	for _, r := range results {
		trimmed := strings.TrimSpace(advanced.NodeText(r.Node))
		cost := (len(trimmed) + 3) / 4
		if w := len(strings.Fields(trimmed)); w > cost {
			cost = w
		}
		if cost < 1 {
			cost = 1
		}
		if used+cost > budget {
			omitted++
			continue
		}
		packed = append(packed, r)
		used += cost
	}
	return packed, used, omitted, omitted > 0
}

// handleReplParse handles POST /api/repl/parse
func (s *Server) handleReplParse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query  string `json:"query"`
		Syntax string `json:"syntax"`
	}

	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	if req.Syntax != "" && req.Syntax != "pipe" && req.Syntax != "cql" {
		writeError(w, http.StatusBadRequest, "syntax must be 'pipe' or 'cql'")
		return
	}

	var query *advanced.Query
	var parseErr error
	switch req.Syntax {
	case "pipe":
		query, parseErr = advanced.ParsePipe(req.Query)
	case "cql":
		query, parseErr = advanced.ParseCQL(req.Query)
	default:
		query, parseErr = advanced.ParseQuery(req.Query)
	}

	if parseErr != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"valid": false,
			"ast":   nil,
			"error": parseErr.Error(),
		})
	} else {
		writeJSON(w, http.StatusOK, map[string]any{
			"valid": true,
			"ast":   query,
			"error": nil,
		})
	}
}

// handleReplReset handles POST /api/repl/reset
func (s *Server) handleReplReset(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	graph, _, _, _ := s.db.Stores()
	retractor := advanced.NewBulkRetractor(graph)

	if _, err := retractor.RetractBySource(ctx, "repl", "corpus:wikipedia", "reset"); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := seed.SeedRepl(s.db); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{
		"ok": true,
	})
}

// textFallbackSearch handles broad multi-word OR queries when no embedder is configured.
func textFallbackSearch(ctx context.Context, s *Server, namespace string, query *advanced.Query, req client.RetrieveRequest) []client.Result {
	graph, _, _, _ := s.db.Stores()
	asOf := req.ValidAt
	if asOf.IsZero() {
		asOf = req.AsOf
	}
	if asOf.IsZero() {
		asOf = time.Now()
	}
	nodes, err := graph.ValidAt(ctx, namespace, asOf, req.Labels)
	if err != nil {
		return nil
	}

	excluded := make(map[string]bool, len(req.ExcludeSourceIDs))
	for _, src := range req.ExcludeSourceIDs {
		excluded[src] = true
	}

	terms := strings.Fields(strings.ToLower(query.SearchText))
	topK := req.TopK
	if topK <= 0 {
		topK = 10
	}

	var matched []client.Result
	for _, node := range nodes {
		if sid, _ := node.Properties["source_id"].(string); excluded[sid] {
			continue
		}
		text := strings.ToLower(advanced.NodeText(node))
		hits := 0
		for _, term := range terms {
			if strings.Contains(text, term) {
				hits++
			}
		}
		if hits == 0 {
			continue
		}

		similarity := float64(hits) / float64(len(terms))
		score := similarity*0.5 + node.Confidence*0.3 + 0.2
		matched = append(matched, client.Result{
			Node:            node,
			Score:           score,
			SimilarityScore: similarity,
			ConfidenceScore: node.Confidence,
			RecencyScore:    0.5,
			UtilityScore:    0.5,
			RetrievalSource: "lexical",
		})
	}

	for i := 0; i < len(matched); i++ {
		for j := i + 1; j < len(matched); j++ {
			if matched[j].Score > matched[i].Score {
				matched[i], matched[j] = matched[j], matched[i]
			}
		}
	}

	if len(matched) > topK {
		matched = matched[:topK]
	}
	return matched
}
