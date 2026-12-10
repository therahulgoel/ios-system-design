#!/usr/bin/env python3
"""
Zero-dependency Ticketmaster-style API Design Hands-On Server.
Demonstrates: REST, URL Versioning, Cursor vs Offset Pagination,
Idempotency-Key, JWT AuthN + RBAC/Ownership AuthZ, Rate Limiting (429),
Consistent Error Envelopes, and GraphQL N+1 vs DataLoader batching.
"""

import base64
import hashlib
import hmac
import json
import os
import re
import sqlite3
import threading
import time
import urllib.parse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

JWT_SECRET = os.environ.get("API_LAB_JWT_SECRET", "local-dev-secret-change-me").encode("utf-8")
DEFAULT_DB_PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "ticketmaster.db")


def _b64url_encode(data: bytes) -> str:
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode("ascii")


def _b64url_decode(text: str) -> bytes:
    padding = "=" * (-len(text) % 4)
    return base64.urlsafe_b64decode(text + padding)


def issue_jwt(user_id: str, role: str, ttl_seconds: int = 3600) -> str:
    header = _b64url_encode(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode("utf-8"))
    payload = _b64url_encode(
        json.dumps(
            {"user_id": user_id, "role": role, "exp": int(time.time()) + ttl_seconds},
            separators=(",", ":"),
        ).encode("utf-8")
    )
    signing_input = f"{header}.{payload}".encode("ascii")
    sig = _b64url_encode(hmac.new(JWT_SECRET, signing_input, hashlib.sha256).digest())
    return f"{header}.{payload}.{sig}"


def verify_jwt(token: str) -> dict | None:
    try:
        parts = token.split(".")
        if len(parts) != 3:
            return None
        header_b64, payload_b64, sig_b64 = parts
        signing_input = f"{header_b64}.{payload_b64}".encode("ascii")
        expected_sig = _b64url_encode(hmac.new(JWT_SECRET, signing_input, hashlib.sha256).digest())
        if not hmac.compare_digest(sig_b64, expected_sig):
            return None
        payload = json.loads(_b64url_decode(payload_b64).decode("utf-8"))
        if payload.get("exp", 0) < int(time.time()):
            return None
        return payload
    except Exception:
        return None


class SlidingWindowRateLimiter:
    """In-memory per-user sliding window limiter for local hands-on testing."""

    def __init__(self, max_requests: int = 20, window_seconds: int = 10):
        self.max_requests = max_requests
        self.window_seconds = window_seconds
        self._hits: dict[str, list[float]] = {}
        self._lock = threading.Lock()

    def allow(self, key: str) -> tuple[bool, int]:
        now = time.time()
        cutoff = now - self.window_seconds
        with self._lock:
            timestamps = [t for t in self._hits.get(key, []) if t > cutoff]
            if len(timestamps) >= self.max_requests:
                retry_after = max(1, int(self.window_seconds - (now - timestamps[0])) + 1)
                self._hits[key] = timestamps
                return False, retry_after
            timestamps.append(now)
            self._hits[key] = timestamps
            return True, 0


