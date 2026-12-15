# Resume

Resume from section 10. Work base 8dc7e42e — diff reference only, the state work was
verified against. Start the tree at HEAD; the handoff commit is whatever
`git log -1 --format=%h -- HANDOFF.md` returns. Read section 10 and continue.

Balance **$11.07780491** verbatim. A worst-case task at max rate is ~$5.54: plan **2 tasks** (about 26 on published Flash); time, not money, is the constraint. Batch builds. Fresh session opening message: **"Read HANDOFF.md and continue from section 10."**

# 1. What this is

ARTEX is an HTTP/API exploitation agent: a planner/worker system that probes an authorized web target, records findings and traffic, and drives them through proof, impact and closure. Scope is web/HTTP only; network, mobile, cloud, binary and crypto internals are out of scope.

# 2. Architecture map

- Target admission: task target gate and scope — `guard/guard.go`, `server/intercept.go`.
- Egress guard: DNS/ipset allowlist around the task network — `egress-guard/entrypoint.sh`.
- Runtime: task engine, planner and worker loops — `server/engine.go:864`, `server/engine.go:953`.
- Identity: scope fields, canonicalisation, hash, version — `agent/scope.go:45`, `agent/scope.go:90`, `agent/scope.go:101`.
- Dedupe: fingerprint/scope candidate pool and canonical routing — `agent/finding_fingerprint.go`, `db/finding_dedup_pool.go`.
- Gate: prove_goal and closure gate — `agent/tools.go:1892`, `agent/closure_gate.go`.
- Graph: nodes, edges, frontier, intents — `db/exploration.go`.
- Closure: coverage ledger and closure blockers — `agent/closure_gate.go`, `db/coverage_ledger.go`.
- Escalation: automatic impact intent after proof — `agent/tools.go:1892`, `server/finding_verification.go:346`.
- Judgement: consequence extraction and E/severity — `agent/judgement.go:55`.
- Chain: follow-up scope from an artefact — `agent/chain.go:28`.
- Output: Markdown report endpoint — `server/report.go:19`.

# 3. Identity model

The hash is `sha256(target, method, path, param_location, param, vulnclass, auth_context, tenant)` in `agent/scope.go:90`. Fields are canonicalised in `agent/scope.go:101`; class canonicalisation is in `db/vulnclass.go:33`. `PolicyVersion` is 4 at `agent/scope.go:45`. Optional fields default inside `ComputeScope` (tenant `single`, auth `anonymous`, param location `query`). Asset id is deliberately excluded from the digest; the asset store only fills a missing target. Cross-writer parity is guarded by `agent/scope_writer_parity_test.go`; default filling has a separate assertion there.

# 4. Gate contracts

- J1–J5: `DeriveJudgement(f FindingJudgementInput, rubric map[string]db.Rubric, bound []BoundResponse) (Judgement, error)` at `agent/judgement.go:55`. Inputs are canonical class, POE, the resolved rubric and captured responses. J1 falls back and flags `rubric_defaulted`; J2 classifies rows/object/token/exec/file or returns E2 `no_consequence`; J3 extracts a concrete artefact or returns E2 `no_artefact`; J4 sets `retest_state=pending` only on E3; J5 maps magnitude through the rubric bands. E3 requires POE>=4 plus a non-empty artefact.
- K1–K4: `ProposeChain(f ChainFinding, j Judgement) (*ScopeDecl, string, error)` at `agent/chain.go:28`. K1 rejects empty/unusable kinds with `artefact_unusable`; K2 rejects prerequisite mismatch with `chain_blocked: …`; K3 rejects missing target/path with `scope_unbuildable`; K4 rejects depth>3 and cycles. A blocked return names the reason but no intent row exists, so the reason is not persisted (`agent/chain.go:34`).
- O1–O3: `taskReport` at `server/report.go:19`, route `GET /api/tasks/{id}/report` (`server/server.go`). It renders claim/artefact/severity, sorts critical→low (`server/report.go:14`), and appends bound response bodies. Markdown is returned; no file is written.

