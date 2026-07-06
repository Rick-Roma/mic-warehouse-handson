# Phase 07 — Solutions

> ⚠ **Spoiler.** Worked solutions for the two parts and the restitution questions in
> `../README.md`. Open this **only after** your own attempt is green.

## Part 1 — MIC demo login (`auth-overlay.js`)

**🎯 TL;DR**

Reference implementation: [`auth_overlay.expected.js`](./auth_overlay.expected.js). The fetch
wrapper clones `init`, and only for same-origin `/api/*` URLs sets `Authorization: Bearer`
from `sessionStorage` plus `X-Workspace-ID`; `loginDemoUser` POSTs the form-urlencoded
`password` grant to `/iam/oauth/token`, stores `access_token`, and reloads. Both login
buttons call the same function with a different username.

**🧠 Reasoning**

- The wrapper never mutates the caller's `init`: it builds `nextInit` with `Object.assign`
  and a fresh `Headers` object. Mutating shared request options is how overlays break the
  host app.
- The `/api/*` + same-origin guard matters: `/iam/oauth/token` must go out **without** a
  Bearer header (it *produces* the token), and external calls are none of the overlay's business.
- The token lives in `sessionStorage` to make propagation visible in DevTools; this is a
  teaching overlay, not production session handling. The real TSID flow would be an
  Authorization Code redirect, not a password grant.
- Alice and Bob both get in: **authentication does not rank people**, it only identifies
  them. Ranking is Part 2's job.

**🔬 Verification**

- `git diff` touches only `mic-integration/auth-overlay.js`.
- After restarting the facade: Articoli fails with `401` before login, loads after either login.
- DevTools Network: requests carry `Authorization` and `X-Workspace-ID`; responses carry
  `X-Strangler-Route: warehouse-bc-auth`, `X-TS-ID` (a different value for Alice and Bob),
  `X-Workspace-ID`.

## Part 2 — The first policy (`warehouse.rego`)

**🎯 TL;DR**

Reference implementation: [`warehouse.expected.rego`](./warehouse.expected.rego).
Two `allow` rules: `article:read` for any input whose principal has a kind, and
`article:create` when `principal_id` (email for users, service id for M2M, resolved by a
helper) is in `article_creators`. Everything else — including a missing principal — falls
through to `default allow := false`.

**🧠 Reasoning**

- **Deny by default is one literal line**: `default allow := false`. In Rego you do not
  write the deny cases at all — you enumerate what is allowed and the default catches the
  rest, including the "no identity" case (no rule can match an input without a principal).
  An authorization policy that fails open turns every future refactor into a security
  incident; you met the same posture in this phase already: the auth checklist fails closed,
  and in Phase 06bis the facade's unknown mode falls back to the monolith.
- The principal is the *identity*, not the token mechanics: email for a person, service id
  for a machine (`principal_id` branches on `kind`). Scopes stay out of it on purpose — they
  are technical token information, not business permissions (that was the Phase 07 auth lesson).
- The Go side (`Can` + `policies/policy.go`) is deliberately thin and given: it translates
  the `AuthContext` into the input document and relays the verdict. The rules live in one
  file, in the language the platform's policy engine speaks — that is the point.

**🔬 Verification**

- `TestCan` green (the table is the specification, exercised through `Can`); whole suite
  green; `git diff` touches only `policies/warehouse.rego`.
- Live: Alice `201` on create (and the article is in **both** stores with the same id, via
  the Phase 04 dual-write); Bob `403` on create, `200` on read; `svc-orders` `201` (M2M).

## Restitution questions

### Q1 — Why is the initial `401` useful in the teaching path?

Because it separates two problems that production incidents also separate: **routing** works
(the facade and adapter deliver the request) while **identity** is missing. Seeing the broken
state first makes the repair observable: the diff between "401" and "list loads" is exactly
the token propagation you added, nothing else. Part 2 repeats the same move one level up:
Alice's `403` before the policy exists makes the authorization gap observable too.

### Q2 — Why propagate the user's token instead of minting an M2M token in the adapter?

Because the caller is a *user session*, and the BC's audit trail, `X-TS-ID`, and the policy
you just wrote must see the real principal. An adapter-minted M2M token would make every
request look like `svc-*` — and with Part 2 in place it would be worse than an audit smell:
**Bob could create articles**, because the policy would see `svc-orders` (on the creators
list) instead of Bob. Authorization is only as good as the identity it receives.

### Q3 — `401`, `403`, `404`: which question does each answer?

- `401` — *who are you?* No token, expired, bad signature, disallowed client. You met it
  before login.
- `403` — *I know you, and no.* Authenticated, but the policy denies the action. You met it
  as Bob (and as Alice, before writing the policy).
- `404` — *you are in, it does not exist.* With a valid token, a missing article is a data
  answer, not a security one.

Reading them precisely is operational skill: each code points to a different layer, so each
sends you debugging a different file.

### Q4 — Why is deny-by-default the only safe default for a policy?

Because the failure modes are asymmetric: a policy that wrongly denies produces a support
ticket; a policy that wrongly allows produces an incident (and an audit problem you may
discover months later). Defaults decide what happens in the cases nobody thought about, so
the default must be the harmless failure. You already met the posture twice today: the claim
checklist fails closed, and the facade's unknown mode falls back to the monolith.

### Q5 — Your rules are already Rego: what is left for Phase 08 to change?

The *home* of the rules, not the rules. Today `warehouse.rego` is embedded in the BC binary:
changing who may create means rebuilding and redeploying the service. In Phase 08 the same
Rego is served by a policy engine outside the BC: versioned, auditable, testable on its own,
changeable without touching the service, and uniform across every BC of the platform. Same
language, same inputs (identity, action, resource), same verdict — different lifecycle.

## Stretch notes

- **IAM mock direct:** the BC validates tokens it did not issue because the mock publishes
  its public key at `/.well-known/jwks.json` and the BC verifies the RS512 signature against
  it — asymmetric trust, no shared secret.
- **Be a machine:** `svc-orders` creates because the *service identity* is on the creators
  list; `X-TS-ID: svc-orders` shows the audit trail records the machine, not a person.
- **Promote Bob:** one line in `article_creators` flips his `403` to `201` — and the fact
  that this required a rebuild is exactly the pain Phase 08 removes.
