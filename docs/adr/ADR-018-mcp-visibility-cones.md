# ADR-018: MCP Server + Visibility Cones for AI Agent Access

**Status:** Accepted

**Date:** 2026-05-08

**Authors:** Architecture Team

---

## Context

Module 2.6 of the training establishes two paths for AI integration with a BC:

- **Personalized AI.** An agent acts on behalf of a specific user. It must see only what the user can see — the agent inherits the user's *visibility cone*.
- **Generic AI.** An agent reasons about the BC abstractly (documentation, public capabilities). It needs no user context. It is fed via static artifacts (`LLMS.txt`, public OpenAPI).

Both paths require a programmatic interface. The Model Context Protocol (MCP) is the chosen standard: BCs expose tools (callable functions with typed inputs/outputs) and resources (readable artifacts) over MCP. AI agents call those tools the same way a human would call an API.

The current repo has no MCP surface and no concept of visibility cones. ADR-003 (OPA/Rego data visibility) addresses RBAC for human users; it does not yet model the agent-as-proxy case.

## Decision

### 1. Warehouse exposes an MCP server

`phase-09-events/mcp/` runs a small MCP server (Go). It declares three tools at minimum:

- `get_article(id)` → returns article fields the caller is authorized to see
- `check_stock(sku)` → returns current stock for the caller's workspace
- `list_low_stock()` → returns articles below reorder threshold within the caller's cone

Each tool wraps existing use cases. The MCP layer adds nothing to the business logic; it adapts inputs/outputs to the MCP envelope.

### 2. Personalized AI inherits the user's visibility cone

When an MCP request is authenticated as "agent acting for user U", the OPA policy (`phase-08-policies/policies/warehouse.rego`) treats the call as if U made it directly. Specifically:

- The agent cannot escalate scope beyond U's role.
- The agent cannot see data belonging to workspaces U cannot see.
- The agent's audit trail records both the user (`acting_for`) and the agent (`agent_id`).

The visibility cone is implemented as an OPA rule that filters query results post-hoc, not as a list of permitted ids in the request — agents must not be able to enumerate ids they can't read.

### 3. Generic AI is fed static artifacts

`LLMS.txt` (a text file at the BC root) summarizes the BC's purpose, public capabilities, and integration points. A public OpenAPI spec (`openapi-public.yaml`) lists endpoints discoverable without authentication.

Generic AI never sees per-tenant data. If a generic agent needs tenant data, it must transition to the personalized path with a user's consent.

## Consequences

**Positive:**
- AI agents have a typed interface, not a free-form prompt that has to parse natural language.
- The visibility cone enforces the principle "agents see what users see" mechanically, not by trust.
- Static artifacts (LLMS.txt) make the BC discoverable to any agent without bespoke integration.

**Negative:**
- MCP runtime is one more component to deploy. Mitigation: it runs in the same container as the BC for the exercise.
- Visibility cone post-filtering is more expensive than pre-filtering (the BC may load rows that are then dropped). Mitigation: the OPA rule pushes filters into the SQL `WHERE` clause where possible; the post-filter is a backstop.

## Implementation Reference

- `phase-09-events/mcp/server.go` — MCP server with tool definitions *(planned — Stream B Plan 3)*.
- `phase-08-policies/policies/warehouse.rego` — extended with `visibility_cone` rule *(planned — Stream B Plan 3)*.
- `phase-09-events/LLMS.txt` — Generic AI summary *(planned — Stream B Plan 3)*.
- `lab-2C-ai-native/` — standalone lab covering all three components *(planned — Stream A Plan 5)*.