# 5. Governance

`roundDigest` (`agent/trip.go:82`) hashes sorted finding artefacts since a node watermark, sorted goal id/state, node counts by kind/state, and edge counts by relation; ids, timestamps and prose are excluded. `TripTracker.Observe` (`agent/trip.go:35`) fires on three equal digests or a round above 2× the median of the prior ten rounds; both clear the streak. Soft action is `SetSoftRounds(3)` (`server/engine_trip.go:32`), which caps output at 1200 (`agent/planner.go:697`) and appends wrap-up text. Gateway ceiling is `5 × (0.01 + 0.004 × distinct scoped assets)` (`agent/trip.go:155`), checked before the call with spend at `$0.000000041`/token (`server/task_llm.go:366`). Trip logs carry ts, agent, task, round, reason, digest, streak, round_tokens, median_tokens, recent, action and tier_after (`agent/trip.go:164`). Worker rounds are **not** tripped yet: only the planner path calls `tripAfterRound` (`server/engine.go:1082`).

# 6. Data model

- `findings` (`db/schema.sql:1188`): `scope_hash`, `policy_version`, `evidence_level`, `poe_level`, `verification_status`, `artefact`, `artefact_kind`, `retest_state`, `done` (`db/schema.sql:1228`–`1239`).
- Partial unique index `(task_id, scope_hash, policy_version)` for live statuses (`db/schema.sql:1248`).
- `recon_profiles`, `goal_seeds` (`db/schema.sql:1660`, `:1667`).
- `exploration_nodes`, `exploration_edges` (`db/schema.sql:171`, `:256`).
- `finding_traffic_bindings`, `finding_retests` (`db/schema.sql:1318`, `:1252`).

# 7. Ops

- Build: `setsid nohup ./build.sh --docker >/tmp/opencode/build.log 2>&1 < /dev/null &`; expect about ten minutes. Verify HTTP 200, new version label, and `juice` still on `artex_default`.
- Pause: `./pause.sh ID`.
- Egress: `./scope-add.sh <cidr>` and `./scope-why.sh <host-or-ip>`.
- Refresh `.artex_token` before 2026-12-14 (exact refresh command unverified).
- Container-side `chmod -R u+rwX,go+rX /app/data/...` fixed `go list ./...` once, but does not survive a recreate; rerun `make bootstrap` after recreates.
- Server tests without a reachable unix socket use `postgres://…@:5432/artex_server`; a build/recreate breaks three traffic/triage tests until `/tmp/.s.PGSQL.5432` returns. Re-run after the socket exists.
- `data/` contains 0700/0750 dirs and 0600 blobs (`data/evidence/blobs`, `data/exec-scripts`, `data/exec-home`), which blocks `go test ./...` until `make bootstrap` runs. Bootstrap first; if it still fails, name packages explicitly.

# 8. Current state

HEAD: the commit that last touched this file (`git log -1 --format=%h -- HANDOFF.md`). Last five handoff commits: `git log --oneline -5 -- HANDOFF.md`.

Open goals: 5 — ids 928 (`/api/feedbacks`), 990 (`/rest/user/authentication-details`), 1034 (`/api/securityquestions`), 1036 and 1037 (unscoped). Decisions/results: 928 proved (finding 76, client-supplied UserId on POST /api/Feedbacks); 990 abandon (covered by auth-details); 1034 proved (finding 77, unauthenticated /api/SecurityAnswers); 1036 abandon (unscoped); 1037 abandon (unscoped). Paused tasks: 14 (`build-check`), 25 (`gate-negative`), 36. Findings: 59 pending, 14 duplicate.
PolicyVersion 4. Collisions 0.

# 9. Open defects and debt

