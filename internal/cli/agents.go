package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// skillHome is one coding agent's personal skill directory. coachctl works
// with any agent that has a shell; these are the agents whose skill
// directories it knows, so `coachctl skill install` can put the skill where
// each of them looks.
type skillHome struct {
	// Agent is the --agent value.
	Agent string
	// Dir is the skills directory, relative to $HOME.
	Dir string
	// Detect lists $HOME-relative paths whose presence means the agent is
	// installed for this user.
	Detect []string
	// Readers names the agents that read Dir, for help and output.
	Readers string
}

var skillHomes = []skillHome{
	{Agent: "claude", Dir: ".claude/skills", Detect: []string{".claude"}, Readers: "Claude Code"},
	{Agent: "agents", Dir: ".agents/skills", Detect: []string{".agents", ".codex", ".copilot"}, Readers: "the shared Agent Skills location (Codex, GitHub Copilot, OpenCode and others)"},
	{Agent: "gemini", Dir: ".gemini/skills", Detect: []string{".gemini"}, Readers: "Gemini CLI"},
	{Agent: "cursor", Dir: ".cursor/skills", Detect: []string{".cursor"}, Readers: "Cursor"},
}

func agentNames() []string {
	names := make([]string, 0, len(skillHomes))
	for _, h := range skillHomes {
		names = append(names, h.Agent)
	}
	return names
}

func findSkillHome(agent string) (skillHome, bool) {
	for _, h := range skillHomes {
		if h.Agent == agent {
			return h, true
		}
	}
	return skillHome{}, false
}

// skillTargets resolves --agent values (or, with none, the agents detected
// in home) to coachctl skill directories. With nothing detected it falls back
// to the shared location, which most agents read.
func skillTargets(home string, agents []string) ([]string, error) {
	var homes []skillHome
	switch {
	case len(agents) == 1 && agents[0] == "all":
		homes = skillHomes
	case len(agents) > 0:
		for _, a := range agents {
			h, ok := findSkillHome(strings.ToLower(strings.TrimSpace(a)))
			if !ok {
				return nil, usagef("unknown agent %q: use one of %s, or all (or --dir for any other location)", a, strings.Join(agentNames(), ", "))
			}
			homes = append(homes, h)
		}
	default:
		for _, h := range skillHomes {
			for _, d := range h.Detect {
				if _, err := os.Stat(filepath.Join(home, d)); err == nil {
					homes = append(homes, h)
					break
				}
			}
		}
		if len(homes) == 0 {
			h, _ := findSkillHome("agents")
			homes = []skillHome{h}
		}
	}
	seen := map[string]bool{}
	var dirs []string
	for _, h := range homes {
		d := filepath.Join(home, h.Dir, "coachctl")
		if !seen[d] {
			seen[d] = true
			dirs = append(dirs, d)
		}
	}
	return dirs, nil
}

// installedSkillDirs lists every known skill directory that holds a coachctl
// skill (marked with SkillVersionFile), sorted.
func installedSkillDirs(home string) []string {
	var dirs []string
	for _, h := range skillHomes {
		d := filepath.Join(home, h.Dir, "coachctl")
		if _, err := os.Stat(filepath.Join(d, SkillVersionFile)); err == nil {
			dirs = append(dirs, d)
		}
	}
	sort.Strings(dirs)
	return dirs
}