class TicketStore:
    def __init__(self, db_path: str = DEFAULT_DB_PATH):
        self.conn = sqlite3.connect(db_path, check_same_thread=False)
        self.conn.row_factory = sqlite3.Row
        self.lock = threading.Lock()
        self._init_schema_and_seed()

    def _init_schema_and_seed(self) -> None:
        with self.lock:
            cur = self.conn.cursor()
            cur.executescript(
                """
                CREATE TABLE IF NOT EXISTS venues (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    name TEXT NOT NULL,
                    city TEXT NOT NULL,
                    address TEXT NOT NULL
                );
                CREATE TABLE IF NOT EXISTS events (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    name TEXT NOT NULL,
                    city TEXT NOT NULL,
                    status TEXT NOT NULL,
                    event_date TEXT NOT NULL,
                    venue_id INTEGER NOT NULL,
                    FOREIGN KEY (venue_id) REFERENCES venues(id)
                );
                CREATE TABLE IF NOT EXISTS tickets (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    event_id INTEGER NOT NULL,
                    section TEXT NOT NULL,
                    price_cents INTEGER NOT NULL,
                    available INTEGER NOT NULL,
                    FOREIGN KEY (event_id) REFERENCES events(id)
                );
                CREATE TABLE IF NOT EXISTS bookings (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    event_id INTEGER NOT NULL,
                    user_id TEXT NOT NULL,
                    section TEXT NOT NULL,
                    quantity INTEGER NOT NULL,
                    created_at INTEGER NOT NULL
                );
                CREATE TABLE IF NOT EXISTS idempotency_keys (
                    idem_key TEXT NOT NULL,
                    user_id TEXT NOT NULL,
                    status_code INTEGER NOT NULL,
                    response_json TEXT NOT NULL,
                    PRIMARY KEY (idem_key, user_id)
                );
                """
            )
            count = cur.execute("SELECT COUNT(*) FROM venues").fetchone()[0]
            if count == 0:
                cur.executemany(
                    "INSERT INTO venues (name, city, address) VALUES (?, ?, ?)",
                    [
                        ("Madison Square Garden", "NYC", "4 Pennsylvania Plaza"),
                        ("Chase Center", "SF", "1 Warriors Way"),
                        ("United Center", "CHI", "1901 W Madison St"),
                    ],
                )
                events_seed = [
                    ("Jazz Night", "NYC", "upcoming", "2026-12-15", 1),
                    ("Tech Conf Live", "SF", "upcoming", "2026-12-16", 2),
                    ("Symphony Gala", "NYC", "upcoming", "2026-12-17", 1),
                    ("Indie Rock Fest", "CHI", "upcoming", "2026-12-18", 3),
                    ("Comedy Special", "NYC", "upcoming", "2026-12-19", 1),
                    ("AI Summit", "SF", "upcoming", "2026-12-20", 2),
                    ("Winter Classic", "CHI", "upcoming", "2026-12-21", 3),
                    ("Acoustic Sessions", "NYC", "upcoming", "2026-12-22", 1),
                ]
                cur.executemany(
                    "INSERT INTO events (name, city, status, event_date, venue_id) VALUES (?, ?, ?, ?, ?)",
                    events_seed,
                )
                for event_id in range(1, 9):
                    cur.executemany(
                        "INSERT INTO tickets (event_id, section, price_cents, available) VALUES (?, ?, ?, ?)",
                        [
                            (event_id, "VIP", 25000, 3),
                            (event_id, "General", 7500, 50),
                        ],
                    )
            self.conn.commit()


