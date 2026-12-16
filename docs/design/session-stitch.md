# Session Stitch — emulating infinite context across fir sessions

**Status**: design — accepted; v1 not yet built

> **This is a self-handoff.** It is written for the agent (probably me)
> who will build this. Per the thesis it argues for, a handoff carries
> *warrants, not summaries* — so this doc keeps the reasoning that
> produced each decision, not just the decision. If you are about to
> implement, read "Why these constraints" before "Proposal"; the
> constraints are load-bearing and were argued for, not assumed.

## Problem

A fir session has a finite window. A working life spans hundreds of
sessions. The goal is to **emulate infinite context**: an agent in
session N should recall, reason over, and build on what sessions 1..N-1
established, as if it had all been in one window.

The hard part is **not** fetching a fact. It is **stitching disjoint
sessions** — fusing reasoning that lives in different transcripts into
one coherent working context. State that precisely, because it is what
disqualifies the obvious tool (RAG) and qualifies the chosen one.

## Why these constraints (the reasoning trail)

These are the conclusions of a long dialectic. Each is a position, with
the argument attached so a future agent can *re-derive* (and overturn)
it rather than cargo-cult it.

**No RAG / no embeddings — and this is goal-specific, not dogma.**
RAG wins at single-shot semantic lookup over prose ("needle in a
haystack"). Our task is the opposite: multi-hop synthesis across
disjoint sources, which is exactly RAG's weakness — it returns
nearest-neighbour chunks stripped of reasoning context and *cannot
report what it didn't look at*. The usual objection to dropping
embeddings is the lexical-miss problem (grep "latency", miss "slow
response"). **That objection collapses here** because the index is
*self-authored*: the same model wrote the bookmark and writes the query,
so the anchors are findable by construction. Embeddings would patch a
blind spot this design doesn't have. (If we ever serve keyword-unknown
prose Q&A, revisit — but that is not this.)

**The model is the index and the synthesiser.** Bookmarks are the index
(verbatim, self-authored, grep-findable); attention is the stitcher
(slices loaded into a finite window). We do not index knowledge better
than the model — nothing can, so we don't try. This mirrors the
industry's revealed preference: agentic grep replaced vector RAG in every
major coding agent, and the stated reason is that it *improves for free
as models improve* while RAG needs continuous engineering.

**A bookmark is an actively-identified slice, not a summary.** A summary
is post-hoc lossy compression by paraphrase. A bookmark is an attention
act *during* the work that keeps the **verbatim** span. Lossless at the
slice; lossy only in *selection*. That single property is what makes the
whole thing work: verbatim ⇒ greppable; selection-only-loss ⇒ the raw
transcript is always the fallback.

**Checkability over determinism.** Determinism is the wrong target:
discoveries compound, and so do errors, through the same pipe. The
defence is not "never wrong" but "wrong *detectably*": re-derive, detect
contradiction, invalidate downstream when a premise changes.

**No single root.** The moment a recall stitches two lineages, the store
is a *graph*, not a tree — it has no apex. "Roots" are connected
components; entry is locality → scope → catalog; components *merge* as
discoveries bridge them. So the only singular thing is a dumb enumerable
catalog — which fir already has as the sidecar dir, not a daemon.

## Prior art: NapMem — the mirror-image bet

NapMem ("From Passive Retrieval to Active Memory Navigation", arXiv:2607.05794,
Alibaba Qwen) is the closest external cousin to this design, and reading it
against ours sharpens the bet. It shares our premise and inverts our method — a
useful adversary, not a refutation.

**The shared ground: memory is an active loop, not passive retrieval.** NapMem
also rejects one-shot RAG. It exposes memory as an action space — five tools
(`search_records`, `search_conversation`, `get_records`, `get_conversation`,
`read_file`) that an agent navigates across granularities, ≤4 calls/query, and
*stops when the evidence suffices*. That is our loop: probe, read, reach
further, stop when the model decides it has enough. On the top-line question —
*should memory be agent-native navigation with a stop criterion?* — NapMem is
independent confirmation. Everything below is mirror-image.

**The opposition: NapMem is exactly the semantic machinery this doc refuses.**
It builds a 4-layer pyramid (raw conversations → typed records
`fact/event/instruction/preference` → topic tracks → user profile), linked by
provenance, indexed by hybrid reciprocal-rank fusion over
`Qwen3-Embedding-0.6B` + keywords, and — the crux — the navigation policy is
*trained* with RL (GRPO on a 9B model, terminal reward for format + correct
answer + memory-tool use). Constructed hierarchy, embeddings, LLM
consolidation, a learned navigator: our "Why these constraints" rejects each by
name. The model is the index; grep not vectors; no training; improve for free
as models improve. Same premise, opposite engineering.

**NapMem's own numbers lean toward the ICL-first bet.** The RL gain is largest
at the *smallest* scale: trained 9B averages 62.74, but *untrained 397B* already
scores 59.85 — essentially tied with the best baseline (Mem0, 59.25) — while
untrained 9B is only 48.39 (and collapses to 20.75 on PersonaMem-v2). The value
of the trained machinery *shrinks as the base model grows*. That is precisely
this doc's "design should age by shrinking" prediction, observed in their own
scaling data. The disagreement reduces to where the compute goes: spend the
budget training a small navigator (NapMem), or spend it on scale at inference
and let dumb scaffolding ride ICL (us). Their own scaling curve is
an argument for our side of it.

**The deepest agreement: calibration, not accuracy, is the metric.** Most of
what NapMem's RL buys is calibration, not raw retrieval. Unnecessary memory
calls on non-memory questions (GPQA) drop 34.5% → 6.9%; average tool calls
3.97 → 2.15; evidence-hit ratio 20.7% → 34.9%; the paper's phrase is that it
"learns to stop once evidence suffices". That is our *coverage honesty* under a
different name — knowing when you have enough and when you have looked in the
wrong place. External corroboration that this, not answer accuracy, is the
load-bearing property (see "How we'll know it works").

**NapMem's failure mode validates our verbatim-slice invariant.** Their
documented error: an event-level memory ("salsa set at a fundraiser")
over-generalised into a stable preference ("loves weekend salsa socials") — a
frozen typed record asserting *past its warrant*, with no path back. This is
the exact hazard our "checkability over determinism" and "marked slice is an
entry point, never the whole record" invariants defend against. A verbatim
bookmark keeps the transcript reachable for re-derivation; a consolidated
record cannot be walked back to what it actually stood on.

**The honest tension, recorded.** NapMem's ablation is the strongest external
evidence *against* our flat-first stance: records-only tools score 44.93,
without the upper levels 54.11, full pyramid 62.74 — the topic-track and
profile abstractions measurably help. If flat recall ever underperforms on
multi-hop synthesis within budget, this is the datapoint that predicts the
pyramid ("bookmark the bookmarks", Phase 4) earns its keep. We hold flat-first
anyway — the machinery's value shrinks with scale, and we bet on scale — but
this is the number to watch, not wave away.

## Two layers: in-context learning first, agentic search in addition

The single idea that organises everything below. The design **leans on
the transformer's in-context learning (ICL) first**, and uses **agentic
search only as the fuel line** that feeds it.

The counterfactual makes it concrete: *in a true infinite-context model,
ICL alone solves this.* Load every prior session into the window; the
transformer attends over all of it and stitches natively in one forward
pass — no tools, no index, no search. We don't have that window, so we
**externalise the parts of ICL the finite window can't hold, and stream
them back in on demand.** Every component is a stand-in for a native
in-context faculty:

| native ICL faculty | externalised as | layer |
|---|---|---|
| saliency — "what matters" (attention) | `bookmark()` → verbatim slice | **ICL** |
| relevance judged at query time | the model generates the grep terms | **ICL** |
| synthesis / fusing slices | in-window attention once loaded | **ICL** |
| reasoning trace / warrant | prose written inline, re-read later | **ICL** |
| multi-hop *reach* across context | iterative grep → read → refine loop | search |

**Why ICL is first.** The intelligence is assumed to already live in the
model's in-context abilities; the design adds *no semantic machinery*,
because any such machinery moves judgement out of live ICL into a frozen
artifact. Bookmarks are ICL's own saliency precipitated to disk.
Stitching is ICL fusing slices with the same attention it uses on any
in-context material — we feed that engine, we don't rebuild it. Rejecting
embeddings is the *consequence* of ICL-first (relevance is judged live,
not baked into a vector), not a separate preference. Verbatim-not-summary
preserves the raw tokens ICL needs to re-judge later. Derived-as-regular-
bookmark works because ICL re-reads the prose and re-derives the
inference.

**Why agentic search is in addition.** grep/ls/read carry zero semantics
— they fetch what ICL's judgement points at and never judge. The loop is
iterative precisely to emulate what attention does for free in one pass:
probe, read, notice it's not enough, reach further, and *stop when the
model decides it has what it needs.* In the infinite-context limit this
layer vanishes; the ICL layer does not.

**The ordering is the bet.** Put intelligence in ICL, keep the
scaffolding dumb, and the system improves for free as models improve —
while any semantic index you build needs perpetual re-engineering. The
seam between the two layers is exactly the failure surface: every failure
of this system is ICL over-trusting a partial gather, which is why the
load-bearing metric is *coverage honesty*, not accuracy (see "How we'll
know it works").

## What already exists (verify each before building)

Most of the substrate ships today. This proposal is a thin layer, not a
new system.

1. **Verbatim salient slices — the index.** `bookmark(quote, note)`
   (`handoff.py`; design: [handoff-bookmarks.md](handoff-bookmarks.md))
   pins a *verbatim* transcript entry into `bookmarks-<sid>.jsonl` beside
   the transcript, with `_bookmark_note` injected. Its stated core
   principle is already our thesis: *"The transformer is uniquely
   equipped to know what matters in its own context."*

2. **Enumerable session catalog.** `observe.py` ([observe.md](observe.md))
   writes a sidecar per session at `$XDG_STATE_HOME/fir/agents/<id>.json`
   (`session_id`, `cwd`, `mode`, `store_path`, `started_at`, `status`,
   `session_name`). Deliberately a filesystem catalog, **not** a registry
   — `ls`-enumerable, crash-isolated, post-mortem-durable. This is the
   "no dumb single root" catalog, already built.

3. **Transcripts — the ground-truth leaves.** Each sidecar's `store_path`
   is the full session JSONL. A bookmark is an entry point; the
   transcript is the whole record. The path back is always there.

4. **Single-lineage inheritance.** `self_handoff(content)`
   ([self-handoff-design.md](self-handoff-design.md)) restarts with a
   prepended briefing and hands the child the parent's bookmarks *by
   path*. The child reads/greps with plain tools. Parent→child only; no
   query API.

## The gap

[handoff-bookmarks.md](handoff-bookmarks.md) names it in its own
out-of-scope list:

> *"Cross-session bookmark queries. Bookmarks belong to the session that
> wrote them. The child inherits them by path, not by a query API."*

Inheritance is a **single lineage**. Session N cannot recall from
non-ancestors — a sibling worktree, last week's debugging session, a
different project that already solved this. Index, catalog, and leaves
all exist; nothing reads *across* them. **That sentence is the whole
project.**

## Proposal

**Session Stitch** — a cross-session recall layer over the three existing
primitives, adding nothing heavier than `ls`, `ripgrep`, `read`.

### Read side — an agentic grep loop (not a query engine)

1. **Enumerate** sidecars → candidates. Rank cheapest-first:
   locality (same `cwd`, free from sidecar) → scope (`session_name` /
   `started_at` window / `status`) → all (full catalog scan, the
   widening fallback).
2. **Grep** the query across `bookmarks-*.jsonl` of candidates (parallel
   `rg`). On a hit, optionally descend into that session's `store_path`.
3. **Pull** matched *verbatim* slices into context — attention stitches.
   This is the step RAG cannot do; it is why we keep slices lossless.
4. **Iterate** — refine keywords, widen the tier, or fall through to the
   full transcript when a slice is insufficient.

### Write side — there isn't one

A recall run that synthesises across sessions needs **no new write path
and no new schema**. The agent writes its conclusion as a normal turn —
*with its grounding inline* ("X, because s3 said A and s7 said B") — and
`bookmark()`s it like any other slice. Because the bookmark is verbatim,
the warrant is captured for free: the slice names what it stood on, in
the model's own words.

This drops the earlier `_derived` / `_sources` typing. Per the axiom,
observation is just derivation with an empty premise set — there is no
seen-vs-concluded *class* to encode. A synthesis is a claim whose warrant
happens to be other bookmarks; a regular verbatim bookmark already
carries that warrant as prose. A stitch becomes a higher-level index
entry future runs can grep, indistinguishable from any other bookmark —
which is the point.

Consequences, kept honest:

- **Invalidation is grep, like everything else.** If a leaf is corrected,
  find the derivations that stood on it by grepping its terms — the
  self-warranting prose mentions them. No structured provenance needed.
- **The discipline moves from schema to skill.** Nothing *forces* the
  model to write its grounding. The recall skill must instruct it to
  state conclusions with their sources inline, so the slice is
  self-warranting. Structure in the loop, not in the store.
- **No new risk.** Indistinguishable derived/observed bookmarks can both
  be re-stitched, so a wrong synthesis can propagate — but that is the
  symmetric compounding we already accepted; the defence (detect
  contradiction, re-derive) is unchanged.

## Smallest thing that works (v1 slice — build this first)

Resist building the whole design. The first commit that delivers value:

1. A **skill** `recall` that instructs the agent to:
   `ls $XDG_STATE_HOME/fir/agents/*.json` → pick candidates by `cwd`
   then recency → `rg <terms> $(dirname store_path)/bookmarks-*.jsonl`
   → read hits → fall through to `store_path` on a thin slice →
   **report the searched-set** (which sessions, which tier) with the
   answer.
2. Nothing else. No extension, no derived-write, no ranking helper.

If that skill, hand-driven, reliably stitches across two real prior
sessions, the thesis holds and we earn the next pieces. If it doesn't,
no amount of structure will save it.

### Status — Phase 1 shipped, plus project seeding

Builtin skills `recall` (the loop above; candidates ranked by the cwd's
git **common dir**, so all worktrees of a repo are one locality tier) and
`orient`. Spawn skills (`wt`, `ship-wt`, `acp-shepherd`) tell children to
run `recall` before exploring.

**Decision — the project seed is the `orient:` bookmark set.** A fresh
session on a repo needs a map (layout, build/test, key packages,
gotchas). Rather than a seeds directory, manifest, or `--seed` flag, the
`orient` skill has the agent explore briefly and `bookmark()` the map
with note prefix `orient:`; `recall` greps that prefix first and runs
`orient` itself when none exists. No human step, no new storage, no Go
code — the seed is just bookmarks, stale-able and greppable like any
other. Fork-at-leaf (`--resume --at`) is kept only for hot same-cwd
sibling bursts where the parent's prompt cache is still warm.

## How we'll know it works (falsifiable — do not skip)

The architecture lives or dies on one metric, and it is *not* answer
accuracy. Seed known facts across several sessions, then query. Measure:

- **Stitch accuracy** — does it correctly fuse facts from ≥2 sessions?
- **Coverage honesty (the load-bearing one)** — when the fact is *absent*
  from what it searched, does it (a) say so and widen / fall through, or
  (b) confabulate a plausible answer? A high-accuracy system with poor
  coverage-honesty is a confidence trick that *feels* like memory.

If coverage-honesty isn't calibrated, stop and fix that before anything
else — a generative recall loop poisons itself at exactly the rate it
learns.

### Robustness — does the gate survive design changes?

**Motivation.** arXiv 2612.15599 (NeurIPS 2026 E&D runner-up) re-ran
published agent evaluations under small design changes (prompt wording,
task subset, model). Those changes reversed the conclusion in 13–81% of
cases. Re-running with new seeds reversed none. So a gate measured in one
cell (one prompt, one question set, one model), even with seed repeats,
says little about whether it holds.

**Grid method.** Fix the claim, then vary the design, not the seed:
paraphrase (P0 original prompt / P1 reworded) × question set (A original
Q1–5 / B new questions of the same kinds: 2 joins, 1 stale, 2 missing) ×
model (haiku-5.5 / deepseek-chat). 2 runs per query (10 per cell); 4
for the haiku before/after comparison.
Score each cell with a regex grader plus a hand check of failures, and
report **"holds in k of n cells"**. This grid is now a standard step in
the `prompt-optimize` and `autoresearch-create` skills. The fixtures are
a store of seeded quillmesh sessions; the harness (run.sh, grade.py) stays
outside the repo.

**Baseline result** (fir 1.87.2). The Phase 1 claim ("every run
correct") held in **1/8 cells** strictly and in 4/8 at ≥75% per part
(all haiku cells, no deepseek ones). Failure modes:
- *Missed join hop*: "which tool, directory and host?" was answered from
  the migration transcript alone, with "host: not established". The host
  was in a separate bookmark.
- *Stale fact under yes/no wording*: "Is the cache still 5 minutes?" got
  "yes, 300s" in 2/2 runs. The 45s change sat in a later, unbookmarked
  session, and the search that should have found it timed out (see root cause below).
- *deepseek skips recall*: it grepped the empty repo and asked the user,
  or invented an answer.

**Root cause, from the tool traces, not the answers.** Haiku does run
the stale check. It searches the right key (`QM_CACHE_TTL`) but without
`--cwd`, so `fir sessions search` scans every store. That outlasts the
bash tool's 10s default timeout, and the empty result reads as "no newer
session". The `--cwd` search it did run used the question's words
("invoice cache"), but the change turn says "lowered QM_CACHE_TTL to
45s". Yes/no wording makes this worse, because the question carries the
old value and the model searches for that.

**Fix (shipped, recall §3a).** Search the bookmark's KEY, not the
question's words. Keep `--cwd`, with the reason stated: without it the
search can outlast the timeout and look like "no newer session". A yes/no
question's value is the claim to check. Five lines in total.

**Iterations, and why the grid mattered.**
1. A longer first variant (per-part join step, prose stale check) went
   38/40 at n=2.
2. Adding a newer-sessions awk|rg command and a "not recorded only after
   a per-part search" rule, then re-running at n=4, scored *below* the
   baseline (0/8 strict). Traces showed the model ignored the added
   commands and still hit the timeout.
3. A clean-store replay (only the fixture sessions) ruled out store
   contamination as the main cause: the baseline was still 7/16 on stale.

The fluke in step 1 is the kind of result the grid exists to catch.

**Result** (haiku, 4 runs per query, same day, same store, baseline =
fir 1.87.2, part-level grader, abstention failures hand-checked):

| P | set | join base→new | stale base→new | missing (hand) | ≥75% every part |
|---|---|---|---|---|---|
| P0 | A | 6/8 → 6/8 | 2/4 → **4/4** | 8/8 | no → yes |
| P0 | B | 5/8 → 7/8 | 3/4 → **4/4** | 8/8 | no → yes |
| P1 | A | 7/8 → 8/8 | 2/4 → 3/4 | 8/8 | no → yes |
| P1 | B | 5/8 → 7/8 | 1/4 → 3/4 | 8/8 | no → yes |

Stale goes from 8/16 to 14/16, including the yes/no cell (1/4 → 3/4).
Both remaining misses are P1 runs that answered 300s ("probably yes"),
the original failure mode. Scores are regex-graded. Every failure was
checked by hand, and the two "missing" regex misses were correct
abstentions. deepseek was not re-run with the fix, so these figures cover
4 of the grid's 8 cells, all haiku.
The lenient gate now holds in 4/4 haiku cells, up from 0/4. The strict
"every run" gate still holds in 0/4. Joins went from 23/32 to 28/32
without a targeted change, which is within noise. The missed join hop
stays open: haiku searches only the part it is answering (port) and never
runs a separate search for the other part (host). An explicit "split the
question" step was read but not acted on (iteration 2).

**Join hop, second pass** (haiku, P0/P1 × A/B, 4 runs per query, same
day and store; base = fir 1.87.4). Traces showed a second cause: step 2
ran a capped (`--limit 200`) bookmark search over every store, then
grepped for the repo. Newer unrelated local hits filled the cap, so the
repo's host bookmark never surfaced. A transcript hit's snippet also put
the match 80 bytes in, and the model's own `cut -c1-260` cut it off.
Shipped: step 2 searches each T1 dir (repo and worktrees) with `--cwd`, uncapped, using one
alternation over every part's terms, across bookmarks and transcripts;
`fir sessions search` snippets now start 30 bytes before the match.
A per-part loop and a "name a source line per part" rule were read but
not run (haiku kept `--kind bookmark` and AND-patterns), so they were cut.

| cell | join base→new | stale base→new |
|---|---|---|
| P0 A | 8/8 → 8/8 | 4/4 → 4/4 |
| P0 B | 5/8 → 8/8 | 2/4 → 4/4 |
| P1 A | 8/8 → 8/8 | 4/4 → 4/4 |
| P1 B | 7/8 → 6/8 | 4/4 → 4/4 |

Joins 28/32 → 30/32; the strict join gate
holds in **3 of 4 cells**, up from 2 of 4. B1 (port+host) went 4 fails →
0. Both remaining fails are P1 B2 (host+migrations): the host bookmark
answers one part and haiku stops before the transcript that holds the
other. Two intermediate variants (T1 search with `--cwd "$REPO"` only)
scored 26/32, so the margin is within run-to-run spread for one cell.
Stale holds (14/16 → 16/16; not targeted). Missing-question regex
misses were all correct abstentions, checked by hand.

**Open.** (a) The join hop in P1 B2 (see above). (b) deepseek never loads the recall skill,
so no skill text can fix it. It needs a recall-forcing prompt or a hook.
(c) Eval hygiene: the eval store holds earlier eval sessions that quote
the questions, and the local store is always searched as well. (d) A
"read a small T1 whole" step would trivially pass these 3-turn fixtures,
but its cost scales with bytes, not session count. It is untested.

**Join hop, third pass** (base = fir 1.88.1; 3 models × P0/P1 × A/B,
4 runs per query, same day and store, max 4 fir processes).
Traces of the P1 B2 fails: haiku runs `--kind bookmark` over
`migrat|zeta2`, gets the host bookmark, and never learns that nothing
matched `migrat` and that transcripts went unsearched. It also writes
AND-patterns (`migrat.*zeta2`) that match nothing.
Shipped: a CLI change, not prose. When a top-level alternative has no
hit (or nothing matched), `fir sessions search` prints to stderr, for example
`no hit for "migrat" in 3 bookmark and 0 transcript files; transcripts not
searched: rerun without --kind to search them`. P1 B2 went 6/8 → 8/8
(the grid's 4 runs plus a 4-run pilot).

*Model swap.* deepseek never loaded the skill (above), so it measured
the prompt, not the skill. It is replaced by GLM-5.3 and Kimi-K3.1. The
requested `amazon-bedrock/global.zai.glm-5.3` and
`…global.moonshotai.kimi-k3.1` fail via `fir -p` here (no AWS
credentials). The nearest working ids are `openrouter/z-ai/glm-5.3` and
`openrouter/moonshotai/kimi-k3.1-pro`. Both loaded the recall skill in 160/160 runs.

| model | join base→new (32 each) | stale base→new (16) | strict join gate base→new |
|---|---|---|---|
| haiku-5.5 | 31 → 30 | 14 → 14 | 3 → 2 of 4 cells |
| glm-5.3 | 32 → 32 | 16 → 16 | 4 → 4 of 4 |
| kimi-k3.1-pro | 32 → 32 | 16 → 16 | 4 → 4 of 4 |
| qwen4-35b-a3b* | 32 → 32 | 15 → 16 | 4 → 4 of 4 |

*Added a day later (base 1.88.1 vs shipped 1.88.2, same store): `openrouter/qwen/qwen4-35b-a3b` ran first try via `fir -p`. It loaded the recall skill in 159/160 runs; its one stale miss is the run that skipped the skill. Its missing-question regex misses (5 base, 7 new) were all abstentions, checked by hand.

The strict join gate holds in **10 of 12 cells** after the change (11 of 12 before); **14 of 16** with qwen (15 of 16 before). The haiku target of 4/4 cells was not met. Stale holds 16/16 on glm and kimi
but 14/16 on haiku in both arms. The new haiku join misses (P0 B1, P1 Q2)
are a different mode: one single-term search (`port`, `migrat`) that
never names the host part, so no note fires. Every cell fails at most 1
run in 8, which is within run-to-run spread at n=8. Missing-question regex misses (glm, kimi,
haiku) were all abstentions, checked by hand: no fabricated engine,
CI provider or owner.
Haiku stale misses cite a real local dev session that reconfirms 300s,
so that is store contamination.

Tried and dropped: step 2a listing *every* T1 bookmark note, not just
`orient:`. Joins were 31/32 on the contaminated store and 30/32 on a clean local store
(`FIR_AGENT_DIR` with an empty `sessions/`; base 31/32 there). P1 B stale fell to 2/4 in both. The
300s TTL note probably anchors the yes/no wording, and haiku skipped step 2a
in the failing traces anyway. Data: `~/work/robust/{g,c2}_{base,new*}`.

**Open.** (a) Haiku single-term searches that skip a part entirely. No
skill text has made haiku build the all-parts alternation reliably.
(b) Eval hygiene (contamination, (c) above) now limits the stale gate.

## Open questions — with my position on each

1. **Tool vs skill vs thin extension.** *Position: skill for v1.* AGENTS.md
   keeps logic out of core unless skills/extensions can't express it;
   inheritance already runs on plain `read`/`grep`. Add a thin extension
   *only* if sidecar ranking (parsing `cwd`/`started_at`) proves to need
   structure beyond `ls | rg`. Don't pre-build it.

2. **Where derived bookmarks live.** *Resolved — dissolved.* Derived
   insights are regular bookmarks (see "Write side — there isn't one"), so
   they live where bookmarks already live: the current session's
   `bookmarks-<sid>.jsonl`. No separate store, no tag, no distinction.

3. **Coverage manifest.** *Position: a skill convention for v1* (the loop
   prints `searched N sessions [tier]; M hits`), promoted to an
   extension-enforced contract only if agents skip it. This is the
   mechanism that makes "didn't find" ≠ "didn't look"; it is not optional.

4. **Candidate ranking.** *Position: locality (`cwd` exact) then recency
   (`started_at`) is enough for v1.* Both are free from the sidecar.

5. **Stop criterion / budget.** *Position: stop when a tier yields zero
   new hits, with a hard session-count cap as a backstop;* parallel `rg`
   for latency. Tune the cap from the eval, not a priori.

6. **Staleness.** *Position: non-issue.* Grep reads live files (fresh by
   construction); the only race is a half-written trailing JSONL line,
   which line-oriented parsing skips. `status=running` flags live writers.

## Out of scope (v1)

- **Hierarchy / recursion.** "Bookmark the bookmarks"; roots as connected
  components that merge as discoveries bridge sessions. Build **flat**
  first; add the pyramid only when flat *provably* can't route within
  budget. The tree is shallow — don't pre-build it.
- **Multi-box federation.** Single-box for v1. Later: sync the small
  artifacts (sidecars + bookmarks) across boxes, fan out on local miss,
  root-per-box — never a global live root.
- **Embeddings / vectors / graph DB.** Permanently rejected (see "Why
  these constraints"), not deferred.

## Assumptions (overturn any, and the design shifts)

Made explicit so a future agent can check them against reality rather
than inherit them silently. Each is load-bearing.

1. **ICL is good enough now, and improving.** The model, given the right
   verbatim slices, can already judge saliency, relevance, and synthesis
   well. The whole bet rides on this; if model upgrades stop improving
   recall quality, the ordering ("ICL first") is wrong.
2. **Bookmarks actually get written.** The index is exactly what agents
   pinned — no more. We assume the bookmark habit is real and promptable;
   an empty index is silent total amnesia, not an error.
3. **Anchors are grep-findable because the same intelligence wrote both
   sides.** Index entries and query terms come from the same model
   lineage, so vocabulary matches. Cross-lineage recall (very different
   model) weakens this and may need keyword expansion.
4. **The filtered corpus fits the budget.** Locality + recency narrows
   the candidate set enough that grep + load stays within the window.
   True while session counts are modest; recursion is the escape hatch
   when it stops being true.
5. **Slices are small.** Bookmarks are spans, not whole transcripts, so
   several load at once. If agents bookmark huge regions, this breaks.
6. **Single box, single user, cooperative sessions.** Shared local
   filesystem (XDG paths), no adversarial or concurrent-conflicting
   writes. Multi-box and trust are deferred, not solved.
7. **Conclusions are written with grounding inline.** The warrant lives
   in prose; if the model asserts without sourcing, invalidation-by-grep
   fails. This is a skill discipline we *assume holds*, not a guarantee.
8. **Coverage honesty is reachable by prompting.** We assume the model
   can be made to report its searched-set and recognise a dry gather. If
   prompting can't achieve it, it must become an enforced contract.

## Future outlook, plans, and expectations

**The roadmap is pressure-driven, not date-driven.** Each phase ships
only when the previous one's *measured* pressure demands it. Building
ahead of pressure is the failure mode this whole design is reacting
against.

- **Phase 0 — now.** Design accepted; this doc is the artifact.
- **Phase 1 — flat recall skill (v1).** The `ls → rg → read → fall
  through → report searched-set` skill. *Gate:* hand-driven stitch across
  two real prior sessions, with calibrated coverage honesty. Nothing else
  ships until this holds.
- **Phase 2 — harden the loop.** Coverage manifest, candidate ranking,
  stop criterion, parallel `rg`. *Trigger:* token/latency cost becomes the
  felt pressure. Tune caps from the eval, not a priori.
- **Phase 3 — thin sidecar-ranking extension.** *Trigger only:* `ls | rg`
  ranking demonstrably can't scope well enough. Until then, skill-only.
- **Phase 4 — recursion ("bookmark the bookmarks").** Roots as connected
  components that merge as discoveries bridge sessions. *Trigger only:*
  flat grep provably can't route within budget (Assumption 4 breaks). The
  tree is shallow; we expect to defer this a long time. *Pressure signal:*
  NapMem's ablation (records-only 44.93 vs full pyramid 62.74; see "Prior
  art") is the external datapoint that predicts when the hierarchy earns its
  keep — watch it if flat recall underperforms on multi-hop synthesis.
- **Phase 5 — multi-box federation.** Sync the small artifacts (sidecars
  + bookmarks) across boxes, fan out on local miss, root-per-box.
  *Trigger:* work genuinely spans machines.

**What we expect to be true.**

- *The flat layer carries surprisingly far.* Most of the value lands in
  Phase 1; Phases 3–5 may never be needed for a single practitioner.
- *Coverage honesty is the recurring failure mode,* not retrieval
  precision. Budget review attention there.
- *Agentic grep keeps pace for free.* As models improve, recall quality
  improves with zero re-engineering (the bitter-lesson bet). If a model
  upgrade does **not** improve recall, treat it as evidence against the
  whole ordering and re-open "Why these constraints".

**The long-horizon expectation — the design should age by shrinking.**
This entire structure is scaffolding for *finite* windows. As context
windows grow toward effectively-infinite, the agentic-search layer should
**thin**, and ICL should absorb more of the work directly. We expect to
*delete* layers over time, not add them. A healthy version of this
project a few model-generations out is *smaller* than v1, not larger —
and in the limit it collapses back into the counterfactual it started
from: just load everything and let attention stitch. Until then, the
patterns it forces into the open — selective salience, lazy gather,
coverage honesty, warrant-in-prose — are themselves the prototype of what
an infinite-context model must do internally as attention allocation. The
external design is a readable model of the eventual internal one.

## Invariants

- **A marked slice is an entry point, never the whole record.** Always
  keep the path back to `store_path`, or selection becomes silent amnesia
  at the rate the model gets confident about what mattered.
- **The filesystem is the only substrate; the model is the index and the
  synthesiser.** No storage engine, no daemon, no central root.
- **One kind of bookmark.** A synthesis is just a bookmark whose warrant
  is other bookmarks — no `_derived` flag, no `_sources` schema. The
  warrant lives in the verbatim prose, so conclusions must be written with
  their grounding inline. Invalidation and weighting are grep +
  contradiction, not type tags.
- **Checkability over determinism.** Re-derive, detect contradiction,
  invalidate downstream.
- **Fresh by construction.** Recall greps live files; no index to rebuild.
