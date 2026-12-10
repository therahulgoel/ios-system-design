package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var jwtSecret = []byte(getEnv("API_LAB_JWT_SECRET", "local-dev-secret-change-me"))

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// --- JWT (HS256) ---

type JWTClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

func b64Encode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func b64Decode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}

func IssueJWT(userID, role string, ttl time.Duration) (string, error) {
	hdrBytes, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	claimsBytes, _ := json.Marshal(JWTClaims{
		UserID: userID,
		Role:   role,
		Exp:    time.Now().Add(ttl).Unix(),
	})
	signingInput := b64Encode(hdrBytes) + "." + b64Encode(claimsBytes)
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(signingInput))
	sig := b64Encode(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

func VerifyJWT(token string) (*JWTClaims, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, false
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(signingInput))
	expectedSig := b64Encode(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, false
	}
	rawClaims, err := b64Decode(parts[1])
	if err != nil {
		return nil, false
	}
	var claims JWTClaims
	if err := json.Unmarshal(rawClaims, &claims); err != nil {
		return nil, false
	}
	if claims.Exp < time.Now().Unix() {
		return nil, false
	}
	return &claims, true
}

// --- Sliding Window Rate Limiter ---

type RateLimiter struct {
	mu          sync.Mutex
	maxRequests int
	window      time.Duration
	hits        map[string][]time.Time
}

func NewRateLimiter(maxRequests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		maxRequests: maxRequests,
		window:      window,
		hits:        make(map[string][]time.Time),
	}
}

func (rl *RateLimiter) Allow(key string) (bool, int) {
	now := time.Now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	var valid []time.Time
	for _, ts := range rl.hits[key] {
		if ts.After(cutoff) {
			valid = append(valid, ts)
		}
	}
	if len(valid) >= rl.maxRequests {
		retryAfter := int(rl.window.Seconds()-now.Sub(valid[0]).Seconds()) + 1
		if retryAfter < 1 {
			retryAfter = 1
		}
		rl.hits[key] = valid
		return false, retryAfter
	}
	valid = append(valid, now)
	rl.hits[key] = valid
	return true, 0
}

// --- Domain Models & In-Memory Thread-Safe Store ---

type Venue struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Address string `json:"address"`
}

type Event struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	City      string `json:"city"`
	Status    string `json:"status"`
	EventDate string `json:"event_date"`
	VenueID   int    `json:"venue_id"`
}

type Ticket struct {
	ID         int    `json:"id"`
	EventID    int    `json:"event_id"`
	Section    string `json:"section"`
	PriceCents int    `json:"price_cents"`
	Available  int    `json:"available"`
}

type Booking struct {
	ID        int    `json:"booking_id"`
	EventID   int    `json:"event_id"`
	UserID    string `json:"user_id"`
	Section   string `json:"section"`
	Quantity  int    `json:"quantity"`
	CreatedAt int64  `json:"created_at"`
}

type IdempotentRecord struct {
	StatusCode int
	Body       []byte
}

type Store struct {
	mu           sync.Mutex
	venues       map[int]Venue
	events       []Event
	tickets      []*Ticket
	bookings     map[int]Booking
	idem         map[string]IdempotentRecord
	nextEventID  int
	nextBookingID int
}

func NewSeededStore() *Store {
	s := &Store{
		venues: map[int]Venue{
			1: {ID: 1, Name: "Madison Square Garden", City: "NYC", Address: "4 Pennsylvania Plaza"},
			2: {ID: 2, Name: "Chase Center", City: "SF", Address: "1 Warriors Way"},
			3: {ID: 3, Name: "United Center", City: "CHI", Address: "1901 W Madison St"},
		},
		events: []Event{
			{ID: 1, Name: "Jazz Night", City: "NYC", Status: "upcoming", EventDate: "2026-12-15", VenueID: 1},
			{ID: 2, Name: "Tech Conf Live", City: "SF", Status: "upcoming", EventDate: "2026-12-16", VenueID: 2},
			{ID: 3, Name: "Symphony Gala", City: "NYC", Status: "upcoming", EventDate: "2026-12-17", VenueID: 1},
			{ID: 4, Name: "Indie Rock Fest", City: "CHI", Status: "upcoming", EventDate: "2026-12-18", VenueID: 3},
			{ID: 5, Name: "Comedy Special", City: "NYC", Status: "upcoming", EventDate: "2026-12-19", VenueID: 1},
			{ID: 6, Name: "AI Summit", City: "SF", Status: "upcoming", EventDate: "2026-12-20", VenueID: 2},
			{ID: 7, Name: "Winter Classic", City: "CHI", Status: "upcoming", EventDate: "2026-12-21", VenueID: 3},
			{ID: 8, Name: "Acoustic Sessions", City: "NYC", Status: "upcoming", EventDate: "2026-12-22", VenueID: 1},
		},
		bookings:      make(map[int]Booking),
		idem:          make(map[string]IdempotentRecord),
		nextEventID:   9,
		nextBookingID: 1,
	}
	tid := 1
	for eid := 1; eid <= 8; eid++ {
		s.tickets = append(s.tickets,
			&Ticket{ID: tid, EventID: eid, Section: "VIP", PriceCents: 25000, Available: 3},
			&Ticket{ID: tid + 1, EventID: eid, Section: "General", PriceCents: 7500, Available: 50},
		)
		tid += 2
	}
	return s
}

