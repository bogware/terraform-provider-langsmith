// Copyright (c) Bogware, Inc. 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/bogware/terraform-provider-langsmith/internal/client"
)

// runRulesListPath is the cursor-paginated run rule listing. It replaces
// GET /api/v1/runs/rules (also served as /runs/rules), which LangSmith removes
// on 2027-04-01.
const runRulesListPath = "/api/v2/runs/rules"

// runRulesPageSize is the largest page the listing returns.
const runRulesPageSize = "100"

// runRulesMaxPages bounds the pagination loop so a misbehaving server cannot
// make a read run forever.
const runRulesMaxPages = 1000

// runRulesV2Page is one page of GET /api/v2/runs/rules.
type runRulesV2Page struct {
	Items      []map[string]json.RawMessage `json:"items"`
	NextCursor *string                      `json:"next_cursor"`
}

// runRulesV1LowercaseEnums names the enum fields nested in a rule's lists that
// the v2 listing spells in upper case and the v1 shape spells in lower case.
var runRulesV1LowercaseEnums = map[string][]string{
	"code_evaluators": {"code_evaluator_input", "language"},
	"alerts":          {"type", "severity"},
}

// listRunRules reads every run rule in the workspace from the v2 listing,
// following next_cursor until it is empty, and decodes the rules into result
// (a pointer to a slice) in the v1 shape the provider's structs expect.
func listRunRules(ctx context.Context, c *client.Client, query url.Values, result interface{}) error {
	rules := make([]map[string]json.RawMessage, 0)
	seen := map[string]bool{}
	cursor := ""
	for page := 0; page < runRulesMaxPages; page++ {
		q := url.Values{}
		for k, v := range query {
			q[k] = v
		}
		q.Set("page_size", runRulesPageSize)
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var resp runRulesV2Page
		if err := c.Get(ctx, runRulesListPath, q, &resp); err != nil {
			return err
		}
		for _, item := range resp.Items {
			rules = append(rules, runRuleAsV1(item))
		}
		if resp.NextCursor == nil || *resp.NextCursor == "" {
			raw, err := json.Marshal(rules)
			if err != nil {
				return fmt.Errorf("encoding run rules: %w", err)
			}
			if err := json.Unmarshal(raw, result); err != nil {
				return fmt.Errorf("decoding run rules: %w", err)
			}
			return nil
		}
		if seen[*resp.NextCursor] {
			return fmt.Errorf("%s returned a cursor it already returned, after %d rule(s)", runRulesListPath, len(rules))
		}
		seen[*resp.NextCursor] = true
		cursor = *resp.NextCursor
	}
	return fmt.Errorf("%s returned more than %d pages", runRulesListPath, runRulesMaxPages)
}

// runRuleAsV1 translates one v2 rule into the v1 field names and enum casing.
// The v2 listing says project_id / project_name where v1 said session_id /
// session_name, and spells its enums in upper case. Every other field passes
// through untouched.
func runRuleAsV1(rule map[string]json.RawMessage) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(rule)+2)
	for k, v := range rule {
		out[k] = v
	}
	if v, ok := rule["project_id"]; ok {
		if _, has := out["session_id"]; !has {
			out["session_id"] = v
		}
	}
	if v, ok := rule["project_name"]; ok {
		if _, has := out["session_name"]; !has {
			out["session_name"] = v
		}
	}
	if raw, ok := out["group_by"]; ok {
		out["group_by"] = lowerJSONString(raw)
	}
	if raw, ok := out["spend_limit"]; ok {
		var limit map[string]json.RawMessage
		if json.Unmarshal(raw, &limit) == nil {
			if w, has := limit["window"]; has {
				limit["window"] = lowerJSONString(w)
				if enc, err := json.Marshal(limit); err == nil {
					out["spend_limit"] = enc
				}
			}
		}
	}
	for field, enums := range runRulesV1LowercaseEnums {
		raw, ok := out[field]
		if !ok {
			continue
		}
		var entries []map[string]json.RawMessage
		if json.Unmarshal(raw, &entries) != nil {
			continue
		}
		for _, entry := range entries {
			for _, name := range enums {
				if v, has := entry[name]; has {
					entry[name] = lowerJSONString(v)
				}
			}
		}
		if b, err := json.Marshal(entries); err == nil {
			out[field] = b
		}
	}
	return out
}

// lowerJSONString lower-cases a JSON string value. Anything else, null
// included, comes back unchanged: decoding null into a Go string would yield
// "" and turn an absent value into an empty one.
func lowerJSONString(raw json.RawMessage) json.RawMessage {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil || string(raw) == "null" {
		return raw
	}
	b, err := json.Marshal(strings.ToLower(s))
	if err != nil {
		return raw
	}
	return b
}