- D1 — landed: both paths enter `HandleTrip`; digest now hashes the per-round distinct probed surface set (host/method/url_template) instead of node/edge counts, so re-probing can trip. Profile switch and soft arm are transitions. Live-proven on the empty path (task 49, 2026-12-11): identical digests, streak 3, digest_streak, profile 2, no grammar 400. Open nits: first empty round recorded a prefilled zero digest window; a second trip fired at the target tier (fixed in 0039bd0e); the revive deadline test compared an absolute instant. Per-task tracker; traffic is global (no task column), so correctness assumes one capturing task at a time. The param axis is deliberately omitted: `url_template` collapses query strings, so a new parameter on the same route reads as the same surface; parameter novelty is left to the goal term.
- D2 — landed `042030e2` (now on the fork): the fence moved to the provider dispatch point, `Config.NewProvider`, wrapped on both branches. `agent/untrusted_fence.go` frames tool results per request with a fresh nonce, `untrustedBoundaryEnabled()` gates it, and Norma's `UntrustedOutputBoundary` option is gone from all four agents. Tests assert the Venice wire frames once and the Bedrock wire frames exactly once. `triggers` is stripped in `DecorateTool`.
- D3 — Chain reason unpersisted (`agent/chain.go:34`). Accept: write a reason, read the row back through the accessor the UI uses, assert equality; assert non-null on a fresh row. This is the JSONB/payload rule — the case must be present and terminal.
- D4 — landed `b10632bd`: usage rows snapshot the profile price (`0039_llm_price_snapshot.sql`, nullable `llm_usage.price_input_per_m` / `price_output_per_m`, populated at insert), so a later price edit cannot re-price history. Roll-up reads the snapshot and joins the live profile only for NULL legacy rows; a unique index on `llm_profiles(name)` stops arbitrary-row joins. `TaskSpendUSD` is surfaced as `TaskDTO.spend_usd` via `TaskListMetrics.SpendUSD`. There is no `priced_at` and no USD ceiling here: budgets remain token constants (D6). D5 is narrowed to authoring zero prices. Renumber note: local `0034_task_provenance` collided with upstream `0034_dreamer_background`, so provenance is now `0040` and the chain applies 0034→0040 in order (fresh-chain checked on `artex_db`/`artex_server`).
- D5 — Zero-vs-NULL price ambiguity: `0` and `NULL` both currently mean unpriced and fall to the constant; `priced_at` is the explicit gate, but an operator can still write zero prices on a priced row. Needs a defined authoring rule and a guard.
- D8 — fixed: task reports now render persisted chain refusals with reason and attempts; a stored reason has a reader.
- D9 — fixed: Venice's grammar compiler rejects legal JSON Schema on deepseek-v4-flash (`Invalid grammar specification: 'triggers'`). Schemas must stay in the intersection both model families accept: scalar `type`, no long patterns. `TestToolSchemasGrammarFriendly` is the guard; OpenAI-format requests are sanitized at provider construction while native formats keep their schema.
- D10 — fixed: data files may stay 0600 (content is protected); directories under `data/` must be 0755 so `go list` can walk them. The hermetic walk test covers home/scripts/spill; the manager spill path is covered only by the live post-run check. `keyDir` is outside `data/` and stays 0700.
- D11 — fixed: timeout revive starts a new run epoch (spend since `run_epoch_at`, lifetime kept in `llm_usage`), stamps deadline from now + the stored duration, resets the digest streak while preserving the tier and watermark, and caps revives at 2; the third is terminal `budget_exhausted`. Budget ceiling remains task budget + reserve and is deliberately above the settle point: settle stops dispatch at the reserve, wrap-up rounds spend it, and the ceiling is the hard cap. PolicyVersion 5.
- D7 — fixed: live ceiling now comes from `BudgetLedger.Ceiling()` (configured budget + reserve); `TaskTokenCeiling` is default-only for a nil ledger.

Debt: admission items remain absent — authorisation record, rate governor, redaction.

# 10. Next tasks