// --- HTTP Server ---

type APIServer struct {
	store   *Store
	limiter *RateLimiter
	mux     *http.ServeMux
}

func NewAPIServer(rateLimit int) *APIServer {
	s := &APIServer{
		store:   NewSeededStore(),
		limiter: NewRateLimiter(rateLimit, 10*time.Second),
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *APIServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *APIServer) routes() {
	s.mux.HandleFunc("POST /v1/auth/login", s.handleLogin)
	s.mux.HandleFunc("GET /v1/events", s.handleListEvents("v1"))
	s.mux.HandleFunc("GET /v2/events", s.handleListEvents("v2"))
	s.mux.HandleFunc("POST /v1/events", s.handleCreateEvent)
	s.mux.HandleFunc("GET /v1/events/{id}", s.handleGetEvent)
	s.mux.HandleFunc("GET /v1/events/{id}/tickets", s.handleListTickets)
	s.mux.HandleFunc("POST /v1/events/{id}/bookings", s.handleCreateBooking)
	s.mux.HandleFunc("GET /v1/bookings/{id}", s.handleGetBooking)
	s.mux.HandleFunc("DELETE /v1/bookings/{id}", s.handleDeleteBooking)
	s.mux.HandleFunc("POST /graphql", s.handleGraphQL)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

func (s *APIServer) authenticate(w http.ResponseWriter, r *http.Request) (*JWTClaims, bool) {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid Authorization Bearer token")
		return nil, false
	}
	claims, ok := VerifyJWT(strings.TrimSpace(strings.TrimPrefix(auth, "Bearer ")))
	if !ok {
		writeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "JWT is invalid or expired")
		return nil, false
	}
	allowed, retryAfter := s.limiter.Allow(claims.UserID)
	if !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Please retry after cooldown.")
		return nil, false
	}
	return claims, true
}

func (s *APIServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID string `json:"user_id"`
		Role   string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UserID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "user_id is required")
		return
	}
	if body.Role == "" {
		body.Role = "customer"
	}
	token, _ := IssueJWT(body.UserID, body.Role, time.Hour)
	writeJSON(w, http.StatusOK, map[string]string{
		"token":   token,
		"user_id": body.UserID,
		"role":    body.Role,
	})
}

