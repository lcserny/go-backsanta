package matches

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-backsanta/api"
)

func setupTestServer() *httptest.Server {
	svc := NewService()
	ctrl := NewController(svc)
	mux := http.NewServeMux()
	ctrl.RegisterRoutes(mux)
	return httptest.NewServer(mux)
}

func TestGenerateLinks(t *testing.T) {
	srv := setupTestServer()
	defer srv.Close()

	body := `{"names":{"leo":["casu"],"sabina":["leo"],"casu":[]}}`
	resp, err := http.Post(srv.URL+"/matches", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var pairs []NameTokenPair
	if err := json.NewDecoder(resp.Body).Decode(&pairs); err != nil {
		t.Fatal(err)
	}

	if len(pairs) != 3 {
		t.Fatalf("expected 3 pairs, got %d", len(pairs))
	}

	names := make(map[string]bool)
	for _, p := range pairs {
		names[p.Name] = true
		if p.Token == "" {
			t.Errorf("token should not be empty for %s", p.Name)
		}
	}

	if !names["leo"] || !names["sabina"] || !names["casu"] {
		t.Error("missing expected names in response")
	}
}

func TestExclusionsCannotExhaustAllNames(t *testing.T) {
	srv := setupTestServer()
	defer srv.Close()

	body := `{"names":{"leo":["sabina"],"sabina":["leo"]}}`
	resp, err := http.Post(srv.URL+"/matches", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	var errResp api.ApplicationError
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(errResp.Detail, "contains all names") {
		t.Errorf("expected error about all names, got: %s", errResp.Detail)
	}
}

func TestFindMatch(t *testing.T) {
	svc := NewService()
	ctrl := NewController(svc)
	mux := http.NewServeMux()
	ctrl.RegisterRoutes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	body := `{"names":{"leo":[],"sabina":[]}}`
	resp, err := http.Post(srv.URL+"/matches", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	var pairs []NameTokenPair
	if err := json.NewDecoder(resp.Body).Decode(&pairs); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	var leoToken string
	for _, p := range pairs {
		if p.Name == "leo" {
			leoToken = p.Token
			break
		}
	}
	if leoToken == "" {
		t.Fatal("could not find leo token")
	}

	getResp, err := http.Get(srv.URL + "/matches/" + leoToken)
	if err != nil {
		t.Fatal(err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", getResp.StatusCode)
	}

	var target TargetWrapper
	if err := json.NewDecoder(getResp.Body).Decode(&target); err != nil {
		t.Fatal(err)
	}

	if target.Target == "" {
		t.Error("target should not be empty")
	}
	if target.Target == "leo" {
		t.Error("target should not be the same person")
	}
}

func TestFindMatchOnlyOnce(t *testing.T) {
	srv := setupTestServer()
	defer srv.Close()

	body := `{"names":{"leo":[],"sabina":[]}}`
	resp, err := http.Post(srv.URL+"/matches", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	var pairs []NameTokenPair
	if err := json.NewDecoder(resp.Body).Decode(&pairs); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	firstResp, err := http.Get(srv.URL + "/matches/" + pairs[0].Token)
	if err != nil {
		t.Fatal(err)
	}
	firstResp.Body.Close()
	if firstResp.StatusCode != http.StatusOK {
		t.Fatalf("first request: expected 200, got %d", firstResp.StatusCode)
	}

	secondResp, err := http.Get(srv.URL + "/matches/" + pairs[0].Token)
	if err != nil {
		t.Fatal(err)
	}
	defer secondResp.Body.Close()
	if secondResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("second request: expected 400, got %d", secondResp.StatusCode)
	}
}

func TestFindMatchNotFound(t *testing.T) {
	srv := setupTestServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/matches/nonexistent-token")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	var errResp api.ApplicationError
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(errResp.Detail, "No match found for token") {
		t.Errorf("expected no match error, got: %s", errResp.Detail)
	}
}

func TestClearMatches(t *testing.T) {
	srv := setupTestServer()
	defer srv.Close()

	body := `{"names":{"leo":["casu"],"sabina":["leo"],"casu":[]}}`
	resp, err := http.Post(srv.URL+"/matches", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	var pairs []NameTokenPair
	if err := json.NewDecoder(resp.Body).Decode(&pairs); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/matches", nil)
	if err != nil {
		t.Fatal(err)
	}

	delResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer delResp.Body.Close()

	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", delResp.StatusCode)
	}

	getResp, err := http.Get(srv.URL + "/matches/" + pairs[0].Token)
	if err != nil {
		t.Fatal(err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 after clear, got %d", getResp.StatusCode)
	}
}
