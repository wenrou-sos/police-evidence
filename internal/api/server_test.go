package api_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"evidence/internal/api"
	"evidence/internal/blobstore"
	"evidence/internal/clock"
	"evidence/internal/service"
	"evidence/internal/store"
)

func newTestServer() http.Handler {
	officerStore, caseStore, taskStore, evidenceStore, custodyStore, retentionStore := store.NewMemory()
	blobs := blobstore.NewMemory()
	clk := clock.NewFake(time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC))
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))

	officerSvc := service.NewOfficerService(officerStore)
	caseSvc := service.NewCaseService(caseStore, officerStore)
	collectionSvc := service.NewCollectionService(caseStore, taskStore, evidenceStore, custodyStore, officerStore, blobs, clk)
	custodySvc := service.NewCustodyService(evidenceStore, officerStore, custodyStore, clk)
	integritySvc := service.NewIntegrityService(evidenceStore, custodyStore, blobs, clk)
	retentionSvc := service.NewRetentionService(retentionStore, evidenceStore, custodyStore, officerStore, clk)
	return api.NewServer(officerSvc, caseSvc, collectionSvc, custodySvc, integritySvc, retentionSvc, logger).Handler()
}

func doJSON(t *testing.T, handler http.Handler, method, path string, body any) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var parsed map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
			t.Fatalf("响应不是合法 JSON: %v, body=%s", err, rec.Body.String())
		}
	}
	return rec, parsed
}

func TestEvidenceLifecycleEndToEnd(t *testing.T) {
	handler := newTestServer()

	_, officer := doJSON(t, handler, http.MethodPost, "/api/v1/officers", map[string]any{
		"badge_number": "900001", "name": "张民警", "clearance": "secret",
	})
	officerID := officer["id"].(string)

	_, reviewer := doJSON(t, handler, http.MethodPost, "/api/v1/officers", map[string]any{
		"badge_number": "900002", "name": "李审核", "clearance": "top_secret",
	})
	reviewerID := reviewer["id"].(string)

	_, caseResp := doJSON(t, handler, http.MethodPost, "/api/v1/cases", map[string]any{
		"case_number": "C-900", "title": "网络诈骗案", "case_type": "刑事",
		"lead_officer_id": officerID, "classification": "secret",
	})
	caseID := caseResp["id"].(string)

	_, evidence := doJSON(t, handler, http.MethodPost, "/api/v1/evidence", map[string]any{
		"case_id": caseID, "type": "electronic", "description": "聊天记录",
		"classification": "secret", "collected_by": officerID,
	})
	evidenceID := evidence["id"].(string)

	rec, _ := doJSON(t, handler, http.MethodPost, "/api/v1/evidence/"+evidenceID+"/collect", map[string]any{
		"handler_id": officerID, "content": "聊天记录正文",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("采集内容应 200，得到 %d", rec.Code)
	}

	rec, _ = doJSON(t, handler, http.MethodPost, "/api/v1/evidence/"+evidenceID+"/submit", map[string]any{
		"handler_id": officerID,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("提交审核应 200，得到 %d", rec.Code)
	}

	rec, _ = doJSON(t, handler, http.MethodPost, "/api/v1/evidence/"+evidenceID+"/review", map[string]any{
		"reviewer_id": reviewerID, "approve": true, "note": "来源合法",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("审核应 200，得到 %d", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/custody?evidence_id="+evidenceID, nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("查询保管链应 200，得到 %d", rec.Code)
	}
	var custody []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &custody); err != nil {
		t.Fatalf("保管链响应不是数组: %v", err)
	}
	if len(custody) < 4 {
		t.Fatalf("完整流程应产生至少 4 条保管链记录，得到 %d", len(custody))
	}
}

func TestClearanceDeniedReturns403(t *testing.T) {
	handler := newTestServer()
	_, officer := doJSON(t, handler, http.MethodPost, "/api/v1/officers", map[string]any{
		"badge_number": "910001", "name": "高密级", "clearance": "secret",
	})
	_, low := doJSON(t, handler, http.MethodPost, "/api/v1/officers", map[string]any{
		"badge_number": "910002", "name": "低密级", "clearance": "public",
	})
	_, caseResp := doJSON(t, handler, http.MethodPost, "/api/v1/cases", map[string]any{
		"case_number": "C-910", "title": "案件", "case_type": "刑事",
		"lead_officer_id": officer["id"].(string), "classification": "secret",
	})
	_, evidence := doJSON(t, handler, http.MethodPost, "/api/v1/evidence", map[string]any{
		"case_id": caseResp["id"].(string), "type": "electronic", "description": "证据",
		"classification": "secret", "collected_by": officer["id"].(string),
	})
	rec, _ := doJSON(t, handler, http.MethodPost, "/api/v1/evidence/"+evidence["id"].(string)+"/access", map[string]any{
		"officer_id": low["id"].(string),
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("密级不足访问应 403，得到 %d", rec.Code)
	}
}
