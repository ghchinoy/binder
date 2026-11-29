## binder enrich

Inject missing OKF frontmatter into a source markdown tree, in place

### Synopsis

Enrich adds the missing required OKF frontmatter (type, title, generated)
to the markdown files under <src>, IN PLACE. It touches FRONTMATTER ONLY:
unlike `binder convert`, it does no link rewriting, no index generation, no
"## Related" section, and no tag merge — bodies are otherwise untouched.

It operates on the YAML only, so its writes stay reviewable on a
git-tracked tree: additive/never-clobber (it adds only ABSENT keys and
never overwrites an existing value; the sole exception is an authorized
`verified` stamp, which is APPENDED to any existing `verified` list, never
replacing a prior attestation), idempotent (a rerun writes nothing —
`verified` stamps dedup by actor `by`, so a repeat run with the same
verifier never appends duplicate timestamps), and atomic (temp file + rename, so
an interrupted run leaves the source as it was rather than half-written).
Files needing no key are not written at all. Files whose frontmatter will not
parse, and reserved files (index.md/log.md), are skipped and never mutated.

Additive/never-clobber is the DEFAULT. --overwrite-keys <k1,k2,...> is an
opt-in exception that REFRESHES only the named keys in place even when they
already exist (e.g. --overwrite-keys status,stale_after after a new
benchmark release). Every other pre-existing key, custom frontmatter, and
key order are left in place; it respects --dry-run, the
atomic write, and skip-unchanged. Trust/attestation keys (verified,
verified_by, sources, generated, and the other provenance keys) are REFUSED
(exit 2) — overwriting them could destroy a human attestation.

Use --dry-run to preview. Skipped files, preserve-or-advise warnings, and a
non-conformant --status-map OKF §5.4 value are advisory: bare enrich exits 0;
--strict gates (exit 1) on them — the status-map value gates BEFORE anything is
written. The read-boundary normalization advisory (a stripped UTF-8 BOM or a
translated lone CR) is always reported and never gates.

```
binder enrich <src> [flags]
```

### Options

```
      --canonicalize-status[=true|false]   opt-in: rewrite known --status-map aliases to the OKF §5.4 vocabulary (active->stable, wip/in-progress->draft, archived/legacy->deprecated); off by default, each rewrite is reported
      --default-type string                type applied when none is present or mapped (default "Note")
      --dry-run[=true|false]               report what would be enriched without writing anything
  -h, --help[=true|false]                  help for enrich
      --json[=true|false]                  emit the run report as deterministic JSON (schema binder.report/v1) instead of prose
      --overwrite-keys string              opt-in: comma-separated keys to REFRESH in place even when present, e.g. "status,stale_after" (default is additive/never-clobber; trust keys attester, computation, executor, generated, parameters, runtime, sources, usage_window, verified, verified_by are refused)
      --stale-after-map string             per-directory stale_after relative to now, e.g. "07-benchmarks=+6m,legacy=+0d" (grammar +Nd/+Nm/+Ny; set only when absent)
      --status-map string                  per-directory status, e.g. "archive=deprecated,drafts=draft,default=active" (set only when status absent)
      --strict[=true|false]                gate (exit 1) on any of enrich's gating conditions, including a skipped file, a preserve-or-advise warning, and a non-conformant --status-map OKF §5.4 value; the read-boundary normalization advisory is reported but never gates; without it enrich never gates (never-reject)
      --type-map string                    per-directory type overrides, e.g. "docs=Guide,adr=Decision"
      --verified-by string                 actor to append as a verified stamp, e.g. "human:ghchinoy" or "binder/<version>"; a stamp is written ONLY when passed here, or when verified_by is set in your GLOBAL config (neither BINDER_VERIFIED_BY nor a repo-local .binder.yaml authorizes stamping; valid forms: human:<id>, process:<id>, team:<id>, or <producer>/<version> (e.g. binder/<version>))
```

### SEE ALSO

* [binder](binder.md)	 - Convert a plain-markdown corpus into a conformant OKF v0.2 bundle

