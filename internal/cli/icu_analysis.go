package cli

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/OliverKrr/coachctl/internal/icu"
	"github.com/spf13/cobra"
)

// The analysis commands: Intervals.icu's own verdict on a submaximal fatigue
// test, best-effort curves, and totals with averages and spread.

func (a *App) icuSFTCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sft <activity-id>",
		Short: "Intervals.icu's verdict on a submaximal fatigue test: GREEN, WITHIN_NOISE, AMBER, RED",
		Long: `Intervals.icu compares a submaximal fatigue test (a fixed-intensity test the
athlete repeats, e.g. 10 minutes at a set heart rate or power) with the
athlete's earlier comparable tests and the wellness around them, and returns a
status with its reasoning: GREEN (fresh), WITHIN_NOISE, AMBER, RED (fatigued)
or INSUFFICIENT_DATA. The verdict is computed by Intervals.icu, not here, so
quote it rather than re-deriving it. An activity that holds no test answers
INSUFFICIENT_DATA with the reason "The activity has no test".`,
		Example: `  coachctl icu sft i98765432
  coachctl icu sft i98765432 --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			var out icu.Object
			if err := c.Get(context.Background(), "/activity/"+url.PathEscape(args[0])+"/sft-analysis", nil, &out); err != nil {
				return activityIDHint(err, args[0])
			}
			if a.JSON {
				return a.printJSON(out)
			}
			a.printSFT(args[0], out)
			return nil
		},
	}
	return cmd
}

func (a *App) printSFT(id string, o icu.Object) {
	a.printf("SFT %s: %s\n", id, icu.Str(o, "status"))
	if s := icu.Str(o, "meaning"); s != "" {
		a.printf("Meaning: %s\n", s)
	}
	if s := icu.Str(o, "action"); s != "" {
		a.printf("Action: %s\n", s)
	}
	if reasons, _ := o["reasons"].([]any); len(reasons) > 0 {
		a.printf("Reasons:\n")
		for _, raw := range reasons {
			r, _ := raw.(map[string]any)
			mark := "·"
			if b, _ := r["flagged"].(bool); b {
				mark = "⚠"
			}
			label := icu.Str(r, "indicator")
			if f := icu.Str(r, "flag"); f != "" {
				label += "/" + f
			}
			a.printf("  %s [%s] %s\n", mark, label, icu.Str(r, "text"))
		}
	}
	if n, ok := icu.Num(o, "baselineTests"); ok {
		a.printf("Compared with %d earlier test(s).\n", int(n))
	}
	var changes []string
	for _, key := range []string{"efficiency", "hrResponse", "hrRise", "hrRecovery"} {
		ch, ok := o[key].(map[string]any)
		if !ok {
			continue
		}
		name := icu.Str(ch, "name")
		if name == "" {
			name = key
		}
		line := name + ":"
		if v, ok := icu.Num(ch, "today"); ok {
			line += " " + trimNum(v)
		}
		if m, ok := icu.Num(ch, "mean"); ok {
			line += " vs mean " + trimNum(m)
		}
		if u := icu.Str(ch, "units"); u != "" {
			line += " " + u
		}
		if z, ok := icu.Num(ch, "z"); ok {
			line += fmt.Sprintf(" (z %+.1f", z)
			if b, _ := ch["clear"].(bool); b {
				line += ", clear change"
			} else if b, _ := ch["possible"].(bool); b {
				line += ", possible change"
			}
			line += ")"
		}
		changes = append(changes, line)
	}
	if len(changes) > 0 {
		a.printf("Against the earlier tests:\n")
		for _, l := range changes {
			a.printf("  %s\n", l)
		}
	}
	if v, ok := icu.Num(o, "rpeChange"); ok {
		a.printf("RPE change: %+g\n", v)
	}
	if r, ok := o["restingHR"].(map[string]any); ok {
		line := "Resting HR:"
		if m, ok := icu.Num(r, "baselineMean"); ok {
			line += " baseline " + trimNum(m) + " bpm"
		}
		if t, ok := icu.Num(r, "threshold"); ok {
			line += ", threshold " + trimNum(t)
		}
		if hi, ok := icu.Num(r, "highMornings"); ok {
			rec, _ := icu.Num(r, "recentMornings")
			line += fmt.Sprintf(", %d of %d recent mornings high", int(hi), int(rec))
		}
		a.printf("%s%s\n", line, flaggedSuffix(r))
	}
	if h, ok := o["hrv"].(map[string]any); ok {
		line := "HRV:"
		if m, ok := icu.Num(h, "recentMean"); ok {
			line += " recent " + trimNum(m)
		}
		if m, ok := icu.Num(h, "baselineMean"); ok {
			line += " vs baseline " + trimNum(m)
		}
		if t, ok := icu.Num(h, "threshold"); ok {
			line += ", threshold " + trimNum(t)
		}
		a.printf("%s%s\n", line, flaggedSuffix(h))
	}
	if s, ok := o["sleep"].(map[string]any); ok {
		line := "Sleep:"
		if m, ok := icu.Num(s, "recentMean"); ok {
			line += " recent " + sleepHours(m)
		}
		if m, ok := icu.Num(s, "usualMean"); ok {
			line += " vs usual " + sleepHours(m)
		}
		if p, ok := icu.Num(s, "points"); ok {
			line += ", points " + trimNum(p)
		}
		a.printf("%s\n", line)
	}
	if flags, _ := o["flags"].([]any); len(flags) > 0 {
		parts := make([]string, 0, len(flags))
		for _, f := range flags {
			parts = append(parts, fmt.Sprint(f))
		}
		a.printf("Flags: %s\n", strings.Join(parts, ", "))
	}
}

func flaggedSuffix(o map[string]any) string {
	if b, _ := o["flagged"].(bool); b {
		return " ⚠ flagged"
	}
	return ""
}

// sleepHours renders a sleep mean in hours whether the API gave hours or seconds.
func sleepHours(v float64) string {
	if v > 24 {
		v /= 3600
	}
	return fmt.Sprintf("%.1fh", v)
}

func trimNum(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// curvePoint is one duration (seconds) or distance (metres) a curve is read at.
type curvePoint struct {
	Label string
	Value float64
}

const defaultDurations = "5s,15s,30s,1m,2m,3m,5m,10m,20m,30m,1h,2h"

func defaultDistances(swim bool) string {
	if swim {
		return "50m,100m,200m,400m,800m,1500m,3800m"
	}
	return "400m,1km,1mi,3km,5km,10km,half,marathon"
}

func parseCurvePoints(spec string, dist bool) ([]curvePoint, error) {
	var out []curvePoint
	for _, raw := range strings.Split(spec, ",") {
		p := strings.ToLower(strings.TrimSpace(raw))
		if p == "" {
			continue
		}
		parse := parseSeconds
		if dist {
			parse = parseDistance
		}
		v, err := parse(p)
		if err != nil {
			return nil, err
		}
		out = append(out, curvePoint{Label: p, Value: v})
	}
	if len(out) == 0 {
		return nil, usagef("--at names no point")
	}
	return out, nil
}

func parseSeconds(p string) (float64, error) {
	units := map[byte]float64{'s': 1, 'm': 60, 'h': 3600}
	if len(p) > 1 {
		if mult, ok := units[p[len(p)-1]]; ok {
			if n, err := strconv.ParseFloat(p[:len(p)-1], 64); err == nil && n > 0 {
				return n * mult, nil
			}
		}
	}
	return 0, usagef("--at %q: durations are like 5s, 1m, 20m, 1h (pace curves take distances)", p)
}

func parseDistance(p string) (float64, error) {
	switch p {
	case "mi", "mile":
		return 1609.344, nil
	case "half", "hm":
		return 21097.5, nil
	case "marathon":
		return 42195, nil
	}
	for _, u := range []struct {
		suffix string
		mult   float64
	}{{"km", 1000}, {"mi", 1609.344}, {"m", 1}} {
		if n, err := strconv.ParseFloat(strings.TrimSuffix(p, u.suffix), 64); strings.HasSuffix(p, u.suffix) && err == nil && n > 0 {
			return n * u.mult, nil
		}
	}
	return 0, usagef("--at %q: distances are like 400m, 1km, 5km, 1mi, half, marathon (power and HR curves take durations)", p)
}

// curveValue is one curve read at one point. Value is watts, bpm, or for
// pace curves the best time in seconds over the distance.
type curveValue struct {
	At         string   `json:"at"`
	Value      *float64 `json:"value"`
	Pace       string   `json:"pace,omitempty"`
	WattsPerKg *float64 `json:"watts_per_kg,omitempty"`
	ActivityID string   `json:"activity_id,omitempty"`
}

type curveOut struct {
	ID     string           `json:"id"`
	Label  string           `json:"label"`
	Start  string           `json:"start_date_local,omitempty"`
	End    string           `json:"end_date_local,omitempty"`
	Points []curveValue     `json:"points"`
	Models []map[string]any `json:"models,omitempty"`
}

func (a *App) icuCurvesCmd() *cobra.Command {
	var sport, kind, curves, at string
	var gap bool
	cmd := &cobra.Command{
		Use:   "curves",
		Short: "Best-effort curves: power, pace or HR at set durations or distances, with fitted models",
		Long: `Best efforts from Intervals.icu's curves, read at fixed points: durations for
