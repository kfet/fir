---
name: release
description: Release a new version. Confirms reviews and tests pass, updates VERSION and CHANGELOG.md, commits, tags, and installs.
override: true
---

# Release Skill

Release a new version of the project.

## Version determination

If the user provides a version, use it. Otherwise, auto-determine:

1. Read the current version from `VERSION`.
2. Look at entries under `## [Unreleased]` in `CHANGELOG.md`.
3. If there are `### Added` or `### Removed` entries → **minor** bump (e.g. 0.1.0 → 0.2.0).
4. If there are only `### Fixed` or `### Changed` entries → **patch** bump (e.g. 0.1.0 → 0.1.1).
5. If the section is empty → ask the user whether to proceed or abort.

A regenerated model catalog (step 1) does **not** count towards the bump — it is
routine data, not a user-visible feature, so it never turns a patch into a minor.
It still gets a `### Changed` catalog entry describing what actually moved (see
step 1); that line alone is not grounds for a minor bump either.

## Steps

1. **Regenerate models** — run `make generate-models` to pull the latest model definitions. If this produces changes, they will be included in the release commit automatically.

   The generator logs a `Catalog diff vs compiled-in:` line — which first-party
   models were added/removed, how much aggregator and pricing churn rode along.
   **Write the `### Changed` catalog entry from that line**, verbatim or lightly
   edited; never the old canned "routine upstream refresh" sentence, which hid
   everything. Name the changed-pricing models too, grouped by provider
   (`provider: id, id`; at most 10, then `+N more`). `-changelog <path>` writes the same text as a ready-to-paste
   bullet if you would rather read it from a file than the log.

   If it reports no changes, **omit the catalog line entirely** — do not write a
   line saying nothing changed. If an upstream source failed to fetch, the
   summary says removals were not reported (everything a dead source lists looks
   deleted); take that at face value and do not go digging for removals. Keep
   the entry to 1–3 lines: it is read on a phone.

   Run the generator **once**. Its baseline is the catalog compiled into the
   binary it just built from the checkout, so a second run diffs against the
   first run's own output and reports nothing changed. If you have already run
   it twice, `git checkout pkg/ai/models_catalog.bin` and run it once more.
