# e2e-watch

A Claude Code plugin that adds `/e2e-watch`: a pane beside the chat that follows the cluster e2e runs of every worktree while the conversation goes on.

It draws what `mage dev:e2eWatch -view=json` writes, so the reading of a run stays in `magefiles/pkg/e2ewatch`. Nothing starts until the command is typed.

Claude Code finds it through the `.claude/skills` link, in a session started at the root of a checkout it trusts. Outside Claude Code, use `mage dev:e2eWatch`, or the [zellij-pane](../zellij-pane/SKILL.md) skill for a pane.

After a change, run `claude plugin validate .agents/skills/e2e-watch` and `claude plugin test .agents/skills/e2e-watch`.
