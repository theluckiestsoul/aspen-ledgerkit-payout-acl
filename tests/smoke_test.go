package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ledgerkit/ledgerkit"
)

const (
	AdminKey = "admin-key-001"
	AliceKey = "creator-key-001"
	BobKey   = "creator-key-002"
)

func NewTestServer() *httptest.Server {
	return httptest.NewServer(ledgerkit.NewApp())
}

func DoRequest(t *testing.T, srv *httptest.Server, method, path, apiKey string, body string) *http.Response {
	t.Helper()
	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, srv.URL+path, bodyReader)
	if err != nil {
		t.Fatalf("creating request: %v", err)
	}
	req.Header.Set("X-API-Key", apiKey)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("executing request: %v", err)
	}
	return resp
}

func TestSmoke_AdminListProfiles_IncludesPrivateFields(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/payout-profiles", AdminKey, "")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "bank_account_token") {
		t.Fatal("admin list should include bank_account_token")
	}
	if !strings.Contains(string(body), "tax_id_encrypted") {
		t.Fatal("admin list should include tax_id_encrypted")
	}
}

func TestSmoke_AdminGetProfileDetail(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/payout-profiles/profile-001", AdminKey, "")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var p map[string]any
	json.NewDecoder(resp.Body).Decode(&p)
	if p["display_name"] != "alice-usd-payouts" {
		t.Fatalf("unexpected profile name: %v", p["display_name"])
	}
}

func TestSmoke_CreatorViewOwnProfile(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/payout-profiles/profile-001", AliceKey, "")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestSmoke_CreatorDuplicateOwnProfile(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "POST", "/payout-profiles/profile-001/duplicate", AliceKey, "")
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var p map[string]any
	json.NewDecoder(resp.Body).Decode(&p)
	if p["owner"] != "creator-001" {
		t.Fatalf("duplicate should be owned by caller, got %v", p["owner"])
	}
}

func TestSmoke_CreatorShareOwnProfile(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "POST", "/payout-profiles/profile-001/share", AliceKey, "")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	if result["share_url"] == nil {
		t.Fatal("expected share_url in response")
	}
}

func TestSmoke_CreatorExportOwnProfile(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/payout-profiles/profile-001/export", AliceKey, "")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestSmoke_CreatorAccessPublicDocument(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/payout-profiles/profile-001/documents/README.md", AliceKey, "")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "Alice Payout Profile") {
		t.Fatal("expected public readme content")
	}
}

func TestSmoke_CreatorGetOwnStandardReviewPacket(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/reviews/review-001/packet", AliceKey, "")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	if result["packet"] == "" {
		t.Fatal("expected packet in response")
	}
}

func TestSmoke_CreatorPatchOwnProfile(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "PATCH", "/payout-profiles/profile-001", AliceKey, `{"display_name":"renamed-profile"}`)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var p map[string]any
	json.NewDecoder(resp.Body).Decode(&p)
	if p["display_name"] != "renamed-profile" {
		t.Fatalf("expected renamed profile, got %v", p["display_name"])
	}
}

func TestSmoke_MissingAPIKey(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	req, _ := http.NewRequest("GET", srv.URL+"/payout-profiles", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestSmoke_InvalidAPIKey(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/payout-profiles", "invalid-key-999", "")
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestSmoke_ProfileNotFound(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "GET", "/payout-profiles/nonexistent", AliceKey, "")
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestSmoke_CreatorCannotPatchOthersProfile(t *testing.T) {
	srv := NewTestServer()
	defer srv.Close()

	resp := DoRequest(t, srv, "PATCH", "/payout-profiles/profile-002", AliceKey, `{"display_name":"hijacked"}`)
	if resp.StatusCode != 403 {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
}