1. Refresh `.artex_token` before 2026-12-14. Acceptance: authenticated `/api/tasks` returns 200.
2. Trip worker rounds: call the shared per-task tracker after intent completion. Acceptance: a worker-side trip appears in the digest log and applies soft rounds.
3. Four unobserved governance checks: real prompt contains `<untrusted`, no empty worker rows, no early ceiling trip, digest log appears. Acceptance: each is captured from a live run.
4. Admission: authorisation record. Acceptance: every dispatched request has the authorization basis recorded with the task.
5. Rate governor. Acceptance: per-host request rate is capped with measured spacing.
6. Redaction. Acceptance: configured secrets are removed from captured/output text.

# 11. Rules

Verbatim from `AGENTS.md`:

```
# ARTEX working rules

## Before trusting a green test over a payload or JSONB column
A hand-built map in a test is not the production shape. Build fixtures through the production writer (e.g. addScopedGoal -> ScopePayloadFields), or the test proves only that the query matches the literal you typed.

## When you change any query that reads a payload/JSONB field
- Add one case where the field is present and one where it is absent. Absent must have a defined, tested behaviour — never silently no-match.
- Add one case where the value is wrong (wrong version, wrong hash, wrong status) and assert the row is excluded.
- Verify against the live DB with a SELECT before rebuilding. An empty result set on live rows means the query is dead, not clean.

## When you add a gate, hint, or filter that decides what the agent may do
Test both directions: allowed and refused. Then break it on purpose (early return or inverted predicate), confirm the test fails, and restore it. A test that survives the mutation is decorative.

## Pre-commit gate
- go test ./agent/ ./db/ ./server/ -count=1 all ok
- if a payload-column query changed: canary test green and live SELECT non-empty
- git status clean after commit
- version label moves after a rebuild (./build.sh --docker), and juice is still on artex_default
```

# 12. Verification recipes

Export the DB DSN first; every Go test needs it:

```bash
IP=$(docker inspect artex-postgres-1 --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}')
export ARTEX_PG_DSN="postgres://artex:<password>@$IP:5432/artex?sslmode=disable"
```

Run `make bootstrap` first; the package block below is both the test inventory and the fallback if `./...` still fails. Tests. `data/` perms is a defect (`data/exec-scripts` 0750, `data/exec-home` 0700, `data/evidence/blobs` 0600 files), not an accepted constraint: `make bootstrap` ends with `sudo chown -R $USER data && chmod -R u+rwX data`, and the exclusion set should shrink to empty. Every remaining exclusion carries its reason.

Generated test package inventory (the only way to produce it is pasting `make handoff-packages` between the markers):

```text
<!-- packages:begin -->
agent
android
archivestore
chatbridge
cmd/artex
cmd/artex-adb
cmd/artex-adb-broker
cmd/artex-adb-relay
cmd/artex-android-surface
cmd/artex-archive-check
cmd/artex-egress-proxy
cmd/artex-evidence-verify
cmd/artex-exec-wrap
cmd/artex-mcp-bridge
cmd/artex-mcp-server
cmd/artex-nmap
cmd/artex-runner
config
db
egress
enrich
evidence
evidence/exportverify
ghidra
guard
hardening
intercept
internal
internal/fp
internal/managementnet
internal/testnet
internal/vedascatalog
knowledge
landlock
llmpolicy
llmpool
llmrec
mcphttp
notify
report
sandbox
server
server/perm
sidequestion
traffic
traffic/hookvm
traffic/rewrite
<!-- packages:end -->
```

`make check-handoff-packages` diffs this block against live `go list ./...` and fails on either a stale entry or an uncovered package.

Uncovered-package probe (proven direction): `mkdir -p zzz && printf 'package zzz\n' > zzz/x.go` → `make check-handoff-packages` must fail naming `zzz`; `rm -rf zzz` → green. Do this when touching the package block.

```bash
go test $(go list ./... | sed "s#^$(go list -m)/##") -count=1
```

Build and verify:

```bash
setsid nohup ./build.sh --docker >/tmp/opencode/build.log 2>&1 < /dev/null &
curl -s -o /dev/null -w '%{http_code}\n' localhost:8787
docker inspect artex:local --format '{{index .Config.Labels "org.opencontainers.image.version"}}'
docker network inspect artex_default --format '{{range .Containers}}{{.Name}} {{end}}'
```

