package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/OliverKrr/coachctl/internal/apierr"
	"github.com/OliverKrr/coachctl/internal/icu"
	"github.com/OliverKrr/coachctl/internal/store"
	"github.com/spf13/cobra"
)

// The logging commands: what the athlete reports (wellness scores, how an
// activity felt, a note on it) and marking a planned workout done.

// intFlag is one integer field a logging command can set.
type intFlag struct {
	flag, key, help string
	min, max        int
}

// setIntFlags copies the changed integer flags into fields, checking ranges.
func setIntFlags(cmd *cobra.Command, specs []intFlag, vals map[string]*int, fields icu.Object) error {
	for _, s := range specs {
		if !cmd.Flags().Changed(s.flag) {
			continue
		}
		v := *vals[s.flag]
		if v < s.min || v > s.max {
			return usagef("--%s %d is out of range: %s", s.flag, v, s.help)
		}
		fields[s.key] = v
	}
	return nil
}

// fieldChanges renders old → new for each written field, in keys order.
func fieldChanges(old, fields icu.Object, keys []string) string {
	var out []string
	for _, k := range keys {
		nv, ok := fields[k]
		if !ok {
			continue
		}
		ov := icu.Str(old, k)
		if ov == "" {
			ov = "-"
		}
		if s, ok := nv.(string); ok && (k == "description" || k == "comments") && len(s) > 40 {
			out = append(out, k+" replaced")
			continue
		}
		out = append(out, fmt.Sprintf("%s %s → %v", k, ov, nv))
	}
	return strings.Join(out, ", ")
}

var wellnessFlags = []intFlag{
	{"soreness", "soreness", "1 = none … 4 = high", 1, 4},
	{"fatigue", "fatigue", "1 = fresh … 4 = very tired (how the athlete feels, not ATL)", 1, 4},
	{"stress", "stress", "1 = relaxed … 4 = very stressed", 1, 4},
	{"mood", "mood", "1 = great … 4 = grumpy", 1, 4},
	{"motivation", "motivation", "1 = extreme … 4 = none", 1, 4},
	{"sleep-quality", "sleepQuality", "1 = great … 4 = poor", 1, 4},
	{"injury", "injury", "0 = none, higher is worse (up to 4)", 0, 4},
}

func (a *App) icuWellnessSetCmd() *cobra.Command {
	var date string
	var comments string
	var dryRun bool
	vals := map[string]*int{}
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Record the athlete's subjective scores for a day: soreness, fatigue, stress, mood, …",
		Long: `Writes the subjective wellness fields the athlete reports, for one day (default
today in the athlete's timezone). Scores run 1–4 with 1 = good and 4 = bad;
injury is 0 for none. Only the fields given are sent, so device data on that
day (HRV, resting HR, sleep, steps) stays as the watch wrote it: this command
cannot write device fields at all. --comments replaces the day's comment.
--dry-run reads the day and shows old → new without writing.`,
		Example: `  coachctl icu wellness set --soreness 3 --fatigue 2 --dry-run
  coachctl icu wellness set --date 2026-10-16 --injury 1 --comments "left calf tight"`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fields := icu.Object{}
			if err := setIntFlags(cmd, wellnessFlags, vals, fields); err != nil {
				return err
			}
			if cmd.Flags().Changed("comments") {
				fields["comments"] = comments
			}
			if len(fields) == 0 {
				return usagef("nothing to record: pass --soreness, --fatigue, --stress, --mood, --motivation, --sleep-quality, --injury or --comments")
			}
			if date == "" {
				loc, err := a.location()
				if err != nil {
					return err
				}
				date = a.Now().In(loc).Format("2006-01-02")
			} else if _, err := store.ParseDate(date); err != nil {
				return err
			}
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			ctx := context.Background()
			path := "/athlete/{athlete}/wellness/" + date
			old := icu.Object{}
			if err := c.Get(ctx, path, nil, &old); err != nil && !isNotFound(err) {
				return err
			}
			keys := []string{"soreness", "fatigue", "stress", "mood", "motivation", "sleepQuality", "injury", "comments"}
			if dryRun {
				if !a.JSON {
					a.printf("Wellness %s: %s\n", date, fieldChanges(old, fields, keys))
				}
				return a.dryRun("PUT", path, fields)
			}
			var out icu.Object
			if err := c.Send(ctx, http.MethodPut, path, nil, fields, &out); err != nil {
				return err
			}
			if a.JSON {
				return a.printJSON(out)
			}
			a.printf("Recorded wellness %s: %s\n", date, fieldChanges(old, fields, keys))
			return nil
		},
	}
	for _, f := range wellnessFlags {
		vals[f.flag] = cmd.Flags().Int(f.flag, 0, f.help)
	}
	cmd.Flags().StringVar(&date, "date", "", "day, YYYY-MM-DD (default today)")
	cmd.Flags().StringVar(&comments, "comments", "", "the day's wellness comment (replaces it)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show old → new, write nothing")
	return cmd
}