func (s *APIServer) handleListEvents(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit := 5
		if lStr := q.Get("limit"); lStr != "" {
			l, err := strconv.Atoi(lStr)
			if err != nil || l < 1 {
				writeError(w, http.StatusBadRequest, "INVALID_LIMIT", "limit must be a positive integer")
				return
			}
			if l > 50 {
				l = 50
			}
			limit = l
		}

		city := q.Get("city")
		status := q.Get("status")
		sortParam := q.Get("sort")
		cursorParam := q.Get("cursor")
		offsetParam := q.Get("offset")

		var cursorID int
		hasCursor := false
		if cursorParam != "" {
			raw, err := b64Decode(cursorParam)
			if err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_CURSOR", "Malformed pagination cursor")
				return
			}
			id, err := strconv.Atoi(string(raw))
			if err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_CURSOR", "Malformed pagination cursor")
				return
			}
			cursorID = id
			hasCursor = true
		}

		s.store.mu.Lock()
		filtered := make([]Event, 0, len(s.store.events))
		for _, ev := range s.store.events {
			if city != "" && ev.City != city {
				continue
			}
			if status != "" && ev.Status != status {
				continue
			}
			filtered = append(filtered, ev)
		}
		s.store.mu.Unlock()

		desc := sortParam == "-id" || sortParam == "-date"
		sort.Slice(filtered, func(i, j int) bool {
			switch sortParam {
			case "-date":
				if filtered[i].EventDate != filtered[j].EventDate {
					return filtered[i].EventDate > filtered[j].EventDate
				}
				return filtered[i].ID > filtered[j].ID
			case "date":
				if filtered[i].EventDate != filtered[j].EventDate {
					return filtered[i].EventDate < filtered[j].EventDate
				}
				return filtered[i].ID < filtered[j].ID
			case "-id":
				return filtered[i].ID > filtered[j].ID
			default:
				return filtered[i].ID < filtered[j].ID
			}
		})

		if hasCursor {
			after := make([]Event, 0, len(filtered))
			for _, ev := range filtered {
				if (desc && ev.ID < cursorID) || (!desc && ev.ID > cursorID) {
					after = append(after, ev)
				}
			}
			filtered = after
		} else if offsetParam != "" {
			off, err := strconv.Atoi(offsetParam)
			if err != nil || off < 0 {
				writeError(w, http.StatusBadRequest, "INVALID_OFFSET", "offset must be a non-negative integer")
				return
			}
			if off >= len(filtered) {
				filtered = nil
			} else {
				filtered = filtered[off:]
			}
		}

		hasMore := len(filtered) > limit
		items := filtered
		if hasMore {
			items = filtered[:limit]
		}
		var nextCursor *string
		if hasMore && len(items) > 0 {
			c := b64Encode([]byte(strconv.Itoa(items[len(items)-1].ID)))
			nextCursor = &c
		}

		if version == "v2" {
			writeJSON(w, http.StatusOK, map[string]any{
				"items": items,
				"meta": map[string]any{
					"version":     "v2",
					"next_cursor": nextCursor,
					"count":       len(items),
				},
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"events":      items,
			"next_cursor": nextCursor,
		})
	}
}

func (s *APIServer) handleCreateEvent(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	if claims.Role != "venue_manager" && claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Only venue_manager or admin can create events")
		return
	}
	var body struct {
		Name      string `json:"name"`
		City      string `json:"city"`
		Status    string `json:"status"`
		EventDate string `json:"event_date"`
		VenueID   int    `json:"venue_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" || body.City == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "name and city are required")
		return
	}
	if body.Status == "" {
		body.Status = "upcoming"
	}
	if body.EventDate == "" {
		body.EventDate = "2026-12-30"
	}
	if body.VenueID == 0 {
		body.VenueID = 1
	}

	s.store.mu.Lock()
	ev := Event{
		ID:        s.store.nextEventID,
		Name:      body.Name,
		City:      body.City,
		Status:    body.Status,
		EventDate: body.EventDate,
		VenueID:   body.VenueID,
	}
	s.store.nextEventID++
	s.store.events = append(s.store.events, ev)
	s.store.mu.Unlock()

	writeJSON(w, http.StatusCreated, ev)
}

func (s *APIServer) handleGetEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid event id")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for _, ev := range s.store.events {
		if ev.ID == id {
			writeJSON(w, http.StatusOK, ev)
			return
		}
	}
	writeError(w, http.StatusNotFound, "EVENT_NOT_FOUND", fmt.Sprintf("Event %d not found", id))
}

func (s *APIServer) handleListTickets(w http.ResponseWriter, r *http.Request) {
	eventID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid event id")
		return
	}
	section := r.URL.Query().Get("section")
	s.store.mu.Lock()
	var out []Ticket
	for _, t := range s.store.tickets {
		if t.EventID == eventID && (section == "" || t.Section == section) {
			out = append(out, *t)
		}
	}
	s.store.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"tickets": out})
}

func (s *APIServer) handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	idemKey := r.Header.Get("Idempotency-Key")
	if idemKey == "" {
		writeError(w, http.StatusBadRequest, "IDEMPOTENCY_KEY_REQUIRED", "Idempotency-Key header is required on POST /bookings")
		return
	}
	eventID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid event id")
		return
	}
	var body struct {
		Section  string `json:"section"`
		Quantity int    `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Section == "" || body.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "section and positive quantity are required")
		return
	}

	compositeKey := claims.UserID + ":" + idemKey

	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	if rec, exists := s.store.idem[compositeKey]; exists {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Idempotent-Replay", "true")
		w.WriteHeader(rec.StatusCode)
		_, _ = w.Write(rec.Body)
		return
	}

	var target *Ticket
	for _, t := range s.store.tickets {
		if t.EventID == eventID && t.Section == body.Section {
			target = t
			break
		}
	}
	if target == nil {
		raw, _ := json.Marshal(map[string]any{"error": map[string]string{"code": "SECTION_NOT_FOUND", "message": "Section does not exist"}})
		s.store.idem[compositeKey] = IdempotentRecord{StatusCode: http.StatusNotFound, Body: raw}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(raw)
		return
	}

	if target.Available < body.Quantity {
		raw, _ := json.Marshal(map[string]any{
			"error": map[string]string{
				"code":    "SEAT_UNAVAILABLE",
				"message": fmt.Sprintf("Section %s has only %d seats remaining", body.Section, target.Available),
			},
		})
		s.store.idem[compositeKey] = IdempotentRecord{StatusCode: http.StatusConflict, Body: raw}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write(raw)
		return
	}

	target.Available -= body.Quantity
	booking := Booking{
		ID:        s.store.nextBookingID,
		EventID:   eventID,
		UserID:    claims.UserID,
		Section:   body.Section,
		Quantity:  body.Quantity,
		CreatedAt: time.Now().Unix(),
	}
	s.store.nextBookingID++
	s.store.bookings[booking.ID] = booking

	raw, _ := json.Marshal(booking)
	s.store.idem[compositeKey] = IdempotentRecord{StatusCode: http.StatusCreated, Body: raw}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write(raw)
}

