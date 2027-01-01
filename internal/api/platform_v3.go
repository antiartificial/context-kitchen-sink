package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/antiartificial/contextdb/pkg/advanced"
	"github.com/antiartificial/contextdb/pkg/client"
)

func (s *Server) handlePlatformSleepConsolidate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		ArchiveOriginals bool `json:"archive_originals"`
		DryRun           bool `json:"dry_run"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	nsName := fmt.Sprintf("sleep-demo-%d", time.Now().UnixNano()%100000)
	ns := s.db.Namespace(nsName, advanced.ModeAgentMemory)

	episodes := []struct {
		content string
		vec     []float32
		conf    float64
	}{
		{
			content: "Cohort B telemetry at 02:00 UTC showed zero arrhythmia anomalies on 25mg maintenance dose",
			vec:     []float32{0.94, 0.22, 0.11, 0.05},
			conf:    0.82,
		},
		{
			content: "Cohort B telemetry at 06:00 UTC confirmed stable sinus rhythm on 25mg maintenance dose",
			vec:     []float32{0.93, 0.24, 0.10, 0.06},
			conf:    0.85,
		},
		{
			content: "Cohort B morning ward round logged normal ECG intervals under 25mg maintenance dose",
			vec:     []float32{0.92, 0.23, 0.12, 0.04},
			conf:    0.88,
		},
	}

	writtenIDs := make([]string, 0, len(episodes))
	for _, ep := range episodes {
		wr, err := ns.Write(ctx, client.WriteRequest{
			Content:    ep.content,
			SourceID:   "ward-telemetry-agent",
			Labels:     []string{"Episode", "Telemetry"},
			Vector:     ep.vec,
			Confidence: ep.conf,
			MemType:    client.MemEpisodic,
			SkipDedup:  true,
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writtenIDs = append(writtenIDs, wr.NodeID.String())
	}

	report, err := ns.Consolidate(ctx, client.SleepConsolidateRequest{
		AgeThreshold:        0,
		MinClusterSize:      2,
		SimilarityThreshold: 0.80,
		ArchiveOriginals:    req.ArchiveOriginals,
		DryRun:              req.DryRun,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	var semanticNode *client.Node
	if !req.DryRun && len(report.Clusters) > 0 {
		semanticNode, _ = ns.GetNode(ctx, report.Clusters[0].SemanticNodeID)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"namespace":          nsName,
		"seeded_episode_ids": writtenIDs,
		"consolidation":      report,
		"semantic_node":      semanticNode,
	})
}

func (s *Server) handlePlatformEntityAliasesDemo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		Canonical string   `json:"canonical"`
		Aliases   []string `json:"aliases"`
		Erase     bool     `json:"erase"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Canonical == "" {
		req.Canonical = "entity:alice-vance"
	}
	if len(req.Aliases) == 0 {
		req.Aliases = []string{"Dr. A. Vance", "alice@vance.med", "Alice Vance"}
	}

	nsName := fmt.Sprintf("alias-demo-%d", time.Now().UnixNano()%100000)
	ns := s.db.Namespace(nsName, advanced.ModeBeliefSystem)

	registry, err := ns.RegisterEntityAlias(ctx, req.Canonical, req.Aliases...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w1, err := ns.Write(ctx, client.WriteRequest{
		Content:    "Dr. A. Vance signed off on Phase III cardiac dosing guidelines",
		SourceID:   "clinical-board",
		Labels:     []string{"Claim"},
		Confidence: 0.91,
		SkipDedup:  true,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w2, err := ns.Write(ctx, client.WriteRequest{
		Content:    "Escalation contact alice@vance.med acknowledged safety review",
		SourceID:   "safety-monitor",
		Labels:     []string{"Claim"},
		Confidence: 0.87,
		SkipDedup:  true,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	nodeBefore, _ := ns.GetNode(ctx, w1.NodeID)

	var erasureReport any
	if req.Erase {
		graph, vecs, kv, evlog := s.db.Stores()
		proc := advanced.NewGDPRProcessor(graph, vecs, kv, evlog)
		rep, err := proc.ProcessErasure(ctx, advanced.ErasureRequest{
			Namespace:  nsName,
			EntityName: req.Canonical,
			Reason:     "GDPR Article 17 canonical entity erasure across aliases",
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		erasureReport = rep
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"namespace":                nsName,
		"alias_registry":           registry,
		"written_node_ids":         []string{w1.NodeID.String(), w2.NodeID.String()},
		"tagged_node_before_erase": nodeBefore,
		"gdpr_entity_erasure":      erasureReport,
	})
}

func (s *Server) handlePlatformIngestDocumentDemo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		DocumentID string `json:"document_id"`
		SourceURL  string `json:"source_url"`
		MaxChars   int    `json:"max_chars"`
		Text       string `json:"text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.DocumentID == "" {
		req.DocumentID = "trial-protocol-v3"
	}
	if req.SourceURL == "" {
		req.SourceURL = "https://clinical.example.internal/protocols/drug-x-v3"
	}
	if req.MaxChars <= 0 {
		req.MaxChars = 180
	}
	if req.Text == "" {
		req.Text = "# Drug X Dosing Protocol\n\nPatients in Cohort A receive 25mg once daily with morning meals.\n\n## Hepatic Monitoring\n\nCheck ALT and AST liver enzymes every 14 days during the first 8 weeks.\n\n## Escalation Criteria\n\nPause dosing immediately if ALT exceeds 3x upper limit of normal."
	}

	nsName := fmt.Sprintf("doc-demo-%d", time.Now().UnixNano()%100000)
	ns := s.db.Namespace(nsName, advanced.ModeGeneral)

	res, err := ns.IngestDocument(ctx, client.IngestDocumentRequest{
		DocumentID: req.DocumentID,
		SourceID:   "clinical-protocol-ingestor",
		SourceURL:  req.SourceURL,
		Labels:     []string{"DocumentChunk", "Protocol"},
		Confidence: 0.93,
		MaxChars:   req.MaxChars,
		Text:       req.Text,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	chunks := make([]*client.Node, 0, len(res.NodeIDs))
	for _, id := range res.NodeIDs {
		if n, err := ns.GetNode(ctx, id); err == nil && n != nil {
			chunks = append(chunks, n)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"namespace":     nsName,
		"ingest_result": res,
		"chunk_nodes":   chunks,
	})
}
