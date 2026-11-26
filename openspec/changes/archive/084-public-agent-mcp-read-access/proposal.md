## Why

The MCP adapter currently refuses every data tool for public principals,
including `who_am_i`. An agent host that already speaks Streamable HTTP MCP
therefore needs a separate Provider HTTP client just to confirm identity and read
governed memory, even though the same exact-scope disclosure grants and
projections already govern Provider reads. This is integration friction rather
than a security requirement.

## What Changes

- Allow public principals to call `who_am_i`, `memory_search`,
  `memory_context`, and `memory_browse` over MCP.
- Resolve the exact tenant/project/namespace from explicit bounded tool
  arguments or a server-owned runtime binding, and recheck current disclosure
  entitlements on every call before any source lookup.
- Default public reads to `reference_only`; return `bounded_content` only when
  the current grant allows `memory-content-v1` and the caller explicitly asks.
- Filter public reads to active, disclosable (`low`/`medium`), versioned,
  normalized-path records; omit raw event IDs, scores, diagnostics, hidden
  candidates, counts, and external references.
- Make `memory_browse` use a disclosure-filtered listing instead of the
  privileged native list.
- Report `writable` and the configured disclosure summary from `who_am_i` so a
  host can detect read-only access without guessing.
- Keep `memory_remember`, `memory_forget_preview`, `memory_forget_apply`, and
  `memory_forget` administrator-only, returning a bounded
  `auth`/`lifecycle_forbidden` error before any source or binding lookup.
- Fix `memory_forget_apply` to resolve the binding supplied in the request body,
  not only the request-header binding.

## Non-goals

- No new MCP tool, write path, Provider capability, storage, migration, or
  authorization role.
- No change to administrator MCP behavior or to native/Provider disclosure
  enforcement.
- No public content disclosure without an explicit `memory-content-v1` grant and
  explicit `bounded_content`.
- No raw provenance, ranking scores, hidden counts, external references, or
  cross-scope listing for public callers.
- No transport fallback, local memory store, client-side ranking, or scope
  widening when a public read is denied.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-scope-profile-context`: public read-only tools, disclosure-filtered
  shaping, and administrator-only writes.
- `context-disclosure-policy`: MCP read routes use the same exact-scope
  disclosure ceiling as Provider reads; other MCP routes still refuse public
  principals.

## Impact

`internal/mcp` adapter, schema, responses, and identity; `internal/memory`
disclosable listing; `internal/app` route gating for the configured MCP path;
MCP/app/memory tests; README, documentation portal, disclosure, architecture,
components, getting-started, self-hosting, MCP integration guide, and the
portable agent skill; `.env.local.example` and `docker-compose.yml` MCP settings.
No OpenAPI shape change and no database migration.