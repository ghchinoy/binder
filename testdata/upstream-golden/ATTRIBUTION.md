# Vendored upstream OKF golden bundles (read-only test fixtures)

These four bundles (`acme_retail`, `crypto_bitcoin`, `ga4`, `stackoverflow`) are
copied verbatim as read-only conformance fixtures. `binder validate` MUST accept
every one of them (OKF §11: a valid bundle is never rejected for optional/unknown
fields, broken links, or trust absence), and `acme_retail` also exercises OKF
v0.3 §12.1 backwards-compatible v0.2 bare-path fallback.

Do not confuse these Apache-2.0 vendored upstream test fixtures with the separate
public-domain [`ghchinoy/okf-bundles`](https://github.com/ghchinoy/okf-bundles)
(CC0-1.0) showcase repository.

Do not edit these files. Regenerate only by re-copying from the upstream source.

- **Source:** https://github.com/GoogleCloudPlatform/knowledge-catalog (now https://github.com/open-knowledge-format/open-knowledge-format)
- **Path:** `okf/bundles/`
- **Commit:** fe3268a
- **License:** Apache License 2.0 (see the upstream repository's `LICENSE.md`)
