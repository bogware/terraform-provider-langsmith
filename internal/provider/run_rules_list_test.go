// Copyright (c) Bogware, Inc. 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/bogware/terraform-provider-langsmith/internal/client"
)

func newRunRulesTestClient(t *testing.T, handler http.HandlerFunc) *client.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return client.NewClient(srv.URL, "test-key", "", "test", false, nil)
}

func TestListRunRules_followsCursorsAndUsesV2Path(t *testing.T) {
	var cursors []string
	c := newRunRulesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/runs/rules" {
			t.Errorf("path = %q, want /api/v2/runs/rules", r.URL.Path)
		}
		if got := r.URL.Query().Get("page_size"); got != "100" {
			t.Errorf("page_size = %q, want 100", got)
		}
		cursor := r.URL.Query().Get("cursor")
		cursors = append(cursors, cursor)
		switch cursor {
		case "":
			_, _ = w.Write([]byte(`{"items":[{"id":"a","display_name":"A"}],"next_cursor":"c1"}`))
		case "c1":
			_, _ = w.Write([]byte(`{"items":[{"id":"b","display_name":"B"}],"next_cursor":"c2"}`))
		default:
			_, _ = w.Write([]byte(`{"items":[{"id":"c","display_name":"C"}],"next_cursor":null}`))
		}
	})

	var rules []runRuleAPIResponse
	if err := listRunRules(context.Background(), c, nil, &rules); err != nil {
		t.Fatalf("listRunRules: %v", err)
	}
	if len(rules) != 3 || rules[0].ID != "a" || rules[1].ID != "b" || rules[2].ID != "c" {
		t.Fatalf("unexpected rules: %+v", rules)
	}
	if strings.Join(cursors, ",") != ",c1,c2" {
		t.Errorf("cursors sent = %v", cursors)
	}
}

func TestListRunRules_emptyList(t *testing.T) {
	c := newRunRulesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[],"next_cursor":null}`))
	})
	var rules []runRuleAPIResponse
	if err := listRunRules(context.Background(), c, nil, &rules); err != nil {
		t.Fatalf("listRunRules: %v", err)
	}
	if len(rules) != 0 {
		t.Fatalf("want no rules, got %d", len(rules))
	}
}

func TestListRunRules_repeatedCursorIsAnError(t *testing.T) {
	c := newRunRulesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{"id":"a"}],"next_cursor":"loop"}`))
	})
	var rules []runRuleAPIResponse
	err := listRunRules(context.Background(), c, nil, &rules)
	if err == nil || !strings.Contains(err.Error(), "already returned") {
		t.Fatalf("want repeated-cursor error, got %v", err)
	}
}

func TestListRunRules_forwardsFilters(t *testing.T) {
	c := newRunRulesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("project_id") != "p1" || q.Get("type") != "PROJECT" {
			t.Errorf("filters not forwarded: %v", q)
		}
		_, _ = w.Write([]byte(`{"items":[],"next_cursor":null}`))
	})
	var rules []runRulesListItemAPI
	query := url.Values{"project_id": {"p1"}, "type": {"PROJECT"}}
	if err := listRunRules(context.Background(), c, query, &rules); err != nil {
		t.Fatalf("listRunRules: %v", err)
	}
}

func TestListRunRules_mapsV2ShapeToV1(t *testing.T) {
	c := newRunRulesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{
			"id":"r1","display_name":"R","project_id":"proj-1","project_name":"Proj",
			"group_by":"THREAD_ID",
			"spend_limit":{"limit_usd":"5","window":"WEEKLY"},
			"code_evaluators":[{"code":"x","language":"PYTHON","code_evaluator_input":"ALL_MESSAGES"}],
			"alerts":[{"type":"PAGERDUTY","severity":"CRITICAL","routing_key":"k","summary":"s"}],
			"webhooks":[{"url":"https://example.com"}]
		}],"next_cursor":null}`))
	})
	var rules []runRuleAPIResponse
	if err := listRunRules(context.Background(), c, nil, &rules); err != nil {
		t.Fatalf("listRunRules: %v", err)
	}
	r := rules[0]
	if r.SessionID != "proj-1" {
		t.Errorf("SessionID = %q, want proj-1", r.SessionID)
	}
	if r.SessionName == nil || *r.SessionName != "Proj" {
		t.Errorf("SessionName = %v, want Proj", r.SessionName)
	}
	if r.GroupBy == nil || *r.GroupBy != "thread_id" {
		t.Errorf("GroupBy = %v, want thread_id", r.GroupBy)
	}
	assertJSONEqual(t, string(r.SpendLimit), `{"limit_usd":"5","window":"weekly"}`)
	assertJSONEqual(t, string(r.CodeEvaluators), `[{"code":"x","language":"python","code_evaluator_input":"all_messages"}]`)
	assertJSONEqual(t, string(r.Alerts), `[{"type":"pagerduty","severity":"critical","routing_key":"k","summary":"s"}]`)
	assertJSONEqual(t, string(r.Webhooks), `[{"url":"https://example.com"}]`)
}

func TestRunRuleAsV1_keepsV1FieldsAndMissingValues(t *testing.T) {
	in := map[string]json.RawMessage{
		"id":         json.RawMessage(`"r"`),
		"session_id": json.RawMessage(`"already"`),
		"project_id": json.RawMessage(`"other"`),
		"group_by":   json.RawMessage(`null`),
	}
	out := runRuleAsV1(in)
	if string(out["session_id"]) != `"already"` {
		t.Errorf("session_id overwritten: %s", out["session_id"])
	}
	if string(out["group_by"]) != `null` {
		t.Errorf("null group_by changed: %s", out["group_by"])
	}
	if _, ok := in["spend_limit"]; ok {
		t.Error("input mutated")
	}
}

func assertJSONEqual(t *testing.T, got, want string) {
	t.Helper()
	var g, w interface{}
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("decoding got %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("decoding want %q: %v", want, err)
	}
	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)
	if string(gb) != string(wb) {
		t.Errorf("got %s, want %s", gb, wb)
	}
}