power and HR (5s … 2h), distances for pace (400m … marathon; 50m … 3800m for
swims). Each point names the activity that set it: open that activity before
quoting a best, since a GPS or power spike makes a false one. Power curves
carry the fitted models (critical power, W', pMax, FTP), pace curves the
critical-speed model (CS shown as pace, D'). --type stands for the sport
family, so Run includes treadmill and trail runs. Curve codes: 42d, 90d, 1y,
s0 (this season), s1, all, r.2026-01-01.2026-06-30; -kj0 or -kj1 on a power
code (90d-kj0) gives the durability curve: power only after the athlete's
first or second work threshold (after_kj0/after_kj1 in the sport settings).`,
		Example: `  coachctl icu curves --type Run --curves 42d,1y
  coachctl icu curves --type Ride --curves 90d --at 1m,5m,20m,1h
  coachctl icu curves --type Run --kind hr --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sport == "" {
				return usagef("--type is required (Run, Ride, Swim, …)")
			}
			lower := strings.ToLower(sport)
			swim := strings.Contains(lower, "swim")
			if kind == "" {
				kind = "power"
				for _, s := range []string{"run", "walk", "hike", "swim"} {
					if strings.Contains(lower, s) {
						kind = "pace"
					}
				}
			}
			endpoint, ok := map[string]string{"power": "power-curves", "hr": "hr-curves", "pace": "pace-curves"}[kind]
			if !ok {
				return usagef("--kind %q: one of power, pace, hr", kind)
			}
			if gap && kind != "pace" {
				return usagef("--gap applies to pace curves only")
			}
			spec := at
			if spec == "" {
				spec = defaultDurations
				if kind == "pace" {
					spec = defaultDistances(swim)
				}
			}
			points, err := parseCurvePoints(spec, kind == "pace")
			if err != nil {
				return err
			}
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			q := url.Values{"type": {sport}, "curves": {curves}}
			if gap {
				q.Set("gap", "true")
			}
			var resp struct {
				List []icu.Object `json:"list"`
			}
			if err := c.Get(context.Background(), "/athlete/{athlete}/"+endpoint+".json", q, &resp); err != nil {
				return err
			}
			outs := make([]curveOut, 0, len(resp.List))
			for _, cv := range resp.List {
				outs = append(outs, readCurve(cv, kind, points, swim))
			}
			if a.JSON {
				return a.printJSON(map[string]any{"type": sport, "kind": kind, "gap": gap, "curves": outs})
			}
			a.printCurves(sport, kind, gap, points, outs, swim)
			return nil
		},
	}
	cmd.Flags().StringVar(&sport, "type", "", "sport: Run, Ride, Swim, … (required)")
	cmd.Flags().StringVar(&kind, "kind", "", "power, pace or hr (default pace for runs, walks, hikes and swims, else power)")
	cmd.Flags().StringVar(&curves, "curves", "42d,1y", "comma-separated curve codes")
	cmd.Flags().StringVar(&at, "at", "", "points to read: durations (5s,1m,20m,1h) or, for pace, distances (1km,5km,half)")
	cmd.Flags().BoolVar(&gap, "gap", false, "grade-adjusted pace curves")
	return cmd
}

