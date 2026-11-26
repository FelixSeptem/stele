## ADDED Requirements

### Requirement: Configured MCP path cannot shadow protected routes

The service SHALL reject an MCP path that is the root path, empty, a
trailing-slash subtree, contains query, fragment, or control characters, or
collides with a registered native route. The adapter MUST be registered after
native routes, and the runtime MUST verify the exact configured path does not
already resolve to another handler before exposing the adapter. On collision the
runtime MUST fail closed for MCP with a bounded configuration error while
leaving native routes and OpenAPI behavior intact. A public MCP request gate MUST
compare the exact configured path so a subtree cannot bypass the native
principal middleware.

#### Scenario: MCP path targets a native route

- **WHEN** the configured MCP path equals an existing native route path
- **THEN** the adapter is not registered for that path, native behavior is
  preserved, and a bounded configuration error is logged

#### Scenario: MCP path is root or a subtree

- **WHEN** the configured path is `/` or ends with `/`
- **THEN** startup fails or MCP fails closed without intercepting unrelated
  requests

#### Scenario: Valid dedicated MCP path

- **WHEN** the configured path is a dedicated exact path such as `/mcp` or
  `/v1/mcp`
- **THEN** the adapter is registered once and public requests to that exact path
  still reach its own credential and disclosure checks