# CP356–365 — Express/CommonJS precision-first contribution plan

Target: upstream issue https://github.com/roshankumar0036singh/gographctx/issues/42. Upstream asks for >=70% resolution coverage, without precision regressions. This is a target, not a predicted result. The existing PR #56 is a partial precision correction and stays separate. On 2026-12-15 another contributor asked to investigate direct member calls on literal local require() expressions; exclude that scope unless explicitly coordinated with maintainers. Do not duplicate PR #56 or that contributor's work.

## Baseline and limits

Pin staging 451aa6ab03952e262f7e241353c9dbacc0d7d8f0, Express v5.1.0 commit previously used in PR #56 (resolve and record full SHA), build flags and tool versions. The previous PR reports 142 files, 9661 call sites, 362 strong call edges, 47.2704% coverage on its measured corpus. The issue reports 10045 call sites and 48.7%; denominators differ, so compare paired measurements, not these percentages as though they were identical.

## Work packages and closure

| CP | Deliverable | Required evidence |
|---|---|---|
| 356 | Scope and ownership | Existing issue, PR, contributor overlap and acceptance criteria recorded (this file). |
| 357 | Reproducible baseline | Pin source and build; rerun original staging and #56 separately; export aggregate denominator, tiers, unresolved groups and strong edges. |
| 358 | Defect selection | Examine a narrowly scoped middleware/callback or receiver-type case not covered by #56 or the other contributor; verify upstream edge semantics. Reject if no defect can be demonstrated. |
| 359 | Minimal failing fixture | One deterministic regression plus negative cases, exact expected graph edges; callback references must not be invented as direct calls. |
| 360 | Minimal implementation | Resolve only statically provable targets; unknown and dynamic cases keep existing conservative tiers. No coverage-count tricks. |
| 361 | Correctness gate | Parser, resolver, recall tests and negative fixtures pass, no known false strong edges. |
| 362 | Paired Express evaluation | Same corpus and denominator; report changes in call tiers and strong edges, investigate every newly promoted target with explicit evidence. |
| 363 | Independent fixture | Separate annotated CommonJS project or synthetic corpus prepared before scoring; record scope and limitations; no tuning on evaluation set. |
| 364 | Cross-platform qualification | gofmt, go vet, build, short tests and relevant race tests; Linux/Windows where available. |
| 365 | Decision | Submit at most one focused contribution if reproduction and precision gates pass and no competing work; otherwise retain lab evidence and close the cycle with NO-GO. Do not claim issue #42 closed unless all upstream acceptance criteria are met. |

Stop rules: existing competing solution, upstream policy restriction, irreproducible bug, unsupported edge semantics, failed precision gate, or no independent evidence. No financial or PR-count target. No edits to existing PRs or production in this plan. No unsolicited review comments.
