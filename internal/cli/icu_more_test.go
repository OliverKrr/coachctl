package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// request is one call the fake Intervals.icu server received.
type request struct {
	method, path, query string
	body                map[string]any
}

// fakeICUMore serves the endpoints of the analysis, logging and library
// commands with synthetic data and records every request.
func fakeICUMore(t *testing.T, e *env) *[]request {
	t.Helper()
	var got []request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "API_KEY" || p != "k3y" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		req := request{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&req.body)
		}
		got = append(got, req)
		w.Header().Set("Content-Type", "application/json")
		write := func(s string) { _, _ = io.WriteString(w, s) }
		switch key := r.Method + " " + r.URL.Path; key {
		case "GET /activity/i7/sft-analysis":
			write(`{"status":"AMBER","meaning":"Some fatigue","action":"Keep tomorrow easy",
				"reasons":[{"indicator":"HR_RISE","flag":"AMBER","flagged":true,"text":"HR rose more than usual"},{"indicator":"EFFICIENCY","flagged":false,"text":"Efficiency normal"}],
				"baselineTests":4,"efficiency":{"name":"Efficiency","units":"m/beat","today":1.52,"mean":1.55,"z":-0.8,"possible":true},
				"restingHR":{"baselineMean":44,"threshold":48,"highMornings":2,"recentMornings":5,"flagged":true},
				"hrv":{"baselineMean":60,"recentMean":52,"threshold":50,"flagged":false}}`)
		case "GET /athlete/i42/pace-curves.json":
			write(`{"list":[{"id":"42d","label":"42 days","distance":[400.0,1000.0,1609.34,5000.0],"values":[80,215,350,1150],
				"activity_id":["i1","i2","i2","i3"],"paceModels":[{"type":"CS","criticalSpeed":4.4,"dPrime":40,"inputPointIndexes":[1,2]}]}]}`)
		case "GET /athlete/i42/power-curves.json":
			write(`{"list":[{"id":"1y","label":"1 year","secs":[1,5,60,1200],"values":[800,700,350,250],"watts_per_kg":[11.4,10,5,3.571],
				"activity_id":["i4","i4","i5","i6"],"powerModels":[{"type":"MORTON_3P","criticalPower":240,"wPrime":15000,"pMax":800,"ftp":245}]}]}`)
		case "GET /athlete/i42/totals":
			write(`{"rows":[{"date":"2026-10-12","activities":3,"activity":{"moving_time":{"total":9000,"avg":3000,"count":3},"distance":{"total":30000},"icu_training_load":{"total":150}},
				"wellness":{"hrv":{"avg":55.25,"count":6}}}]}`)
		case "GET /athlete/i42/wellness/2026-10-17":
			write(`{"id":"2026-10-17","soreness":1,"hrv":58}`)
		case "PUT /athlete/i42/wellness/2026-10-17":
			write(`{"id":"2026-10-17","soreness":3,"hrv":58}`)
		case "GET /activity/i7":
			write(`{"id":"i7","name":"3x1k","type":"Run","icu_rpe":5}`)
		case "PUT /activity/i7":
			write(`{"id":"i7","name":"3x1k","icu_rpe":7,"feel":2}`)
		case "GET /activity/9":
			write(`{"id":"9","name":"Strava run","source":"STRAVA"}`)
		case "POST /activity/i7/messages":
			write(`{"id":555,"content":"nice"}`)
		case "GET /athlete/i42/events/77":
			write(`{"id":77,"category":"WORKOUT","start_date_local":"2026-10-16T00:00:00","type":"Run","name":"Easy 40"}`)
		case "POST /athlete/i42/events/77/mark-done":
			write(`{"id":"i99","name":"Easy 40"}`)
		case "GET /athlete/i42/folders":
			write(`[{"id":10,"name":"Run intervals","type":"FOLDER","num_workouts":1,"children":[{"id":501,"name":"6x1k","type":"Run","moving_time":3600,"icu_training_load":70}]},
				{"id":11,"name":"Base plan","type":"PLAN","num_workouts":0,"children":[]}]`)
		case "GET /athlete/i42/workouts/501":
			write(`{"id":501,"name":"6x1k","type":"Run","folder_id":10,"moving_time":3600,"description":"- 15m Z2 Pace\n6x\n- 1km Z4 Pace"}`)
		case "POST /athlete/i42/workouts":
			write(`{"id":502,"name":"Tempo"}`)
		default:
			t.Errorf("unexpected %s?%s", key, r.URL.RawQuery)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("INTERVALS_API_BASE", srv.URL)
	t.Setenv("INTERVALS_ATHLETE_ID", "i42")
	t.Setenv("INTERVALS_API_KEY", "k3y")
	return &got
}

