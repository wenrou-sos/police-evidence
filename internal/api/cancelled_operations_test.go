package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCancelledMutationRequestsRespectContext(t *testing.T) {
	t.Run("collect content", func(t *testing.T) {
		handler := newTestServer()
		_, officer := doJSON(t, handler, http.MethodPost, "/api/v1/officers", map[string]any{
			"badge_number": "920001", "name": "采集民警", "clearance": "secret",
		})
		_, caseRecord := doJSON(t, handler, http.MethodPost, "/api/v1/cases", map[string]any{
			"case_number": "C-920", "title": "取消请求测试", "case_type": "刑事",
			"lead_officer_id": officer["id"].(string), "classification": "secret",
		})
		_, evidence := doJSON(t, handler, http.MethodPost, "/api/v1/evidence", map[string]any{
			"case_id": caseRecord["id"].(string), "type": "electronic", "description": "待采集证据",
			"classification": "secret", "collected_by": officer["id"].(string),
		})

		body, err := json.Marshal(map[string]any{
			"handler_id": officer["id"].(string), "content": "客户端已取消的内容",
		})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/evidence/"+evidence["id"].(string)+"/collect", bytes.NewReader(body))
		ctx, cancel := context.WithCancel(req.Context())
		cancel()
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code >= 200 && rec.Code < 300 {
			t.Fatalf("已取消的采集请求不得成功，得到状态码 %d", rec.Code)
		}

		getRec, current := doJSON(t, handler, http.MethodGet, "/api/v1/evidence/"+evidence["id"].(string), nil)
		if getRec.Code != http.StatusOK {
			t.Fatalf("查询证据应成功，得到状态码 %d", getRec.Code)
		}
		if current["status"] != "pending" || current["content_hash"] != "" {
			t.Fatalf("取消后证据不得被修改，status=%v content_hash=%v", current["status"], current["content_hash"])
		}
	})

	t.Run("integrity scan", func(t *testing.T) {
		handler := newTestServer()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/integrity/scan", nil)
		ctx, cancel := context.WithCancel(req.Context())
		cancel()
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code >= 200 && rec.Code < 300 {
			t.Fatalf("已取消的完整性扫描不得成功，得到状态码 %d", rec.Code)
		}
	})
}
