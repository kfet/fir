---
builtin: true
name: notify
description: Send a native OS-level terminal notification to alert the user about long-running task completion or important events.
override: true
---

# Notify Skill

Send native OS-level terminal notifications to the user. Notifications appear even when the terminal window is not focused, making them ideal for alerting on long-running tasks.

## How to send a notification

Use the script in this skill's `scripts/` directory:

```bash
bash "$SKILL_DIR/scripts/notify.sh" "TITLE" "BODY"
```

The script finds fir's terminal and picks the escape sequence for it. Do not write to `/dev/tty` yourself: commands in the `bash` tool have no controlling terminal, so the write fails. If the script says "no terminal to notify", fir runs without one (for example in ACP mode); skip the notification.

## Terminal support

- **Ghostty, iTerm2, WezTerm, rxvt-unicode** — OSC 777
- **Kitty** — OSC 99
- **tmux** — DCS passthrough wrapping (handled by the script)

## Notes

- Keep titles short (1–3 words)
- The body should summarize what happened and any key metrics
- Don't send notifications for trivial operations — only for things the user would want to be alerted about