func wantAll(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
}

func TestICUSFT(t *testing.T) {
	e := newEnv(t)
	fakeICUMore(t, e)
	out := e.ok("", "icu", "sft", "i7")
	wantAll(t, out, "SFT i7: AMBER", "Action: Keep tomorrow easy", "⚠ [HR_RISE/AMBER] HR rose more than usual",
		"· [EFFICIENCY] Efficiency normal", "Compared with 4 earlier test(s).", "Efficiency: 1.52 vs mean 1.55 m/beat (z -0.8, possible change)",
		"Resting HR: baseline 44 bpm, threshold 48, 2 of 5 recent mornings high ⚠ flagged", "HRV: recent 52 vs baseline 60, threshold 50\n")
}

func TestICUCurves(t *testing.T) {
	e := newEnv(t)
	got := fakeICUMore(t, e)
	out := e.ok("", "icu", "curves", "--type", "Run", "--curves", "42d", "--at", "400m,1km,1mi,10km")
	wantAll(t, out, "Run pace curves", "1km   3:35 (3:35/km)", "1mi   5:50 (3:37/km)", "10km  –", "42 days, CS model: CS 3:47/km, D' 40 m")
	if q := (*got)[0].query; !strings.Contains(q, "type=Run") || !strings.Contains(q, "curves=42d") {
		t.Errorf("query = %s", q)
	}
	js := e.ok("", "icu", "curves", "--type", "Ride", "--curves", "1y", "--at", "5s,1m,20m,1h", "--json")
	var res struct {
		Kind   string
		Curves []curveOut
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatal(err)
	}
	p := res.Curves[0].Points
	if res.Kind != "power" || *p[0].Value != 700 || p[0].ActivityID != "i4" || *p[2].WattsPerKg != 3.57 || p[3].Value != nil {
		t.Errorf("power points = %+v", p)
	}
	if _, ok := res.Curves[0].Models[0]["inputPointIndexes"]; ok || res.Curves[0].Models[0]["criticalPower"] != 240.0 {
		t.Errorf("models = %v", res.Curves[0].Models)
	}
	for _, bad := range [][]string{{"--type", "Run", "--at", "5s"}, {"--type", "Ride", "--at", "1km"}, {"--type", "Ride", "--gap"}, {}, {"--type", "Run", "--kind", "speed"}} {
		if _, _, code := e.run("", append([]string{"icu", "curves"}, bad...)...); code != ExitUsage {
			t.Errorf("curves %v: exit %d, want usage", bad, code)
		}
	}
}

func TestICUTotals(t *testing.T) {
	e := newEnv(t)
	got := fakeICUMore(t, e)
	out := e.ok("", "icu", "totals", "--days", "7", "--group-by", "week", "--wellness", "hrv")
	wantAll(t, out, "from        acts  moving_time  distance  icu_training_load  hrv avg", "2026-10-12  3     2:30:00      30.0 km   150                55.25")
	q := (*got)[0].query
	for _, w := range []string{"oldest=2026-10-11", "newest=2026-10-17", "groupBy=week", "wellnessFields=hrv", "activityFields=moving_time%2Cdistance%2Cicu_training_load"} {
		if !strings.Contains(q, w) {
			t.Errorf("query %s lacks %s", q, w)
		}
	}
	if _, _, code := e.run("", "icu", "totals", "--group-by", "fortnight"); code != ExitUsage {
		t.Errorf("bad --group-by: exit %d", code)
	}
}

func TestICUWellnessSet(t *testing.T) {
	e := newEnv(t)
	got := fakeICUMore(t, e)
	dry := e.ok("", "icu", "wellness", "set", "--soreness", "3", "--injury", "0", "--dry-run")
	wantAll(t, dry, "Wellness 2026-10-17: soreness 1 → 3, injury - → 0", "Dry run, nothing sent: PUT /athlete/{athlete}/wellness/2026-10-17")
	if n := len(*got); n != 1 || (*got)[0].method != http.MethodGet {
		t.Fatalf("dry run sent %+v", *got)
	}
	out := e.ok("", "icu", "wellness", "set", "--soreness", "3")
	wantAll(t, out, "Recorded wellness 2026-10-17: soreness 1 → 3")
	put := (*got)[len(*got)-1]
	if put.method != http.MethodPut || len(put.body) != 1 || put.body["soreness"] != 3.0 {
		t.Errorf("PUT = %+v, want only soreness", put)
	}
	for _, bad := range [][]string{{}, {"--soreness", "5"}, {"--injury", "-1"}, {"--hrv", "50"}, {"--mood", "2", "--date", "17.10.2026"}} {
		if _, _, code := e.run("", append([]string{"icu", "wellness", "set"}, bad...)...); code != ExitUsage {
			t.Errorf("wellness set %v: exit %d, want usage", bad, code)
		}
	}
}