2. **Full build & test** — execute `make all` and confirm everything passes.
2b. **Docs** — review repo docs against this release; update them, and update or generate high-level docs. Bigger diagrams, less words.
3. **Check CHANGELOG** — read `CHANGELOG.md` and confirm there are entries under `## [Unreleased]`. If empty, ask the user.
4. **Determine version** — follow the rules above if the user didn't specify one. State the version and proceed.
5. **Update CHANGELOG** — rename `## [Unreleased]` to `## [VERSION] - YYYY-MM-DD` (today's date) and add a fresh empty `## [Unreleased]` section above it. Keep reverse-chronological order.
6. **Update VERSION** — write the new version to the `VERSION` file (no trailing newline beyond one).
7. **Commit** — stage **all** uncommitted changes with `git add -A`, then commit with `git commit -m "release: vVERSION"`. Check `git status` first.
8. **Tag** — use `git tag -a vVERSION -m "release: vVERSION"` (pass `-m` to avoid opening an editor).
9. **Install** — `make install` to install the new version.
10. **Verify** — run **the binary `make install` just wrote**, by absolute path, and confirm it prints the new version:

    ```bash
    # go install honours GOBIN when set, else GOPATH/bin.
    installdir="$(go env GOBIN)"; [ -n "$installdir" ] || installdir="$(go env GOPATH)/bin"
    "$installdir/fir" --version
    ```

    Then diagnose PATH: compare `command -v fir` against `$installdir/fir`. If
    they differ (and are not the same file — a symlink is fine), PATH is serving
    a **stale, shadowing** binary and a bare `fir --version` will silently report
    the old version. `make install` warns about this; do not ignore the warning.
    Never accept a bare `fir --version` as proof.

    At this step you **diagnose and report only** — say which path holds which
    version. Do not touch the shadowing binary here: nothing is published yet, so
    there is no release artifact to reconcile against. Reconciliation happens
    after publishing (see *Post-publish: reconcile a shadowing PATH binary*).

## Important notes

- **Uncommitted changes**: Always check `git status` before committing. All release-related and pending changes should be included in the release commit.
- **Avoid interactive git**: Always pass `-m` to `git tag -a` and `git commit`. Git may try to open vim/nano, which fails in non-interactive environments.
- **Moving tags**: If you need to move a tag after an additional commit, use `git tag -d vVERSION` then re-create it.
- **Dependabot PRs**: some may be open, e.g. a dependency bump that auto-merge could not land because CI failed. `gh pr list` shows them.

## Publishing

After the user confirms, run `make publish` to regenerate the PGO profile and amend the release commit if it changed, push the commit and tag to origin, and let GoReleaser CI build and create the release.

The release body is automatic: CI runs `scripts/release-notes.sh <tag>` (the version's `CHANGELOG.md` section as **Highlights** + compare link) and passes it to GoReleaser; the mirror step copies it to kfet/fir-dist. So the CHANGELOG section *is* the release notes — write it for users. After CI is green, check `gh release view vVERSION --repo kfet/fir-dist` shows the highlights; if not, fix with `scripts/release-notes.sh vVERSION > n.md && gh release edit vVERSION --repo kfet/fir --notes-file n.md` (and the same for `kfet/fir-dist`).

Alternatively, `make deploy HOST=<host>` scp's a locally built binary straight
onto a host. That is **not** the update path — it installs an unpublished,
locally built artifact and leaves a `~/.local/bin/fir.prev` backup file behind.
Reserve it for the case where no published artifact exists for that platform, or
for deliberate pre-release testing, and say out loud that you are doing it.
Hosts are normally brought current with `fir update` — see below.

If any step fails, stop and report the error. Do not push or publish unless the user confirms.

**Before publishing, re-check that `origin/main` has not moved** since you
started — another agent may be releasing the same repo concurrently. `git
fetch origin` and confirm your branch is not behind.

**If the push is rejected:** discard the *release*, keep the *work*. Delete
the tag (`git tag -d vVERSION`), unwind the release commit, rebase onto the
new `origin/main`, then redo the release from the start — re-pick the
version (theirs may have taken it), re-derive the CHANGELOG section from
`## [Unreleased]`, and re-run `make all` on the merged tree. Never rebase a
finalised release commit and push it: the version, changelog and test run
are assertions about a tree that no longer exists.

## Post-publish: Track All GitHub Actions

**A red workflow is a broken release, period.** Every workflow on the release commit — `ci` included, not only `release` — must be green. Do not report "released" with a red `ci`, and do not excuse it as pre-existing: a failure that was already red on earlier commits is still a broken release. Fix it (new patch release if needed) before you call the release done.

After `make publish` succeeds, poll GitHub Actions until every triggered workflow finishes:

```bash
SHA=$(git rev-parse HEAD)   # the release commit; runs are matched on this

# env -u ...: a shell that exports CLICOLOR_FORCE / FORCE_COLOR / CLICOLOR makes
# `gh` emit ANSI escapes *into its --json output*, so jq fails with
# "Invalid numeric literal". NO_COLOR=1 does NOT override CLICOLOR_FORCE, and
# gh's own --jq is colourised too — unsetting the forcing vars is the fix.
# No 2>&1 either: merging stderr into output that must parse as JSON turns a
# transient gh error into unparseable garbage.
GH="env -u CLICOLOR_FORCE -u FORCE_COLOR -u CLICOLOR gh"

runs=$($GH run list --limit 15 --json status,conclusion,name,headSha,databaseId) || {
  echo "PROBE ERROR: gh run list failed"; exit 1; }
echo "$runs" | jq -e . >/dev/null || { echo "PROBE ERROR: output is not JSON"; exit 1; }
echo "$runs" | jq -r --arg sha "$SHA" '.[] | select(.headSha==$sha) | "\(.name) \(.status) \(.conclusion)"'
```

`$SHA` must be set, and the selection must be non-empty: zero matching runs is
"probe not working yet", **not** "all runs finished". Treat an empty match as
not-ready early on, and as an error if it persists.

This must **not** use `--branch` filtering — tag-triggered workflows (like `release`) don't appear under a branch filter. Instead, match runs by `headSha` against the release commit.

Loop every 30 seconds. Stop when all runs for the release commit SHA are `completed`. If any conclude with `failure` or `cancelled`, report the failure details:

```bash
$GH run view <run-id> --log-failed | tail -40
```

### Probe hygiene (applies to any poll loop)

**A probe that errored or produced unparseable output is a FAILURE, not a
"keep waiting".** Treat these as three distinct outcomes and never collapse them:

- **ready** → stop, success.
- **not ready** → the probe ran, parsed cleanly, and the state is genuinely
  still in progress. Only this continues the loop.
- **errored / unparseable** → a broken probe. Retry at most 2–3 *consecutive*
  times (network blips are real), then **stop and report**. Never let it fall
  through to "continue" indefinitely.

Concretely: check the command's exit code before piping to `jq`; validate with
`jq -e .` before extracting fields; never pipe a command's stderr (`2>&1`) into
something that must parse as structured data; and **never assume a `--json` flag
yields clean JSON** — a colour-forcing environment, a pager, or a progress
spinner can all corrupt it, and the tool still exits 0. If you cannot distinguish
"not ready" from "broken", the loop is wrong — a broken probe polls happily until
timeout while the thing it watches has long since finished. Also bound the loop
(a wall-clock cap and a max poll count) so even a mis-classified probe cannot
run for the better part of an hour.

When a probe *does* come back unparseable, look at the raw bytes
(`printf '%s' "$out" | od -c | head`) before assuming it was transient. An ANSI
escape or a BOM at byte 0 is a permanent, reproducible fault that no amount of
retrying will clear.

Do not ask the user whether to monitor — always do it automatically after a successful publish.

## Post-publish: reconcile a shadowing PATH binary

Only once the CI monitoring above reports every workflow for the release commit
`completed` / `success` does a published artifact exist. That green result — not
a guess, not a sleep — is the signal that the following is safe to run.

**A shadowing PATH binary is brought current by the canonical update path, and
by nothing else: `fir update`, run on the host that carries it.** `fir update`
upgrades a Homebrew-managed install via brew and otherwise self-replaces
atomically from the published GitHub release, leaving no backup files behind.

**Copying a build artifact over an installed binary is not a supported update
path.** Do not `cp`/`scp`/`mv` the output of `make install` or `make build` onto
a binary on someone's `PATH`, and do not leave `.prev` (or any other) backup
litter next to it. A host that gets hand-copied artifacts is running an
unpublished build that no release tag describes.

Run it as a bare command so the shell resolves the **shadowing** binary — that
is the one that needs replacing, and `fir update` rewrites the running binary in
place:

```bash
fir update            # NOT "$installdir/fir" update — that one is already new
hash -r               # shells cache PATH lookups; clear before re-checking
"$(command -v fir)" --version
```

For a remote host, run `fir update` **on that host** (e.g. over ssh). Never scp
a binary to it.

Then verify. `fir update` prints "already up to date" and exits 0 when the
running binary's version string compares no older than the release — so a
dev/dirty build can silently no-op. If `"$(command -v fir)" --version` does not
report the version you just released, that host is carrying a non-release build
and `fir update` will not fix it.

**Exception — no published artifact for the platform.** If the release has no
asset for that host's OS/arch, there is nothing to self-update from. Then, and
only then, build and install into the PATH location deliberately: state out loud
which path you are overwriting and why, get the user's confirmation first, and do
not leave a backup file behind. This is the exception, never the offer.

## Known pitfalls

- **Re-tagging a tag GoReleaser already published fails with 422 `already_exists`**, and the fir-dist mirror step then never runs. Fix: `gh release delete <tag> --yes --cleanup-tag=false`, then rerun with `gh workflow run release.yml -f tag=<tag>`. Prefer a new patch version over amending a pushed release commit.
- **Python linters are unpinned**: `make lint-python` runs `uvx ruff@latest` and `uvx ty@latest`. If lint fails on files you did not touch, suspect a new linter release. Do not chase it inside a release, and do not mass-`--fix` noqa.
- `.fir/extensions` is a symlink to `pkg/resources/builtin_extensions`: lint errors under the former are in the latter. Root `CHANGELOG.md` is a symlink into `cmd/fir/`.
- **Fleet deploy:** the fleet is not a fixed list. Enumerate hosts with `rhosts probe=true` and run `fir update` on every reachable host that has fir. Then grep each host's `~/.config/fir/settings.json` `defaultModel` and `~/.config/poe-acp/*/config.json` `model`: a pin there beats any built-in default. Deploy the binary before changing a bot's model. On slow hosts (Raspberry Pi) `fir update` can outlast the ssh timeout; re-check `fir --version` before calling it failed.
