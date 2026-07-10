# Phase 11 — Solutions

>
> ⚠️ **Spoiler warning.** Open this only after your own suite is green (or
> after honestly timing out on a task). Use it as a checklist, not a copy
> source: the value of the phase is deciding the tool contracts yourself.

Reference files, each a full replacement for its starter:

- [`tools_list.expected.go.txt`](./tools_list.expected.go.txt) — Task 1
- [`tools_create.expected.go.txt`](./tools_create.expected.go.txt) — Task 2
- [`tools_adjust.expected.go.txt`](./tools_adjust.expected.go.txt) — flex

## Task 1 — `list_articles`

**TL;DR.** Fetch everything from `GET /articles`, filter in the handler
(case-insensitive `strings.Contains` on SKU and name), cap at `Limit` with 20
as the default for 0, return `Count` plus the slice.

**Reasoning.** The BC endpoint is deliberately unfiltered, so the shaping
happens in the tool: the agent asks conversational questions ("anything about
bolts?") and must get a bounded, relevant answer, not the whole catalogue
dumped into its context. The default cap matters more than it looks: without
it, one innocent "what do we have?" pulls every article into the
conversation. The descriptions state the defaults explicitly ("omitted or 0
means the default of 20") because the agent cannot read your handler: the
schema text is all it has.

**Verification.** Suite green; then ask the agent for articles matching a
word and watch it pick `query` on its own. Ask "list everything" and check it
still gets at most 20.

## Task 2 — `create_article`

**TL;DR.** Validate SKU and name locally, default currency to EUR, POST the
BC's `CreateArticleRequest` shape without an id, map `403` to an error naming
the policy and `400` to the BC's message, return the persisted article.

**Reasoning.** Three decisions carry the lesson. **No id in the request:**
the system of record mints it (Phase 04's dual-write, legacy first), and the
minted id coming back proves the write went through the whole chain.
**Local validation:** an obviously incomplete article should fail fast with a
message naming the missing field, not burn a round-trip to the BC.
**The 403 mapping:** a policy denial is a decision, not a malfunction; the
error text says so, and names `policies/warehouse.rego`, so the agent explains
the refusal to the user instead of retrying. The description says CREATES and
"permanent side effect" in plain words: write tools must be unmistakable,
because the model decides on its own when to call them.

**Verification.** Suite green; agent creates an article from a price given in
euros (it converts to cents because the schema says integer cents); Adminer
shows the same id in `mic.business_data` and `warehouse_db.articles`.

## Flex — `adjust_inventory`

**TL;DR.** Validate article id and location locally, POST
`location_code`/`delta`/`reason` to
`/articles/{id}/inventory/adjust`, map `404` to an error suggesting
`list_articles`, return the updated article.

**Reasoning.** Same pattern a third time, with one nuance: `delta` is signed,
and the description gives an example in each direction because "adjust by 5"
in a conversation is ambiguous in a way an integer field cannot resolve by
itself. `reason` exists for the audit trail, and saying so in the schema makes
agents pass meaningful values instead of placeholders.

**Verification.** Suite green; ask the agent to remove a few units from an
article "because damaged" and check the reason it passes.

## The restitution questions

**Q1.** In the BC: the Rego policy in `policies/warehouse.rego`, written in
Phase 07 (`middleware.Can` only translates the AuthContext into the policy's
input document). The granting line is `"svc-warehouse-agent"` in
`article_creators`. Keeping
the decision in the BC means every path — UI, service, agent — hits the same
rule; a check inside the MCP server would be a second authorization system
that the next caller bypasses.

**Q2.** The model reads them, at call time, to decide whether and how to use
the tool. Nothing breaks at compile time: vague descriptions break the
*conversation*, silently, as wrong or missing calls. That is why the tests
cannot check them and the agent-in-the-loop step exists.

**Q3.** A Bearer token from the `client_credentials` grant and ordinary HTTP:
Phase 07's machinery. The BC cannot tell an agent from any other service, and
that is the design working, not a gap: no special door was added for AI.

**Q4.** The agent reads them. An error that names the failing id and the tool
that can recover it ("list_articles shows the ids that do") lets the agent
correct itself in the next step; "failed" leaves it guessing or hallucinating.
Error text is part of the tool contract.

**Q5.** The agent acted as itself (`svc-warehouse-agent`), with one global
power list. Production needs the agent to act **on behalf of a user** (the
acting-for claim), permissions scoped to that user's visibility (ADR-018's
cones), an audit trail distinguishing "the agent did it" from "Alice did it
through the agent", and human confirmation on writes.
