# Return inference qualification — technical cycle CP11–20

## Baselines and corrections

Phase-one baseline: a8d9643f64aeb4ae4c3e746710cf6fe80d76dca5. Final combined return candidate: 9ab653c8437299309e8eb86c8fab814efe7f830f.

- CP11: capture implicit expression-bodied arrow returns. [49699181903](https://github.com/SamDevlab/gographctx/actions/runs/49699181903), original 5/8, candidate 8/8; 14 packages and vet passed.
- CP12: expanded JS/TS diagnostics exposed an unawaited-async regression in the initial candidate and pre-existing nullish/lexical shadowing issues. [49699528554](https://github.com/SamDevlab/gographctx/actions/runs/49699528554). This was a diagnostic rather than a full-pass assertion.
- CP13: restrict new concise inference to synchronous functions. [49699746683](https://github.com/SamDevlab/gographctx/actions/runs/49699746683), Linux/Windows/macOS all passed format, gated tests, short race, vet and build. Async block inference and awaited concise inference remain separate limitations.
- CP14: retain explicit bare and null return statements in parser metadata. [49699861674](https://github.com/SamDevlab/gographctx/actions/runs/49699861674), original 6/10, candidate 10/10, all 14 short packages and vet pass. Conservative when branches are not statically narrowed.
- CP15: local Node 22.16.0 independent runtime oracle: 24/24 concrete observations, synthetic fixtures only, including both outcomes of the nullish branches.
- CP16: combined parser regression and labeled upstream benchmark [49700197518](https://github.com/SamDevlab/gographctx/actions/runs/49700197518), job 153095357994, SUCCESS. All gating fixtures pass, 14/14 short-race packages, gofmt, vet, build. Existing 12 labeled benchmark fixtures have reported 100% precision and recall on 95 annotated edges total. Other unresolved call sites exist. This is not global accuracy.
- CP17–19: same workflow, three pinned corpora, exact record-level multiset comparisons; 3/3 success. Repeated baseline also matched. Express 142 files/9661 calls/2054 edges, Axios 164/6205/2352, Lodash 26/17347/2578. Total 332 files, 33213 callsites, 6984 edges, no added or removed records and no parse errors. No global precision or 70% issue coverage claim.
- CP20: this report.

## Remaining limitations

Final combined diagnostic reports 7/10 expected outcomes: async block called without await, awaited concise async function, and function parameter shadowing an imported factory still differ from runtime expectations. These are explicitly diagnostic and not passed tests. Synchronous arrow correction alone was qualified across three OSes; combined nullish+arrow candidate has Linux race/build and real-corpus evidence only. Prolonged fuzz/stress and independent review were not performed. No upstream PR changed. All these changes are AI-assisted laboratory candidates.

## Reproduction

Use Go 1.25 at the exact combined commit; run `go test -v -count=1 -run '^TestLab(ConciseArrowReturn|ArrowSafetyMatrix|NullishReturnBranches|CJSNonidentifierDefaultGuard|ObjectDefaultPrecision)$' ./internal/resolver/lang`, then `go test -short -race -count=1 ./...` and `go vet ./...`. For graph comparisons use `.github/workflows/lab-combined-returns.yml` and the pinned SHA matrix. For the labeled fixture results run `go test -v -count=1 -run 'Test(CrossLanguageRecallAndPrecision|RealWorldRecallAbove80AndLowFalsePositives)$' ./internal/bench`. The diagnostic safety test intentionally gates only explicitly supported paths; inspect printed match=false cases separately. Do not treat all logged diagnostics as assertions.