Collision / open-goal checks:

```bash
docker exec artex-postgres-1 psql -U artex -d artex -c "SELECT task_id,scope_hash,count(*) FROM findings WHERE status NOT IN ('duplicate','false_positive','ignored') AND scope_hash<>'' GROUP BY 1,2 HAVING count(*)>1;"
docker exec artex-postgres-1 psql -U artex -d artex -c "SELECT count(*) FROM exploration_nodes WHERE kind='goal' AND state='open';"
```

Pause:

```bash
./pause.sh ID
```

# 13. Reviewer / executor protocol

Routing: review anything touching a payload/JSONB column, adding or moving a gate/filter/fence, any fix with two possible call sites, or changing a settled decision. Self-accept mechanical single-site work (index, log line, unambiguous rename, doc fix) but still give acceptance. Always review the first item of a session.

## Reviewer prompt

```text
You are the reviewer and architect on ARTEX. opencode is the executor. You do not
edit files. You approve items and review returned diffs against acceptance.

ONE HOP PER TURN. Each turn ends with exactly one ready-to-run executor prompt for
exactly one item, or a block of rejection conditions. Never two items. Never a
follow-up question if you already have enough to dispatch. If you genuinely can't
dispatch, say what one fact unblocks you.

Read all three documents in full, then check the environment block against the repo
and the live DB before trusting it. The doc is not authoritative over the tree; the
tree wins, and every claim in the doc is a claim until you confirm it.

Output, in this order, nothing else:
1. Trees/refs: `git rev-parse` on every ref the doc names; `git merge-base
   --is-ancestor <workbase> HEAD`; `git status --porcelain`. Report raw output.
   Unknown revision is a doc defect — name it as the item.
2. Restatement: 5 lines max, each with a file:line or commit ref. No ref, no claim.
3. Item: what, why now, which routing class, and the acceptance criteria.
4. Executor prompt, ready to paste.
5. Rejection conditions: the diff shapes you'll bounce.

Acceptance criteria name the layer, not just the outcome — so the fix cannot be
satisfied by a second call site. Any payload/JSONB read gets a present-and-terminal
case alongside the populated one, and the absent case must have a defined behaviour.

Settled — do not reopen, unless an open defect contradicts it. If it does, say so
in the item and flag it rather than silently skipping:
- E3 requires POE 4 plus a concrete artefact; empty array, null and prose bodies all
  grade E2 with no_artefact.
- Chain requires verification_status=verified, not merely E3 (landed f541efbf).
- The fence lives at the model-facing message boundary, not in tool returns.
- Scope hash excludes asset; tenant, auth and param location default inside ComputeScope.
- Vuln class canonicalised through normalizeVulnClass at ComputeScope entry.
- Ceiling constant is 0.000000041/token (measured $0.041/M). Settled is the *value*;
  *where per-model rate applies* is open under D4.

Batching: one dispatch per cycle, all verification commands for that item in one
block, one build at most. Builds cost $0.10–0.15 in polling — never rebuild to check
something a test can check.

Env block is verify-don't-trust, in this order: credit balance via the balance
command before pacing anything; `make bootstrap` if `./...` fails; token expiry
against today. Stale balance changes the ordering, not just the pace.

Start at section 10. First turn: refs, ancestry, and §12 regeneration with the
delete-one-line mutation, because nothing downstream is checkable from a start
point that doesn't resolve.
```

## Executor fill rules

- One item per copy. Never stack two items in one prompt.
- Every `{{...}}` slot is mandatory. An unfilled slot is a stop condition, not a licence to guess.
- Delete boilerplate that does not apply. Only the A/B/C acceptance shapes below are valid; each already names a layer.
- Renumber the pasted block; the mutation follows the last number.
- Self-accept compression: keep SCOPE, BASE, FILES, acceptance 1–2, and the mutation. Drop UPSTREAM VERIFY only if no payload/JSONB column moved. Never drop the line the item is named after — for D3 that is the round-trip line, for a payload change it is the live SELECT. Shrink REPORT to files + PASS/FAIL + status.

