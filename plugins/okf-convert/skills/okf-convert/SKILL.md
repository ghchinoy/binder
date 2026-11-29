---
name: okf-convert
description: "Drive the binder CLI to ingest a plain-markdown corpus into a conformant Open Knowledge Format (OKF) v0.3 (or v0.2) bundle, reasoning over binder's structured --json output rather than scraping prose. Use when asked to convert or ingest a directory of markdown notes/docs into an OKF bundle, or to drive binder end-to-end (convert, lint, enrich, validate, review, graph). Teaches ingestion-analysis judgment: detect binder and its JSON contract, dry-run and read triage, remediate, convert, and validate for §11 conformance. Assumes the binder binary is installed (binder-driven bulk workflow). For authoring, repairing, or validating a single bundle without binaries, use upstream okf-generate; for read-only bundle Q&A, use okf-consume; for v0.2-to-v0.3 migration readiness audits, use okf-migrate. Never fabricates trust."
license: Apache-2.0
metadata:
  version: "1.3.0"
  sources:
    - Open Knowledge Format (OKF) SPEC.md v0.3
    - binder --json envelope (schema binder.report/v1)
---

# Ingest a markdown corpus into an OKF v0.3 bundle with binder

This skill teaches you to **drive the `binder` CLI** to turn a plain-markdown
corpus (a directory tree of `.md` files) into a **conformant OKF v0.3 bundle**
(or an OKF v0.2 bundle via `--spec 0.2`), making the ingestion-analysis judgment
calls the deterministic converter cannot make for you, and reasoning over
binder's **structured `--json` output** rather than scraping its prose.

**This is the binder-present, binder-driven bulk ingestion surface.** It
*assumes `binder` is installed* and complements three tool-agnostic skills that
ship in separate repositories and marketplaces:

| Task | Skill | Repository |
|---|---|---|
| Author, update, repair, record verifications, or validate a single bundle with no binary | **`okf-generate`** | [`open-knowledge-format/open-knowledge-format` → `skills/okf-generate`](https://github.com/open-knowledge-format/open-knowledge-format/tree/main/skills/okf-generate) |
| Read-only Q&A from an OKF bundle with trust tier, freshness, and Attested Computation reporting | **`okf-consume`** | [`open-knowledge-format/open-knowledge-format` → `skills/okf-consume`](https://github.com/open-knowledge-format/open-knowledge-format/tree/main/skills/okf-consume) |
| Read-only OKF v0.1/v0.2 → v0.3 migration readiness audit (bundles, codebases, protos, skills) | **`okf-migrate`** | [`ghchinoy/agent-skills` → `plugins/okf-authoring/skills/okf-migrate`](https://github.com/ghchinoy/agent-skills/tree/main/plugins/okf-authoring/skills/okf-migrate) |

When migrating an existing v0.1/v0.2 bundle to v0.3, run **`okf-migrate`** first
to surface breaking changes (bare path fields, current-only verification
downgrades, malformed Attested Computations), then use **`binder`** (`validate`,
`review`, `enrich`) as the deterministic verification and remediation loop.

The OKF v0.3 specification itself lives at
[`open-knowledge-format/open-knowledge-format` → `SPEC.md`](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md).

## The one guardrail that overrides everything: never fabricate trust

binder stamps a `generated: binder/<version>` provenance mark, and it
writes a `verified` actor or `sources` **only** from what you point it at: a
`verified` stamp only from an attestation you supply, through one of three routes
(the `--verified-by` flag, a `verified_by:` default you set in your **global**
config, or the `verified_by` input to the MCP `convert` tool), and `sources` only
from real corpus content you map. **Verify what binder wrote using two checks, both
required and not interchangeable:** (1) Reparse the output with a YAML
parser other than binder's: this catches a **fabricated actor**, which is visible
in the parse. (2) **Copy the file *before* you invoke binder** and diff the result
against that copy: this is the **only** check that catches **destroyed content**,
because with more than one block-scalar attestation every value but the last can
be lost while the damaged file still **reparses cleanly and shows nothing missing**.
Without a prior copy the loss is **undetectable** because nothing left in the
file reveals it, so reparse cannot find it and keeping the copy is required. A
correct diff shows **one** change (the attestation you asked for), with every
pre-existing entry byte-identical; any altered entry or any
block-scalar value that shrank or vanished **is** the defect. `binder
validate` and `binder review` report this corruption class as healthy, so binder's
own output cannot be the check. As of
`binder/0.3.1` it is also **safe by default**: with no `--verified-by` flag and
no attester *you* configured, `convert` and `enrich` write **no** `verified`
stamp at all. On any surface a stamp is written only when you supply one (via the
`--verified-by` flag, a global default you set, or the MCP `convert` input), and
every stamp is disclosed (`.result.verified` in `--json`). The remaining trap is a *default you
set* applying to a corpus you did not mean it for:

> A `verified` stamp is written only from one of three routes: two are
> **explicit** (an **explicit `--verified-by`** and the **`verified_by` input to
> the MCP `convert` tool**, the MCP analog of the flag), and the third is a
> **non-explicit** default **you set** in your **global** config
> (`~/.config/binder/config.yaml`). A global `verified_by:` counts as
> you having chosen a default and **will** stamp `convert` and `enrich` (which
> writes into your **source tree**) without the flag. On the CLI, **neither
> `BINDER_VERIFIED_BY` (env) nor a repo-local `./.binder.yaml` authorizes
> stamping**: binder refuses both and discloses the refused value in
> `.result.verified.note`; the MCP surface reaches the writer only from its
> explicit `verified_by` input, never from env or any config.

So the risk is no longer a stray repo-local file *or* an env export; both are
refused. The remaining risk is a machine-wide **global** default applying
where you did not intend. Step 1 checks for such a configured attester before you
run anything.

- Do **not** pass `--verified-by` unless a real, named actor attests to
  the content. A verification stamp is a claim; only make claims that are true.
- Do **not** let a *default you set* stamp a corpus it should not. If step 1
  finds a live global-config attester you cannot vouch for here, pass
  `--verified-by ""` explicitly to suppress it.
- Do **not** invent `sources`/provenance the corpus does not contain.
- Do **not** write a credibility score or trust *tier* into any concept; tiers
  are *derived* on read, never stored.

binder will also **decline to co-sign**: when a concept already carries a
`verified` attestation from a *different* identity, a non-explicit (global-config)
default does **not** add a second stamp; it skips and discloses the skip under
`.result.verified.skipped`. Only an **explicit** attestation co-signs (the
`--verified-by` flag or the MCP `convert` `verified_by` input), never a
non-explicit global-config default. Propose
trust to the user; defer all stamping to deterministic binder. The full
treatment, including the `--verified-by` guardrail, is in
[`references/trust-discipline.md`](references/trust-discipline.md), loaded at
step 6.

## Load these when you need them (progressive disclosure)

Don't pull these into context up front; open each when the step calls for it:

- [`references/binder-json-contract.md`](references/binder-json-contract.md) — the
  exact `--json` envelope, exit codes, and every command's `result` shape with
  `jq` examples. Load whenever you parse binder output.
- [`references/ingestion-workflow.md`](references/ingestion-workflow.md) — the
  pre-convert flag-choice triage, the `enrich`/`lint` remediation loop, and the
  accept-vs-remediate decision table. Load for steps 2–5.
- [`references/trust-discipline.md`](references/trust-discipline.md) — the
  never-fabricate-trust discipline, derive-tiers rule, the `--verified-by`
  guardrail (including the configured-actor trap), and pointers to the canonical
  OKF v0.3 upstream vocabulary. Load for step 6.

## The binder JSON contract (what you parse)

Eight commands accept `--json`: `convert`, `enrich`, `validate`, `review`,
`lint`, `infer`, `graph`, and `config`. (`index` and `mcp` do **not**; they
reject the flag.) Of those, **six** print the deterministic `binder.report/v1`
envelope (`convert`, `enrich`, `validate`, `review`, `lint`, and `infer`):

```json
{ "binder": "binder/0.10.0", "command": "convert",
  "schema": "binder.report/v1", "result": { } }
```

The `binder` field carries the running version, so treat it as informational and
never match on it.

Reason over `.result` with `jq`; never parse the human prose. Two exceptions:
`graph --json` emits the **raw** `{nodes,edges}` export (not the envelope), and
`config --json` uses schema `binder.config/v1`. Exit codes are a 4-value
contract: **0** ok · **1** findings/gate tripped · **2** usage error · **3** I/O
error. Full shapes: [`references/binder-json-contract.md`](references/binder-json-contract.md).

## Procedure (the 7-step ingestion loop)

### 1. Detect binder, confirm the version, check for a configured attester

```bash
command -v binder || { echo "binder not installed"; exit 1; }
binder --version    # need binder/0.3.1 or newer
```

**Minimum version is `binder/0.3.1`.** Safe-by-default stamping (no stamp
without an explicit flag or a default you set), the repo-local exclusion, and the
`.result.verified` disclosure this skill relies on all landed in `0.3.1`. Earlier
builds stamp `verified` from ambient config *without* the flag and predate parts
of the `--json` contract this skill parses.

If binder is **absent**, install it (do **not** fake a conversion):

```bash
brew install ghchinoy/tap/binder            # or:
go install github.com/ghchinoy/binder@latest
```

Prebuilt binaries: <https://github.com/ghchinoy/binder/releases>. Full
instructions: <https://github.com/ghchinoy/binder#installation>. If you cannot
install a binary at all, this skill does not apply; hand off to upstream's
tool-agnostic **`okf-generate`** skill in
[`open-knowledge-format/open-knowledge-format` → `skills/okf-generate`](https://github.com/open-knowledge-format/open-knowledge-format/tree/main/skills/okf-generate)
(or **`okf-migrate`** in
[`ghchinoy/agent-skills` → `plugins/okf-authoring/skills/okf-migrate`](https://github.com/ghchinoy/agent-skills/tree/main/plugins/okf-authoring/skills/okf-migrate)
for v0.2 → v0.3 readiness audits).

**Then check whether an attester is already configured**: per the guardrail
above, a *global*-config `verified_by` you never passed will still stamp (an env
`BINDER_VERIFIED_BY` and a repo-local one will not).

**Pin your working directory first, and run every later step from it.** binder
looks for `./.binder.yaml` relative to the *current* directory, so run this
pre-flight from the corpus directory to see the same config binder will. A
global default stamps regardless of cwd; `BINDER_VERIFIED_BY` and a repo-local
`./.binder.yaml` do **not** stamp, but you still want the pre-flight to surface
that they exist so you are not surprised by a repo-local `config_file` shadowing
the global one.

```bash
cd <the directory you will run every binder command from>
binder config --json | jq -c '.result | {config_file, verified_by: .values.verified_by}'
```

Match the reply against this table before running anything (binder itself keys
its stamping decision on the `config_file` discriminator below; a repo-local
path never authorizes a stamp):

| Reply | Meaning | Do |
|---|---|---|
| `{"config_file":"","verified_by":{"value":"","source":"default"}}` | nothing configured | proceed: nothing will stamp |
| `{"config_file":"","verified_by":{"value":"human:x","source":"env"}}` | inherited from `BINDER_VERIFIED_BY` | **does not stamp**: env is refused and disclosed in `.result.verified.note`; pass `--verified-by` only if a real actor attests |
| `{"config_file":".binder.yaml","verified_by":{"value":"human:x","source":"file"}}` | repo-local setting: **does not stamp** (Option A) | binder ignores it for stamping and discloses so; pass `--verified-by` only if a real actor attests |
| `{"config_file":"/home/u/.config/binder/config.yaml","verified_by":{"value":"human:x","source":"file"}}` | machine-wide default: **will stamp** | **stop**: a global default stamps without the flag; pass `--verified-by ""` to suppress it unless a real actor attests |

`source` **cannot** separate the last two rows because both report `file`, yet they
behave **oppositely**: the global one stamps, the repo-local one does not.
`config_file` is the discriminator: binder loads **exactly one** config file, a
repo-local `.binder.yaml` suppresses the global one in its entirety rather than merging
with it, and Option A honors *only* the global path for a no-flag stamp. (See the
binder user guide, *Configuration*.) `binder config`
itself does not accept `--verified-by`, so a `flag` source never appears here;
that case is one you typed yourself and already own.

### 2. Pre-convert triage: choose the flags (judgment)

The converter cannot infer your corpus's conventions; you must decide. Inspect
the tree and pick the flags (`binder convert --help`):

- **Bundle metadata & spec (`binder/0.10.0`+):** `--spec 0.3` (default) or
  `--spec 0.2` (opt-out); `--title`, `--description`, and `--license` populate
  §8.1 root `index.md` metadata so consuming agents can identify bundle scope
  without scanning every concept.
- **Types:** `--default-type` (fallback) and `--type-map "docs=Guide,adr=Decision"`
  (per-directory) so every concept gets a non-empty `type`.
- **Edges:** `--fm-ref-keys "related,parent"` for frontmatter keys that are edges;
  `--workspace-root` for the `file://` resolution boundary.
- **Provenance:** `--source-keys`, `--map-citations`: map only *real* provenance
  (see step 6 first).
- **Lifecycle:** `--map-draft`, `--status-map`, `--stale-after-map` (set only when
  absent), `--canonicalize-status` (opt-in: rewrite `--status-map` aliases to the
  OKF §5.4 vocabulary).
- **Catalog/structure:** `--group-by-type` appends an additive `# Catalog` to the
  root; `--include-graph` / `--include-backlinks` annotate catalog entries with
  outbound / inbound edges (both require `--group-by-type`).
- **Scope & gating:** `--external-root` (repeatable) declares a known sibling
  workspace for `file://` resolution; `--strict` gates on unresolved links or
  recovery warnings (exit 1) instead of the default never-reject; `--report
  <file>` also writes the run report to disk.

If you cannot tell what the directories mean, ask binder rather than guessing:
`binder infer <corpus> --json` proposes a `dir=Type` mapping from folder
structure, filename patterns, and frontmatter hints. It is **proposal-only and
never writes**: review the proposal, then feed it to `--type-map`.

Full flag-choice triage: [`references/ingestion-workflow.md`](references/ingestion-workflow.md) §A.

### 3. Dry-run and read the structured triage

Never write a bundle blind. Dry-run writes nothing; reason over the report:

```bash
binder convert <corpus> --dry-run --json > triage.json
jq '.result | {num_concepts, num_links, num_unresolved, num_recovered}' triage.json
jq '.result.unresolved' triage.json   # links that will not resolve
jq '.result.warnings'   triage.json   # recovered/unparseable frontmatter, etc.
binder lint <corpus> --json | jq '.result'   # corpus-as-authored: missing type/title, orphans
```

Decide **remediate-source vs accept** *before* writing. Broken links and missing
optional fields are **legal**: fix only what is wrong in the source. Decision table:
[`references/ingestion-workflow.md`](references/ingestion-workflow.md) §B.

### 4. Remediate at the source (never fabricate)

- Missing required frontmatter (`type`/`title`/`generated`): prefer `binder
  enrich` (additive, frontmatter-only, and atomic). It rewrites
  your **source tree in place**, so commit or stash first. Preview, then apply:

  ```bash
  binder enrich <corpus> --dry-run --json | jq -c '.result.files[] | select(.added|length>0)'
  binder enrich <corpus> --dry-run --json | jq -c '.result.verified'   # trust disclosure
  binder enrich <corpus> --json                      # apply (safe by default)
  ```

  **Check `.result.verified` in the dry-run before applying.** By default (no
  flag, no global default from step 1), it stays empty and **no** `verified` is
  written. If a global default *you set* is live, the dry-run discloses what it
  will stamp, and `verified` also appears in that file's `added`:

  ```json
  { "actor": "human:you", "source": "config",
    "stamped": ["README.md", "notes/scratch.md", "topics/architecture.md"],
    "num_stamped": 3, "skipped": [], "num_skipped": 0 }
  ```

  Add `--verified-by ""` to **suppress** a global default you cannot vouch
  for here; it is not needed when nothing is configured. Nothing unstamps a
  `verified` block after the fact (and there is no MCP `enrich` tool), so decide
  before applying. binder will not co-sign a concept a *different* identity
  already attested unless you pass an explicit `--verified-by`: it reports those
  under `.result.verified.skipped` and leaves the prior attestation untouched.
  Pass a real `--verified-by` only when a real actor attests.

  Enrich is idempotent across repeat runs (`#134`): `verified` stamps deduplicate
  by actor (`by`), so re-running under an advancing wall clock does not append
  duplicate timestamps for the same actor. Pin `SOURCE_DATE_EPOCH` when you want
  deterministic initial timestamps. A different actor under an explicit
  `--verified-by` appends a co-signature. As of `binder/0.10.0` (OKF v0.3 §5.2/§5.3),
  when a concept already carries `verified` and no `generated`, `enrich` omits
  `generated.at` so mechanical enrichment never retroactively downgrades
  pre-existing human reviews.

- Structural/link issues: edit the source. Never invent a target to satisfy a
  link. Trust fields are *proposed*, never invented; see step 6.

### 5. Convert for real, then validate & review

Still in the directory you pinned in step 1:

```bash
binder convert <corpus> -o <bundle> --verified-by "" --json | jq '.result | {num_concepts, num_unresolved}'
binder validate <bundle> --json | jq '.result.findings'   # [] ⇒ conformant (exit 0)
binder review   <bundle> --json | jq '.result | {by_type, tiers, orphans, stale, unresolved}'
```

**On the CLI, `convert` applies the same `--verified-by` resolution as `enrich`**,
and this equivalence is a CLI fact: the MCP `convert` tool takes its
`verified_by` as a direct input and does not go through that resolution, and
there is no MCP `enrich` tool. A **global**-config default *you set* that you
don't suppress writes `verified` into **every concept in the bundle**, and
`review` then reports them `human-reviewed` rather than `unverified`. Neither
`BINDER_VERIFIED_BY` nor a repo-local `./.binder.yaml` stamps; both are refused
and disclosed. Measured on the sample corpus (5 concepts) with `binder/0.3.1`:

| step-5 `convert` | attester in scope | stamped | `review` tiers |
|---|---|---|---|
| no flag | global `~/.config/binder/config.yaml` → `verified_by: human:ghost` | 5 of 5 | `{"human-reviewed":5}` |
| `--verified-by ""` | same global default | 0 of 5 | `{"unverified":5}` |
| no flag | repo-local `./.binder.yaml` → `verified_by: human:ghost` | 0 of 5 (ignored) | `{"unverified":5}` |

The ignored repo-local case is disclosed in `.result.verified.note`
(`ignored repo-local .binder.yaml verified_by ...`). An inherited
`BINDER_VERIFIED_BY` behaves the same way: it is refused (0 stamped) and
disclosed with a parallel note (`ignored BINDER_VERIFIED_BY "...": an
environment default does not authorize stamping ...`), so only a **global**
config `verified_by` stamps without the flag. Pass a real `--verified-by` only
when a real actor attests. Confirm with the `tiers` line in the
`review` output below, which is the quickest check that no claim was fabricated.
To gate a bundle against a minimum trust floor in CI, pass `--require-tier
unverified`, `--require-tier machine-confirmed`, or `--require-tier
human-reviewed` to `binder review` (#243, #247); any concept below the floor is
reported with why it fell short (`no verified entry`, `verified only by
non-human actor(s): ...`, or under OKF v0.3 §5.3, historical verifications that
predate `generated.at` — also surfaced in `.result.historical_verified`).

`binder validate` checks OKF §11.1 conformance across both concept frontmatter
and reserved files (`index.md`, `log.md`, §8/§9), reporting
`reserved_structure_checked: true`. In OKF v0.3 bundles, non-concept `.md` files
without frontmatter or `type` (such as `README.md`) are skipped with an advisory
warning rather than failing conformance; pass `--spec 0.2` for strict v0.2 rules:

```bash
binder validate <bundle> --json | jq -c '.result | {findings, reserved_structure_checked}'
```

A clean bundle reports `findings: []` and **exits 0**. If `findings` is non-empty
(exit 1), read each finding, fix the source or your flag choices, and iterate 3→5
until validate is clean and the `review` advisories are understood. Optionally
`binder lint <corpus> --json` for source health, `binder graph <bundle> --json`
for the raw edge export, and `binder infer <corpus> --json` to propose a
`--type-map` (proposal-only, never writes).

### 6. Trust-extraction review (the never-fabricate-trust crux)

Load [`references/trust-discipline.md`](references/trust-discipline.md). binder
stamps a `generated: binder/<ver>` mark and writes a `verified` actor only from
an attestation you supply (the `--verified-by` flag, a default **you set** in your
global config, or the `verified_by` input to the MCP `convert` tool); by default it
writes no `verified` at all, and it discloses every stamp under `.result.verified`.
Hold the line binder cannot hold for you:

- No `--verified-by` unless a **real, named actor attests**: never
  auto-pass it, never default it to yourself/the agent.
- No global default stamping where it should not. Re-check step 1 if your config
  changed since; pass `--verified-by ""` to suppress an attester you cannot vouch
  for here. (Neither `BINDER_VERIFIED_BY` nor a repo-local `./.binder.yaml` ever
  stamps; both are refused and disclosed.)
- No invented provenance; enable `--source-keys`/`--map-citations` only for keys
  that carry *real* provenance.
- Never store a credibility score/tier; tiers are **derived** (`binder review`
  computes them on read).
- **Verify what binder wrote using two checks, both required and not interchangeable:**
  (1) Reparse the output with a YAML parser other than binder's to catch a
  **fabricated actor** (visible in the parse). (2) **Copy the file *before* you run
  binder** and diff the result against that copy to catch
  **destroyed content**: with more than one block-scalar attestation every value
  but the last can be lost while the damaged file **reparses cleanly and shows
  nothing missing**. Without a prior copy the loss is **undetectable**, so keeping
  the copy is required. A correct diff shows **one** change (the attestation you asked
  for), with every pre-existing entry byte-identical; any altered entry or
  shrunken/vanished block scalar **is** the defect.
  `binder validate`/`binder review` report this class as healthy, so binder's own
  output cannot be the check.

Propose trust to the user; defer all stamping to deterministic binder.

### 7. Hand off / summarize

Report the bundle location, what you **remediated vs accepted**, and any residual
advisories (unresolved links, orphans, recovered files) so the user knows the
bundle's state. Do not add trust you could not assert.

---

*A plain-markdown corpus you can practice on ships at
[`assets/sample-corpus/`](assets/sample-corpus/); it contains an
unresolved link, a missing-title file, and a no-frontmatter file to exercise the
triage/enrich loop. Run steps 3–5 against it. It converts to a bundle that
`binder validate` already reports clean (`findings: []`, exit 0) **whether or not
you run `enrich` first** (`enrich` improves the source; it is not what makes the
bundle valid). Do not read a passing validate as proof that enrich worked.*