class APILabHandler(BaseHTTPRequestHandler):
    store: TicketStore
    limiter: SlidingWindowRateLimiter

    def log_message(self, format: str, *args) -> None:
        # Keep stdout clean during automated tests; set API_LAB_VERBOSE=1 to print request logs.
        if os.environ.get("API_LAB_VERBOSE") == "1":
            super().log_message(format, *args)

    def _send_json(self, status_code: int, payload: dict | None, extra_headers: dict[str, str] | None = None) -> None:
        self.send_response(status_code)
        if extra_headers:
            for k, v in extra_headers.items():
                self.send_header(k, v)
        if payload is None:
            self.end_headers()
            return
        body = json.dumps(payload).encode("utf-8")
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _send_error(self, status_code: int, code: str, message: str, extra_headers: dict[str, str] | None = None) -> None:
        self._send_json(status_code, {"error": {"code": code, "message": message}}, extra_headers=extra_headers)

    def _read_json_body(self) -> dict | None:
        length = int(self.headers.get("Content-Length", "0"))
        if length <= 0:
            return {}
        try:
            raw = self.rfile.read(length)
            return json.loads(raw.decode("utf-8"))
        except Exception:
            return None

    def _authenticate(self) -> dict | None:
        auth = self.headers.get("Authorization", "")
        if not auth.startswith("Bearer "):
            self._send_error(401, "UNAUTHORIZED", "Missing or invalid Authorization Bearer token")
            return None
        claims = verify_jwt(auth[len("Bearer "):].strip())
        if not claims:
            self._send_error(401, "INVALID_TOKEN", "JWT is invalid or expired")
            return None
        allowed, retry_after = self.limiter.allow(claims["user_id"])
        if not allowed:
            self._send_error(
                429,
                "RATE_LIMITED",
                "Too many requests. Please retry after cooldown.",
                extra_headers={"Retry-After": str(retry_after)},
            )
            return None
        return claims

    def do_GET(self) -> None:
        parsed = urllib.parse.urlparse(self.path)
        path = parsed.path
        qs = urllib.parse.parse_qs(parsed.query)

        if path in ("/v1/events", "/v2/events"):
            self._handle_list_events(qs, version="v2" if path.startswith("/v2") else "v1")
            return

        m_tickets = re.fullmatch(r"/v1/events/(\d+)/tickets", path)
        if m_tickets:
            self._handle_list_tickets(int(m_tickets.group(1)), qs)
            return

        m_event = re.fullmatch(r"/v1/events/(\d+)", path)
        if m_event:
            self._handle_get_event(int(m_event.group(1)))
            return

        m_booking = re.fullmatch(r"/v1/bookings/(\d+)", path)
        if m_booking:
            claims = self._authenticate()
            if not claims:
                return
            self._handle_get_booking(int(m_booking.group(1)), claims)
            return

        self._send_error(404, "NOT_FOUND", f"Route {path} not found")

    def do_POST(self) -> None:
        parsed = urllib.parse.urlparse(self.path)
        path = parsed.path

        if path == "/v1/auth/login":
            body = self._read_json_body()
            if body is None or not body.get("user_id"):
                self._send_error(400, "BAD_REQUEST", "user_id is required")
                return
            role = body.get("role", "customer")
            token = issue_jwt(str(body["user_id"]), str(role))
            self._send_json(200, {"token": token, "user_id": body["user_id"], "role": role})
            return

        if path == "/graphql":
            self._handle_graphql()
            return

        if path == "/v1/events":
            claims = self._authenticate()
            if not claims:
                return
            if claims.get("role") not in ("venue_manager", "admin"):
                self._send_error(403, "FORBIDDEN", "Only venue_manager or admin can create events")
                return
            body = self._read_json_body()
            if not body or not body.get("name") or not body.get("city"):
                self._send_error(400, "BAD_REQUEST", "name and city are required")
                return
            with self.store.lock:
                cur = self.store.conn.cursor()
                cur.execute(
                    "INSERT INTO events (name, city, status, event_date, venue_id) VALUES (?, ?, ?, ?, ?)",
                    (body["name"], body["city"], body.get("status", "upcoming"), body.get("event_date", "2026-12-30"), int(body.get("venue_id", 1))),
                )
                event_id = cur.lastrowid
                self.store.conn.commit()
            self._send_json(201, {"id": event_id, "name": body["name"], "city": body["city"]})
            return

        m_book = re.fullmatch(r"/v1/events/(\d+)/bookings", path)
        if m_book:
            claims = self._authenticate()
            if not claims:
                return
            self._handle_create_booking(int(m_book.group(1)), claims)
            return

        self._send_error(404, "NOT_FOUND", f"Route {path} not found")

    def do_DELETE(self) -> None:
        parsed = urllib.parse.urlparse(self.path)
        m_del = re.fullmatch(r"/v1/bookings/(\d+)", parsed.path)
        if not m_del:
            self._send_error(404, "NOT_FOUND", f"Route {parsed.path} not found")
            return
        claims = self._authenticate()
        if not claims:
            return
        booking_id = int(m_del.group(1))
        with self.store.lock:
            row = self.store.conn.execute("SELECT * FROM bookings WHERE id = ?", (booking_id,)).fetchone()
            if not row:
                self._send_error(404, "BOOKING_NOT_FOUND", f"Booking {booking_id} not found")
                return
            if row["user_id"] != claims["user_id"] and claims.get("role") != "admin":
                self._send_error(403, "FORBIDDEN", "You can only cancel your own bookings")
                return
            self.store.conn.execute(
                "UPDATE tickets SET available = available + ? WHERE event_id = ? AND section = ?",
                (row["quantity"], row["event_id"], row["section"]),
            )
            self.store.conn.execute("DELETE FROM bookings WHERE id = ?", (booking_id,))
            self.store.conn.commit()
        self._send_json(204, None)

    def _handle_list_events(self, qs: dict, version: str) -> None:
        try:
            limit = min(50, max(1, int(qs.get("limit", ["5"])[0])))
        except ValueError:
            self._send_error(400, "INVALID_LIMIT", "limit must be an integer")
            return

        city = qs.get("city", [None])[0]
        status = qs.get("status", [None])[0]
        sort_param = qs.get("sort", ["id"])[0]
        cursor_param = qs.get("cursor", [None])[0]
        offset_param = qs.get("offset", [None])[0]

        order_sql = "id DESC" if sort_param == "-id" else "id ASC"
        if sort_param == "-date":
            order_sql = "event_date DESC, id DESC"
        elif sort_param == "date":
            order_sql = "event_date ASC, id ASC"

        clauses = []
        params: list = []
        if city:
            clauses.append("city = ?")
            params.append(city)
        if status:
            clauses.append("status = ?")
            params.append(status)

        if cursor_param is not None:
            try:
                last_id = int(_b64url_decode(cursor_param).decode("utf-8"))
            except Exception:
                self._send_error(400, "INVALID_CURSOR", "Malformed pagination cursor")
                return
            op = "<" if "DESC" in order_sql else ">"
            clauses.append(f"id {op} ?")
            params.append(last_id)

        where_sql = ("WHERE " + " AND ".join(clauses)) if clauses else ""
        sql = f"SELECT id, name, city, status, event_date, venue_id FROM events {where_sql} ORDER BY {order_sql} LIMIT ?"
        query_params = params + [limit + 1]

        if offset_param is not None and cursor_param is None:
            try:
                offset = max(0, int(offset_param))
            except ValueError:
                self._send_error(400, "INVALID_OFFSET", "offset must be an integer")
                return
            sql += " OFFSET ?"
            query_params.append(offset)

        with self.store.lock:
            rows = [dict(r) for r in self.store.conn.execute(sql, query_params).fetchall()]

        has_more = len(rows) > limit
        items = rows[:limit]
        next_cursor = _b64url_encode(str(items[-1]["id"]).encode("utf-8")) if (has_more and items) else None

        if version == "v2":
            self._send_json(200, {"items": items, "meta": {"version": "v2", "next_cursor": next_cursor, "count": len(items)}})
        else:
            self._send_json(200, {"events": items, "next_cursor": next_cursor})

    def _handle_get_event(self, event_id: int) -> None:
        with self.store.lock:
            row = self.store.conn.execute("SELECT * FROM events WHERE id = ?", (event_id,)).fetchone()
        if not row:
            self._send_error(404, "EVENT_NOT_FOUND", f"Event {event_id} not found")
            return
        self._send_json(200, dict(row))

    def _handle_list_tickets(self, event_id: int, qs: dict) -> None:
        section = qs.get("section", [None])[0]
        sql = "SELECT id, event_id, section, price_cents, available FROM tickets WHERE event_id = ?"
        params: list = [event_id]
        if section:
            sql += " AND section = ?"
            params.append(section)
        with self.store.lock:
            rows = [dict(r) for r in self.store.conn.execute(sql, params).fetchall()]
        self._send_json(200, {"tickets": rows})

    def _handle_get_booking(self, booking_id: int, claims: dict) -> None:
        with self.store.lock:
            row = self.store.conn.execute("SELECT * FROM bookings WHERE id = ?", (booking_id,)).fetchone()
        if not row:
            self._send_error(404, "BOOKING_NOT_FOUND", f"Booking {booking_id} not found")
            return
        if row["user_id"] != claims["user_id"] and claims.get("role") != "admin":
            self._send_error(403, "FORBIDDEN", "You do not own this booking")
            return
        self._send_json(200, dict(row))

    def _handle_create_booking(self, event_id: int, claims: dict) -> None:
        idem_key = self.headers.get("Idempotency-Key")
        if not idem_key:
            self._send_error(400, "IDEMPOTENCY_KEY_REQUIRED", "Idempotency-Key header is required on POST /bookings")
            return

        body = self._read_json_body()
        if not body or not body.get("section") or not body.get("quantity"):
            self._send_error(400, "BAD_REQUEST", "section and quantity are required")
            return

        section = str(body["section"])
        quantity = int(body["quantity"])
        user_id = claims["user_id"]

        with self.store.lock:
            existing = self.store.conn.execute(
                "SELECT status_code, response_json FROM idempotency_keys WHERE idem_key = ? AND user_id = ?",
                (idem_key, user_id),
            ).fetchone()
            if existing:
                self._send_json(existing["status_code"], json.loads(existing["response_json"]), extra_headers={"X-Idempotent-Replay": "true"})
                return

            ticket = self.store.conn.execute(
                "SELECT available FROM tickets WHERE event_id = ? AND section = ?",
                (event_id, section),
            ).fetchone()
            if not ticket:
                resp = {"error": {"code": "SECTION_NOT_FOUND", "message": f"Section {section} does not exist"}}
                self._store_idempotency(idem_key, user_id, 404, resp)
                self._send_json(404, resp)
                return

            if ticket["available"] < quantity:
                resp = {
                    "error": {
                        "code": "SEAT_UNAVAILABLE",
                        "message": f"Section {section} has only {ticket['available']} seats remaining",
                    }
                }
                self._store_idempotency(idem_key, user_id, 409, resp)
                self._send_json(409, resp)
                return

            self.store.conn.execute(
                "UPDATE tickets SET available = available - ? WHERE event_id = ? AND section = ?",
                (quantity, event_id, section),
            )
            cur = self.store.conn.cursor()
            cur.execute(
                "INSERT INTO bookings (event_id, user_id, section, quantity, created_at) VALUES (?, ?, ?, ?, ?)",
                (event_id, user_id, section, quantity, int(time.time())),
            )
            booking_id = cur.lastrowid
            resp = {"booking_id": booking_id, "event_id": event_id, "user_id": user_id, "section": section, "quantity": quantity}
            self._store_idempotency(idem_key, user_id, 201, resp)
            self.store.conn.commit()
            self._send_json(201, resp)

    def _store_idempotency(self, idem_key: str, user_id: str, status_code: int, payload: dict) -> None:
        self.store.conn.execute(
            "INSERT OR IGNORE INTO idempotency_keys (idem_key, user_id, status_code, response_json) VALUES (?, ?, ?, ?)",
            (idem_key, user_id, status_code, json.dumps(payload)),
        )

    def _handle_graphql(self) -> None:
        body = self._read_json_body() or {}
        mode = body.get("mode", "dataloader")
        limit = min(50, max(1, int(body.get("limit", 8))))
        sql_count = 0

        with self.store.lock:
            events = [dict(r) for r in self.store.conn.execute("SELECT id, name, city, event_date, venue_id FROM events LIMIT ?", (limit,)).fetchall()]
            sql_count += 1

            if mode == "naive":
                # Deliberate N+1 query pattern: 1 query per event to fetch its venue
                for ev in events:
                    venue = self.store.conn.execute("SELECT id, name, address FROM venues WHERE id = ?", (ev["venue_id"],)).fetchone()
                    sql_count += 1
                    ev["venue"] = dict(venue) if venue else None
            else:
                # DataLoader batching pattern: collapse N venue lookups into 1 IN (...) query
                venue_ids = sorted({ev["venue_id"] for ev in events})
                venues_by_id = {}
                if venue_ids:
                    placeholders = ",".join("?" for _ in venue_ids)
                    rows = self.store.conn.execute(f"SELECT id, name, address FROM venues WHERE id IN ({placeholders})", venue_ids).fetchall()
                    sql_count += 1
                    venues_by_id = {r["id"]: dict(r) for r in rows}
                for ev in events:
                    ev["venue"] = venues_by_id.get(ev["venue_id"])

        self._send_json(200, {"data": {"events": events}, "extensions": {"mode": mode, "sql_queries_executed": sql_count}})


def create_server(host: str = "127.0.0.1", port: int = 8080, db_path: str = DEFAULT_DB_PATH, rate_limit: int = 20) -> ThreadingHTTPServer:
    store = TicketStore(db_path=db_path)
    limiter = SlidingWindowRateLimiter(max_requests=rate_limit, window_seconds=10)

    class ConfiguredHandler(APILabHandler):
        pass

    ConfiguredHandler.store = store
    ConfiguredHandler.limiter = limiter
    return ThreadingHTTPServer((host, port), ConfiguredHandler)


if __name__ == "__main__":
    port = int(os.environ.get("PORT", "8080"))
    server = create_server(port=port)
    print(f"API Design Lab listening on http://127.0.0.1:{port} (SQLite: {DEFAULT_DB_PATH})")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nShutting down...")
        server.server_close()
