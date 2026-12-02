# Testing OSC 7577 (terminal resume) reporting

fir's TUI reports `fir --resume <session>` to terminals that speak the
OSC 7577 Program Resume Protocol when `OSC7577_TOKEN` is set (see
`terminalResume` in settings). `fir pty` records every OSC 7577 sequence a
window's program emits, so the reporter can be checked end to end without
a supporting terminal:

```bash
fir pty serve --detach --exit-when-empty
fir pty win t fir 'unset TMUX; OSC7577_TOKEN=test-token fir'
fir pty wait t:fir '⟩' 20          # TUI up
fir pty osc t:fir                  # 7577;pid=…:argv=…:mac=… one body per line
fir pty osc t:fir --clear          # print, then forget
fir pty kill t
```

The window command runs under `$SHELL -c`, so env such as
`OSC7577_TOKEN` goes inline. The reporter is skipped inside tmux, hence
`unset TMUX`. Both BEL and ST terminators are recognised; the last 64
bodies are kept.