func floatsOf(o icu.Object, key string) []float64 {
	arr, _ := o[key].([]any)
	out := make([]float64, len(arr))
	for i, v := range arr {
		out[i] = math.NaN()
		if f, ok := v.(float64); ok {
			out[i] = f
		}
	}
	return out
}

// curveIndex finds the point a curve holds at x: the exact second for
// duration curves, and for pace curves a distance within 0.5%, since the API
// lists metric and imperial distances with float noise (1609.34 for a mile).
func curveIndex(xs []float64, x float64, dist bool) int {
	best, bestDiff := -1, math.Inf(1)
	for i, v := range xs {
		d := math.Abs(v - x)
		if d < bestDiff {
			best, bestDiff = i, d
		}
	}
	tol := 0.5
	if dist {
		tol = x * 0.005
	}
	if best < 0 || bestDiff > tol {
		return -1
	}
	return best
}

func readCurve(cv icu.Object, kind string, points []curvePoint, swim bool) curveOut {
	out := curveOut{
		ID: icu.Str(cv, "id"), Label: icu.Str(cv, "label"),
		Start: icu.Str(cv, "start_date_local"), End: icu.Str(cv, "end_date_local"),
	}
	xKey := "secs"
	if kind == "pace" {
		xKey = "distance"
	}
	xs, vals, wkg := floatsOf(cv, xKey), floatsOf(cv, "values"), floatsOf(cv, "watts_per_kg")
	acts, _ := cv["activity_id"].([]any)
	for _, p := range points {
		v := curveValue{At: p.Label}
		if i := curveIndex(xs, p.Value, kind == "pace"); i >= 0 && i < len(vals) && !math.IsNaN(vals[i]) {
			val := vals[i]
			v.Value = &val
			if kind == "pace" && val > 0 {
				v.Pace = icu.Pace(xs[i]/val, swim)
			}
			if i < len(wkg) && !math.IsNaN(wkg[i]) {
				w := math.Round(wkg[i]*100) / 100
				v.WattsPerKg = &w
			}
			if i < len(acts) {
				v.ActivityID = fmt.Sprint(acts[i])
			}
		}
		out.Points = append(out.Points, v)
	}
	for _, key := range []string{"powerModels", "paceModels"} {
		ms, _ := cv[key].([]any)
		for _, m := range ms {
			if mo, ok := m.(map[string]any); ok {
				delete(mo, "inputPointIndexes")
				out.Models = append(out.Models, mo)
			}
		}
	}
	return out
}

