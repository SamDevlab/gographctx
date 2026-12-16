# CommonJS precision qualification — technical cycle, CP01–10

## Scope and decision

This report evaluates two conservative changes built on the submitted PR #56 head `f74a3d0962a628e9e24027e77cefb8b36b971aa5`. No change was made to the existing upstream PR. The work is an AI-assisted laboratory experiment, not an independent maintainer review.

1. Check the count of explicit whole-module CommonJS assignments even if none has an identifier on its right-hand side.
2. Record literal object exports and abstain from treating the object itself as an exported callable, while preserving member and destructured imports.

These changes do not implement flow-sensitive last-assignment inference or general object-return inference. The first guard deliberately abstains on some determinable last assignments, so its improvement is conservative precision, not unconditional recall.

## Exact evidence

| Experiment | Baseline | Candidate | Evidence |
| --- | ---: | ---: | --- |
| Multiple assignment diagnostic | 4/8 | 8/8 | [49694833830](https://github.com/SamDevlab/gographctx/actions/runs/49694833830) |
| Object default diagnostic | 5/7 | 7/7 | [49696297019](https://github.com/SamDevlab/gographctx/actions/runs/49696297019) |
| Go short package regression | — | 14/14 (both changes separately) | same runs |
| Reference Node runtime (object fixtures) | — | 7/7 observations matched | Node 22.16.0, local independent execution |
| Complete canonical records, first guard | — | zero differences | [49696110535](https://github.com/SamDevlab/gographctx/actions/runs/49696110535) |
| Complete canonical records, combined guards | — | zero differences | [49696882763](https://github.com/SamDevlab/gographctx/actions/runs/49696882763), corpus jobs only |

Combined candidate source qualification branch: [lab/technical-cycle-cp07-10-qualification](https://github.com/SamDevlab/gographctx/tree/lab/technical-cycle-cp07-10-qualification). Source/test commit `a8d9643f64aeb4ae4c3e746710cf6fe80d76dca5` fixes formatting after first cross-platform run stopped at gofmt. No logical code changes in the formatting commit. The cross-platform rerun [49697036945](https://github.com/SamDevlab/gographctx/actions/runs/49697036945) completed successfully: all three platform jobs (Linux, macOS, Windows) passed gofmt, the short suite with race detector, go vet, and build; all three corpus jobs passed. The prolonged stress/fuzz suite was not run.

## Real corpus comparison

Each corpus was cloned at a fixed Git commit. Baseline, repeated baseline and candidate ran at the same path with force reindex. Each complete edge and callsite was serialized as JSON, sorted and compared as a multiset. All first-guard and combined-guard comparisons found zero additions and removals. The repeated baseline also found zero differences. Parse errors: zero.

| Corpus | SHA | Files | Callsites | Edges | Coverage |
| --- | --- | ---: | ---: | ---: | ---: |
| Express 5.1.0 | cd7d4397c398a3f3ecadeaf9ef6ac1377bd414c4 | 142 | 9,661 | 2,054 | 47.2704% |
| Axios 1.7.9 | b2cb45d5a533a5465c99559b16987e4d5fc08cbc | 164 | 6,205 | 2,352 | 26.1837% |
| Lodash 4.17.21 | f299b52f39486275a9e6483b60a410e06520c538 | 26 | 17,347 | 2,578 | 21.7294% |
| Total | — | 332 | 33,213 | 6,984 | — |

These are 40,197 distinct baseline records per comparison, not independent labeled accuracy examples. The matching records prove no observed record-level regression in these three corpora, not correctness of every pre-existing edge. The GitHub Actions artifacts contain the full comparison evidence.

## Reproduction

Use Go 1.25 and the exact candidate commit in a disposable checkout. Run:

```sh
go test -v -count=1 -run '^TestLab(CJSNonidentifierDefaultGuard|ObjectDefaultPrecision)$' ./internal/resolver/lang
go test -short -count=1 ./...
go vet ./...
```

For canonical comparisons, follow `.github/workflows/lab-technical-cycle-combined.yml`. The test `TestLabCanonicalGraph` requires `LAB_CORPUS` and `LAB_OUTPUT`; it otherwise skips. The workflow swaps the exact baseline parser/resolver source into a disposable runner, captures two baseline graphs, restores candidate files, captures the candidate graph and compares multiset records. The jobs intentionally do not treat equality as a global precision oracle.

## Remaining gates

- Cross-platform short/race, format, vet and build gates passed. Independent human review is still required before changing upstream PRs.
- Check any real review feedback before altering PR #56; the PR remains unchanged.
- Full stress/fuzz suite is not qualified by short/race.
- A factory returning an object literal (as opposed to exporting the literal directly) is still a separate unresolved inference problem.
- No proof of the issue #42 global 70% coverage target. Do not claim a merge or new contribution.
