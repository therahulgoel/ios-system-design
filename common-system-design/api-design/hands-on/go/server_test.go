package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func doJSON(t *testing.T, client *http.Client, method, url string, body any, headers map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	var out map[string]any
	if resp.ContentLength != 0 && resp.StatusCode != http.StatusNoContent {
		_ = json.NewDecoder(resp.Body).Decode(&out)
	}
	return resp, out
}

func login(t *testing.T, client *http.Client, baseURL, userID, role string) string {
	t.Helper()
	resp, data := doJSON(t, client, "POST", baseURL+"/v1/auth/login", map[string]string{
		"user_id": userID,
		"role":    role,
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: %d", resp.StatusCode)
	}
	return data["token"].(string)
}

func TestAPIDesignEndToEnd(t *testing.T) {
	ts := httptest.NewServer(NewAPIServer(15))
	defer ts.Close()
	client := ts.Client()

	// 1. REST filtering & sorting
	r1, d1 := doJSON(t, client, "GET", ts.URL+"/v1/events?city=NYC&sort=-date&limit=2", nil, nil)
	if r1.StatusCode != 200 || len(d1["events"].([]any)) != 2 {
		t.Fatalf("expected 2 NYC events, got status=%d data=%v", r1.StatusCode, d1)
	}

	// 2. Cursor pagination returns disjoint pages
	_, p1 := doJSON(t, client, "GET", ts.URL+"/v1/events?limit=3", nil, nil)
	nextCursor := p1["next_cursor"].(string)
	_, p2 := doJSON(t, client, "GET", ts.URL+"/v1/events?cursor="+nextCursor+"&limit=3", nil, nil)
	ids1 := map[float64]bool{}
	for _, item := range p1["events"].([]any) {
		ids1[item.(map[string]any)["id"].(float64)] = true
	}
	for _, item := range p2["events"].([]any) {
		if ids1[item.(map[string]any)["id"].(float64)] {
			t.Fatalf("cursor pagination returned duplicate event across pages")
		}
	}

	// 3. URL versioning (/v1 vs /v2)
	_, v1 := doJSON(t, client, "GET", ts.URL+"/v1/events?limit=2", nil, nil)
	_, v2 := doJSON(t, client, "GET", ts.URL+"/v2/events?limit=2", nil, nil)
	if _, ok := v1["events"]; !ok {
		t.Fatalf("v1 contract missing events")
	}
	if v2["meta"].(map[string]any)["version"] != "v2" {
		t.Fatalf("v2 contract missing meta.version=v2")
	}

	// 4. Concurrent Idempotency-Key safety (10 goroutines firing same tap UUID)
	tokC1 := login(t, client, ts.URL, "cust_1", "customer")
	tokC2 := login(t, client, ts.URL, "cust_2", "customer")
	tokMgr := login(t, client, ts.URL, "mgr_1", "venue_manager")

	var wg sync.WaitGroup
	bookingIDs := make([]float64, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, b := doJSON(t, client, "POST", ts.URL+"/v1/events/1/bookings",
				map[string]any{"section": "VIP", "quantity": 2},
				map[string]string{
					"Authorization":   "Bearer " + tokC1,
					"Idempotency-Key": "concurrent-tap-uuid",
				})
			bookingIDs[idx] = b["booking_id"].(float64)
		}(i)
	}
	wg.Wait()
	for i := 1; i < len(bookingIDs); i++ {
		if bookingIDs[i] != bookingIDs[0] {
			t.Fatalf("concurrent idempotency mismatch: %v", bookingIDs)
		}
	}

	// 5. Consistent error envelope (409 SEAT_UNAVAILABLE)
	rErr, dErr := doJSON(t, client, "POST", ts.URL+"/v1/events/1/bookings",
		map[string]any{"section": "VIP", "quantity": 5},
		map[string]string{
			"Authorization":   "Bearer " + tokC1,
			"Idempotency-Key": "over-capacity-uuid",
		})
	if rErr.StatusCode != 409 || dErr["error"].(map[string]any)["code"] != "SEAT_UNAVAILABLE" {
		t.Fatalf("expected 409 SEAT_UNAVAILABLE, got %d %v", rErr.StatusCode, dErr)
	}

	// 6. AuthN (401), AuthZ ownership & RBAC (403), and idempotent DELETE (204 -> 404)
	bid := int(bookingIDs[0])
	rUnauth, _ := doJSON(t, client, "DELETE", fmt.Sprintf("%s/v1/bookings/%d", ts.URL, bid), nil, nil)
	rOther, _ := doJSON(t, client, "DELETE", fmt.Sprintf("%s/v1/bookings/%d", ts.URL, bid), nil, map[string]string{"Authorization": "Bearer " + tokC2})
	rRbacDeny, _ := doJSON(t, client, "POST", ts.URL+"/v1/events", map[string]string{"name": "Blocked", "city": "NYC"}, map[string]string{"Authorization": "Bearer " + tokC1})
	rRbacOk, _ := doJSON(t, client, "POST", ts.URL+"/v1/events", map[string]string{"name": "Allowed", "city": "NYC"}, map[string]string{"Authorization": "Bearer " + tokMgr})
	rDel1, _ := doJSON(t, client, "DELETE", fmt.Sprintf("%s/v1/bookings/%d", ts.URL, bid), nil, map[string]string{"Authorization": "Bearer " + tokC1})
	rDel2, _ := doJSON(t, client, "DELETE", fmt.Sprintf("%s/v1/bookings/%d", ts.URL, bid), nil, map[string]string{"Authorization": "Bearer " + tokC1})

	if rUnauth.StatusCode != 401 || rOther.StatusCode != 403 || rRbacDeny.StatusCode != 403 || rRbacOk.StatusCode != 201 {
		t.Fatalf("auth check failed: unauth=%d other=%d rbacDeny=%d rbacOk=%d", rUnauth.StatusCode, rOther.StatusCode, rRbacDeny.StatusCode, rRbacOk.StatusCode)
	}
	if rDel1.StatusCode != 204 || rDel2.StatusCode != 404 {
		t.Fatalf("delete idempotency failed: del1=%d del2=%d", rDel1.StatusCode, rDel2.StatusCode)
	}

	// 7. Rate limiting (429 + Retry-After)
	tokSpam := login(t, client, ts.URL, "spam_user", "customer")
	got429 := false
	for i := 0; i < 20; i++ {
		rRL, dRL := doJSON(t, client, "GET", ts.URL+"/v1/bookings/999", nil, map[string]string{"Authorization": "Bearer " + tokSpam})
		if rRL.StatusCode == 429 {
			if dRL["error"].(map[string]any)["code"] != "RATE_LIMITED" || rRL.Header.Get("Retry-After") == "" {
				t.Fatalf("expected RATE_LIMITED + Retry-After, got %v", dRL)
			}
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatalf("expected rate limiter to trigger 429")
	}

	// 8. GraphQL N+1 vs DataLoader batching
	_, gNaive := doJSON(t, client, "POST", ts.URL+"/graphql", map[string]any{"mode": "naive", "limit": 8}, nil)
	_, gBatch := doJSON(t, client, "POST", ts.URL+"/graphql", map[string]any{"mode": "dataloader", "limit": 8}, nil)
	if gNaive["extensions"].(map[string]any)["queries_executed"].(float64) != 9 {
		t.Fatalf("expected 9 naive queries, got %v", gNaive["extensions"])
	}
	if gBatch["extensions"].(map[string]any)["queries_executed"].(float64) != 2 {
		t.Fatalf("expected 2 batched queries, got %v", gBatch["extensions"])
	}
}