func (a *App) printCurves(sport, kind string, gap bool, points []curvePoint, outs []curveOut, swim bool) {
	title := map[string]string{"power": "power", "pace": "pace", "hr": "heart-rate"}[kind]
	if gap {
		title = "grade-adjusted pace"
	}
	if len(outs) == 0 {
		a.printf("No %s curves for %s.\n", title, sport)
		return
	}
	a.printf("%s %s curves\n", sport, title)
	header := []string{"at"}
	for _, o := range outs {
		header = append(header, o.Label)
	}
	rows := [][]string{header}
	for i, p := range points {
		row := []string{p.Label}
		for _, o := range outs {
			row = append(row, curveCell(o.Points[i], kind))
		}
		rows = append(rows, row)
	}
	a.printGrid(rows)
	for _, o := range outs {
		for _, m := range o.Models {
			a.printf("%s, %s model: %s\n", o.Label, icu.Str(m, "type"), modelLine(m, swim))
		}
	}
	a.printf("Each best names its activity in --json; check it before quoting a best.\n")
}

func curveCell(v curveValue, kind string) string {
	if v.Value == nil {
		return "–"
	}
	switch kind {
	case "pace":
		return clock(*v.Value) + " (" + v.Pace + ")"
	case "hr":
		return fmt.Sprintf("%.0f bpm", *v.Value)
	}
	s := fmt.Sprintf("%.0f W", *v.Value)
	if v.WattsPerKg != nil {
		s += fmt.Sprintf(" %.2f W/kg", *v.WattsPerKg)
	}
	return s
}

func modelLine(m map[string]any, swim bool) string {
	var parts []string
	if v, ok := icu.Num(m, "criticalPower"); ok {
		parts = append(parts, fmt.Sprintf("CP %.0f W", v))
	}
	if v, ok := icu.Num(m, "wPrime"); ok {
		parts = append(parts, fmt.Sprintf("W' %.0f J", v))
	}
	if v, ok := icu.Num(m, "pMax"); ok {
		parts = append(parts, fmt.Sprintf("pMax %.0f W", v))
	}
	if v, ok := icu.Num(m, "ftp"); ok {
		parts = append(parts, fmt.Sprintf("FTP %.0f W", v))
	}
	if v, ok := icu.Num(m, "criticalSpeed"); ok {
		parts = append(parts, "CS "+icu.Pace(v, swim))
	}
	if v, ok := icu.Num(m, "dPrime"); ok {
		parts = append(parts, fmt.Sprintf("D' %.0f m", v))
	}
	return strings.Join(parts, ", ")
}

