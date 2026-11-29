## binder validate

Check a bundle for OKF v0.3 / v0.2 conformance (spec §11)

### Synopsis

Validate checks the hard conformance rules: every concept frontmatter block
parses as a YAML mapping, and reserved files (index.md, log.md) follow §8/§9.
In OKF v0.3 bundles, non-reserved .md files without frontmatter or type
(such as README.md) are skipped with an advisory warning; in v0.2 bundles,
missing frontmatter or type is a hard error. Trust well-formedness is
reported as advisories; validate NEVER rejects a bundle for missing optional
fields, unknown keys, unknown type values, broken links, or absent trust
families.

```
binder validate <bundle> [flags]
```

### Options

```
  -h, --help[=true|false]     help for validate
      --json[=true|false]     emit the validation result as deterministic JSON (schema binder.report/v1) instead of prose
      --spec string           override OKF spec version (0.3 or 0.2; default auto-detects from root index.md)
      --strict[=true|false]   gate (exit 1) on trust well-formedness advisories, not just hard non-conformance
```

### SEE ALSO

* [binder](binder.md)	 - Convert a plain-markdown corpus into a conformant OKF v0.2 bundle