func (s *APIServer) handleGetBooking(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	bookingID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid booking id")
		return
	}
	s.store.mu.Lock()
	b, exists := s.store.bookings[bookingID]
	s.store.mu.Unlock()
	if !exists {
		writeError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", fmt.Sprintf("Booking %d not found", bookingID))
		return
	}
	if b.UserID != claims.UserID && claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "You do not own this booking")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *APIServer) handleDeleteBooking(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	bookingID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid booking id")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	b, exists := s.store.bookings[bookingID]
	if !exists {
		writeError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", fmt.Sprintf("Booking %d not found", bookingID))
		return
	}
	if b.UserID != claims.UserID && claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "You can only cancel your own bookings")
		return
	}
	for _, t := range s.store.tickets {
		if t.EventID == b.EventID && t.Section == b.Section {
			t.Available += b.Quantity
			break
		}
	}
	delete(s.store.bookings, bookingID)
	w.WriteHeader(http.StatusNoContent)
}

func (s *APIServer) handleGraphQL(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode  string `json:"mode"`
		Limit int    `json:"limit"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Mode == "" {
		body.Mode = "dataloader"
	}
	if body.Limit <= 0 || body.Limit > 50 {
		body.Limit = 8
	}

	queriesExecuted := 0
	s.store.mu.Lock()
	n := body.Limit
	if n > len(s.store.events) {
		n = len(s.store.events)
	}
	events := append([]Event(nil), s.store.events[:n]...)
	queriesExecuted++

	type eventWithVenue struct {
		Event
		Venue *Venue `json:"venue"`
	}
	out := make([]eventWithVenue, 0, len(events))

	if body.Mode == "naive" {
		for _, ev := range events {
			v, ok := s.store.venues[ev.VenueID]
			queriesExecuted++
			var vp *Venue
			if ok {
				vc := v
				vp = &vc
			}
			out = append(out, eventWithVenue{Event: ev, Venue: vp})
		}
	} else {
		// DataLoader batching: collect unique venue IDs and resolve in 1 batched lookup.
		venueSet := make(map[int]Venue)
		for _, ev := range events {
			if _, seen := venueSet[ev.VenueID]; !seen {
				if v, ok := s.store.venues[ev.VenueID]; ok {
					venueSet[ev.VenueID] = v
				}
			}
		}
		queriesExecuted++
		for _, ev := range events {
			var vp *Venue
			if v, ok := venueSet[ev.VenueID]; ok {
				vc := v
				vp = &vc
			}
			out = append(out, eventWithVenue{Event: ev, Venue: vp})
		}
	}
	s.store.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{"events": out},
		"extensions": map[string]any{
			"mode":             body.Mode,
			"queries_executed": queriesExecuted,
		},
	})
}

func main() {
	port := getEnv("PORT", "8080")
	srv := NewAPIServer(20)
	log.Printf("Go API Design Lab listening on http://127.0.0.1:%s", port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, srv))
}
