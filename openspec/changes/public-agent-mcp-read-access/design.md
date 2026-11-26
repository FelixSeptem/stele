## Context

The MCP adapter already resolves principal identity and exact scope, and public
Provider reads already pass through disclosure authorization. The adapter
previously rejected all public data tools at the scope resolver, so an agent
host had to add a Provider client only to read the same authorized memory.

## Decisions

1. **Explicit scope arguments instead of Provider bootstrap.** MCP calls may
   carry the exact `tenant`/`project`/`namespace` (or a server-owned
   `runtime_binding_id`). This keeps MCP-direct onboarding possible without
   calling `/v1/provider/runtime`. The adapter still rejects any scope outside
   the principal's grants and never lets arguments widen a binding.

2. **Disclosure resolution before dependency checks.** `memory_search`,
   `memory_context`, and `memory_browse` resolve current disclosure entitlements
   before touching retrieval or listing dependencies, so a missing grant is a
   `403` rather than an availability error that could invite a fallback.

3. **Reference-only by default with explicit bounded content.** Public reads use
   `reference_only` unless the caller names `disclosure_profile=memory-content-v1`
   and `response_mode=bounded_content` and the current grant permits it.
   Administrator behavior is unchanged.

4. **Disclosure-filtered browse listing.** Public browse uses a dedicated
   listing that keeps only active, versioned, disclosable records with a
   normalized path, then paginates the filtered set. The privileged native list
   is never used for public callers.

5. **Canonical reference identity without raw lineage.** Public hits expose
   `id`, path, class, state, version, effective `source_metadata`, and content
   only under bounded mode. `retrieval.Citation` (which carries raw event IDs)
   is omitted; the canonical ID plus version is the citation identity.

6. **Writes stay administrator-only.** `memory_remember` and the forgetting
   tools check `isAdmin` before any source lookup, so a public caller receives a
   stable `auth`/`lifecycle_forbidden` category with no existence signal.

7. **Configured MCP path bypasses duplicate middleware.** When MCP is enabled at
   a `/v1/` path, the route layer no longer requires scope headers for that exact
   path because the adapter performs its own authentication and per-call scope
   and disclosure recheck.

## Risks / Trade-offs

- An agent could pass a valid but unintended grant. Mitigation: grants are
  operator-provisioned, and `who_am_i` returns an opaque `scope_digest` plus the
  disclosure summary for confirmation.
- Reference-only hits disclose canonical IDs. This is already the Provider
  default and remains bounded to authorized, disclosable records.
- Public browse applies class/path/state filters in the adapter in addition to
  the store filter. This is deliberate defense in depth and does not enlarge the
  result set.

## Migration

None. The change is additive for public principals and preserves administrator
behavior. Operators may enable MCP with the documented `STELE_MCP_*` settings
and provision exact-scope grants as before.