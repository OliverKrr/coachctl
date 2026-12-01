# scripts/

Analysis scripts (run with `uv run scripts/<name>.py`), recipes, and the routine runner.

## Recipes

`recipes/` holds scripts that compose `coachctl … --json` calls for questions asked more than once.
`recipes/README.md` is the catalog: check it before composing raw calls, and add a row when you add
a recipe. Recipes only read; external writes stay direct `coachctl` calls.

## Routines

`run_routine.sh <name> [extra context]` runs one routine as a headless agent turn from `$HOME`. The
prompt is `routines/<name>.md`. Each run appends to `data/routines.log`.

- **Agent.** `routines/config.env` picks it. `ROUTINE_AGENT=claude` (the default) runs `claude -p`
  with this repo added through `--add-dir`. `ROUTINE_AGENT=command` runs `ROUTINE_COMMAND` with
  `bash -c` for any other agent CLI (Codex, Gemini CLI, …): it gets the prompt in
  `$ROUTINE_PROMPT_FILE` and the workspace in `$ROUTINE_REPO`, and must print the agent's output.
  Headless flags change between releases: build the command from the agent's current docs.

- **Tool grants (Claude Code).** A headless `claude -p` silently denies every tool not granted.
  `routines/<name>.tools` lists them, space separated (`Bash Read Write Edit Grep Glob`,
  `WebSearch`, an MCP server). `coachctl` runs through `Bash`; without a `.tools` file the runner
  grants `Bash` only. With `ROUTINE_AGENT=command` the file is ignored: the agent's own sandbox and
  approval flags in `ROUTINE_COMMAND` decide, and coachctl needs network access.
- **External writes.** A routine that pushes workouts or creates routines does it with a direct
  `coachctl` call, never inside a recipe script, so the grant stays visible.
- **Verdict.** The run must end on a `DELIVERED`, `SILENT` or `FAILED` line. Anything else is a
  failure: logged, pinged to healthchecks as `/fail`, and sent to the athlete as a short
  `coachctl notify` notice when Telegram is configured.
- **Delivery.** A routine reaches the athlete through `coachctl notify` or, failing that, a journal
  entry the next session sees.
- **Watchdog.** Optional: one healthchecks.io check per routine, its ping URL in `healthchecks.env`
  as `<name>=<url>`. A dead machine stops every routine silently; this is how you notice.
- **Scheduling.** One crontab line per routine, e.g.
  `45 7 * * * /path/to/workspace/scripts/run_routine.sh readiness`. cron uses the system timezone.
- **Login.** Claude Code runs share the interactive claude.ai login, so the runner spaces their
  starts at least 20 s apart (needs `flock`). When the login dies, every run fails within seconds
  with an auth error in the log; the fix is an interactive `claude` then `/login`. Other agents
  need their own unattended login (an API key or a stored session); test one run by hand.

Test a routine by running it by hand and reading the last lines of `data/routines.log`.
