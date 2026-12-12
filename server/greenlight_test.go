package main

import (
	"testing"
	"time"
)

// The clock's colours over a week, in a made-up zone with a daylight-saving change.
func TestGreenChanges(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no zone data")
	}
	g := &GreenLight{School: GreenTimes{"19:30", "07:00"}, Weekend: GreenTimes{"20:30", "08:00"}, GreenFor: 60}
	at := func(s string) time.Time {
		tm, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	stateAt := func(s string) string { return greenChanges(g, at(s))[0].State }
	cases := []struct{ when, want string }{
		{"2026-12-09 12:00", "day"},   // Wednesday midday
		{"2026-12-09 19:29", "day"},   // just before a school-night bedtime
		{"2026-12-09 19:30", "red"},   // bedtime
		{"2026-12-10 03:00", "red"},   // the middle of the night
		{"2026-12-10 06:59", "red"},   // a minute before wake-up
		{"2026-12-10 07:00", "green"}, // wake-up
		{"2026-12-10 07:59", "green"},
		{"2026-12-10 08:00", "day"}, // green for an hour
		{"2026-12-11 19:45", "day"}, // Friday night ends on Saturday: the weekend bedtime (20:30)
		{"2026-12-11 20:30", "red"},
		{"2026-12-12 07:30", "red"}, // Saturday: up at 8
		{"2026-12-12 08:00", "green"},
		{"2026-12-13 19:30", "red"}, // Sunday night ends on a school morning
	}
	for _, c := range cases {
		if got := stateAt(c.when); got != c.want {
			t.Errorf("%s: got %s, want %s", c.when, got, c.want)
		}
	}

	// A one-off change for one morning.
	g.Exceptions = []GreenException{{Date: "2026-12-10", GreenTimes: GreenTimes{"21:00", "09:00"}}}
	if got := stateAt("2026-12-09 20:00"); got != "day" {
		t.Errorf("exception bedtime: got %s", got)
	}
	if got := stateAt("2026-12-10 08:30"); got != "red" {
		t.Errorf("exception wake-up: got %s", got)
	}
	g.Exceptions = nil

	// Green until bedtime.
	g.GreenFor = 0
	if got := stateAt("2026-12-10 15:00"); got != "green" {
		t.Errorf("green all day: got %s", got)
	}
	g.GreenFor = 60

	// The clocks go forward on 2027-03-14 in New York: 7:00 is still 7:00 on the clock.
	ch := greenChanges(g, at("2027-03-14 01:00"))
	var wake time.Time
	for _, c := range ch {
		if c.State == "green" {
			wake = time.UnixMilli(c.At).In(loc)
			break
		}
	}
	if wake.Hour() != 8 || wake.Minute() != 0 { // a Sunday: weekend wake-up at 8
		t.Errorf("DST morning wake-up: %v", wake)
	}

	// Changes come in order, without repeats, and cover two days.
	ch = greenChanges(g, at("2026-12-09 12:00"))
	for i := 1; i < len(ch); i++ {
		if ch[i].At <= ch[i-1].At || ch[i].State == ch[i-1].State {
			t.Fatalf("changes out of order or repeated: %v", ch)
		}
	}
	if last := time.UnixMilli(ch[len(ch)-1].At); last.Before(at("2026-12-11 07:00")) {
		t.Errorf("changes stop too soon: %v", last)
	}
}

func TestGreenTimesChecks(t *testing.T) {
	for _, c := range []struct {
		t  GreenTimes
		ok bool
	}{
		{GreenTimes{"19:30", "07:00"}, true},
		{GreenTimes{"00:30", "09:00"}, true},  // after midnight
		{GreenTimes{"07:00", "19:30"}, false}, // waking in the evening
		{GreenTimes{"7pm", "07:00"}, false},
		{GreenTimes{"13:00", "12:00"}, false}, // a 23-hour night
	} {
		if got := validGreenTimes(c.t); got != c.ok {
			t.Errorf("%v: got %v", c.t, got)
		}
	}
}

// Parents set clocks; a child sees only their own and can't change it; another child sees none.
func TestGreenLightAccess(t *testing.T) {
	f := newChatFamily(t)
	e := f.e
	e.cookie = f.owner
	e.status("PUT", "/api/admin/modules", "", map[string]any{"enabled": map[string]bool{"greenlight": true}, "setupDone": true})
	e.cookie = nil

	st, made := e.status("POST", "/api/greenlight", f.mom, map[string]any{"for": f.kidID, "school": map[string]string{"sleep": "19:00", "wake": "06:45"}})
	if st != 200 || made["id"] == nil || made["name"] != "Kid's clock" {
		t.Fatalf("parent creates: %d %v", st, made)
	}
	id := made["id"].(string)
	if st, _ := e.status("POST", "/api/greenlight", f.mom, map[string]any{"for": f.dadID}); st != 400 {
		t.Fatalf("a clock for a grown-up: %d", st)
	}
	if st, _ := e.status("POST", "/api/greenlight", f.kid, map[string]any{"for": f.kidID}); st != 403 {
		t.Fatalf("child creates: %d", st)
	}
	if st, _ := e.status("PUT", "/api/greenlight/"+id, f.kid, map[string]any{"off": true}); st != 403 {
		t.Fatalf("child changes: %d", st)
	}
	if st, _ := e.status("PUT", "/api/greenlight/"+id, f.teen, map[string]any{"off": true}); st != 403 {
		t.Fatalf("teen changes: %d", st)
	}
	count := func(tok string) int {
		st, out := e.status("GET", "/api/greenlight", tok, nil)
		if st != 200 {
			t.Fatalf("list: %d %v", st, out)
		}
		return len(out["clocks"].([]any))
	}
	if count(f.kid) != 1 || count(f.teen) != 0 || count(f.dad) != 1 {
		t.Fatalf("visibility: kid %d teen %d dad %d", count(f.kid), count(f.teen), count(f.dad))
	}
	if st, out := e.status("PUT", "/api/greenlight/"+id, f.dad, map[string]any{"school": map[string]string{"sleep": "07:00", "wake": "19:00"}}); st != 400 {
		t.Fatalf("bad times accepted: %d %v", st, out)
	}
	if st, _ := e.status("DELETE", "/api/greenlight/"+id, f.dad, nil); st != 204 {
		t.Fatalf("delete: %d", st)
	}
	if count(f.kid) != 0 {
		t.Fatal("deleted clock still shown")
	}
}
