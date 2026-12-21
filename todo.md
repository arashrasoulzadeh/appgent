# Appgent — consolidated TODO

Last audit: 2026-12-21 (main). This is the canonical work backlog. Architecture references: [plan](plan.md), [API](docs/api.md), [agents](docs/agents.md), [workflow](docs/temporal-workflow.md), [runtime decision](docs/open-questions.md), [dev setup](docs/dev-setup.md), [deployment](docs/deploy.md).
 
**Status convention:** [x] = implementation directly observed in source, not a claim that tests pass; [ ] = missing, partial, proposed or awaiting verification. **NEW** denotes recommended scope. P0 blocks public access; P1 completes MVP; P2 prepares production; P3 is optional growth. Do not mark verification complete without test evidence. Audit was targeted, not a full checkout; GitHub code search returned no TODO matches, which does not establish absence of inline TODOs. No open issues were returned; 11 open dependency PRs were returned.

## P0 — Security and correctness (before public access)

- [x] SEC-01a Remove plaintext password printing from cmd/seed/main.go (ea43fdc; tests pending).
- [ ] SEC-01b **NEW:** reject default credentials and JWT secrets in production; rotate any exposed credentials. Compose currently hardcodes database and MinIO defaults.
- [ ] SEC-02 **NEW:** isolate generated previews/live sites on separate origins from the API and dashboard; review cookie scope, iframe sandbox, CSP, service-worker scope, CORS and cross-app isolation. Public live content currently has an API route.
- [ ] SEC-03 **NEW:** move untrusted npm/build execution to a dedicated least-privilege runner; remove worker's root-equivalent host Docker socket access, use non-root builds, restricted egress, no secrets, dropped capabilities, PID/disk/output limits and cleanup on timeout. Existing builder has CPU/memory/time limits only; inspect symlinks and binary artifact handling.
- [ ] SEC-04 **NEW:** enforce source path, file count, source/built bundle size (original target ~2 MB source), archive and dependency policies; test traversal, symlinks, oversized output and malicious packages.
- [ ] SEC-05 **NEW:** test ownership on every app/run/files/edit/SSE/deployment endpoint; CSRF, session expiry/revocation, login throttling, input validation and secret redaction.
- [x] QA-01a Report unchecked build/link/a11y/PWA evidence explicitly instead of hardcoded success (78eefbc, 12ddd1c; tests pending).
- [ ] QA-01 Replace placeholder link/a11y/PWA results in internal/agents/qa.go with real checks: crawl built routes, axe-core browser checks, manifest/icons, service-worker registration and offline/cache behavior. Missing builder must not report success in production. Preserve deterministic build gate; add lint/type checks and test blocking vs warning semantics.
- [ ] QA-02 Ensure repaired builds pass full QA again before ready/publish; never expose failed or unsafe output as a successful deployment. Provide safe needs_review diagnostics and preview only when a valid isolated artifact exists.
- [ ] DEP-01 Review security-relevant Go dependency updates (#20) and all remaining dependency PRs below; verify compatibility and CI before merge.

## P1 — Complete and verify the MVP

### Foundation and API (original phases 0–1)
- [x] Go module/shared packages, Next.js TypeScript/Tailwind app, Compose Postgres/pgvector/Temporal/MinIO, env example, seed binary and DB pool exist.
- [x] API entrypoint registers login/logout/me, health, app CRUD (list/create/read/delete), regenerate, run list/detail/events, preview, deployment list/create and file browse/edit routes; rate limiter is wired.
- [ ] Verify all migrations (original users through design_patterns plus subsequent migrations), clean install, migration upgrade/rollback, seed idempotency, infra readiness and health DB connectivity.
- [ ] Verify auth cookies, CORS, structured logging/error middleware, all API contracts and ownership with integration tests; reconcile signup stub vs intentionally seeded-only MVP.
- [ ] Verify atomic app/run creation, workflow start failure recovery, delete cascades and object cleanup; test concurrent creates against existing 10-app cap.
- [ ] Verify SSE reconnect, terminal events, cancellation and authorization; confirm UI progress matches persisted state.

### Frontend (original phases 2 and 11)
- [x] Login page, dashboard with app creation/name/kind/prompt, app detail page, regenerate/edit/deploy handlers and frontend API client exist; dashboard includes loading/error states, dark/responsive styling and deployment polling.
- [ ] Verify protected routes/session persistence, run history selection, agent timeline and expandable logs/token counts, SSE consumption, preview iframe, deploy status/URL and expiry/error handling across desktop/mobile.
- [ ] Complete version restore and file-level diff; allow deploying an explicitly selected successful run rather than silently selecting the latest.
- [ ] **NEW:** improve prompt iteration with contextual follow-up edits, clear change summaries, undo/rollback and confirmation before destructive actions; preserve prior versions. Existing file-targeted AI edit is a foundation, not a new task to reimplement.
- [ ] **NEW:** add cancel generation, retry failed stage without full regeneration, actionable error messages and clear progress/estimated usage.
- [ ] **NEW:** source ZIP download and portable project export; verify exported source builds independently.

### Generation pipeline (original phases 3–7)
- [x] Worker entrypoint, GenerateAppWorkflow, real Plan/Design/Code/QA agents, OpenRouter HTTP client, structured outputs, concurrent design/code workflow and bounded QA/build repair paths exist.
- [x] Source persistence and separate built bundle, missing-component detection, targeted build repair and RedeployWorkflow exist.
- [ ] Verify activity registration, timeout/retry policies, worker concurrency env, progress query or persisted equivalent, final state persistence and workflow replay determinism.
- [ ] Verify per-attempt agent_steps input/output/model/token persistence, including retries, failed targets and design-token references.
- [ ] Verify design/code handoff and fallback; document actual behavior versus old 20-second signal/reinvoke specification; test parallel and sequential generation modes.
- [ ] Verify Plan schema validation, Code file-block parsing, manifest completeness, static export config and website/PWA generation end-to-end.
- [ ] Verify QA max retries, needs_review and failure states; handle unattributed/root config build errors and prevent endless repair loops.
- [ ] **NEW:** provider contract tests for OpenRouter/OpenAI/Anthropic/Ollama/GapGPT, model configuration precedence, structured-output capability, rate limits, timeouts, malformed/truncated responses and cost-aware fallback. Provider options are already present in env configuration.
- [ ] **NEW:** generation quality benchmark with representative landing page, multi-page site, dashboard and offline PWA prompts; track success rate, latency, cost and visual/functional quality.
- [ ] **NEW:** validate generated forms and integrations; clearly label mock data/nonfunctional actions, never claim a static export provides a real backend.

### Preview and deployment (original phases 8–9)
- [x] StaticExportProvisioner and Provisioner interface exist; Docker builder compiles Next.js static output; API serves run/live files rather than exposing signed MinIO URLs; source and built files have separate prefixes.
- [x] Deploy/redeploy workflow and API routes exist; redeploy can rebuild saved source without full regeneration.
- [ ] Verify preview asset routing, basePath, deep links, fonts/images/binary files, MIME types, cache headers, expiry/access and PWA service-worker behavior.
- [ ] Verify promotion, deployment records, status UI, old artifact removal, atomic publish and rollback; failed deploy must not break last working live version.
- [ ] Finish original persistent per-app subdomain hosting/TLS requirement; evaluate reverse proxy/DNS wildcard and isolated origins before exposing public apps. Signed MinIO URL and no-op teardown were superseded by API serving; verify actual cleanup semantics.
- [ ] **NEW:** shareable revocable preview links, responsive viewport controls, open-in-new-tab and unpublish.
- [ ] **NEW:** support real offline PWA install, update and cache invalidation; test on browser/device, not just manifest presence.

### MVP acceptance
- [ ] Run clean Compose setup, migrations and seed; run go test ./..., frontend lint/build/Vitest/Playwright and integration tests.
- [ ] Demonstrate login → create website/PWA → Plan/Design/Code/QA → preview → edit/regenerate → deploy → reload/live access → rollback/delete; test failure and retry paths without requiring paid AI in CI.
- [ ] Record test results, commit SHA and known limitations before declaring MVP complete.

## P2 — Production readiness and quality

### RAG (original phase 10)
- [x] pgvector similarity query, AddPattern, seed pattern definitions and extraction helper exist in internal/rag/service.go; Plan/Design/Code agents call RAG.
- [ ] Verify seed execution, extraction wiring/background job, embedding model compatibility/dimensions, index tuning, deduplication and fallback when embeddings fail.
- [ ] **NEW:** prevent private user code/secrets from entering shared RAG; require opt-in/sanitization, provenance, deletion and quality review.

### Operations (original phase 11)
- [ ] Verify structured API/worker logs with request/run IDs, Temporal UI workflow links and user-friendly errors.
- [ ] Verify per-user workflow-start throttling and token aggregation per user/app; existing generic API rate limit is not proof of spend control.
- [ ] **NEW:** hard token/cost/concurrency/storage budgets, idempotency, quotas and cancellation before real signup.
- [ ] **NEW:** health/readiness probes, pinned images, automated CI release/deploy, vulnerability scanning, backup/restore drills for Postgres/MinIO, retention and orphan cleanup.
- [ ] **NEW:** metrics/alerts for queue lag, build failures, latency, provider errors, disk and cost; admin diagnostics and runbook.
- [ ] **NEW:** real registration/invite, email verification, password reset or OAuth, account deletion/export and privacy controls; keep seeded-only mode until P0 and budgets pass.
- [ ] **NEW:** billing/usage dashboard and subscription/credits only after cost accounting works; audit logs and abuse reporting/takedown for public sites.

## P3 — Product expansion (proposed, not committed scope)
- [ ] Custom domains with ownership verification and TLS (original deferred feature).
- [ ] Template gallery, reusable design systems, asset/image uploads and brand kits.
- [ ] Visual editor, direct code editor with validation, GitHub import/export and collaboration.
- [ ] Optional managed backend/data/auth/forms integrations for genuinely functional apps; separate architecture decision from static MVP.
- [ ] SEO metadata, sitemap, analytics, localization/RTL and accessibility/performance reports for generated sites.
- [ ] Team workspaces, roles, sharing and approval flows.

## Maintenance — open pull requests
Review/rebase, run tests and merge compatible updates; do not merge blindly.
- [ ] [#20](https://github.com/arashrasoulzadeh/appgent/pull/20) — Go modules
- [ ] [#19](https://github.com/arashrasoulzadeh/appgent/pull/19) — frontend dependencies
- [ ] [#13](https://github.com/arashrasoulzadeh/appgent/pull/13) — dev dependencies
- [ ] [#11](https://github.com/arashrasoulzadeh/appgent/pull/11) — Node types
- [ ] [#8](https://github.com/arashrasoulzadeh/appgent/pull/8) — TypeScript
- [ ] [#6](https://github.com/arashrasoulzadeh/appgent/pull/6) — React
- [ ] [#5](https://github.com/arashrasoulzadeh/appgent/pull/5) — setup-go
- [ ] [#4](https://github.com/arashrasoulzadeh/appgent/pull/4) — setup-node
- [ ] [#3](https://github.com/arashrasoulzadeh/appgent/pull/3) — checkout
- [ ] [#2](https://github.com/arashrasoulzadeh/appgent/pull/2) — Codecov
- [ ] [#1](https://github.com/arashrasoulzadeh/appgent/pull/1) — release action

## Documentation and decisions
- [x] Static export selected and implemented for MVP; runtime sandbox for arbitrary server-side apps is not required for current static hosting. Build isolation remains P0.
- [ ] Synchronize plan.md, docs/open-questions.md, API/workflow/agent/environment/data-model/dev-setup/deploy docs with current code: static API serving, multiple AI providers, file edit/redeploy, actual ports/toolchain (Go 1.26.8, Next.js 16), current status and security limitations.
- [ ] Decide whether future dynamic apps use managed backends or isolated runtime; defer until static MVP passes acceptance.
- [ ] Perform full checkout audit of all inline TODO/FIXME, docs, migrations, tests, CI and branches; merge newly discovered unfinished work here. Code search returned no results during this audit.
- [ ] Keep this file current in every implementation PR; link evidence and remove duplicate backlogs from other docs after preserving architecture rationale.

## Recommended execution order
SEC-01–05 → QA-01/02 → clean MVP acceptance and fixes → version/preview/deploy UX → RAG and operations → public signup/billing → optional expansion. Dependency security review can run in parallel.

## Performance backlog
- [x] PERF-01 Dashboard: serial scheduled polling, 2-second delay, suspend while hidden (bc17d10; tests pending).
- [ ] PERF-02 Test polling with slow requests, visibility transitions, unmount and terminal statuses; measure request volume.
- [ ] PERF-03 First align QA and publish basePath normalization (QA currently uses empty basePath); then reuse QA build artifacts for publishing only when normalized source, basePath, toolchain and dependency lock match; avoid duplicate npm install/build without bypassing QA.
- [ ] PERF-04 Profile agent latency and token use; reduce repeated context, cap fan-out and cache safe reusable context with tenant isolation.
- [ ] PERF-05 Profile SQL queries with EXPLAIN ANALYZE; eliminate N+1, add justified indexes and paginate run/step history.
- [ ] PERF-06 Stream progress efficiently, consolidate app-detail polling, add backoff and cancellation.
- [ ] PERF-07 Benchmark cold/warm generation, build, preview and deployment; record p50/p95 latency, tokens, CPU, memory and API requests before/after.
- [ ] PERF-08 Cache immutable static assets with content hashes; preserve authorization and deployment invalidation.

### Build reuse implementation progress
- [x] Pass AppID into QA and align deployment base path (f09af7d, 63f1ccf).
- [x] Implement bounded same-run, exact-input worker-local build reuse (b058bc0; unverified).
- [ ] Verify cache hit/miss, concurrent runs, memory limits, cancellation, mutable image tags and dependency resolution; add expiry and toolchain identity before production rollout.
- [ ] Measure cache hit rate and generation latency; assess multi-worker durable artifact reuse.

- [x] Add five-minute cache expiry, container PID limit, no-new-privileges and capability dropping (81df825; tests pending).
- [x] Reject invalid source paths and non-regular output files; unique build container names (aa42ae6; tests pending).
- [ ] Verify container restrictions with real Next.js builds; test traversal, symlinks, concurrent builds and cache expiry. Host Docker socket isolation remains open.

- [x] Add source/output file count and byte limits (57157ec; provisional limits).
- [x] Add regression tests for paths, symlinks, cache copy isolation and source/output limits (7040692, 83b10aa).
- [ ] Execute sandbox regression tests and Docker integration tests; tune limits based on representative workloads.

- [x] Validate source before cache serialization and bound Docker cleanup (2577222).
- [x] Add cache hit/miss, expiry and cancellation regression tests (fb6095f).
- [x] Bound build diagnostics to 256 KiB and clear expired cache on access (9d40147); add log regression test (6944d10).
- [ ] Verify all recent commits with Go compilation, race detector and Docker integration tests; local network access blocked.