func isNotFound(err error) bool {
	var e *apierr.Error
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

var activityFlags = []intFlag{
	{"rpe", "icu_rpe", "RPE 1 = very easy … 10 = maximal", 1, 10},
	{"feel", "feel", "1 = strong … 5 = weak", 1, 5},
}

func (a *App) icuActivitySetCmd() *cobra.Command {
	var name string
	var fromStdin, dryRun bool
	vals := map[string]*int{}
	cmd := &cobra.Command{
		Use:   "set <activity-id>",
		Short: "Record how an activity went: RPE, feel, name, description",
		Long: `Changes the athlete-entered fields of a completed activity. --rpe writes the
RPE Intervals.icu shows and uses for session load (icu_rpe, 1–10); --feel runs
1 = strong … 5 = weak. Only the fields given are sent; the recorded data is
never touched. Activities imported from Strava cannot be changed through the
API. --dry-run reads the activity and shows old → new without writing.`,
		Example: `  coachctl icu activity set i98765432 --rpe 7 --feel 2
  coachctl icu activity set i98765432 --name "6x1k @ 10k pace" --dry-run
  coachctl icu activity set i98765432 --description-stdin <<'EOF'
Windy on the way back, legs fine.
EOF`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields := icu.Object{}
			if err := setIntFlags(cmd, activityFlags, vals, fields); err != nil {
				return err
			}
			if name != "" {
				fields["name"] = name
			}
			if fromStdin {
				desc, err := a.readStdin("the new description")
				if err != nil {
					return err
				}
				fields["description"] = strings.TrimSpace(desc)
			}
			if len(fields) == 0 {
				return usagef("nothing to change: pass --rpe, --feel, --name or --description-stdin")
			}
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			ctx := context.Background()
			old, err := c.Activity(ctx, args[0], false)
			if err != nil {
				return activityIDHint(err, args[0])
			}
			if isStravaStub(old) {
				return fmt.Errorf("activity %s came in through Strava, and the Intervals.icu API cannot change such activities: change it at its source", args[0])
			}
			keys := []string{"name", "icu_rpe", "feel", "description"}
			path := "/activity/" + url.PathEscape(args[0])
			if dryRun {
				if !a.JSON {
					a.printf("Activity %s %q: %s\n", args[0], icu.Str(old, "name"), fieldChanges(old, fields, keys))
				}
				return a.dryRun("PUT", path, fields)
			}
			var out icu.Object
			if err := c.Send(ctx, http.MethodPut, path, nil, fields, &out); err != nil {
				return err
			}
			if a.JSON {
				return a.printJSON(out)
			}
			a.printf("Updated activity %s %q: %s\n", args[0], icu.Str(old, "name"), fieldChanges(old, fields, keys))
			return nil
		},
	}
	for _, f := range activityFlags {
		vals[f.flag] = cmd.Flags().Int(f.flag, 0, f.help)
	}
	cmd.Flags().StringVar(&name, "name", "", "new name")
	cmd.Flags().BoolVar(&fromStdin, "description-stdin", false, "replace the description with stdin")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show old → new, write nothing")
	return cmd
}

func (a *App) icuActivityCommentCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "comment <activity-id> [text]",
		Short: "Post a comment on an activity (text as arguments or on stdin)",
		Long: `Adds a comment to the activity's discussion on Intervals.icu, where the
athlete (and a coach they share with) sees it next to the activity. Comments
cannot be edited or removed through coachctl, so check the text first; the
coaching record stays in the journal.`,
		Example: `  coachctl icu activity comment i98765432 "Even splits, good control on the last rep."
  coachctl icu activity comment i98765432 --dry-run <<'EOF'
Pace drifted in rep 5: start the last two 3 s/km slower next time.
EOF`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, err := a.textArg(args[1:], "the comment")
			if err != nil {
				return err
			}
			text = strings.TrimSpace(text)
			if text == "" {
				return usagef("the comment is empty")
			}
			body := icu.Object{"content": text}
			path := "/activity/" + url.PathEscape(args[0]) + "/messages"
			if dryRun {
				return a.dryRun("POST", path, body)
			}
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			var out icu.Object
			if err := c.Send(context.Background(), http.MethodPost, path, nil, body, &out); err != nil {
				return activityIDHint(err, args[0])
			}
			if a.JSON {
				return a.printJSON(out)
			}
			a.printf("Commented on activity %s (message %s).\n", args[0], icu.Str(out, "id"))
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the request, send nothing")
	return cmd
}

func (a *App) icuWorkoutDoneCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "done <event-id>",
		Short: "Mark a planned workout done without a recording (creates a manual activity)",
		Long: `For a session that was done but not recorded (no watch, failed upload): Intervals.icu
creates a manual activity from the planned workout, with its planned duration and load,
and pairs it with the event. Do not use it for a session a device recorded: that
activity syncs and pairs by itself, and marking it done as well counts it twice.`,
		Example: "  coachctl icu workout done 12345678 --dry-run",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			ctx := context.Background()
			ev, err := c.Event(ctx, args[0])
			if err != nil {
				return err
			}
			path := "/athlete/{athlete}/events/" + url.PathEscape(args[0]) + "/mark-done"
			if dryRun {
				if !a.JSON {
					a.printf("Would mark done: %s\n", eventLine(ev, false))
				}
				return a.dryRun("POST", path, nil)
			}
			var out icu.Object
			if err := c.Send(ctx, http.MethodPost, path, nil, nil, &out); err != nil {
				return err
			}
			if a.JSON {
				return a.printJSON(out)
			}
			a.printf("Marked done: %s", eventLine(ev, false))
			if id := icu.Str(out, "id"); id != "" {
				a.printf(" → activity %s", id)
			}
			a.printf("\n")
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show the event, send nothing")
	return cmd
}