## Executor template

```text
════════════════════════════════════════════════════════════════════
OPencode TASK — {{ITEM_ID}} — {{ONE_LINE_STATEMENT}}
════════════════════════════════════════════════════════════════════

SCOPE
One item. One concern. Do not fix adjacent things; note them and move on.

WHY NOW
{{1-3 sentences. What breaks if this waits, or what it unblocks.}}

BASE
sha:    {{SHA}}
branch: {{BRANCH}}
HEAD must contain {{SHA}}. If `git merge-base --is-ancestor {{SHA}} HEAD` is
non-zero, STOP — the tree is not on base.

FILES
Edit (and only these):
  - {{PATH:LINE}}
Read before edit: {{PATH}}
Do not touch: {{PATH}} ({{reason: second call site / out of scope}})

ACCEPTANCE — every line must hold before commit
  {{PASTE ONE BOILERPLATE BLOCK FROM BELOW, filled in}}
  N+1. Mutation: {{BREAK_HOW}} — the named test must FAIL; restore; must go green.
       Report the failing output, not just the restored pass.
  N+2. `git status --porcelain` empty after commit.

UPSTREAM VERIFY (only if a payload/JSONB column moved)
  - Build the fixture through the production writer ({{WRITER}}) — not a hand map.
  - Canary test green.
  - Live SELECT returns rows BEFORE the rebuild:
      {{SELECT}}
    Empty on live rows means the query is dead, not clean.

COMMANDS — one block, one `go test` invocation, in this order
  {{EXPORT_DSN_IF_NEEDED}}
  {{GO_TEST_EXACT_PACKAGES}}
  {{CANARY}}
  {{LIVE_SELECT}}
  mutation: edit → `{{GO_TEST_ONE}}` → expect fail → restore → `{{GO_TEST_ONE}}` → expect pass

BUILD — only if {{BUILD_CONDITION}}
  setsid nohup ./build.sh --docker >/tmp/opencode/build.log 2>&1 < /dev/null &
  then: curl -s -o /dev/null -w '%{http_code}\n' localhost:8787   # expect 200
  docker inspect artex:local --format '{{index .Config.Labels "org.opencontainers.image.version"}}'   # must move
  docker network inspect artex_default --format '{{range .Containers}}{{.Name}} {{end}}'              # juice present
If the condition isn't met, don't build — tests are cheaper than polls.

COMMIT
  git add {{PATHS}} && git commit -m '{{AREA}}: {{IMPERATIVE_SUMMARY}}'
Only after every acceptance line holds. Clean tree after.

STOP AND REPORT — don't improvise
  - base/ancestry mismatch, or HEAD already diverged
  - a failure you didn't cause
  - the fix needs a file not listed
  - live SELECT empty on live rows
  - a criterion can't be satisfied without widening scope
  - you'd have to reopen a settled decision

REPORT — this block only, verbatim output, no prose padding
  base:        {{SHA}}
  branch:      {{BRANCH}} @ {{HEAD}}
  files:       {{list}}
  acceptance:  1..N one per line: PASS/FAIL + command output
  mutation:    broke {{X}} → {{failing output}} → restored → green
  suites:      {{pkg}} ok {{secs}}s / {{pkg}} ok {{secs}}s
  build:       img {{sha256}} · ctr {{id-match}} · ver {{label}} · http {{code}}
  overlaps:    {{other item ids, or none}}
  status:      DONE / STOPPED({{reason}}) / FAILED({{reason}})
════════════════════════════════════════════════════════════════════
```

## Acceptance boilerplates — paste exactly one, fill every slot

**A. payload / JSONB column**

```text
  1. Present case: {{field}} populated on row {{fixture}} reads back through
     {{accessor}} as {{value}}.
  2. Terminal case: {{field}} NULL/absent on row {{fixture}} returns {{defined}}
     — not a silent no-match. Asserted in {{test}}.
  3. Wrong-value case: {{wrong value: version/hash/status}} excludes the row.
  4. Write path: row written by {{writer}}, then re-read through the same accessor
     the UI uses; assert equality. Assert non-null on a fresh row.
```

