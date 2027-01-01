# Set up a coachctl coaching workspace

You are a coding agent with a shell on the user's own machine (Claude Code, Codex, Gemini CLI,
Cursor or another), and the user asked you to set up coaching with `coachctl`. This guide is printed
by `coachctl setup`, so it matches the installed version. Work through it with the user step by step
and adapt it to what you find: it describes the target, not a script to paste. Where a step names a
Claude Code feature, use your own equivalent or tell the user plainly that you have none.

**What the user ends up with.** A git repo (the _workspace_) holding their coaching record as plain
files in `coaching/`, the `coachctl` skill installed for their agent, and their own API keys in
`~/.config/coachctl/env`. Sessions coach from the record, read Intervals.icu and Hevy, and write
back through `coachctl`. Optionally, on a machine that stays on: scheduled routines that run
headless from cron, and with Claude Code, Remote Control, so the Claude app on their phone opens
sessions in the workspace.

**Which agent.** Everything works with any agent that can run shell commands and read files. The
workspace's `AGENTS.md` is the operating manual every agent reads; Claude Code gets `CLAUDE.md`
(which imports it) and `.claude/settings.json` on top.

Agents change how they load instructions and skills, and their headless flags, from release to
release, so this guide does not pin them. For any agent other than Claude Code, look up **your
agent's current documentation** (browse it if you can) for four things, and tell the user what you
found:

1. **Instruction file.** Does it read `AGENTS.md`? If it reads another file name, point that
   setting at `AGENTS.md` or add a one-line file that refers to it.
2. **Skills.** Where does it read personal skills (`SKILL.md` folders), if at all? Step 3 covers
   the install.
3. **Guard.** Can it deny edits to paths? If so, deny edits to `coaching/**/*.jsonl` and
   `coaching/journal/**`; otherwise the rule in `AGENTS.md` is the only guard.
4. **Headless mode**, for routines: how it runs one prompt without prompts for approval, with
   network access, printing its output (step 6).

Phone access through Remote Control (step 5) is a Claude Code feature; another agent may have its
own remote or cloud option.

**Rules for this setup.**

- Ask before anything outside the workspace: `sudo`, systemd, crontab, `~/.gitconfig`, files in
  `~/.claude` or `/etc`. Show the exact command or file first. When you cannot run a step (no sudo,
  an interactive prompt), hand the user the command and wait.
- Never ask the user to paste a key into the chat, and never print, commit or echo one. The user
  types keys into `~/.config/coachctl/env` themselves; you only check that they are set
  (`coachctl doctor` never prints values).
- Agents protect their own configuration: Claude Code, for example, asks before writing to `.claude/`
  directories and `~/.claude/settings.json`, and an unattended run is refused. Do not work around a
  refusal; hand the user the content or command and list it in the hand-over.

## 1. Check the preconditions

Report the result to the user in one short list before you go on.

1. **coachctl is installed**: `coachctl --version`. If not, install a release binary from
   <https://github.com/OliverKrr/coachctl/releases> (linux/darwin, arm64/amd64; verify it against
   `checksums.txt`) into a directory on `PATH`, or `go install github.com/OliverKrr/coachctl/cmd/coachctl@latest`
   with Go 1.25+.
2. **Tools.** `git` is required. `uv` is needed only for analysis scripts in Python
   (`curl -LsSf https://astral.sh/uv/install.sh | sh` installs it per user).
3. **Accounts.** Which integrations does the user want? Each one is optional:
   - Intervals.icu: API key and athlete id from intervals.icu → Settings → Developer Settings.
   - Hevy: an API key from hevy.com → Settings → Developer. Needs Hevy Pro.
   - Telegram pushes: a bot from @BotFather and the user's chat id (the user sends the bot a
     message, then `https://api.telegram.org/bot<token>/getUpdates` shows `chat.id`; they open
     that URL themselves).
4. **Machine.** The OS, and whether it stays on (a server, a home box) or sleeps (a laptop).
   Routines need the agent to run unattended with a stored login or API key; Remote Control needs
   Claude Code logged in with a claude.ai account.
