#!/usr/bin/env python3
"""End-to-end verification suite for the API Design Hands-On Lab."""

import json
import threading
import urllib.error
import urllib.request

from server import create_server


def request_json(base_url: str, method: str, path: str, body: dict | None = None, headers: dict[str, str] | None = None):
    url = f"{base_url}{path}"
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req_headers = dict(headers or {})
    if data is not None:
        req_headers["Content-Type"] = "application/json"
    req = urllib.request.Request(url, data=data, headers=req_headers, method=method)
    try:
        with urllib.request.urlopen(req) as resp:
            raw = resp.read().decode("utf-8")
            return resp.status, dict(resp.headers), (json.loads(raw) if raw else None)
    except urllib.error.HTTPError as err:
        raw = err.read().decode("utf-8")
        return err.code, dict(err.headers), (json.loads(raw) if raw else None)


def run_tests() -> None:
    server = create_server(host="127.0.0.1", port=0, db_path=":memory:", rate_limit=15)
    port = server.server_address[1]
    base_url = f"http://127.0.0.1:{port}"
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()

    try:
        # 1. REST filtering + sorting
        status, _, data = request_json(base_url, "GET", "/v1/events?city=NYC&sort=-date&limit=2")
        assert status == 200 and len(data["events"]) == 2
        assert all(e["city"] == "NYC" for e in data["events"])
        assert data["events"][0]["event_date"] >= data["events"][1]["event_date"]
        print("[PASS] 1. REST filtering & sorting (/v1/events?city=NYC&sort=-date)")

        # 2. Cursor pagination stability
        status, _, p1 = request_json(base_url, "GET", "/v1/events?limit=3")
        assert status == 200 and len(p1["events"]) == 3 and p1["next_cursor"]
        status, _, p2 = request_json(base_url, "GET", f"/v1/events?cursor={p1['next_cursor']}&limit=3")
        assert status == 200 and len(p2["events"]) == 3
        p1_ids = {e["id"] for e in p1["events"]}
        p2_ids = {e["id"] for e in p2["events"]}
        assert p1_ids.isdisjoint(p2_ids)
        print("[PASS] 2. Cursor-based pagination returns disjoint pages")

        # 3. URL Versioning (/v1 vs /v2)
        s1, _, d1 = request_json(base_url, "GET", "/v1/events?limit=2")
        s2, _, d2 = request_json(base_url, "GET", "/v2/events?limit=2")
        assert s1 == 200 and "events" in d1
        assert s2 == 200 and d2["meta"]["version"] == "v2" and "items" in d2
        print("[PASS] 3. URL versioning (/v1 vs /v2 contracts preserved)")

        # Login as customer_1, customer_2, and venue_manager
        _, _, c1 = request_json(base_url, "POST", "/v1/auth/login", {"user_id": "cust_1", "role": "customer"})
        _, _, c2 = request_json(base_url, "POST", "/v1/auth/login", {"user_id": "cust_2", "role": "customer"})
        _, _, mgr = request_json(base_url, "POST", "/v1/auth/login", {"user_id": "mgr_1", "role": "venue_manager"})
        t_c1 = {"Authorization": f"Bearer {c1['token']}"}
        t_c2 = {"Authorization": f"Bearer {c2['token']}"}
        t_mgr = {"Authorization": f"Bearer {mgr['token']}"}

        # 4. Idempotency-Key prevents duplicate bookings on retry
        idem_headers = {**t_c1, "Idempotency-Key": "tap-uuid-1234"}
        b1_s, _, b1 = request_json(base_url, "POST", "/v1/events/1/bookings", {"section": "VIP", "quantity": 2}, headers=idem_headers)
        b2_s, b2_h, b2 = request_json(base_url, "POST", "/v1/events/1/bookings", {"section": "VIP", "quantity": 2}, headers=idem_headers)
        assert b1_s == 201 and b2_s == 201
        assert b1["booking_id"] == b2["booking_id"]
        assert b2_h.get("X-Idempotent-Replay") == "true"
        print("[PASS] 4. Idempotency-Key prevents double-booking on retry")

        # 5. Consistent error envelope (SEAT_UNAVAILABLE)
        err_s, _, err_d = request_json(
            base_url,
            "POST",
            "/v1/events/1/bookings",
            {"section": "VIP", "quantity": 5},
            headers={**t_c1, "Idempotency-Key": "tap-uuid-9999"},
        )
        assert err_s == 409 and err_d["error"]["code"] == "SEAT_UNAVAILABLE"
        print("[PASS] 5. Consistent error envelope (409 SEAT_UNAVAILABLE)")

        # 6. AuthN (401) vs AuthZ (403) + RBAC + idempotent DELETE
        s_unauth, _, _ = request_json(base_url, "DELETE", f"/v1/bookings/{b1['booking_id']}")
        s_other, _, _ = request_json(base_url, "DELETE", f"/v1/bookings/{b1['booking_id']}", headers=t_c2)
        s_rbac_deny, _, _ = request_json(base_url, "POST", "/v1/events", {"name": "Blocked", "city": "NYC"}, headers=t_c1)
        s_rbac_ok, _, _ = request_json(base_url, "POST", "/v1/events", {"name": "New Show", "city": "NYC"}, headers=t_mgr)
        s_del_1, _, _ = request_json(base_url, "DELETE", f"/v1/bookings/{b1['booking_id']}", headers=t_c1)
        s_del_2, _, _ = request_json(base_url, "DELETE", f"/v1/bookings/{b1['booking_id']}", headers=t_c1)
        assert s_unauth == 401 and s_other == 403 and s_rbac_deny == 403 and s_rbac_ok == 201
        assert s_del_1 == 204 and s_del_2 == 404
        print("[PASS] 6. AuthN (401), AuthZ ownership & RBAC (403), and idempotent DELETE (204 -> 404)")

        # 7. Rate Limiting (429 + Retry-After)
        _, _, spammer = request_json(base_url, "POST", "/v1/auth/login", {"user_id": "spam_user", "role": "customer"})
        t_spam = {"Authorization": f"Bearer {spammer['token']}"}
        got_429 = False
        for _ in range(20):
            s_rl, h_rl, d_rl = request_json(base_url, "GET", "/v1/bookings/999", headers=t_spam)
            if s_rl == 429:
                assert d_rl["error"]["code"] == "RATE_LIMITED" and int(h_rl["Retry-After"]) >= 1
                got_429 = True
                break
        assert got_429
        print("[PASS] 7. Rate limiting returns 429 RATE_LIMITED with Retry-After")

        # 8. GraphQL N+1 vs DataLoader batching
        _, _, g_naive = request_json(base_url, "POST", "/graphql", {"mode": "naive", "limit": 8})
        _, _, g_batch = request_json(base_url, "POST", "/graphql", {"mode": "dataloader", "limit": 8})
        assert g_naive["extensions"]["sql_queries_executed"] == 9
        assert g_batch["extensions"]["sql_queries_executed"] == 2
        print("[PASS] 8. GraphQL N+1 (9 SQL queries) vs DataLoader batching (2 SQL queries)")
        print("\nAll 8 end-to-end API Design lab checks passed!")
    finally:
        server.shutdown()
        server.server_close()


if __name__ == "__main__":
    run_tests()
