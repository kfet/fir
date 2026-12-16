---
builtin: true
name: recall
description: Recall what earlier fir sessions built or decided — search bookmarks, transcripts and sibling repo docs. Use BEFORE you say you lack a tool or capability or do not know how; when the user says "we did/patched/added/built X", "don't you have/know X", "can't you X", "what did we decide about X"; and before exploring a repo you were spawned into. Always reports exactly what was searched.
---

# recall — cross-session memory via `fir sessions` + rg + read

No index, no service. Sessions leave transcripts and bookmarks on disk, in
fir's own store and in any read-only archive stores (other hosts' synced
sessions, configured as `sessionStores`). `fir sessions` reads all of them.
Work cheapest tier first and stop as soon as you have enough.

## 1. Enumerate and rank candidates

```bash
R=$(mktemp -d)   # private scratch; concurrent agents must not share files
fir sessions dirs > $R/stores.tsv      # store  path  readonly  exists — name these in your report
fir sessions list --all > $R/cands.tsv # store  modified  id  msgs  path  cwd  name  first_msg — newest first
HERE=$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null)
```

Rank into tiers (record which tier each hit came from):

- **T1 repo** — `cwd` is this repo or a sibling worktree `<repo>-wt-*`.
  Archive sessions come from other hosts, so match on the path, not with git.
- **T2 recent** — any other session, newest first.
- **T3 all** — the full catalog. Widen only when T1/T2 come up empty.

Skip your own session id.

```bash
# Not in a git repo? Skip T1 entirely (an empty $REPO would match every path).
REPO=${HERE%/.git}
[ -n "$HERE" ] && awk -F'\t' -v r="$REPO" '$6==r || index($6, r"/")==1 || index($6, r"-wt-")==1' $R/cands.tsv > $R/t1.tsv || : > $R/t1.tsv
wc -l < $R/t1.tsv
cut -f6 $R/t1.tsv | sort -u > $R/t1cwds   # repo + worktree dirs
t1() { while read -r d; do fir sessions search "$@" --cwd "$d"; done < $R/t1cwds; }   # search T1 only
```

## 2. Search bookmarks first — `orient:` notes before anything else

`fir sessions search` greps every store, newest first. Each hit is
`store  kind  id  path:line  snippet`. Bookmark search is fast; a transcript
scan of a large archive takes tens of seconds, so narrow it (step 3).

```bash
# a) the repo map, always first (keep T1 hits)
t1 --kind bookmark '"_bookmark_note"\s*:\s*"orient:' | head
# b) then ONE alternation over every part's terms ("which tool, dir and
#    host?" -> 'migrat|goose|tool|dir|host|ssh'), bookmarks AND transcripts
t1 -i 'part1|part2|part3' | head -40                                     # T1
fir sessions search --kind bookmark -i 'part1|part2|part3' --limit 100   # T2
```

Parts often sit in different sessions (port in one, host in another),
some only in an unbookmarked transcript, so the T1 line searches both
kinds; `--cwd` keeps that fast and stops other repos' hits from filling
the cap.

Read a hit at its line: `sed -n '<line>p' <path> | jq -r '._bookmark_note, (.message.content // . | tostring)'`
or `rg -n -i -C0 'term' <path>` — pull the verbatim slice, not a paraphrase.

## 3. Fall through to the transcript when the slice is thin

A bookmark is an entry point; the transcript (`path` in cands.tsv) is the
whole record. If a hit lacks the why/how, `rg -n -i 'term' <path> | head` and
read around the match. No bookmark hit? Search transcripts, narrowest first:
`fir sessions search --kind transcript -i 'terms' --cwd "$REPO"` (one project
dir, every store), then add `--since 720h` without `--cwd`, then everything. Refine terms, widen the tier, iterate — a few rounds,
not dozens. Archive transcripts are read-only: read them, never write there.

## 3a. Check, ground, correct — a bookmark can be stale

A bookmark is true as of its date, not now. When it gives a value that can
change (port, host, path, version, timeout, config, a decision), check before
you answer: search the transcripts of sessions NEWER than the bookmark's
session for the same terms, bookmarked or not. A complete-looking slice is
the trap here: later sessions often change a value without bookmarking it.

```bash
fir sessions search --kind transcript -i 'KEY|term1' --cwd "$REPO" | head -40   # newest first: hits above the bookmark's session are newer
```

KEY is the name the bookmark gives the value (env var, config key, file,
host alias). A later change names the key, rarely the question's words.
Keep `--cwd`: without it the search scans every store and can outlast the
bash timeout, which looks like "no newer session". A yes/no question ("is
X still Y?") carries the old value; check it like any other.

Answer with the newest grounded value and cite both ("45s per s7 on 11-09;
was 300s per s3 bookmark"). If the live system is cheap to check (a file, a
command), check it too. On a contradiction, `bookmark()` your reply with note
prefix `correct:` so the next recall finds the fix.

## 3b. Capability question? Grep the repo that would hold it

Sessions record work; repos record what shipped. Pick the likely repo beside this one
(e.g. "patched zulip" → `$SRC/zulip*`) and search its docs and log:

```bash
SRC=$(dirname "${REPO:-$PWD}")   # the dir holding your repos
for d in "$SRC"/*term*/; do git -C "$d" grep -iEl 'term1|term2' -- '*.md'; git -C "$d" log --oneline -i -E --grep 'term1|term2' | head -5; done
```

## 4. ALWAYS report the searched set

End every recall with a block like:

```
recall: stores local + zbox (read-only); searched T1 repo=7 sessions, T2 recent=20;
terms: "cache|ttl"; hits: s1a2b (T1 local, orient: map), s9f0e (T1 zbox, 2 bookmarks, transcript read)
```

If nothing matched, say so plainly — "no prior session mentions X in the
N sessions searched" — and do not fill the gap with a plausible guess.
Absence reported honestly is the most important output of this skill.

When you state something learned, cite the session inline ("X — per s9f0e
bookmark"), so a later bookmark of your conclusion carries its warrant.

## 5. No repo map? Run `orient`

If step 2a found no `orient:` bookmark for this repo, run the `orient` skill
now (no need to ask) so the next session starts warm.
