package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/OliverKrr/coachctl/internal/icu"
	"github.com/spf13/cobra"
)

// The workout library: the athlete's folders and plans of reusable workouts.

func (a *App) icuLibraryCmd() *cobra.Command {
	var folder string
	cmd := &cobra.Command{
		Use:   "library",
		Short: "The workout library: folders and plans, or the workouts in one (show, save)",
		Long: `Lists the athlete's workout library: each folder or plan with its id and number
of workouts. --folder (id or exact name) lists the workouts in one, with id,
type, duration and load. ` + "`library show`" + ` prints one workout with its
description, which ` + "`icu workout push`" + ` takes on stdin to put it on the
calendar; ` + "`library save`" + ` stores a new one.`,
		Example: `  coachctl icu library
  coachctl icu library --folder "Run intervals"
  coachctl icu library show 4567890`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			folders, err := a.icuFolders(c)
			if err != nil {
				return err
			}
			if folder == "" {
				if a.JSON {
					for _, f := range folders {
						delete(f, "children")
					}
					return a.printJSON(nonNil(folders))
				}
				if len(folders) == 0 {
					a.printf("The workout library is empty.\n")
					return nil
				}
				grid := [][]string{{"id", "kind", "workouts", "name"}}
				for _, f := range folders {
					grid = append(grid, []string{icu.Str(f, "id"), strings.ToLower(icu.Str(f, "type")), icu.Str(f, "num_workouts"), icu.Str(f, "name")})
				}
				a.printGrid(grid)
				return nil
			}
			f, err := findFolder(folders, folder)
			if err != nil {
				return err
			}
			kids, _ := f["children"].([]any)
			if a.JSON {
				return a.printJSON(f)
			}
			a.printf("%s (%s, id %s): %d workout(s)\n", icu.Str(f, "name"), strings.ToLower(icu.Str(f, "type")), icu.Str(f, "id"), len(kids))
			grid := [][]string{{"id", "type", "duration", "load", "name"}}
			for _, raw := range kids {
				w, _ := raw.(map[string]any)
				dur := "-"
				if v, ok := icu.Num(w, "moving_time"); ok && v > 0 {
					dur = icu.Duration(v)
				}
				load := "-"
				if v, ok := icu.Num(w, "icu_training_load"); ok && v > 0 {
					load = fmt.Sprintf("%.0f", v)
				}
				grid = append(grid, []string{icu.Str(w, "id"), icu.Str(w, "type"), dur, load, icu.Str(w, "name")})
			}
			if len(kids) > 0 {
				a.printGrid(grid)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&folder, "folder", "", "list the workouts of this folder or plan (id or exact name)")
	cmd.AddCommand(a.icuLibraryShowCmd(), a.icuLibrarySaveCmd())
	return cmd
}

func (a *App) icuFolders(c *icu.Client) ([]icu.Object, error) {
	var folders []icu.Object
	err := c.Get(context.Background(), "/athlete/{athlete}/folders", nil, &folders)
	return folders, err
}

// findFolder matches a folder by id, then by name ignoring case.
func findFolder(folders []icu.Object, want string) (icu.Object, error) {
	var byName []icu.Object
	for _, f := range folders {
		if icu.Str(f, "id") == want {
			return f, nil
		}
		if strings.EqualFold(icu.Str(f, "name"), want) {
			byName = append(byName, f)
		}
	}
	switch len(byName) {
	case 1:
		return byName[0], nil
	case 0:
		return nil, usagef("no folder or plan %q: `coachctl icu library` lists them with their ids", want)
	}
	return nil, usagef("%d folders are named %q: pass the id instead (`coachctl icu library`)", len(byName), want)
}

func (a *App) icuLibraryShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <workout-id>",
		Short: "One library workout with its description in Intervals.icu's workout text format",
		Example: `  coachctl icu library show 4567890
  coachctl icu library show 4567890 --json | jq -r .description | coachctl icu workout push --date 2026-10-21 --type Run --name "6x1k"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			var w icu.Object
			if err := c.Get(context.Background(), "/athlete/{athlete}/workouts/"+url.PathEscape(args[0]), nil, &w); err != nil {
				return err
			}
			if a.JSON {
				return a.printJSON(w)
			}
			line := fmt.Sprintf("%s · %s · %s", icu.Str(w, "id"), icu.Str(w, "type"), icu.Str(w, "name"))
			if v, ok := icu.Num(w, "moving_time"); ok && v > 0 {
				line += " · " + icu.Duration(v)
			}
			if v, ok := icu.Num(w, "icu_training_load"); ok && v > 0 {
				line += fmt.Sprintf(" · load %.0f", v)
			}
			if f := icu.Str(w, "folder_id"); f != "" {
				line += " · folder " + f
			}
			a.printf("%s\n", line)
			if d := strings.TrimSpace(icu.Str(w, "description")); d != "" {
				a.printf("\n%s\n", d)
			}
			return nil
		},
	}
}

func (a *App) icuLibrarySaveCmd() *cobra.Command {
	var folder, name, sport string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "save",
		Short: "Store a workout in a library folder (description on stdin)",
		Long: `Stores a reusable workout in a folder or plan of the library. The description,
read from stdin, uses Intervals.icu's workout text format, the same as
` + "`icu workout push`" + `. It does not put anything on the calendar.`,
		Example: `  coachctl icu library save --folder "Run intervals" --name "6x1k" --type Run --dry-run <<'EOF'
- 15m Z2 Pace
6x
- 1km Z4 Pace
- 2m Z1 Pace
- 10m Z2 Pace
EOF`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if folder == "" || name == "" || sport == "" {
				return usagef("--folder, --name and --type are required")
			}
			desc, err := a.readStdin("the workout description")
			if err != nil {
				return err
			}
			desc = strings.TrimSpace(desc)
			if desc == "" {
				return usagef("the workout description on stdin is empty")
			}
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			folders, err := a.icuFolders(c)
			if err != nil {
				return err
			}
			f, err := findFolder(folders, folder)
			if err != nil {
				return err
			}
			id, _ := icu.Num(f, "id")
			body := icu.Object{"folder_id": int64(id), "name": name, "type": sport, "description": desc}
			path := "/athlete/{athlete}/workouts"
			if dryRun {
				return a.dryRun("POST", path, body)
			}
			var out icu.Object
			if err := c.Send(context.Background(), http.MethodPost, path, nil, body, &out); err != nil {
				return err
			}
			if a.JSON {
				return a.printJSON(out)
			}
			a.printf("Saved workout %s %q in %s.\n", icu.Str(out, "id"), name, icu.Str(f, "name"))
			return nil
		},
	}
	cmd.Flags().StringVar(&folder, "folder", "", "folder or plan, id or exact name (required)")
	cmd.Flags().StringVar(&name, "name", "", "workout name (required)")
	cmd.Flags().StringVar(&sport, "type", "", "activity type: Run, Ride, Swim, … (required)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the request, send nothing")
	return cmd
}