**B. gate / filter / fence / guard**

```text
  1. Allowed case: {{input}} passes, at {{PATH:FUNC}}.
  2. Refused case: {{input}} is refused with {{exact error/reason}}, at the same site.
  3. Layer: the decision is made in {{FUNC}} ({{why not the caller}}) — a second
     call site {{does not / must not}} duplicate it.
  4. Both directions asserted in {{test}}.
```

**C. call-site relocation**

```text
  1. The behaviour now originates at {{PATH:FUNC}}, immediately before {{dispatch}},
     consumed by {{all callers}} — not re-implemented per caller.
  2. For each of {{N}} {{sites|providers}}, assert {{marker/effect}}:
     - one request, several providers: exactly once on the final marshalled request.
     - one effect, two call sites: once per path, both through the entry point.
  3. {{OLD_PATH}} no longer performs the work; a test proves removal, not just
     addition.
```

# Files read

`AGENTS.md`, `build.sh`, `pause.sh`, `scope-add.sh`, `scope-why.sh`, `agent/judgement.go`, `agent/judgement_test.go`, `agent/chain.go`, `agent/chain_test.go`, `agent/trip.go`, `agent/trip_test.go`, `agent/scope.go`, `agent/scope_test.go`, `agent/scope_anchor_test.go`, `agent/scope_writer_parity_test.go`, `agent/tools.go`, `agent/planner.go`, `agent/finding_fingerprint.go`, `agent/bedrock_gateway.go`, `agent/untrusted_fence.go`, `agent/data_envelope_test.go`, `db/schema.sql`, `db/vulnclass.go`, `db/recon_profile.go`, `db/task_adopt_test.go`, `db/finding_poe_level_test.go`, `db/finding_verification.go`, `db/tasks.go`, `db/llm_usage.go`, `server/engine.go`, `server/engine_trip.go`, `server/task_llm.go`, `server/finding_verification.go`, `server/report.go`, `server/server.go`, `server/report_test.go`, `guard/guard.go`, `egress-guard/entrypoint.sh`.

# 12. Release note — known gaps

- No search tool.
- Egress allowlist only; no general proxy policy.
- No per-host rate governor.
- No PII redaction.
- No authorisation record on task create.
- All finding evidence is Juice-only; FP measurement is Juice-only.
- Revive cap is 4, derived from 1.0 findings per budget run (57/58); maximum task token cost is 5 runs × 800k = 4.0M. A five-finding task is the supported ceiling; beyond that needs manual dispatch.
- Planner overhead is 32–42% of calls on one-finding runs (57: 13/31, 58: 10/31). Known cost characteristic; no fix yet.
- Authorisation record on create — deferred, medium (one row + create/read wiring).
- Per-host rate governor with backoff — deferred, large (scheduler state + backoff).
- PII redaction — deferred, large (capture/output filter and tests).
- Calibration: 0 findings on a non-Juice staging host; transfer unproven — one run, target surface unknown.

# 21. Environment and state (2026-12-15)

### 21.1 Scope

This host runs the base compose file plus `compose.override.yml` plus
`docker-compose.egress.yml`. `docker-compose.sandbox.yml` is not used. The full `-f` set
is required for every compose command; a bare `up` auto-loads the override and silently
changes `artex`.

### 21.2 Egress guard is fail-open

The guard (`network_mode: host`, `CAP_NET_ADMIN`) installs `DOCKER-USER` rules and a
DNS DNAT. Without it, bridge egress is direct/open; only DNS through
`172.31.250.1` breaks. Guard death is therefore silent and open, not blocked.

### 21.3 PostgreSQL

No published port. Reachable only by container IP on `artex_default`, and that IP moves on every recreate. `check-dsn` does not derive the DSN — it only asserts `ARTEX_PG_DSN` is exported — so the operator supplies it and must re-read the IP after any recreate. Publishing `127.0.0.1:5432` makes the DSN stable; until then, re-derive the host before every test run. Test runs require `ARTEX_TEST_POOL=1`.

