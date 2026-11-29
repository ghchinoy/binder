/**
 * Trust derivation — a direct port of binder's `internal/okfrules/trust.go`
 * and `pkg/okf/trust.go` for OKF v0.3.
 *
 * The OKF spec fixes these rules (§5.3 current-only tiers, §5.5 fail-closed
 * staleness, §7 actor convention), and binder already implements them. This
 * module re-implements the SAME rules in pure TypeScript so that a bundle
 * rendered through `astro-okf` shows exactly the tier binder computes for it.
 *
 * Nothing in this module is stored in a bundle. Everything it returns is
 * DERIVED, and callers are expected to keep it in the namespaced `_okf` block
 * so a template can never confuse it with frontmatter the author wrote.
 *
 * Agreement with Go is ENFORCED by `scripts/conformance/cross-language-conformance.sh`
 * (issues #171, #175).
 */

/** A derived trust level (spec §5.3). Never stored, only computed. */
export type Tier = "unverified" | "machine-confirmed" | "human-reviewed";

/** A `{ by, at }` provenance stamp (spec §5.2). */
export interface Actorstamp {
  by: string;
  at?: string;
}

const ACTOR_SCHEME_RE = /^[a-z][a-z0-9_.-]*$/;
const RFC3339_FULL_DATE_RE = /^\d{4}-\d{2}-\d{2}$/;
const RFC3339_DATE_TIME_RE =
  /^\d{4}-\d{2}-\d{2}[Tt]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:[Zz]|[+-]\d{2}:\d{2})$/;

/**
 * Parses an OKF v0.3 §5 timestamp (RFC 3339 date-time with explicit offset, or
 * RFC 3339 full-date YYYY-MM-DD interpreted as UTC midnight) into epoch ms.
 * Offset-less datetimes and invalid calendar dates return `undefined`.
 */
export function parseOKFTimestamp(raw: string | undefined): number | undefined {
  if (typeof raw !== "string") return undefined;
  const s = raw.trim();
  if (s === "") return undefined;
  if (RFC3339_FULL_DATE_RE.test(s)) {
    const ms = Date.parse(`${s}T00:00:00Z`);
    if (Number.isNaN(ms)) return undefined;
    // Guard against JS rolling over impossible calendar dates like 2026-02-31.
    if (new Date(ms).toISOString().slice(0, 10) !== s) return undefined;
    return ms;
  }
  if (RFC3339_DATE_TIME_RE.test(s)) {
    const ms = Date.parse(s);
    if (Number.isNaN(ms)) return undefined;
    // Validate the calendar date portion didn't roll over (e.g. Feb 30).
    const datePart = s.slice(0, 10);
    const parts = datePart.split("-").map(Number);
    const y = parts[0];
    const m = parts[1];
    const d = parts[2];
    if (y === undefined || m === undefined || d === undefined) return undefined;
    const check = new Date(Date.UTC(y, m - 1, d));
    if (
      check.getUTCFullYear() !== y ||
      check.getUTCMonth() !== m - 1 ||
      check.getUTCDate() !== d
    ) {
      return undefined;
    }
    return ms;
  }
  return undefined;
}

/**
 * Reports whether `actor` carries the `human:` prefix that promotes a verified
 * stamp to the human-reviewed tier (spec §5.3).
 *
 * Port of `okfrules.IsHumanActor`.
 */
export function isHumanActor(actor: string): boolean {
  return typeof actor === "string" && actor.startsWith("human:");
}

/**
 * Reports whether `actor` follows the OKF v0.3 actor convention (spec §7):
 * `<producer>/<version>` for tools and agents, or `<scheme>:<id>` for people,
 * teams, processes, and other schemes (with a lowercase scheme name and
 * non-empty id).
 *
 * Port of `okf.IsValidActor`. A false result is ADVISORY only — it never
 * rejects a concept (spec §11).
 */
export function isValidActor(actor: string): boolean {
  if (typeof actor !== "string") return false;
  const a = actor.trim();
  if (a === "") return false;
  const colon = a.indexOf(":");
  if (colon > 0) {
    const scheme = a.slice(0, colon);
    const id = a.slice(colon + 1);
    return ACTOR_SCHEME_RE.test(scheme) && id.trim() !== "";
  }
  const slash = a.indexOf("/");
  if (slash > 0 && slash < a.length - 1) return !/[ \t]/.test(a);
  return false;
}

/**
 * Returns the subset of `verified[]` events that are CURRENT under OKF v0.3 §5.3:
 * non-empty `by`, valid RFC 3339 `at`, and `at >= generatedAt` (when `generatedAt`
 * is present and valid).
 */
export function currentVerifications(
  verified: readonly Actorstamp[] | undefined,
  generatedAt?: string,
): Actorstamp[] {
  if (!verified || verified.length === 0) return [];
  const genMs = parseOKFTimestamp(generatedAt);
  const out: Actorstamp[] = [];
  for (const v of verified) {
    const by = typeof v?.by === "string" ? v.by.trim() : "";
    const at = typeof v?.at === "string" ? v.at.trim() : "";
    if (by === "" || at === "") continue;
    const verMs = parseOKFTimestamp(at);
    if (verMs === undefined) continue;
    if (genMs !== undefined && verMs < genMs) continue;
    out.push(v);
  }
  return out;
}

/**
 * Derives the trust tier from a concept's CURRENT `verified[]` events (OKF v0.3 §5.3).
 *
 * Port of `okfrules.TrustTier`: only complete events (`by` + valid RFC 3339 `at`)
 * with `at >= generatedAt` (or all complete events when `generatedAt` is absent)
 * count toward the active tier. Older verifications remain in frontmatter as
 * history without elevating the active tier.
 */
export function deriveTier(
  verified: readonly Actorstamp[] | undefined,
  generatedAt?: string,
): Tier {
  const current = currentVerifications(verified, generatedAt);
  if (current.length === 0) return "unverified";
  for (const v of current) {
    if (isHumanActor(v.by)) return "human-reviewed";
  }
  return "machine-confirmed";
}

/**
 * Reports whether a concept is stale as of `today` (an RFC 3339 full-date
 * `YYYY-MM-DD` or date-time), i.e. `today >= stale_after` (OKF v0.3 §5.5).
 *
 * Port of `okfrules.IsStale`: a concept without `stale_after` is never stale;
 * an UNPARSEABLE `stale_after` MUST NOT be treated as fresh (fails closed by
 * returning `true`, spec §5.5 / §11.2).
 */
export function isStale(staleAfter: string | undefined, today: string): boolean {
  if (!staleAfter) return false;
  const sa = staleAfter.trim();
  if (sa === "") return false;
  const saMs = parseOKFTimestamp(sa);
  if (saMs === undefined) return true; // fail closed per OKF v0.3 §5.5
  const todayMs = parseOKFTimestamp(today);
  if (todayMs === undefined) return true;
  return todayMs >= saMs;
}

/**
 * Formats a `Date` as the `YYYY-MM-DD` UTC day string that {@link isStale}
 * compares against. UTC (not local time) keeps a build reproducible wherever
 * it runs.
 */
export function toISODay(now: Date): string {
  return now.toISOString().slice(0, 10);
}