// printGrid prints rows as left-aligned columns.
func (a *App) printGrid(rows [][]string) {
	widths := map[int]int{}
	for _, r := range rows {
		for i, c := range r {
			widths[i] = max(widths[i], utf8.RuneCountInString(c))
		}
	}
	for _, r := range rows {
		var b strings.Builder
		for i, c := range r {
			if i > 0 {
				b.WriteString("  ")
			}
			b.WriteString(c)
			if i < len(r)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)))
			}
		}
		a.printf("%s\n", b.String())
	}
}

var defaultTotalsActivity = []string{"moving_time", "distance", "icu_training_load"}

func (a *App) icuTotalsCmd() *cobra.Command {
	var r dateRange
	var groupBy, sport string
	var actFields, wellFields []string
	cmd := &cobra.Command{
		Use:   "totals",
		Short: "Totals and averages per day, week, month or year: activity and wellness fields",
		Long: `Intervals.icu's own aggregation over a date range: for each group, the number
of activities and, per field, total, average, count and standard deviation.
Activity fields are activity API names (moving_time, distance,
icu_training_load, average_heartrate, …); wellness fields are wellness API
names (hrv, restingHR, sleepSecs, weight, …), averaged over the days that
have them. --type limits activities to one sport.`,
		Example: `  coachctl icu totals --days 90 --group-by month
  coachctl icu totals --since 2026-01-01 --group-by week --type Run
  coachctl icu totals --days 28 --wellness hrv,restingHR --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !slices.Contains([]string{"day", "week", "month", "year", "all"}, groupBy) {
				return usagef("--group-by %q: one of day, week, month, year, all", groupBy)
			}
			since, until, err := a.resolveRange(r)
			if err != nil {
				return err
			}
			c, err := a.icuClient()
			if err != nil {
				return err
			}
			q := url.Values{"oldest": {since}, "newest": {until}, "groupBy": {groupBy}}
			if len(actFields) > 0 {
				q.Set("activityFields", strings.Join(actFields, ","))
			}
			if len(wellFields) > 0 {
				q.Set("wellnessFields", strings.Join(wellFields, ","))
			}
			if sport != "" {
				q.Set("type", sport)
			}
			var out icu.Object
			if err := c.Get(context.Background(), "/athlete/{athlete}/totals", q, &out); err != nil {
				return err
			}
			if a.JSON {
				return a.printJSON(out)
			}
			a.printTotals(out, since, until, actFields, wellFields)
			return nil
		},
	}
	r.flags(cmd, 28)
	cmd.Flags().StringVar(&groupBy, "group-by", "week", "day, week, month, year or all")
	cmd.Flags().StringVar(&sport, "type", "", "only activities of this sport (Run, Ride, …)")
	cmd.Flags().StringSliceVar(&actFields, "activity", defaultTotalsActivity, "activity fields to total")
	cmd.Flags().StringSliceVar(&wellFields, "wellness", nil, "wellness fields to average (hrv, restingHR, sleepSecs, …)")
	return cmd
}

func (a *App) printTotals(out icu.Object, since, until string, actFields, wellFields []string) {
	rows, _ := out["rows"].([]any)
	if len(rows) == 0 {
		a.printf("No activities or wellness %s – %s.\n", since, until)
		return
	}
	header := append([]string{"from", "acts"}, actFields...)
	for _, f := range wellFields {
		header = append(header, f+" avg")
	}
	grid := [][]string{header}
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		line := []string{icu.Str(row, "date"), icu.Str(row, "activities")}
		act, _ := row["activity"].(map[string]any)
		for _, f := range actFields {
			agg, _ := act[f].(map[string]any)
			v, ok := icu.Num(agg, "total")
			line = append(line, totalCell(f, v, ok))
		}
		well, _ := row["wellness"].(map[string]any)
		for _, f := range wellFields {
			agg, _ := well[f].(map[string]any)
			v, ok := icu.Num(agg, "avg")
			line = append(line, totalCell(f, v, ok))
		}
		grid = append(grid, line)
	}
	a.printGrid(grid)
}

func totalCell(field string, v float64, ok bool) string {
	switch {
	case !ok:
		return "–"
	case strings.HasSuffix(field, "_time") || field == "sleepSecs" || field == "elapsed_time":
		return icu.Duration(v)
	case field == "distance":
		return fmt.Sprintf("%.1f km", v/1000)
	}
	return trimNum(v)
}
