# coachctl

[![ci](https://github.com/OliverKrr/coachctl/actions/workflows/ci.yml/badge.svg)](https://github.com/OliverKrr/coachctl/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/OliverKrr/coachctl?sort=semver)](https://github.com/OliverKrr/coachctl/releases)

A single-user coaching CLI for coding agents with a shell: [Claude Code](https://code.claude.com),
Codex, Gemini CLI, Cursor or any other. Your coaching record lives as
plain files in a git workspace; `coachctl` validates every write to it and talks to
[Intervals.icu](https://intervals.icu), [Hevy](https://www.hevyapp.com) and Telegram with your own
keys. A skill that ships inside the binary teaches the agent how to coach with it.

![Your training goes through coachctl to your coding agent, which keeps your record as plain files](docs/flow.svg)

The same with pictures, and what goes well with it: [oliverkrr.de/projects/coachctl](https://oliverkrr.de/projects/coachctl/)

The whole way, step by step: [One lap: from a spoken note to tomorrow's session](https://oliverkrr.de/posts/one-lap/)

```
$ coachctl session start
Today: Sat 2026-10-17, 09:30 (Europe/Berlin)

## Open items (2 open, 1 OVERDUE)

#81 [commitment] (opened 2026-10-10, for 2026-10-16 — OVERDUE) If the calf is quiet, run the 6x1k
#84 [flag] (opened 2026-10-17) HRV 18 % under baseline two days running  — src: readiness

## Journal: latest 2 in full
...
```

Coaching is not limited to endurance sport: the journal, open items, metrics and prose documents
serve training, strength, nutrition, sleep or lifestyle coaching alike. Every integration is
optional.

## Why a CLI

An athlete coaching with a coding agent has a shell, a git repo and their own API keys. A CLI composes
with pipes, `jq` and scripts; its permissions can be scoped per subcommand; plain files diff in git,
which is the record's history and backup. For coaching in a chat app (claude.ai, ChatGPT,
Gemini, …), for several users, or
without a machine of your own, use the multi-user MCP server
[coaching-mcp](https://github.com/OliverKrr/coaching-mcp) instead; `coachctl import` moves a record
from there.

## Install

Download the binary for your platform from the
[releases](https://github.com/OliverKrr/coachctl/releases) and check it against `checksums.txt`:

```sh
curl -fsSLO https://github.com/OliverKrr/coachctl/releases/latest/download/coachctl_linux_arm64
curl -fsSL https://github.com/OliverKrr/coachctl/releases/latest/download/checksums.txt | grep coachctl_linux_arm64 | sha256sum -c
install -m 0755 coachctl_linux_arm64 ~/.local/bin/coachctl
```

Builds exist for `linux` and `darwin`, `amd64` and `arm64`. With Go 1.25+:
`go install github.com/OliverKrr/coachctl/cmd/coachctl@latest`.

## Set up

Ask your coding agent: **"run `coachctl setup` and follow it"**. The guide it prints walks through
creating the workspace (`coachctl init`), the keys file, the skill (`coachctl skill install`),
verification (`coachctl doctor --online`) and, on a machine that stays on, scheduled routines and
(with Claude Code) Remote Control.

### Coming from coaching-mcp

The setup guide has your agent ask about an earlier record and offer to import it. By hand: download
the zip on the server's account page, unzip it, and run `coachctl import <dir>` while the new record
is still empty. Documents, journal, open items and metrics keep their ids. Stored routines are not
imported; the export lists them in `routines.md`, so your agent can rebuild them.

### On the watch (optional)

[Coach Glance](https://github.com/OliverKrr/garmin-connectiq/tree/main/apps/coach-glance), a
Garmin watch app, shows one note per day from your Intervals.icu calendar: a status, the session's
range from floor to ceiling, and why, next to fitness, fatigue and form. The agent writes it with
`coachctl icu workout push --category NOTE`, for example at the end of a morning routine. Its
[setup guide for AI assistants](https://github.com/OliverKrr/garmin-connectiq/blob/main/apps/coach-glance/COACH_SETUP.md)
has the format and the rules to save; ask your agent to read it and apply it to your workspace.

The way back is a spoken message: the [Voice Notes](https://github.com/OliverKrr/garmin-connectiq/tree/main/apps/voice-notes)
watch app and its self-hosted [server](https://github.com/OliverKrr/voice-notes#talk-to-an-ai-coach) put what
you say, transcribed, into a folder your agent reads.

### Agents

coachctl only needs an agent that runs shell commands and reads files. The workspace template ships
`AGENTS.md` as the operating manual every agent reads, plus Claude Code's own layer: `CLAUDE.md`
(which imports `AGENTS.md`) and `.claude/settings.json`.

- **Skill.** `coachctl skill install` writes the skill into the skill directories it knows for the
  agents it finds in your home directory (`--help` lists them; `~/.agents/skills` is the shared
  location several agents read). Agents move these conventions now and then: if yours documents
  another location, use `--dir`.
- **Guard on the CLI-owned files.** Claude Code enforces it through `.claude/settings.json`; for
  other agents the rule in `AGENTS.md` is the guard.
- **Routines.** `scripts/run_routine.sh` runs `claude -p` by default; set `ROUTINE_AGENT=command`
  and `ROUTINE_COMMAND` in `scripts/routines/config.env` for another agent's headless mode, built
  from that agent's current documentation.
- **Instruction file.** An agent that reads another file name than `AGENTS.md` gets pointed at it
  as its documentation describes; `coachctl setup` has the agent look this up.

Keys live in `~/.config/coachctl/env` (mode 0600), outside the workspace:

```sh
COACH_HOME=~/coach-workspace/coaching
COACH_TIMEZONE=Europe/Berlin
INTERVALS_API_KEY=...        # intervals.icu → Settings → Developer Settings
INTERVALS_ATHLETE_ID=i12345
HEVY_API_KEY=...             # hevy.com → Settings → Developer (needs Hevy Pro)
TELEGRAM_BOT_TOKEN=...       # @BotFather
TELEGRAM_CHAT_ID=...
```

The process environment overrides the file.

## The record

```
coaching/
  main.md                 the coaching document every session reads     (edited by the agent)
  sections/<name>.md      further sections                              (edited by the agent)
  references/<name>.md    one file per topic: zones, injuries, plans    (edited by the agent)
  journal/YYYY-MM.md      session history with stable ids               (coachctl journal)
  journal/archive/        archived entries, still readable              (coachctl journal archive)
  open-items.jsonl        commitments and flags                         (coachctl item)
  metrics/series.toml     metric series definitions                     (coachctl metric define)
  metrics/<series>.jsonl  measurements                                  (coachctl metric record)
```

The workspace template's `.claude/settings.json` denies Claude Code direct edits to the CLI-owned
files, allows the record and read commands, and asks before calendar, settings and Hevy
writes. `AGENTS.md` states the rules for every agent, including the external writes that run without
a prompt.

## Commands

| Area    | Commands                                                                                 |
| ------- | ---------------------------------------------------------------------------------------- |
| Session | `session start [--scope context\|items\|journal]`                                        |
| Journal | `journal add` (stdin), `list [--since] [--grep] [--headlines]`, `show <id>`, `correct <id>`, `archive <id>` |
| Items   | `item add --kind commitment\|flag`, `list [--overdue]`, `resolve <id> [--note] [--dismiss]` |
| Metrics | `metric define`, `record <series> <value>`, `get <series> [--as-of] [--all]`, `list`, `stale`, `delete <id>` |
| ICU     | `icu profile\|activity\|streams\|wellness\|fitness\|events\|week\|summary\|totals\|curves\|sft`, `icu activities [--type\|--sport]`, `icu library [show]`, `icu get <path>` |
| ICU (w) | `icu workout push\|edit\|delete\|done`, `icu wellness set`, `icu activity set\|comment`, `icu library save`, `icu settings set` (`--dry-run`) |
| Hevy    | `hevy workouts\|workout\|history\|routines\|folders`, `hevy templates search`, `hevy routine show` |
| Hevy (w) | `hevy routine create\|update`, `hevy workout create` (`--dry-run`)                     |
| Notify  | `notify` (stdin, Telegram, `--dry-run`)                                                  |
| Setup   | `setup`, `init <dir>`, `skill install`, `doctor [--online]`, `import <coaching-mcp snapshot>` |

Every command prints concise text, or JSON with `--json`; writes data with `--csv` where tabular;
reports errors on stderr with the fix; and exits 0 (ok), 1 (failure), 2 (wrong call, including a
service's 400, 404 or 422) or 3 (the external service failed). Nothing prompts. `coachctl <command>
--help` has examples.

## Development

```sh
just ci        # gofmt, go vet, golangci-lint, go test -race
just build     # ./coachctl
just snapshot  # every release target into dist/
```

Tests never touch the network: Intervals.icu, Hevy and Telegram are faked with `httptest`. Design
notes are in [docs/design.md](docs/design.md), the release process in [RELEASING.md](RELEASING.md).

## Credits

The Intervals.icu guide in `skill/references/intervals.md` is written from the official API
documentation and the Intervals.icu forum. For claude.ai users who want a connector instead,
Intervals.icu's own [MCP connector](https://www.intervals.icu/connector/) (Supporter plan) and
[IcuSync](https://forum.intervals.icu/t/icusync-claude-ai-mcp-connector-for-intervals-icu-no-technical-setup-required/126632)
need no setup.

## Related projects

![You speak into the watch, your server writes it down, the AI coach decides, your calendar gets the note, and the watch shows it](docs/together.svg)

This is how they play together. Each also works alone: **[oliverkrr.de](https://oliverkrr.de/)** shows them all with pictures and helps you pick the parts you need.

- [**coaching-mcp**](https://github.com/OliverKrr/coaching-mcp): the multi-user coaching server for chat apps such as Claude or ChatGPT
- [**Coach Glance**](https://github.com/OliverKrr/garmin-connectiq/tree/main/apps/coach-glance) ([Connect IQ Store](https://apps.garmin.com/apps/89c26703-facc-46fc-81ab-c012d02f5a10)): shows the coach's daily note on a Garmin watch
- [**garmin-connectiq**](https://github.com/OliverKrr/garmin-connectiq): all the Garmin watch apps, also Run Cockpit (a full-screen running page) and Sauna Cockpit (a sauna timer with heart rate)
- [**voice-notes**](https://github.com/OliverKrr/voice-notes): speak a note into the watch; it arrives transcribed, also in an agent's inbox folder
- [**hevy2garmin**](https://github.com/OliverKrr/hevy2garmin): puts Hevy gym workouts on Garmin Connect with exercises, sets and weights
- [**agent-homelab**](https://github.com/OliverKrr/agent-homelab): runs Claude Code agents unattended on a home server or Raspberry Pi

**Need a hand?** Give your AI assistant the link to this repository and ask it to help you install it and start your coaching record:
https://github.com/OliverKrr/coachctl

## Support

coachctl is free. If it is useful to you, you can
[leave a tip on Ko-fi](https://ko-fi.com/oliverkrr). It is optional and unlocks nothing.

## License

MIT — see [LICENSE](LICENSE).