5. **An earlier record.** Ask whether the user has been coached through coaching-mcp, the multi-user
   server, unless they already said so; coaching tools from such a connector in your session are a
   sign. If so, propose importing that record instead of starting empty, and have the user fetch the
   export now: on the server's account page, "Download everything (zip)". Step 3 imports it.

## 2. Agree on the shape

Ask these together, offer the defaults, and continue with them if the user has no preference:

1. Workspace path. Default `~/coach-workspace`.
2. A private git remote? Recommended: the machine is the least durable part, and the record lives
   in git. The user creates an empty **private** repo; on a headless machine a deploy key with
   write access to that one repo is safer than a personal token.
3. Coaching timezone. Default the system's; the IANA name (`Europe/Berlin`) goes into the env file.
4. Routines, and with Claude Code, Remote Control? Only on a machine that stays on.
5. A dedicated user account? On a machine others use or that holds other services' data, run the
   workspace as an unprivileged user (no sudo, no docker group). Every later step then runs as that
   user, in a terminal of theirs; you guide, they type.

## 3. Create the workspace and the record

1. `coachctl init <workspace>`. It writes the record skeleton (`coaching/`), the workspace
   `AGENTS.md` and `CLAUDE.md`, `.claude/settings.json` (Claude Code's command permissions and the
   guard on CLI-owned files), the capture skill in `.agents/skills/` (mirrored to `.claude/skills/`),
   the routine runner and a recipe catalog. Existing files are kept. A user who never runs Claude
   Code may delete `CLAUDE.md` and `.claude/`. Wire `AGENTS.md` into the agent as its
   documentation says (see "Which agent" above).
2. Create `~/.config/coachctl/env` with mode 0600 and these lines; the user fills in the values in
   their editor, you never see them:

   ```sh
   COACH_HOME=<workspace>/coaching
   COACH_TIMEZONE=<Area/City>
   INTERVALS_API_KEY=
   INTERVALS_ATHLETE_ID=
   HEVY_API_KEY=
   TELEGRAM_BOT_TOKEN=
   TELEGRAM_CHAT_ID=
   ```

   Leave out the integrations the user does not want.
3. `coachctl skill install` puts the coachctl skill into the skill directories it knows for the
   agents it finds in the home directory (`coachctl skill install --help` lists them). If your
   agent's documentation names a different location, install there with `--dir`. An agent without
   skill support reads the installed `SKILL.md` as a file; mention it in `AGENTS.md`. Rerun it
   after every coachctl upgrade.
4. Coming from coaching-mcp (step 1)? Import before anything else is recorded, because the journal,
   open items and metrics must still be empty. Unzip the account page's export into a directory
   outside the repo, since it is personal data (whoever runs the server can use
   `coaching-mcp-snapshot <dir> --db <skill.db>` instead), then `coachctl import <dir>`. It moves the
   documents, the journal, open items and metrics with their ids. Then:
   - Review `coaching/metrics/series.toml`.
   - Stored routines are not imported. Show the user the ones in the export's `routines.md` and offer
     to rebuild them in step 6.
   - The two records do not sync. Tell the user to coach only here from now on, and to switch off
     the old scheduled routines and the connector in their chat app once this one works.
5. With `uv`: `uv sync` installs the analysis toolchain from the template's `pyproject.toml`
   (pandas, matplotlib); confirm `uv run python -c "import pandas, matplotlib"`. On a small ARM
   board this takes minutes; say so first. `uv.lock` is committed with the rest.
6. `git init -b main`, commit everything, and with a remote, add it and push. A fresh account has no
   git identity; if `git config --global user.email` is empty, ask the user for a name and email (a
   noreply address is fine) and set both. Without a remote, delete the push rules from the
   workspace `AGENTS.md` so sessions do not try to push.

## 4. Verify the record and the keys

1. `coachctl doctor --online`. Every configured integration must say `ok`; `off` is fine for one
   the user skipped. A `FAIL` names its fix.
2. `coachctl session start` prints today's date, open items, the journal and the record files.
3. Without an import, run the onboarding: `coaching/main.md` starts with an onboarding section that
   tells the session what to ask. Offer it to the user now or in their first session.

## 5. Remote Control (Claude Code, machine that stays on)

