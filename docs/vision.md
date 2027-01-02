# Vision & Design Principles

This document is the canonical rubric for evaluating changes, new commands, and
new dependencies in `binder`. When a proposal feels borderline, test it against
the invariants, non-goals, and checklist below before writing code.

## Purpose

`binder` is a standalone Go CLI, Go library, and local stdio MCP server that
bridges ordinary Markdown repositories and the
[Open Knowledge Format (OKF)](https://github.com/open-knowledge-format/open-knowledge-format):

- **Convert & enrich** existing Markdown corpora into conformant OKF v0.3 (and
  v0.2) bundles without rewriting authors' prose or clobbering authored metadata.
- **Validate, lint, and review** bundles and source corpora with deterministic,
  CI-gateable verdicts (`--strict`, `--require-tier`).
- **Project & inspect** extracted relationships (wikilinks, markdown links,
  anchor links, frontmatter references, §6.4 path-field edges) as concept graphs
  and offline property-graph DDL (`binder project`).
- **Serve agents locally** over stdio (`binder mcp`) and via the companion
  `okf-convert` Agent Plugin using the exact same core and JSON contracts as the
  CLI.

`binder` exists to make OKF adoption **incremental, lossless, and verifiable**
for teams that already have Markdown in Git.

## Relationship to Upstream OKF & Design Boundaries

`binder` complements upstream
[Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format)
and [`okfcli/okf`](https://github.com/okfcli/okf) rather than competing with
them. Upstream owns the specification and vendor-neutral reference CLI; `binder`
supplies the corpus-onboarding and ecosystem-integration layer that teams need
to adopt OKF over existing Markdown repositories:

| Layer | Owns | Intentionally Leaves Out |
| :--- | :--- | :--- |
| **Upstream OKF (`open-knowledge-format` + `okfcli/okf`)** | `SPEC.md` rules, canonical finding codes, reference validation and graph semantics, vendor-neutral conformance oracle | Opinionated corpus migration, lossless Markdown frontmatter enrichment, ecosystem adapters (Astro, Protobuf, Spanner PGQ, MCP) |
| **`binder` (CLI, Go SDK, `astro-okf`, `okf-convert`)** | Lossless Markdown ↔ OKF conversion and in-place enrichment, pre-conversion linting and type inference (`infer`), CI trust-tier gating, Protobuf / Spanner / Astro / MCP bridges, cross-language conformance (`Go` / `TS` / `Python`) | Redefining the OKF spec, competing with `okfcli/okf` as spec authority, hosted SaaS or note-taking UIs |
| **Your Knowledge Repo & Consumers (Git, CI, Docs Site, Agents)** | Domain concepts, authored prose, editorial review and trust policy (`--status-map`, `--require-tier`), deployment pipelines | Hand-authoring boilerplate frontmatter, rewriting wikilinks, re-implementing OKF validation or graph extraction |

### Upstream Stewardship Principles

1. **Complement, don't fork the spec:** `binder` is the onboarding and
   integration layer, never a competing spec authority.
2. **Converge and retire local divergences as upstream matures:** Track
   upstream via `scripts/upstream-okf.json` and the weekly
   `.github/workflows/upstream-okf-watch.yml` check, adopt upstream finding
   codes and semantics as `SPEC.md` and `okfcli/okf` evolve, and keep the
   `okf.Codec` seam ready to delegate to a community-core codec once verified
   byte-complete.
3. **Contribute spec ambiguities and interop disagreements upstream:** When
   `make interop` surfaces a spec gap or a verdict disagreement between
   `binder` and `okfcli/okf`, file an issue or PR upstream in
   `open-knowledge-format` or `okfcli/okf` rather than carrying silent local
   workarounds.

## Core Invariants

Every change to `binder` should preserve these seven properties:

1. **Deterministic output.** Identical inputs (with `SOURCE_DATE_EPOCH` set for
   synthesised timestamps) produce byte-identical output. Maps, directories,
   findings, and graph exports are sorted before emission; generated docs
   (`docs/commands/`) are deterministic and drift-gated in CI.
2. **Lossless frontmatter round-trip.** Unmodified YAML frontmatter is
   re-emitted verbatim from the original source, preserving key order and
   unmodeled OKF families (trust, Attested Computation, custom keys). Additive
   in-place operations (`enrich`) touch frontmatter only and never alter body
   bytes.
3. **Derived, never stored, trust.** Trust tiers (`unverified`,
   `machine-confirmed`, `human-reviewed`), staleness, and attested flags are
   computed from frontmatter stamps at read time—never persisted as authored
   claims.
4. **Never assert the unverified.** `binder` discloses unparsed files, boundary
   normalizations (UTF-8 BOM / lone-CR fences), and shortfalls explicitly rather
   than silently dropping inputs or fabricating provenance. The same rule holds
   for docs and the site: CLI command docs are generated from Cobra, site
   version badges are derived at build time, and unshipped capabilities are
   never advertised.
5. **Single serialization path.** Every machine-readable surface—CLI `--json`,
   `binder mcp` tool responses, and Go service `Result.EncodeJSON`—emits the
   same `binder.report/v1` envelope. Transports do not invent parallel schemas
   or duplicate business logic.
6. **Narrow public surface & dependency confinement.**
   - `pkg/okf` exposes only the domain model and `Codec` interface; the concrete
     codec (`pkg/okf/native`) is injected once at the composition root.
   - Transport and protocol SDKs (such as `github.com/modelcontextprotocol/go-sdk`)
     stay confined to their adapter package (`pkg/mcp`) and never leak into
     `pkg/okf`, `pkg/binder`, or `cmd/`.
   - The Go SDK (`pkg/binder`, `pkg/okf`, `pkg/okfproto`) remains provisional
     while `0.x` (see `docs/api-stability.md`).
7. **Independent differential validation.** `binder` does not only grade its
   own homework. The maintainer exit gate (`make gate` / `make interop`)
   cross-checks `binder`'s validation verdicts and graph edges bidirectionally
   against the independent, vendor-neutral
   [`okfcli/okf`](https://github.com/okfcli/okf) CLI. `okf` is strictly a
   test/CI oracle—never a runtime dependency of `binder`.

## Non-Goals

Knowing what `binder` is *not* keeps the binary small, auditable, and easy to
reason about:

- **Not a hosted or multi-tenant server.** `binder mcp` is a local stdio
  transport for agent harnesses. HTTP listeners, OAuth/OIDC authorization
  servers, rate limiters, and cloud runtime plumbing are out of scope unless a
  dedicated remote-mode milestone is explicitly adopted.
- **Not a note-taking app, editor, or search service.** `binder` operates on
  files in a directory and exits (or serves stdio tool calls); it does not run
  background daemons, manage user accounts, or ship a search UI.
- **Not a destructive migrator.** Commands that touch a source tree (`enrich`)
  are additive and atomic by default; destructive rewrites require explicit
  opt-in flags (e.g., `--overwrite-keys`).
- **Not coupled to `okfcli/okf` at runtime.** Installing or running `binder`
  must never require `okf` or any external runtime binary.
- **Not a kitchen-sink dependency tree.** Prefer Go standard library primitives
  (e.g., `os.OpenRoot` for bundle confinement) over third-party frameworks when
  a small, clear implementation suffices.

## Change & Dependency Evaluation Checklist

Before adding a command, flag, transport, or dependency, check:

1. **Layer check:** Does this belong in `binder`, upstream OKF / `okfcli/okf`,
   or the user's own repository?
2. **Invariant check:** Does it preserve determinism, lossless frontmatter,
   derived-only trust, and explicit disclosure of parse/boundary edge cases?
3. **Single-path check:** Does it reuse `pkg/binder` and emit the existing
   `binder.report/v1` envelope rather than creating a second code path?
4. **Confinement check:** Is any new SDK or protocol dependency isolated to an
   adapter package without leaking into `pkg/okf` or `cmd/`?
5. **Spec & interop check:** If it changes OKF output or validation rules, does
   it align with the pinned OKF spec (`scripts/upstream-okf.json`), pass
   `make conformance` (Go / TypeScript / Python), and agree with `okfcli/okf`
   in `make interop`?
6. **Surface & drift check:** Does it stay truthful under `make check`
   (`internal/gendocs` CLI docs drift, `internal/plugindocs` skill transcript
   parity, and `site` guardrail tests)?
7. **ROI vs. scope:** Does the capability solve a real current need in
   `binder`, or is it speculative infrastructure better deferred until a
   concrete milestone requires it?