func TestICUActivitySetAndComment(t *testing.T) {
	e := newEnv(t)
	got := fakeICUMore(t, e)
	dry := e.ok("", "icu", "activity", "set", "i7", "--rpe", "7", "--feel", "2", "--dry-run")
	wantAll(t, dry, `Activity i7 "3x1k": icu_rpe 5 → 7, feel - → 2`)
	out := e.ok("", "icu", "activity", "set", "i7", "--rpe", "7", "--feel", "2")
	wantAll(t, out, `Updated activity i7 "3x1k": icu_rpe 5 → 7, feel - → 2`)
	put := (*got)[len(*got)-1]
	if put.method != http.MethodPut || put.body["icu_rpe"] != 7.0 || put.body["feel"] != 2.0 || len(put.body) != 2 {
		t.Errorf("PUT = %+v", put)
	}
	if _, errOut, code := e.run("", "icu", "activity", "set", "9", "--rpe", "4"); code != ExitFailure || !strings.Contains(errOut, "Strava") {
		t.Errorf("strava activity: exit %d, %s", code, errOut)
	}
	if _, _, code := e.run("", "icu", "activity", "set", "i7", "--rpe", "11"); code != ExitUsage {
		t.Errorf("--rpe 11: exit %d", code)
	}
	// The plain activity view still takes the id.
	if _, _, code := e.run("", "icu", "activity", "set"); code != ExitUsage {
		t.Errorf("activity set without id: exit %d", code)
	}

	n := len(*got)
	dry = e.ok("Pace drifted.\n", "icu", "activity", "comment", "i7", "--dry-run")
	wantAll(t, dry, "Dry run, nothing sent: POST /activity/i7/messages", `"content": "Pace drifted."`)
	if len(*got) != n {
		t.Errorf("comment dry run sent a request")
	}
	out = e.ok("", "icu", "activity", "comment", "i7", "Nice", "work")
	wantAll(t, out, "Commented on activity i7 (message 555).")
	if b := (*got)[len(*got)-1].body; b["content"] != "Nice work" {
		t.Errorf("comment body = %v", b)
	}
}

func TestICUWorkoutDone(t *testing.T) {
	e := newEnv(t)
	got := fakeICUMore(t, e)
	dry := e.ok("", "icu", "workout", "done", "77", "--dry-run")
	wantAll(t, dry, `Would mark done:`, `"Easy 40"`, "POST /athlete/{athlete}/events/77/mark-done")
	if len(*got) != 1 {
		t.Errorf("dry run sent %d requests", len(*got))
	}
	out := e.ok("", "icu", "workout", "done", "77")
	wantAll(t, out, "Marked done:", "→ activity i99")
}

func TestICULibrary(t *testing.T) {
	e := newEnv(t)
	got := fakeICUMore(t, e)
	wantAll(t, e.ok("", "icu", "library"), "id  kind    workouts  name", "10  folder  1         Run intervals", "11  plan    0         Base plan")
	wantAll(t, e.ok("", "icu", "library", "--folder", "run INTERVALS"), "Run intervals (folder, id 10): 1 workout(s)", "501  Run   1:00:00   70    6x1k")
	wantAll(t, e.ok("", "icu", "library", "show", "501"), "501 · Run · 6x1k · 1:00:00 · folder 10", "6x\n- 1km Z4 Pace")
	if _, _, code := e.run("", "icu", "library", "--folder", "Nope"); code != ExitUsage {
		t.Errorf("unknown folder: exit %d", code)
	}
	desc := "- 20m Z3 Pace\n"
	dry := e.ok(desc, "icu", "library", "save", "--folder", "10", "--name", "Tempo", "--type", "Run", "--dry-run")
	wantAll(t, dry, "POST /athlete/{athlete}/workouts", `"folder_id": 10`)
	out := e.ok(desc, "icu", "library", "save", "--folder", "Run intervals", "--name", "Tempo", "--type", "Run")
	wantAll(t, out, `Saved workout 502 "Tempo" in Run intervals.`)
	if b := (*got)[len(*got)-1].body; b["folder_id"] != 10.0 || b["description"] != "- 20m Z3 Pace" {
		t.Errorf("save body = %v", b)
	}
}
