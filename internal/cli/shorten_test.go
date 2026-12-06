package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeShortenAPI answers POST /v1/links/shorten-text and the custom domain
// list the way the API does, and keeps the last request body it was sent.
func fakeShortenAPI(t *testing.T, sent *map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer lb_agent_token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/custom-domains":
			_ = json.NewEncoder(w).Encode(map[string]any{"customDomains": []map[string]any{
				{"id": "6f1c2d9e-0b7a-4c55-9a51-3e2f8d7c1b40", "name": "go.acme.com"},
			}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/links/shorten-text":
			body := map[string]any{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("body: %v", err)
			}
			*sent = body
			text, _ := body["text"].(string)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"text": strings.ReplaceAll(text, "https://example.com/booking", "https://lbr.ai/x1"),
				"links": []map[string]any{{
					"originalUrl": "https://example.com/booking", "shortUrl": "https://lbr.ai/x1",
					"linkId": "1b9d6bcd-bbfd-4b2d-9b5d-ab8dfbbd4bed", "reused": false,
				}},
				"skipped": []map[string]any{
					{"originalUrl": "https://lbr.ai/old", "reason": "SHORTEN_TEXT_SKIP_REASON_ALREADY_SHORT", "message": "Already a short link of this workspace."},
					{"originalUrl": "https://example.com/menu", "reason": "SHORTEN_TEXT_SKIP_REASON_NOT_ENOUGH_CREDITS", "message": "The workspace ran out of platform credits."},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func withStdin(t *testing.T, text string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(text); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	orig := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = orig; _ = r.Close() })
}

func TestShortenPrintsTheRewrittenTextFromStdin(t *testing.T) {
	useTempConfig(t)
	var sent map[string]any
	api := fakeShortenAPI(t, &sent)
	defer api.Close()
	t.Setenv("LINKBREAKERS_TOKEN", "lb_agent_token")
	t.Setenv("LINKBREAKERS_BASE_URL", api.URL)

	withStdin(t, "Hi Jane, book here: https://example.com/booking\n")
	printed := captureStdout(t, func() {
		if err := runCLI(t, "shorten", "--recipient", "jane@example.com", "--campaign", "winter-sms", "--tags", "sms", "--domain", "go.acme.com"); err != nil {
			t.Fatalf("shorten: %v", err)
		}
	})
	if printed != "Hi Jane, book here: https://lbr.ai/x1\n" {
		t.Fatalf("printed %q", printed)
	}
	if sent["text"] != "Hi Jane, book here: https://example.com/booking\n" || sent["recipient"] != "jane@example.com" ||
		sent["campaign"] != "winter-sms" || sent["customDomainId"] != "6f1c2d9e-0b7a-4c55-9a51-3e2f8d7c1b40" {
		t.Fatalf("sent %v", sent)
	}
	if tags, _ := sent["tags"].([]any); len(tags) != 1 || tags[0] != "sms" {
		t.Fatalf("tags %v", sent["tags"])
	}
}

func TestShortenTakesTheTextAsAnArgumentAndPrintsJSON(t *testing.T) {
	useTempConfig(t)
	var sent map[string]any
	api := fakeShortenAPI(t, &sent)
	defer api.Close()
	t.Setenv("LINKBREAKERS_TOKEN", "lb_agent_token")
	t.Setenv("LINKBREAKERS_BASE_URL", api.URL)

	printed := captureStdout(t, func() {
		if err := runCLI(t, "shorten", "Book: https://example.com/booking", "--workflow-from", "3f0e2a4b-8c1d-4e5f-9a6b-7c8d9e0f1a2b", "--json"); err != nil {
			t.Fatalf("shorten: %v", err)
		}
	})
	var res struct {
		Text  string `json:"text"`
		Links []struct {
			ShortURL string `json:"shortUrl"`
		} `json:"links"`
		Skipped []any `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(printed), &res); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, printed)
	}
	if res.Text != "Book: https://lbr.ai/x1" || len(res.Links) != 1 || len(res.Skipped) != 2 {
		t.Fatalf("printed %s", printed)
	}
	if sent["workflowFromLinkId"] != "3f0e2a4b-8c1d-4e5f-9a6b-7c8d9e0f1a2b" || sent["workflow"] != nil {
		t.Fatalf("sent %v", sent)
	}
}

func TestShortenSendsAnExportedWorkflowFromAFile(t *testing.T) {
	useTempConfig(t)
	var sent map[string]any
	api := fakeShortenAPI(t, &sent)
	defer api.Close()
	t.Setenv("LINKBREAKERS_TOKEN", "lb_agent_token")
	t.Setenv("LINKBREAKERS_BASE_URL", api.URL)

	// What `linkbreakers workflow-steps export` prints: the document under "document".
	file := filepath.Join(t.TempDir(), "steps.json")
	if err := os.WriteFile(file, []byte(`{"document":{"type":"linkbreakers.workflow-steps","version":1,"entry":"s1","steps":[]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	captureStdout(t, func() {
		if err := runCLI(t, "shorten", "https://example.com/booking", "--workflow-from", "@"+file); err != nil {
			t.Fatalf("shorten: %v", err)
		}
	})
	workflow, _ := sent["workflow"].(map[string]any)
	if workflow["entry"] != "s1" || sent["workflowFromLinkId"] != nil {
		t.Fatalf("sent %v", sent)
	}
}

func TestShortenRefusesWhatItCannotSend(t *testing.T) {
	useTempConfig(t)
	var sent map[string]any
	api := fakeShortenAPI(t, &sent)
	defer api.Close()
	t.Setenv("LINKBREAKERS_TOKEN", "lb_agent_token")
	t.Setenv("LINKBREAKERS_BASE_URL", api.URL)

	if err := runCLI(t, "shorten", "https://example.com/booking", "--domain", "go.other.com"); err == nil || !strings.Contains(err.Error(), "go.acme.com") {
		t.Fatalf("unknown domain = %v", err)
	}
	if err := runCLI(t, "shorten", "https://example.com/booking", "--workflow-from", "not-a-link"); err == nil || !strings.Contains(err.Error(), "--workflow-from") {
		t.Fatalf("bad workflow source = %v", err)
	}
	withStdin(t, "")
	if err := runCLI(t, "shorten"); err == nil || !strings.Contains(err.Error(), "no text") {
		t.Fatalf("empty stdin = %v", err)
	}
	if sent != nil {
		t.Fatalf("a refused command still called the API: %v", sent)
	}
}
