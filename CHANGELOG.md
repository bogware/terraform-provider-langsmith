## 1.2.3 (Unreleased)

BUG FIXES:

* `langsmith_run_rule`, and the `langsmith_run_rule` and `langsmith_run_rules` data sources, listed rules through `GET /api/v1/runs/rules`, which LangSmith has deprecated and removes on 2027-04-01. They now read `GET /api/v2/runs/rules` and follow its cursor pagination. The v2 response is translated back to the v1 field names and enum casing, so schemas and state do not change. The `session_id` and `type` filters of `langsmith_run_rules` are sent as the v2 `project_id` and `type` filters. Create, update and delete are unchanged. ([#110](https://github.com/bogware/terraform-provider-langsmith/issues/110))

## 1.2.2 (November 19, 2026)

DEPRECATIONS:

* `langsmith_feedback_formula` and the `langsmith_feedback_formulas` data source are deprecated and will be removed in the next major version. LangSmith has retired the feedback formula endpoints; every call now returns `410 Gone`. Composite scores are now created as a code evaluator plus a run rule through LangSmith's composite evaluators. ([#98](https://github.com/bogware/terraform-provider-langsmith/issues/98))

BUG FIXES:

* `langsmith_feedback_formula` broke every plan once LangSmith retired the formula endpoints. `Read` treated the `410 Gone` as an error, so any configuration with a formula in state could neither plan nor destroy. A `410` on read now drops the formula from state with a warning, and a `410` on delete lets the destroy complete. Creating or updating a formula fails before any request is sent, with a message pointing to composite evaluators. The `langsmith_feedback_formulas` data source returns an empty list with a warning instead of failing. No provider version avoids this, since the change comes from LangSmith. ([#98](https://github.com/bogware/terraform-provider-langsmith/issues/98))
* `langsmith_chart` could no longer create charts, and existing charts could no longer be updated: LangSmith Cloud now rejects the V1 chart series format with `400 V1 chart series cannot be saved. Use V2 chart definitions instead.` The provider's schema is unchanged, since `series` was already a free-form JSON string, but the series you write must move to the V2 keys: `metric_definition` in place of `metric`, and `filter_definition` in place of `filters`. For example, `metric = "run_count"` becomes `metric_definition = { type = "count" }`, and `filters = { session = [id] }` becomes `filter_definition = { source_type = "tracing_project", project_ids = [id] }`. A series that still uses V1 keys now gets a plan-time warning, and fails at apply with a translation guide before anything is sent, instead of the bare API error. An untouched V1 chart can still be read, so the warning does not block plans. The documentation and example show the V2 shape. This change comes from LangSmith, so no provider version avoids it. ([#97](https://github.com/bogware/terraform-provider-langsmith/issues/97))
* `langsmith_alert_rule` failed every create that had `actions` with `Provider produced inconsistent result after apply`. LangSmith echoes each action back with `id`, `alert_rule_id`, `created_at` and `updated_at` added, and the provider copied that response into state in place of the configured value. The rule was created in LangSmith but never recorded in state, so it was orphaned, and `ignore_changes` could not help because the check fails during create. LangSmith Cloud adds four more (`is_suspended`, `suspended_at`, `suspended_status_code`, `suspended_reason`). The provider now reduces each returned action to `target` and `config`, compares `config` by its decoded value (GET re-sorts its keys), and keeps the configured `actions` value whenever the returned actions still match it, in any order. A config edited, or an action added or removed, outside Terraform still shows up as drift. ([#93](https://github.com/bogware/terraform-provider-langsmith/issues/93))
* `langsmith_alert_rule` could never be updated. The `PATCH` endpoint checks each action against `rule.id`, which the provider did not send, so every update failed with `action alert rule uid does not match: `. Because `actions` is required, every update sends them. On success the endpoint returns only a status message, which the provider would have mapped as an empty rule. `Update` now sends `rule.id` and reads the rule back after patching.
* `langsmith_alert_rule` could record a rule with no ID. LangSmith answers some malformed action configs, such as a webhook `headers` or `body` given as an object instead of a JSON-encoded string, with a bare `200` and creates nothing. The provider now rejects object-valued webhook `headers` / `body` before sending, and treats an empty create response as an error that names the likely cause.
* `langsmith_alert_rule` did not document the `config` keys each action target needs. The `actions` description and example now list them, as established against the live API: `webhook` needs `url`, `project_name`, `headers` and `body`; `slack` needs `team_id` and `channel_id`; `pagerduty` needs `severity` plus `integration_key` or `secret_name`; `dynatrace` needs `environment_url` (without a scheme), `api_token` or `secret_name`, and a JSON-encoded `payload` with an `eventType`. The alert rule acceptance test is no longer opt-in and now covers update and import. ([#86](https://github.com/bogware/terraform-provider-langsmith/issues/86))
* `langsmith_model_price_map` failed its first apply with `Provider produced inconsistent result after apply: .match_path: was null, but now ...` whenever `match_path` was omitted. LangSmith fills in its own default list, and the attribute was `Optional` but not `Computed`, so the provider was not allowed to record it. The resource was created anyway and then tainted on every later run. `match_path` is now `Optional + Computed`; omit it and the API's default is recorded in state. ([#89](https://github.com/bogware/terraform-provider-langsmith/issues/89))
* `langsmith_model_price_map` planned an in-place update to `prompt_cost_details` / `completion_cost_details` on every run and never converged. The API re-serializes these objects (`0.0000001` comes back as `1e-7`), and `Read` wrote the API's spelling over the configured string, while `Create` and `Update` put the configured one back. `Read` now keeps the configured string whenever it decodes to the same JSON as the response, so formatting differences in numbers, key order or whitespace no longer show as a diff. A value actually changed outside Terraform still shows as drift. ([#90](https://github.com/bogware/terraform-provider-langsmith/issues/90))

SECURITY:

* Release binaries are now built with Go 1.26.11 (was 1.26.5), and `google.golang.org/grpc`, `golang.org/x/net` and `golang.org/x/text` are updated. `govulncheck` reported 19 vulnerabilities reachable from the provider's code, most in the standard library's `net/http`, `crypto/tls` and `crypto/x509`; it now reports none, and a new CI job keeps it that way. The patched `golang.org/x/net` requires Go 1.26, so building the provider from source now needs Go 1.26 or later; with the default `GOTOOLCHAIN=auto`, an older Go downloads it automatically. ([#72](https://github.com/bogware/terraform-provider-langsmith/issues/72))

## 1.2.1 (September 2026)

BUG FIXES:

* `langsmith_alert_rule` documented — and shipped an example using — an `actions` value the API rejects. The published example used an empty array, which LangSmith answers with `400 request validation failed: [Actions: min]`, and the schema description cited `{"target": "email"}` when `email` is not one of the accepted targets at all. `actions` is `minItems: 1` (on update as well as create) and its targets are `webhook`, `slack`, `pagerduty` and `dynatrace`. A second undocumented detail: each action's `config` is a JSON-encoded *string*, not a nested object as the OpenAPI spec declares — passing an object fails with `cannot unmarshal object into Go value of type string`. The provider now catches an empty, non-array, targetless or object-config `actions` itself and explains what to fix, rather than passing the opaque API error through. The example and schema description show the correct shape.
* `langsmith_prompt` could not commit a changed `manifest` on repos with more than one head — typically a repo adopted into Terraform alongside a pre-existing commit lineage. The commit payload carried only `manifest`, leaving the API to infer where to attach the new commit, and that inference fails on an ambiguous graph: every apply died with `409 Parent commit validation failed` and the live commit never advanced, while the same edit committed fine through the LangSmith UI. The provider now sends `parent_commit`, pinned to the head recorded in state, exactly as `langsmith_hub_directory` already did. A conflict on that parent means the prompt was committed to outside Terraform since the last refresh, so a 409 whose body reports a parent-commit conflict now carries a diagnostic saying so instead of the raw API body. ([#81](https://github.com/bogware/terraform-provider-langsmith/issues/81))
* `langsmith_prompt` could silently lose applied metadata when an update changed both the repo settings and the manifest. The `PATCH` lands first, so if the follow-up commit then failed, the resource returned without writing state — and terraform-plugin-framework seeds the update response from the *prior* state, so Terraform persisted the pre-update description, tags and `tag_value_ids` even though the API already had the new ones. State stayed wrong until something forced a refresh, and `tag_value_ids` is never re-read, so for that attribute it stayed wrong indefinitely. The already-applied metadata is now persisted on the failure path, alongside the unchanged manifest and commit hash. This is the `Update` counterpart to the partial-state fix `Create` received in 1.1.0.

## 1.2.0 (August 2026)

BUG FIXES:

* `langsmith_workspace_member` would fail every create with "Provider produced inconsistent result after apply" once the new `pending` attribute existed, because the create path never populated it.
* `langsmith_workspace_member` dropped a member from state on every refresh while their invitation was unaccepted, so Terraform recreated it on the next apply. Pending workspace members are served by a separate endpoint (`/api/v1/workspaces/current/members/pending`) that `Read` never consulted.
* `langsmith_org_member` and `langsmith_workspace_member` sent updates and deletes to the accepted-member endpoint even when the invitation was still pending, where the API answers 404 — revoking an unaccepted invitation through Terraform did not work. Both now address the `/pending` form when appropriate, and fall back to the other endpoint if the invitation was accepted or revoked since the last refresh. A new computed `pending` attribute records which applies.
* `langsmith_run_rule` could not be updated at all once it had an evaluator. Creating a rule with `evaluators` or `code_evaluators` makes the server assign an `evaluator_id`, which `Read` stored and every subsequent update then sent back alongside the inline evaluators, so the API answered `422 Provide either evaluator_id or evaluators/code_evaluators, not both` — reproducible by changing nothing but `display_name`. The provider now withholds `evaluator_id` whenever the configuration defines the evaluators inline.
* `langsmith_run_rule` showed a permanent diff on `evaluators` / `code_evaluators`. The API expands them on the way in (a code evaluator submitted as `{"code": "..."}` comes back with `"language": "python"`), and `Read` wrote the expanded copy into state. The configured form is now kept whenever the response merely adds to it; a genuine server-side change still surfaces.
* `langsmith_project` failed `ImportStateVerify` on `start_time`. The create response omits the time zone where the read response includes it, so the same instant was stored two ways. Timestamps are now canonicalised to UTC, while a configured value that denotes the same instant keeps its original spelling.

* `langsmith_data_plane` now deletes the data plane on `terraform destroy`. It previously removed the resource from state and warned that the API had no delete endpoint, which is no longer true — `DELETE /orgs/current/data-planes/{id}` exists, so destroying the resource silently left the data plane running. If a deployment does not expose the endpoint (HTTP 404 or 405) the previous behavior is kept: the resource leaves state and a warning explains that the data plane must be deprovisioned through LangSmith support.
* Self-hosted instances: `langsmith_prompt`, `langsmith_prompt_tag`, the `langsmith_prompt_commit` data source, `langsmith_sandbox_registry` and the `langsmith_sandbox_registries` data source were still broken on self-hosted. They call root-mounted paths (`/commits/...`, `/v2/sandboxes/registries`) that the 1.1.0 `self_hosted` rewrite deliberately did not cover, so those requests fell through to the frontend web app instead of reaching the API. All of them now use the canonical `/api`-prefixed form (`/api/v1/commits/...`, `/api/v2/sandboxes/registries`), which LangSmith Cloud serves identically, so they work on both deployment types with no extra configuration. ([#64](https://github.com/bogware/terraform-provider-langsmith/issues/64), [#77](https://github.com/bogware/terraform-provider-langsmith/issues/77))
* Self-hosted instances: `langsmith_workspace_ttl_settings` and `langsmith_data_plane` use families that Cloud serves only at the root, with no `/api`-prefixed equivalent at all. With `self_hosted = true` these now gain the prefix (`/workspaces/...` → `/api/workspaces/...`, `/orgs/...` → `/api/orgs/...`). ([#64](https://github.com/bogware/terraform-provider-langsmith/issues/64))

ENHANCEMENTS:

* Closed attribute gaps against the LangSmith API for seven resources. Every field below is accepted by the API but had no Terraform attribute:
    * `langsmith_organization_settings`: `llm_auth_proxy_enabled`, `llm_auth_proxy_jwt_audience`, `llm_auth_proxy_allowed_urls`, `disabled_model_providers`, `restrict_browser_secrets`, `byoc_create_saas_workspace_enabled`, `engine_enabled`, `engine_lcu_spend_limit_monthly`.
    * `langsmith_run_rule`: `is_tracing_disabled`, `spend_limit`, `tracer_session_issue_id`, and the four per-target retention extensions `extend_evaluator_trace_retention`, `extend_dataset_trace_retention`, `extend_annotation_queue_trace_retention`, `extend_webhook_trace_retention`. The retention flags require the rule to carry an evaluator; the API rejects them otherwise.
    * `langsmith_playground_settings`: the OAuth block (`oauth_enabled`, `oauth_token_url`, `oauth_client_id`, `oauth_client_secret`, `oauth_token_endpoint_auth_method`, `oauth_params`, `oauth_headers`) and the six `available_in_*` flags. The availability flags are accepted only by the update endpoint, so creating a resource that sets them now issues a follow-up call.
    * `langsmith_sso_settings`: `attribute_mapping` (previously decoded from the API but never exposed) plus `sso_groups_enabled`, `sso_groups_claim_field`, `sso_groups_required`, `sso_groups_role_sync_enabled`.
    * `langsmith_api_key` and `langsmith_personal_access_token`: `read_only`, so read-only credentials can be issued from Terraform. Also `default_workspace_id` on `langsmith_api_key`, and `role_id` / `workspaces` on `langsmith_personal_access_token`. The API does not return `read_only`, so it cannot be refreshed and changing it forces a new key.
    * `langsmith_annotation_queue`: `reviewer_access_mode` and `session_ids`.
* Added acceptance tests for `langsmith_run_rule` and `langsmith_playground_settings`, neither of which had a test file.

* The platform API family now uses its canonical documented path (`/api/v1/platform/...`) on every deployment, instead of the bare `/v1/platform/...` form that was rewritten only when `self_hosted` was set. LangSmith Cloud serves both forms identically — verified against every platform endpoint this provider calls — so Cloud behavior is unchanged, and self-hosted no longer depends on the rewrite for this family. The bare form is still accepted and rewritten when `self_hosted = true`.

FEATURES:

* New resource `langsmith_optimization_job`, running a prompt optimization job against a Hub repo, paired with a `langsmith_optimization_job_logs` data source for its log stream. A job is a unit of work rather than steady state: the server advances `status` on its own, and `algorithm` / `config` cannot be changed once submitted, so editing either forces a new job. Imported as `<owner>/<repo>/<job_id>`. Acceptance tests are opt-in behind `LANGSMITH_TEST_OPTIMIZATION` because a run incurs model spend.
* New resource `langsmith_hub_directory`, managing the file contents of a directory-style Hub repository. Each apply that changes `files` writes a commit, with the known head sent as the parent so a write that raced with an out-of-band change is rejected rather than silently overwriting it. Imported as `<owner>/<repo>`.
* New data source `langsmith_info_health`, reporting instance health (currently ClickHouse disk headroom) — most useful on self-hosted, where storage is the operator's problem.
* `langsmith_oauth_client` gained a `rotate_secret` trigger attribute: change its value and the next apply issues a fresh `client_secret` while leaving `client_id` and every other setting intact. The value is never sent to LangSmith; only the fact that it changed matters.
* New resource `langsmith_oauth_client`, registering an OAuth client with the LangSmith authorization server (name, type, redirect URIs, grant types, allowed scopes, and a `disabled` switch). The client secret is issued once at registration and cannot be read back, so it is stored in state and marked sensitive; `client_type` and `grant_types` are not accepted by the update endpoint and therefore force replacement. Paired with a `langsmith_oauth_authorized_apps` data source listing the applications the caller has consented to. These endpoints are entitlement-gated — they return 404 on an organization without OAuth — so the acceptance tests are opt-in behind `LANGSMITH_TEST_OAUTH`.
* New data sources for API surface the provider did not reach:
    * `langsmith_dataset_versions` — the version history of a dataset (`as_of` plus any tags pointing at it), so a version can be discovered before pinning a tag or an experiment to it.
    * `langsmith_shared_tokens` — everything in the workspace currently published through a public share link, including shares created outside Terraform. A share token is an unauthenticated capability, so this exists to audit what is exposed.
    * `langsmith_session_agent_versions` — the agent versions (by commit) observed sending traces to a project.
    * `langsmith_mcp_vendor_details` — a vendor's linked account, MCP servers and published tools, each fetched only when its `include_*` flag is set.
* `langsmith_tool` (data source) can now look a tool up by `id` as well as by `handle`, using the API's `/tools/id/{id}` form. Exactly one of the two must be set.

* Added the provider-level `path_overrides` attribute (and the `LANGSMITH_PATH_OVERRIDES` environment variable, a JSON object): a map of API path prefix → replacement, applied after the built-in routing rules, with the longest matching prefix winning. It is an escape hatch for deployments whose routing differs from what the provider assumes, so a routing mismatch can be corrected in configuration instead of waiting for a provider release.

## 1.1.0 (July 2026)

BUG FIXES:

* Self-hosted instances: resources that use the platform API family (`langsmith_evaluator`, `langsmith_tool`, `langsmith_gateway_policy`, `langsmith_mcp_vendor_settings`, `langsmith_access_policy`, `langsmith_feature_model_config`, `langsmith_experiment_view_override`, `langsmith_role_access_policies`, and the other `/v1/platform/...` resources and data sources) were broken on self-hosted LangSmith. Self-hosted serves the API under a `/api` path prefix, while Cloud serves it at the root of the `api.` subdomain, so these `/v1/platform/...` paths fell through to the frontend web app (HTTP 200 with SPA HTML, or 405) instead of reaching the API. Set the new provider attribute `self_hosted = true` (or `LANGSMITH_SELF_HOSTED=true`) and the provider rewrites `/v1/platform/...` to `/api/v1/platform/...`. This matches the routing in the official `langchain-ai/helm` chart. Cloud behavior is unchanged (`self_hosted` defaults to `false`). ([#64](https://github.com/bogware/terraform-provider-langsmith/issues/64))
    * Note: a few non-platform resources also use root-mounted paths on Cloud (`langsmith_prompt`/`langsmith_prompt_tag` via `/commits/...`, `langsmith_sandbox_registry` via `/v2/sandboxes/...`, `langsmith_agent_builder_integrations` via `/v1/agent-builder/...`, and `langsmith_workspace_ttl_settings`). Their self-hosted routing is not yet confirmed, so they are intentionally left unchanged for now. Please open an issue if you need one of these on self-hosted.

FEATURES:

* Added the provider-level `self_hosted` attribute (and `LANGSMITH_SELF_HOSTED` environment variable) for self-hosted deployments.

DEPENDENCIES:

* Bumped `terraform-plugin-framework` (1.17.0 → 1.19.0), `terraform-plugin-go` (0.29.0 → 0.31.0), and `terraform-plugin-testing` (1.14.0 → 1.16.0). ([#71](https://github.com/bogware/terraform-provider-langsmith/pull/71))

## 1.0.0 (July 2026)

First stable release. 0.11.0 was never cut; everything planned for it ships here.

From 1.0.0 onward the provider schema is a compatibility promise: no attribute or resource will be
removed or renamed without a major version bump. The breaking changes below exist precisely so that
promise is worth making — they are the last free ones.

**Upgrading from 0.10.x?** See [BREAKING CHANGES](#breaking-changes) below. The two that will touch
almost every configuration are the removal of `tenant_id` and `workspace_id` now forcing
replacement. A new [INSTALL.md](./INSTALL.md) specifies how to stand up an entire LangSmith
platform with this provider, end to end.

BREAKING CHANGES:

* **The deprecated `tenant_id` attribute is removed** from 26 resources and data sources, from the
  provider block, and as the `LANGSMITH_TENANT_ID` environment variable. Use `workspace_id` /
  `LANGSMITH_WORKSPACE_ID`; the values were always identical. This is only the Terraform-facing
  attribute — the provider still decodes both `workspace_id` and `tenant_id` from API responses,
  because LangSmith endpoints inconsistently return one or the other.
  Migration: replace `.tenant_id` with `.workspace_id` in outputs and interpolations. No state
  migration is required.

* **`workspace_id` now forces replacement** on all 53 resources that expose it. It selects which
  workspace an API call targets (it sets the `X-Tenant-Id` header), and objects do not move between
  workspaces, so changing it must destroy and recreate. Previously it planned an in-place update
  that either returned 404, recorded state claiming the wrong workspace, or silently did nothing.

* **`langsmith_access_policy`** and **`langsmith_comparative_experiment`** now force replacement on
  every configurable attribute. Neither supports in-place update, but nothing forced replacement, so
  editing any field produced a plan that hard-failed at apply with no clean recovery.

* **The provider now rejects configuration values that are unknown at plan time** (`api_key`,
  `api_url`, `workspace_id`) instead of silently treating them as empty. An empty `workspace_id`
  dropped the `X-Tenant-Id` header and mis-scoped every call to the default workspace. In
  particular, a `provider` block can never consume a workspace created in the same apply — use the
  per-resource `workspace_id` attribute, which can.

FEATURES:

* **New Resource:** `langsmith_sandbox_registry` - Private container-image registry credentials for sandboxes. The password is write-only.
* **New Data Source:** `langsmith_sandbox_registries` - List the configured sandbox registries.
* **New Data Source:** `langsmith_access_policies` - Discover ABAC access policy IDs (for `langsmith_role_access_policies`). Requires ABAC.
* **New Data Source:** `langsmith_gateway_policies` - List LLM-gateway policies. Requires the LLM Gateway feature.
* **New Data Source:** `langsmith_bulk_exports` and `langsmith_bulk_export_destinations` - List bulk exports and their destinations (credential values are never returned).
* **New Data Source:** `langsmith_examples` - List a dataset's examples (`dataset_id` required, optional `as_of`).
* **New Data Source:** `langsmith_feedback_formulas` - List feedback formulas for a dataset or a project (exactly one of `dataset_id` / `session_id`).
* **New Data Source:** `langsmith_workspace_tags` - Discover the workspace tag taxonomy.
* **New Data Source:** `langsmith_repo_tags` - The prompt-repo tag catalog with usage counts.
* **New Resource:** `langsmith_api_key` - Workspace/org API key credential with role and workspace scoping. The secret is returned only at creation (create+delete only, like `langsmith_service_key`).
* **New Resource:** `langsmith_workspace_ttl_settings` - Per-workspace longlived trace retention window (`longlived_ttl_days`); distinct from the org-level `langsmith_ttl_settings`, which cannot set this value.
* **New Resource:** `langsmith_comparative_experiment` - Durable comparison of experiments against a reference dataset (create+delete only).
* **New Resource:** `langsmith_role_access_policies` - Binds a set of access policies to an org role (requires ABAC enabled on the organization).
* **New Data Source:** `langsmith_tools` - List the platform tool definitions for a workspace.
* **New Data Source:** `langsmith_mcp_vendors` - List the registered MCP vendors.
* **New Data Source:** `langsmith_bulk_export_destination` - Look up a bulk-export destination by ID (credential values are never returned).
* **New Data Source:** `langsmith_repo_owners` - List the collaborators ("owners") of a prompt repo.
* **New Data Source:** `langsmith_prompt_repo_tags` - List the named version tags of a prompt repo and the commits they point at.
* **New Data Source:** `langsmith_run_rule_logs` - Read a run rule's execution history (`last_applied` and `logs`).

ENHANCEMENTS:

* **`langsmith_org_member` now exports `user_id`**, so an org invite can be chained straight into `langsmith_workspace_member.user_id`. It was parsed off the wire and thrown away, which forced a two-phase apply to put a person into a workspace. It is null until a pending invite is accepted.
* `langsmith_org_role`: added `is_restricted`. A restricted role may hold only the permissions explicitly granted to it — an access-control flag the provider previously could not set at all. Also exposed on the `langsmith_org_role` data source.
* `langsmith_issues_agent`: added `overview`.
* **New: [INSTALL.md](./INSTALL.md)** - a specification for provisioning a complete LangSmith platform with this provider: preconditions, the dependency layers, a validated reference configuration, feature gates, import ID formats, and what remains out of band.
* `langsmith_service_key`: the associated role (`role_id`) can now be changed in place via `PATCH` instead of forcing replacement, and a new `org_role_id` attribute was added. Other attributes remain replace-only.
* `langsmith_chart` and `langsmith_org_chart`: `chart_type` now accepts the full set of supported types (`line`, `bar`, `table`, `kpi`, `top-k`, `pie`) rather than only `line`/`bar`.
* `langsmith_project`: added `tag_value_ids` (link projects to the `langsmith_tag_value` taxonomy) and `end_time`, and made `start_time` settable (was read-only).
* `langsmith_prompt`: added `restricted_mode` and `tag_value_ids`.
* `langsmith_dataset`: added `baseline_experiment_id` to pin a comparison baseline.
* `langsmith_info` (data source): exposed the computed `git_sha` and `customer_info` fields.

SECURITY:

* `langsmith_webhook.headers` and `langsmith_run_rule.{webhooks,alerts}` are now marked sensitive. These routinely carry bearer tokens and were previously printed in plan output and logs.
* Updated `golang.org/x/net` (v0.48.0 → v0.55.0) and `google.golang.org/grpc` (v1.77.0 → v1.79.3), which resolves GO-2026-5026 and GO-2026-4762. Pinned the build toolchain to Go 1.26.5 so released binaries carry a patched standard library (GO-2026-5856, GO-2026-5039, GO-2026-5037). `govulncheck ./...` now reports no vulnerabilities.
* `.gitignore` now covers `*.tfvars`, `.env`, and `crash.log` — files that hold secrets in plaintext.

BUG FIXES:

* **Import was broken on every resource whose `Read` needs a parent ID**, because `ImportState` passed the bare object ID through:
  * `langsmith_secret` wrote the ID to `id`, but `Read` matches on `key`, so an import could never resolve the object. Now takes `<key>` or `<key>:<workspace_id>`.
  * `langsmith_tagging` now takes `<tag_value_id>:<tagging_id>`, and `Read` populates `resource_type` / `resource_id` instead of leaving them null (which planned a forced replacement after every import).
  * `langsmith_comparative_experiment` now takes `<reference_dataset_id>/<experiment_id>`; a bare ID produced a request to `/api/v1/datasets//comparative`.
* `langsmith_access_policy`: `Read` overwrote the config-owned JSON attributes (`condition_groups`, `role_ids`, `description`) with the server's re-serialized echo. Combined with the new `RequiresReplace`, that would have destroyed and recreated the policy on every apply, forever. State now keeps the practitioner's literal value when it is semantically equal to the server's.
* `langsmith_ttl_settings`: `Read` fell back to `results[0]` when no entry matched the ID, so any import ID — including a garbage one — silently adopted an unrelated row.
* `langsmith_feedback_formula`: the update request omitted `dataset_id` / `session_id`, so a change to either was silently dropped and then overwritten from the server.
* `langsmith_chart` / `langsmith_org_chart`: `Read` restored `series` and `section_id` from prior state unconditionally, so an import (which has no prior state) left a required attribute null.
* `Update` is now an explicit error rather than a silent no-op on the create-and-delete-only resources (`langsmith_api_key`, `langsmith_annotation_queue_reviewer`, `langsmith_repo_owner`).
* Resources with multi-step creates no longer orphan the remote object when a follow-up step fails (#61). Previously, e.g., `langsmith_prompt` could create the prompt repo and then fail on the initial manifest commit (such as a 400 for an unsupported manifest type) without recording anything in state, so the next apply hit `409 already exists`. Affected creates now persist partial state on follow-up failures, so Terraform tracks the resource as tainted and replaces it cleanly on the next apply. Hardened: `langsmith_prompt`, `langsmith_chart_section_clone`, `langsmith_issues_agent`, `langsmith_feature_model_config`, `langsmith_access_policy`, `langsmith_feedback_config`, `langsmith_hub_environment`, `langsmith_org_member`, `langsmith_workspace_member`.
* `langsmith_chart`: an in-place update could fail with "Provider returned invalid result object after apply: ... updated_at ... unknown". `updated_at` is now preserved from state across updates (the chart API does not return timestamps).

## 0.10.0 (June 2026)

BUG FIXES:

* Many resources could fail apply with "Provider returned invalid result object after apply: ... workspace_id ... unknown" or leave `workspace_id` null in state. All resources and data sources now resolve `workspace_id` to a known value after every operation: the API-returned value when available (decoding both the `workspace_id` and legacy `tenant_id` response keys — several endpoints only return the latter), falling back to the workspace the provider is configured against. Affected: `langsmith_project`, `langsmith_dataset`, `langsmith_prompt`, `langsmith_annotation_queue`, `langsmith_tool`, `langsmith_alert_rule`, `langsmith_chart`, `langsmith_chart_section`, `langsmith_chart_section_clone`, `langsmith_org_chart`, `langsmith_org_chart_section`, `langsmith_example`, `langsmith_secret`, `langsmith_tagging`, `langsmith_tag_key`, `langsmith_tag_value`, `langsmith_dataset_share`, `langsmith_dataset_split`, `langsmith_insights_config`, `langsmith_feedback_formula`, and the corresponding data sources.
* `langsmith_feedback_config`: a server-returned JSON `null` for `categories` was stored as the literal string `"null"`, causing "inconsistent result after apply" errors.

FEATURES:

* **New Resource:** `langsmith_experiment_view_override` - Per-dataset experiment view column configuration
* **New Resource:** `langsmith_feature_model_config` - Default/disabled model configuration per platform feature
* **New Resource:** `langsmith_mcp_vendor_settings` - MCP vendor settings (org/project bindings per vendor)
* **New Resource:** `langsmith_agent_builder_integrations` - Workspace Agent Builder integrations settings (singleton)
* **New Resource:** `langsmith_issues_agent` - **Beta:** per-project issues agent configuration
* **New Resource:** `langsmith_data_plane` - Self-hosted data planes (create-only; deprovisioning requires support)
* **New Resource:** `langsmith_dataset_version_tag` - Named tags on dataset versions (e.g. pin `prod` to a snapshot; `as_of` accepts a version timestamp or `latest`)
* **New Resource:** `langsmith_run_share` - Public share state for a run (mirror of `langsmith_dataset_share`)
* **New Resource:** `langsmith_workspace_handle` - Workspace hub handle (set-only; handles cannot be unset)
* **New Resource:** `langsmith_organization_settings` - Current-organization settings (display name, login methods, security toggles)
* **New Data Source:** `langsmith_workspaces` - List all workspaces; combine with `for_each` and resource-level `workspace_id` for dynamic multi-workspace management (#21)
* **New Data Source:** `langsmith_permissions` - Org permission catalog for authoring `langsmith_org_role`
* **New Data Source:** `langsmith_projects`, `langsmith_datasets`, `langsmith_prompts`, `langsmith_evaluators`, `langsmith_run_rules` - Filterable plural listings with pagination
* **New Data Source:** `langsmith_playground_settings`, `langsmith_usage_limits`, `langsmith_hub_environments`, `langsmith_secret_names` - Workspace-level listings (secret values are never returned)
* **New Data Source:** `langsmith_workspace_members`, `langsmith_org_members` - Member and pending-invite listings
* **New Data Source:** `langsmith_example`, `langsmith_feedback_config`, `langsmith_filter_view`, `langsmith_tag_value`, `langsmith_bulk_export`, `langsmith_sso_settings` - Singular lookups for existing resource types
* **New Data Source:** `langsmith_workspace_stats`, `langsmith_org_usage`, `langsmith_evaluator_spend` - Usage and statistics reads
* **New Data Source:** `langsmith_issues` - **Beta:** list detected issues, optionally per project

## 0.9.0 / 0.9.1 (May–June 2026)

BREAKING CHANGES:

* `langsmith_prompt` resource: removed the `num_likes`, `num_views`, `num_downloads`, `num_commits`, and `last_commit_hash` attributes. These were observability counters that the server bumps on every UI view/download, causing perpetual phantom drift on `terraform plan`. They have no declarative use case — if you need the numbers, fetch them with `curl` or the LangSmith SDK against `/api/v1/repos/-/{handle}`.
* `langsmith_prompt` data source: removed the same fields (`num_likes`, `num_commits`, `last_commit_hash`) for consistency.

  *Upgrade note:* existing state containing these attributes will be silently dropped on next `terraform plan`/`apply`; no migration required.

BUG FIXES:

* `langsmith_prompt` (resource): `owner` and `full_name` were never populated on Create/Read because the API nests them inside `repo` while the wire struct expected them at the top level. Fixed; `owner` may now be empty (the API returns `null` for service-account-created prompts), so all path construction falls back to `-` (current-workspace wildcard) when `owner` is unset.
* `langsmith_prompt` (resource): Update path could leave `manifest` as unknown after apply when the repo had no commits; now explicitly nulled.
* `langsmith_prompt` (data source): same nested-`repo` decoding bug as the resource — every read returned all-zero values. Fixed.
* `langsmith_insights_config`: server-injected nulls + default `filter` field in the `config` JSON caused "Provider produced inconsistent result after apply" errors. The plan's `config` value is now preserved across Create/Update/Read so server-side normalization is invisible to Terraform.
* `langsmith_evaluator`: removed `UseStateForUnknown` from `feedback_keys` (it's derived from `name`, so renaming was crashing with "inconsistent result").

INTERNAL / RESILIENCY:

* `internal/client`: `APIError` now carries the failing HTTP method and path; error messages read e.g. `LangSmith POST /v1/platform/evaluators returned 422: ...` instead of just `(status 422): ...`.
* `internal/client`: 408 (Request Timeout) is now treated as a transient retriable status alongside 429 and 5xx.
* `internal/client`: added 14 unit tests covering header injection, retry behavior on 408/429/5xx, `Retry-After` honoring, non-retriable 4xx fail-fast, context cancellation, body marshaling, and query encoding (this package previously had zero tests).
* `provider`: `api_url` trailing slashes are trimmed so self-hosted instances configured as `https://host/` no longer produce `//api/v1/info` requests.

FEATURES:

* **New Resource:** `langsmith_org_chart` - Organization-scoped custom charts (mirror of `langsmith_chart` at org scope)
* **New Resource:** `langsmith_org_chart_section` - Organization-scoped chart sections
* **New Resource:** `langsmith_evaluator` - Code and LLM-as-judge evaluators
* **New Resource:** `langsmith_gateway_policy` - LLM Gateway policies (spend caps, allow/deny)
* **New Resource:** `langsmith_tool` - Agent Builder platform-level tool definitions
* **New Resource:** `langsmith_hub_environment` - Prompt-hub environment list (1–4 named environments)
* **New Resource:** `langsmith_personal_access_token` - Org-scoped personal access tokens (create + delete only)
* **New Resource:** `langsmith_feedback_ingest_token` - Scoped feedback ingest tokens (no delete; tokens expire on their own)
* **New Resource:** `langsmith_dataset_share` - Public share state per dataset
* **New Resource:** `langsmith_dataset_split` - Named split membership within a dataset
* **New Resource:** `langsmith_annotation_queue_reviewer` - Reviewer membership on annotation queues
* **New Resource:** `langsmith_repo_owner` - Prompt-repo collaborators (added by email)
* **New Resource:** `langsmith_insights_config` - **Beta:** run-insights (clustering) job configs
* **New Data Source:** `langsmith_evaluator` - Look up an evaluator by ID
* **New Data Source:** `langsmith_tool` - Look up a tool by handle
* **New Data Source:** `langsmith_gateway_policy` - Look up a gateway policy by ID
* **New Data Source:** `langsmith_mcp_vendor` - Look up an MCP vendor by slug
* **New Data Source:** `langsmith_audit_log` - Page audit log entries in OCSF format
* **New Data Source:** `langsmith_data_planes` - List self-hosted data planes for the org

ENHANCEMENTS:

* `internal/client/client.go`: added `PutWithQuery` to support endpoints (like dataset share) that take query parameters on PUT
* `provider.Configure`: trailing slashes on `api_url` are now trimmed, preventing double-slash URLs against self-hosted instances

## 0.5.4 (February 2026)

FEATURES:

* **New Resource:** `langsmith_project` - Manage tracing projects
* **New Resource:** `langsmith_dataset` - Manage evaluation datasets
* **New Resource:** `langsmith_example` - Manage dataset examples
* **New Resource:** `langsmith_annotation_queue` - Manage annotation queues for human review
* **New Resource:** `langsmith_service_account` - Manage service accounts
* **New Resource:** `langsmith_service_key` - Manage API service keys
* **New Resource:** `langsmith_prompt` - Manage prompts in the LangSmith Hub
* **New Resource:** `langsmith_run_rule` - Manage automation rules for runs
* **New Resource:** `langsmith_webhook` - Manage prompt webhooks
* **New Resource:** `langsmith_feedback_config` - Manage feedback score configurations
* **New Resource:** `langsmith_workspace` - Manage workspaces
* **New Resource:** `langsmith_tag_key` - Manage tag keys
* **New Resource:** `langsmith_tag_value` - Manage tag values
* **New Resource:** `langsmith_bulk_export_destination` - Manage bulk export S3 destinations
* **New Resource:** `langsmith_bulk_export` - Manage bulk export jobs
* **New Resource:** `langsmith_model_price_map` - Manage model pricing configuration
* **New Resource:** `langsmith_usage_limit` - Manage usage limits
* **New Resource:** `langsmith_playground_settings` - Manage playground settings
* **New Resource:** `langsmith_secret` - Manage workspace secrets (key/value store)
* **New Resource:** `langsmith_ttl_settings` - Manage trace retention (TTL) settings
* **New Resource:** `langsmith_alert_rule` - Manage alert rules for project monitoring
* **New Resource:** `langsmith_org_role` - Manage organization roles (RBAC)
* **New Resource:** `langsmith_sso_settings` - Manage SSO/SAML settings
* **New Resource:** `langsmith_workspace_member` - Manage workspace members
* **New Data Source:** `langsmith_project` - Look up a project by name or ID
* **New Data Source:** `langsmith_dataset` - Look up a dataset by name or ID
* **New Data Source:** `langsmith_workspace` - Look up a workspace by name or ID
* **New Data Source:** `langsmith_info` - Retrieve LangSmith server information
* **New Data Source:** `langsmith_organization` - Retrieve current organization information

ENHANCEMENTS:

* Provider supports `workspace_id` for org-scoped API key authentication
* Immutable fields marked with `RequiresReplace` plan modifiers across all resources
* Proper null handling in all response-to-state mappers to prevent drift
* Feedback config resource gracefully handles external deletion via `RemoveResource`
* Run rule defaults for `add_to_dataset_prefer_correction` and `num_few_shot_examples` prevent perpetual diffs
* Project resource now supports `trace_tier` for controlling trace retention
* Dataset resource now exposes `transformations`, `metadata`, and computed stats (`example_count`, `session_count`, `modified_at`)
* Run rule resource now supports evaluators, code evaluators, alerts, webhooks, dataset_id, group_by, and all boolean flags
* Annotation queue resource now supports `rubric_items`, `metadata`, and computed `queue_type`/`source_rule_id`/`run_rule_id`
* Prompt resource now supports `is_archived` and computed stats (num_commits, num_likes, etc.)
* Bulk export resource now supports `format_version`, `export_fields`, and computed `finished_at`
* Playground settings resource now supports `options` and `settings_type`
* Service key resource now supports `expires_at`, `default_workspace_id`, and `role_id`
* Model price map resource now supports `prompt_cost_details` and `completion_cost_details`
* Workspace resource now exposes computed `organization_id` and `is_personal`