Skip unless the user chose it. This is Claude Code's phone access; with another agent, use its own
remote or cloud option if it has one, or skip this step.

1. **One-time interactive login and consent**, by the user in a terminal on the machine, as the
   workspace user: `cd <workspace> && claude`, then `/login` if needed, accept the trust dialog,
   `/exit`. Trust is per directory: trust accepted elsewhere, even in `$HOME`, does not count, and
   the service then restarts in a loop with "Workspace not trusted" in its journal. Then
   `claude remote-control --name <device name> --spawn same-dir`, answer "Enable Remote Control?"
   with `y`, wait for "Connected", Ctrl+C.
2. **Keep it running.** Linux with systemd: fill the placeholders in
   `host/claude-remote-control.service` (print it with the command below) and give the user the
   install commands: `sudo cp claude-remote-control.service /etc/systemd/system/`,
   `sudo systemctl daemon-reload`, `sudo systemctl enable --now claude-remote-control`. Verify with
   `systemctl is-active claude-remote-control` (`active`, not `activating`). The unit's `PATH` must
   include the directory that holds `coachctl`. macOS: a LaunchAgent with `KeepAlive` and
   `WorkingDirectory` set to the workspace; a sleeping Mac drops the connection.
3. The user opens the Claude app: the device appears under its name.

The host files are embedded in coachctl. Print one with
`coachctl setup --host-file claude-remote-control.service` (also `autosave.sh`,
`crontab.example`).

## 6. Routines (machine that stays on)

Skip unless the user chose them. Read the workspace's `scripts/README.md` first.

1. Pick the agent in `scripts/routines/config.env`: `ROUTINE_AGENT=claude` (default), or
   `ROUTINE_AGENT=command` with `ROUTINE_COMMAND` set to your agent's headless command, built from
   its current documentation: it must run without approval prompts, reach the network for
   `coachctl`, and print its output. Show the user the command and its permissions before saving
   it, since it runs unattended.
2. Write each routine as a prompt file `scripts/routines/<name>.md`, together with the user: goal,
   cadence, when to stay silent. With Claude Code, grant its tools in
   `scripts/routines/<name>.tools`: routines call `coachctl` through `Bash`, and a headless run
   silently denies every tool not granted.
3. macOS lacks `flock` and `timeout`; offer `brew install flock coreutils`.
4. Run one routine by hand (`scripts/run_routine.sh <name>`) and read the tail of
   `data/routines.log`: it must end on a `DELIVERED`, `SILENT` or `FAILED` line. It is a real run
   that may write the journal or message the user; pick it with the user.
5. Install the crontab from `crontab.example` with the user's routines and paths. cron uses the
   system timezone, and Debian's cron ignores `CRON_TZ`. cron's `PATH` is minimal: the runner reads
   `COACHCTL_BIN` and `CLAUDE_BIN` (or the agent's path inside `ROUTINE_COMMAND`) from
   `scripts/routines/config.env`. With a git remote, also
   install `autosave.sh` (outside the repo) and its cron line. Show the crontab and ask first.

## 7. The note on the watch (optional)

Only with Intervals.icu, and only if the user has a Garmin watch: offer
[Coach Glance](https://github.com/OliverKrr/garmin-connectiq/tree/main/apps/coach-glance), an app that shows
one coach note per day on the watch, next to fitness, fatigue and form. If they want it, read its
setup guide at <https://raw.githubusercontent.com/OliverKrr/garmin-connectiq/main/apps/coach-glance/COACH_SETUP.md>,
walk them through the watch part, save its rules in the workspace's `AGENTS.md`, and add the note to
the morning routine from step 6. Done when a note pushed with `coachctl icu workout push --category
NOTE` shows on the watch.

## 8. Hand over

Tell the user briefly: where the workspace is, how to start a session (`cd <workspace>` and start
their agent there, e.g. `claude` or `codex`; or the device in the Claude app), what runs on a schedule, which manual steps are open, and that
`coachctl doctor` is the first check when something breaks. If a step of this guide was wrong for
this machine, offer to report it at <https://github.com/OliverKrr/coachctl/issues>, generically,
without personal data, hostnames or keys.
