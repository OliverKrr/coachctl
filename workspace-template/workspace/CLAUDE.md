# CLAUDE.md — coaching workspace

The operating manual every agent follows is `AGENTS.md`, imported here:

@AGENTS.md

## Claude Code specifics

- **Permissions.** `.claude/settings.json` allows the read-only `coachctl` commands, asks before
  `icu workout`, `icu settings` and the Hevy writes, and denies `Edit`/`Write` on the CLI-owned
  files (`coaching/**/*.jsonl`, `coaching/journal/**`). `icu wellness set` and
  `icu activity set|comment` match the allow rules and run without a prompt, so ask the user
  yourself first.
- **Skills.** `capture` is mirrored into `.claude/skills/`; edit `.agents/skills/capture/SKILL.md`
  and copy it over, so both agents' copies stay equal. The `PreCompact` hook reminds you to run it.
- **Remote Control.** On a machine that stays on, the Claude app on the user's phone opens sessions
  here through `claude remote-control` (see `coachctl setup`).
- **Routines** run as `claude -p` turns from `$HOME` with this repo added via `--add-dir`, so this
  file does not load in them; the `.tools` file is their `--allowedTools`.

## Gotchas (Claude Code)

Maintained by `capture`, like the Gotchas in `AGENTS.md`.

- A headless `claude -p` silently denies any tool missing from `--allowedTools`; the run continues
  and does less.
