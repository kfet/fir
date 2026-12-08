---
builtin: true
name: wt
description: Spawn a fresh fir agent on its own git worktree (in fir's own PTY, not your tmux). Use whenever the user wants the work — or the conversation about the work — to happen over there, not here. If the user points at this skill, or has directly loaded it in the context, that alone is the cue — spawn, don't inline.
override: true
---

Delegate all to a new agent!

1. Pick a short kebab-case feature name from the task description.

2. Construct the task text. The spawned agent will land in
   `<cwd>-wt-<feature>` on branch `work/<feature>` — that is its
   workspace. It must do *all* work and commits there.

   Prepend the task text with an explicit pin, e.g.:

   ```
   You are in a dedicated git worktree on branch work/<feature>.
   Do all work and commits in this CWD.
   Before exploring, run the `recall` skill for this repo (it runs
   `orient` if no repo map exists yet).

   <original task here>
   ```

   If the original task names a repo path, clarify that the path
   identifies the *project*, not the working directory.

3. Run the spawn script:
   ```bash
   bash "$SKILL_DIR/scripts/spawn.sh" <feature-name> "<task text with pin>"
   ```

   The agent is an interactive, multi-turn fir in fir's own PTY server
   (`fir pty`), not in the user's tmux. It exits by itself after 6h with no
   turn running (`WT_IDLE_EXIT` changes that), and the PTY server exits
   when its last agent does. Nothing needs cleaning up. The script prints
   the worktree, branch and the commands below. It fails if an agent with
   this name is still running.

   Low priority: the agent starts behind a prefix so parallel agents'
   builds cannot starve the box. `WT_WRAP` sets the prefix; `WT_WRAP=none`
   turns it off. When it is unset, the script uses the systemd user
   `agents.slice` on Linux if a probe of it works, `taskpolicy -b` on macOS,
   and `nice -n 15` otherwise. A failed probe falls back; it never blocks
   a spawn. This skill does not install the slice.

4. Report back what the spawn script printed.

Checking in — the agent is a named fir session:

```bash
fir observe <feature-name> --status                 # idle | running | error
fir observe <feature-name> -n 40                    # what it did
fir send <feature-name> --wait --timeout 10m 'msg'  # next turn, wait for reply
fir pty capture <feature-name>:agent                # its screen
```

The same commands work for an agent on another host — run them there
over ssh (`rexec`). `observe_session` / `send_session` only see this machine.

The task description usually follows below, after the skill body:
