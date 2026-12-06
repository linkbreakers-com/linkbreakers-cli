package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJSONOrCSVListsPrintTheirPayload(t *testing.T) {
	for _, cmd := range [][]string{{"events", "list"}, {"visitors", "list"}} {
		found := false
		for _, op := range generatedOperations {
			if op.Group == cmd[0] && op.Name == cmd[1] {
				found = true
				if !op.JSONOrCSV {
					t.Errorf("%s %s answers {json} or {csv} but is not marked JSONOrCSV", cmd[0], cmd[1])
				}
			}
		}
		if !found {
			t.Errorf("no operation %s %s", cmd[0], cmd[1])
		}
	}

	answer := ""
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(answer))
	}))
	defer api.Close()
	useTempConfig(t)
	t.Setenv("LINKBREAKERS_TOKEN", "lb_test_token")
	t.Setenv("LINKBREAKERS_BASE_URL", api.URL)

	answer = `{"json":{"events":[{"id":"ev-1"}],"totalCount":"1","hasMore":false}}`
	printed := captureStdout(t, func() {
		if err := runCLI(t, "events", "list", "--link-id", "link-1"); err != nil {
			t.Fatalf("events list: %v", err)
		}
	})
	var got map[string]any
	if err := json.Unmarshal([]byte(printed), &got); err != nil {
		t.Fatalf("events list printed no JSON: %v\n%s", err, printed)
	}
	if _, wrapped := got["json"]; wrapped {
		t.Fatalf("events list printed the {json} wrapper:\n%s", printed)
	}
	if events, _ := got["events"].([]any); len(events) != 1 {
		t.Fatalf("events list printed %s", printed)
	}

	answer = `{"csv":{"csvData":"id,link_id\nev-1,link-1\n","contentType":"text/csv"}}`
	printed = captureStdout(t, func() {
		if err := runCLI(t, "events", "list", "--response-format", "RESPONSE_FORMAT_CSV"); err != nil {
			t.Fatalf("events list as CSV: %v", err)
		}
	})
	if printed != "id,link_id\nev-1,link-1\n" {
		t.Fatalf("events list as CSV printed %q", printed)
	}
}
