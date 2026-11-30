---
builtin: true
name: wt
description: Spawn a fresh headless fir agent on its own git worktree. Use whenever the user wants the work — or the conversation about the work — to happen over there, not here. If the user points at this skill, or has directly loaded it in the context, that alone is the cue — spawn, don't inline.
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

   The agent runs headless (`fir -p`, no tmux): it does the task, then
   exits. Under systemd it is the user unit `fir-wt-<feature>`; elsewhere
   a background process. The script prints the worktree, branch, log path,
   a status command and a stop command. It fails if this feature's agent
   is still running.

4. Report back what the spawn script printed.

Checking in: the agent is a named fir session, so talk to it through fir:

```bash
fir observe <feature-name> --status     # idle | running | error, last error
fir observe <feature-name> -n 40        # snapshot of what it did
tail -f <log path>                      # its final reply lands here
```

Next turn: the agent exits after each task, so `fir send` reaches it only
while it runs. When it has finished (a `Mode: discuss.` reply, or more work
on the same branch), start a new turn in the same session and worktree:

```bash
bash "$SKILL_DIR/scripts/spawn.sh" --continue <feature-name> "<message>"
```

Old tmux leftovers: agents spawned before this change ran in the user's
tmux server. `scripts/reap-idle.sh` (dry run; `--reap` to act) closes tmux
sessions whose panes are all idle shells. Run it only when the user asks.

The same commands work for an agent on another host — run them there
over ssh (`rexec`). `observe_session` / `send_session` only see this machine.

The task description usually follows below, after the skill body:
