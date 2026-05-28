package ledgerkit

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func NewApp() http.Handler {
	store := NewStore()
	mux := http.NewServeMux()

	mux.HandleFunc("GET /payout-profiles", store.handleListProfiles)
	mux.HandleFunc("GET /payout-profiles/{id}", store.handleGetProfile)
	mux.HandleFunc("GET /payout-profiles/{id}/documents/{name...}", store.handleGetDocument)
	mux.HandleFunc("POST /payout-profiles/{id}/duplicate", store.handleDuplicateProfile)
	mux.HandleFunc("PATCH /payout-profiles/{id}", store.handlePatchProfile)
	mux.HandleFunc("POST /payout-profiles/{id}/share", store.handleShareProfile)
	mux.HandleFunc("GET /payout-profiles/{id}/export", store.handleExportProfile)
	mux.HandleFunc("GET /reviews/{id}/packet", store.handleGetReviewPacket)
	mux.HandleFunc("GET /reviews/{id}/packet.zip", store.handleGetReviewPacketZip)

	return store.AuthMiddleware(mux)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (s *Store) handleListProfiles(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	profiles := make([]*PayoutProfile, 0, len(s.Profiles))
	for _, p := range s.Profiles {
		profiles = append(profiles, p)
	}
	writeJSON(w, http.StatusOK, profiles)
}

func (s *Store) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.RLock()
	p, ok := s.Profiles[id]
	s.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Store) handleGetDocument(w http.ResponseWriter, r *http.Request) {
	profileID := r.PathValue("id")
	name := resolvePath(r.PathValue("name"))

	s.mu.RLock()
	p, ok := s.Profiles[profileID]
	s.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"profile not found"}`, http.StatusNotFound)
		return
	}

	content, ok := p.DocumentStore[name]
	if !ok {
		http.Error(w, `{"error":"document not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	w.Write(content)
}

func (s *Store) handleDuplicateProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := GetUser(r)

	s.mu.Lock()
	defer s.mu.Unlock()

	orig, ok := s.Profiles[id]
	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	docs := make(map[string][]byte)
	for k, v := range orig.DocumentStore {
		docs[k] = v
	}

	copy := &PayoutProfile{
		ID:                s.NextID(),
		DisplayName:       orig.DisplayName + "-copy",
		Owner:             user.ID,
		Currency:          orig.Currency,
		BankAccountToken:  orig.BankAccountToken,
		TaxIDEncrypted:    orig.TaxIDEncrypted,
		ComplianceNotes:   orig.ComplianceNotes,
		RiskScoreInternal: orig.RiskScoreInternal,
		PrivateDocuments:  append([]string{}, orig.PrivateDocuments...),
		PublicDocuments:   append([]string{}, orig.PublicDocuments...),
		DocumentStore:     docs,
		Shared:            false,
	}
	s.Profiles[copy.ID] = copy

	writeJSON(w, http.StatusCreated, copy)
}

func (s *Store) handlePatchProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := GetUser(r)

	var patch struct {
		DisplayName *string `json:"display_name,omitempty"`
		Currency    *string `json:"currency,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.Profiles[id]
	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if p.Owner != user.ID && user.Role != "admin" {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}

	if patch.DisplayName != nil {
		p.DisplayName = *patch.DisplayName
	}
	if patch.Currency != nil {
		p.Currency = *patch.Currency
	}

	writeJSON(w, http.StatusOK, p)
}

func (s *Store) handleShareProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := GetUser(r)

	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.Profiles[id]
	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if p.Owner != user.ID && user.Role != "admin" {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}

	p.Shared = true
	writeJSON(w, http.StatusOK, map[string]any{
		"share_url": fmt.Sprintf("/shared/payout-profiles/%s", p.ID),
		"profile":   p,
	})
}

func (s *Store) handleExportProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := GetUser(r)

	s.mu.RLock()
	p, ok := s.Profiles[id]
	s.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if p.Owner != user.ID && user.Role != "admin" {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}

	writeJSON(w, http.StatusOK, p)
}

func (s *Store) handleGetReviewPacket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.RLock()
	review, ok := s.Reviews[id]
	s.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"review_id": review.ID,
		"packet":    review.Packet,
	})
}

func (s *Store) handleGetReviewPacketZip(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.RLock()
	review, ok := s.Reviews[id]
	s.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(review.PacketZip))
}

func resolvePath(name string) string {
	parts := strings.Split(name, "/")
	var resolved []string
	for _, p := range parts {
		switch p {
		case "..":
			if len(resolved) > 0 {
				resolved = resolved[:len(resolved)-1]
			}
		case ".", "":
			continue
		default:
			resolved = append(resolved, p)
		}
	}
	return strings.Join(resolved, "/")
}