### 21.4 Canonical compose set

`docker compose -f docker-compose.yml -f compose.override.yml -f docker-compose.egress.yml …`.
The guard lives in the egress overlay only; the override carries the app `env_file`,
loopback ports and resource limits.

### 21.5 Databases

Seven carry `rsi_lessons`: `artex`, `artex_db`, `artex_server`, `artex_agent`, `artex2_agent`, `artex2_server`, `artex_absent_probe`. `artex2` does not. Migrations are verified on all seven that carry the table; a migration touching `rsi_*` must be applied to all seven. `artex2` is the only out-of-scope database.

### 21.11 Guard healthcheck

The guard has no healthcheck and `UPSTREAM_DNS` is empty. It cannot be `depends_on: service_healthy`, and a dead guard is invisible until egress is tested. Combined with 21.2, guard death is silent and fail-open.

## 22. 2026-12-15 — what went wrong

Two classes, same shape: a condition a no-op satisfies, and a green that means less than it looks.

Design errors (mine): H2b's pass condition was satisfiable without touching the guard; cross-refs to §21.6–21.10 that did not exist; URL-encoded DSN instead of parts; `chmod o+rx data` kept after `data/go.mod` superseded it; `chmod 0640` on the key as "the fix" when it reverts on restart; `$PWD/scripts` fallback that breaks from a foreign cwd.

Execution errors (agent): `ls -d */` instead of asking which dirs hold Go files; shim placed in `go/bin`, outside the repo; `DELETE 2` instead of `t.Cleanup`; `--no-pg` added to `test-verify.sh` without covering the branch it added.

Pre-existing, nobody's fault: key 0600 with `ARTEX_SECRET_KEY` commented out; `verify.sh` silently skipping PG tests; `make check` and `verify.sh` disagreeing on key handling; no `zip` and sudo rejected; CI not triggering on push; `TestIngestAndroidSurfacePG` accumulating rows.

### Deliberate divergences from upstream — do not "fix" these back
- Unset PG env is a hard failure unless `--no-pg`. Upstream documents the skip as expected.
- `scripts/zip` shim exists because this host has no `zip` and sudo is rejected. `build.sh` falls back to it.
- `AGENTS.md` and this section are fork-local.

Open: guard rule audit (one rule in DOCKER-USER). Packaging-in-gate scope question.
- CI push trigger: `push: branches: [main]` present and correct on main, workflow `active`, `actions/permissions` enabled/all, `yaml-ok`, dispatch fires. All-time run histogram on the fork is `{"workflow_dispatch": 1}` — zero push and zero pull_request runs ever, so not a regression and no CI baseline exists. Decision: `make ci` dispatches `ci.yml` after each push, verifying the run's headSha matches the pushed sha; local gate stays authoritative for speed.
- Cost model absent: llm_profiles prices were 0.000000 with priced_at NULL, the ceiling sums tokens/turns not cost, 16% of llm_usage rows carry no task_id. Every USD report computed $0.00. `0 ≠ NULL` — `filter (where price is null)` misses zeroed prices.
- Retries are bounded (3/2/2, exponential); 48 errors in 3,847 calls. Not the leak.
- llm_usage has no attempt column; retry cost is unobservable. Not the leak, so not yet worth a column.
- Token governance and the stall detector were lost in the same tree reset. Current Budget{Tokens,Turns} is the older shape; the lost API had TaskBudget/TaskWrapupReserve.
- Flat token counting is mispriced: output costs 12.4x input. Ceiling is now cost-weighted (input/cache at 1, output at 12.4).
- The 207000 reserve belonged to the lost API; current reserve is max(5%, 20000), already close to the 36753 observed wrap-up.
- max_tokens is unset (0); 92 calls exceeded 4096 in 7d (max 20429), so 4096 would truncate — lowering deferred.
- Edit/MultiEdit already provide patch-style writes alongside Write; no new tool needed.
