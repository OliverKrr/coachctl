# Security

coachctl runs with your Intervals.icu, Hevy and Telegram keys and writes to those services on an
agent's behalf, so a flaw can reach more than the local coaching record.

## Reporting a vulnerability

Report it privately through GitHub: the repo's **Security** tab, **Report a vulnerability**. Please
do not open a public issue for it. Include the command or file, what an attacker can do, and the
conditions (which flags, which input, which agent).

## Scope

In scope: the `coachctl` binary and its commands, the release artifacts and `checksums.txt`, the
skill that ships inside the binary, and the workspace template (its `.claude/settings.json` guard,
`AGENTS.md` and routine scripts).

Out of scope: Intervals.icu, Hevy, Telegram and the coding agents themselves (report those
upstream), and an agent that was told to ignore the workspace's rules.

## What the defaults assume

- The keys file (see "Set up" in the README) has mode 0600 and lives outside the workspace and its
  git history.
- Writes to external services show what they would do with `--dry-run`; the workspace template
  makes Claude Code ask before calendar, settings and Hevy writes. `icu wellness set` and
  `icu activity set|comment` run without a prompt; the rule in its `AGENTS.md` is their only guard.
