package main

// Green Light Clock: a wake-up clock for a young child. Red means stay in bed (or play quietly);
// green means it's time to get up. Parents set it for a child, or for a shared display (a wall
// or counter panel): bedtime and wake-up on school mornings and on weekend mornings, and one-off
// exceptions for a particular morning (a holiday, an early flight).
//
// A night belongs to the morning it ends on: Saturday morning's schedule (weekend) sets both
// Friday's bedtime and Saturday's wake-up; Sunday night ends on a school morning, so it uses the
// school-morning bedtime. Times are in the family's time zone (familytime.go), so the clock
// changes keep working across daylight-saving changes.
//
// Devices get the next two days of changes with each answer, so a tablet that loses its
// connection (or restarts) keeps the right colour without the server. It's a helpful signal for
// small children, nothing more: no sound, no keeping the screen awake, no locking anything.

import (
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

// GreenLight is one clock.
type GreenLight struct {
	ID   string `json:"id"`
	Name string `json:"name"` // "Sam's clock"
	// For: a child's member id, or a display's. A display shows its own clocks and those of the
	// children its kids' tablet is for.
	For        string           `json:"for"`
	School     GreenTimes       `json:"school"`                // school (week) mornings
	Weekend    GreenTimes       `json:"weekend"`               // weekend mornings
	Days       []string         `json:"weekendDays,omitempty"` // which mornings are weekend ones (default sat, sun)
	GreenFor   int              `json:"greenFor"`              // minutes green stays on after wake-up (0: until bedtime)
	Exceptions []GreenException `json:"exceptions,omitempty"`
	Off        bool             `json:"off,omitempty"` // paused by a parent
}

// GreenTimes: bedtime (the evening before; a time before noon means after midnight) and wake-up.
type GreenTimes struct {
	Sleep string `json:"sleep"` // "19:30"
	Wake  string `json:"wake"`  // "07:00"
}

// GreenException: different times for the night ending on one morning.
type GreenException struct {
	Date string `json:"date"` // the morning, YYYY-MM-DD
	GreenTimes
}

// GreenChange: from At (unix ms) the clock shows State: red, green or day (neither).
type GreenChange struct {
	At    int64  `json:"at"`
	State string `json:"state"`
}

const (
	maxGreenLights  = 30
	maxGreenExcepts = 30
)

var greenDays = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

func validGreenTimes(t GreenTimes) bool {
	if !clockOnly.MatchString(t.Sleep) || !clockOnly.MatchString(t.Wake) {
		return false
	}
	s, wk := greenSleepOffset(t.Sleep), clockMinutes(t.Wake)
	return wk > s && wk-s <= 18*60 && wk >= 3*60 && wk <= 14*60 // a night of at most 18 hours, waking between 3am and 2pm
}

// greenSleepOffset: bedtime in minutes from the morning's midnight (negative: the evening before).
func greenSleepOffset(sleep string) int {
	m := clockMinutes(sleep)
	if m >= 12*60 {
		return m - 24*60
	}
	return m
}

// timesFor: the times for the night ending on the morning of day.
func (g *GreenLight) timesFor(day time.Time) GreenTimes {
	date := day.Format("2006-01-02")
	for _, e := range g.Exceptions {
		if e.Date == date {
			return e.GreenTimes
		}
	}
	weekend := g.Days
	if len(weekend) == 0 {
		weekend = []string{"sat", "sun"}
	}
	if slices.Contains(weekend, greenDays[day.Weekday()]) {
		return g.Weekend
	}
	return g.School
}

// greenChanges: the clock's changes from shortly before now to the next two days, oldest first,
// starting with the state at now.
func greenChanges(g *GreenLight, now time.Time) []GreenChange {
	type ev struct {
		t     time.Time
		state string
	}
	var evs []ev
	base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for d := -1; d <= 3; d++ {
		morning := base.AddDate(0, 0, d)
		t := g.timesFor(morning)
		sleep := clockAtOffset(morning, greenSleepOffset(t.Sleep))
		wake := clockAtOffset(morning, clockMinutes(t.Wake))
		evs = append(evs, ev{sleep, "red"}, ev{wake, "green"})
		if g.GreenFor > 0 {
			evs = append(evs, ev{wake.Add(time.Duration(g.GreenFor) * time.Minute), "day"})
		}
	}
	sort.SliceStable(evs, func(i, j int) bool { return evs[i].t.Before(evs[j].t) })
	// The state at now: the last change at or before it. A green that runs into the next bedtime
	// simply ends there (green-for longer than the day).
	state, out := "day", []GreenChange{}
	for _, e := range evs {
		if !e.t.After(now) {
			state = e.state
		}
	}
	out = append(out, GreenChange{now.UnixMilli(), state})
	until := now.Add(48 * time.Hour)
	for _, e := range evs {
		if e.t.After(now) && !e.t.After(until) && e.state != out[len(out)-1].State {
			out = append(out, GreenChange{e.t.UnixMilli(), e.state})
		}
	}
	return out
}

// clockAtOffset: midnight of day plus mins (which may be negative), as a wall-clock time, so a
// 7:00 wake-up is 7:00 on the clock even on the morning the clocks change.
func clockAtOffset(day time.Time, mins int) time.Time {
	d := day
	for mins < 0 {
		d = d.AddDate(0, 0, -1)
		mins += 24 * 60
	}
	y, mo, dd := d.Date()
	return time.Date(y, mo, dd, mins/60, mins%60, 0, 0, d.Location())
}

// mayEditGreen: parents (and the console's admin) set clocks; children and displays only look.
func mayEditGreen(me *Member) bool { return mayManageLaunchers(me) }

// greenVisible: may me see g? Parents see all; a child their own; a display its own and those of
// the children its kids' tablet is for.
func greenVisible(me *Member, g *GreenLight, members []Member) bool {
	switch {
	case me == nil:
		return false
	case mayEditGreen(me):
		return true
	case me.Display:
		return g.For == me.ID || slices.Contains(tabletKids(me, members), g.For)
	default:
		return g.For == me.ID
	}
}

func (g *GreenLight) view(now time.Time) map[string]any {
	return map[string]any{"id": g.ID, "name": g.Name, "for": g.For, "school": g.School, "weekend": g.Weekend,
		"weekendDays": g.Days, "greenFor": g.GreenFor, "exceptions": g.Exceptions, "off": g.Off,
		"changes": func() []GreenChange {
			if g.Off {
				return []GreenChange{{now.UnixMilli(), "off"}}
			}
			return greenChanges(g, now)
		}()}
}

// GET /api/greenlight: the clocks this person (or display) may see, each with its changes.
func (s *Server) handleGreenList(w http.ResponseWriter, r *http.Request, me *Member) {
	if !s.moduleOn(w, me, "greenlight", true) {
		return
	}
	members := s.store.Members()
	now := time.Now()
	s.store.pruneGreenExceptions(now) // old one-off changes go a week after their morning
	s.store.mu.RLock()
	out := []map[string]any{}
	for i := range s.store.d.GreenLights {
		g := &s.store.d.GreenLights[i]
		if greenVisible(me, g, members) {
			out = append(out, g.view(now))
		}
	}
	s.store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"clocks": out, "canEdit": mayEditGreen(me)})
}

type greenBody struct {
	Name       *string           `json:"name"`
	For        *string           `json:"for"`
	School     *GreenTimes       `json:"school"`
	Weekend    *GreenTimes       `json:"weekend"`
	Days       *[]string         `json:"weekendDays"`
	GreenFor   *int              `json:"greenFor"`
	Exceptions *[]GreenException `json:"exceptions"`
	Off        *bool             `json:"off"`
}

// apply checks and applies b to g; the error message is for the person.
func (s *Server) applyGreen(g *GreenLight, b greenBody, members []Member) string {
	if b.Name != nil {
		g.Name = strings.TrimSpace(*b.Name)
		if len(g.Name) > 60 {
			g.Name = g.Name[:60]
		}
	}
	if b.For != nil {
		i := slices.IndexFunc(members, func(m Member) bool { return m.ID == *b.For })
		if i < 0 || !(members[i].Display || members[i].role() == RoleChild) {
			return "a clock is for a child or a display"
		}
		g.For = *b.For
	}
	if b.School != nil {
		if !validGreenTimes(*b.School) {
			return "bedtime and wake-up need to be times like 19:30 and 07:00, waking between 3am and 2pm"
		}
		g.School = *b.School
	}
	if b.Weekend != nil {
		if !validGreenTimes(*b.Weekend) {
			return "bedtime and wake-up need to be times like 20:00 and 08:00, waking between 3am and 2pm"
		}
		g.Weekend = *b.Weekend
	}
	if b.Days != nil {
		days := []string{}
		for _, d := range *b.Days {
			d = strings.ToLower(strings.TrimSpace(d))
			if len(d) > 3 {
				d = d[:3]
			}
			if !slices.Contains(greenDays, d) {
				return "weekend days are days of the week"
			}
			if !slices.Contains(days, d) {
				days = append(days, d)
			}
		}
		g.Days = days
	}
	if b.GreenFor != nil {
		if *b.GreenFor < 0 || *b.GreenFor > 12*60 {
			return "green stays on for 0 to 720 minutes"
		}
		g.GreenFor = *b.GreenFor
	}
	if b.Exceptions != nil {
		if len(*b.Exceptions) > maxGreenExcepts {
			return "that's too many one-off changes"
		}
		ex := []GreenException{}
		for _, e := range *b.Exceptions {
			if _, err := time.ParseInLocation("2006-01-02", e.Date, time.Local); err != nil || !validGreenTimes(e.GreenTimes) {
				return "each one-off change needs a morning and times like 21:00 and 08:30"
			}
			ex = append(ex, e)
		}
		sort.Slice(ex, func(i, j int) bool { return ex[i].Date < ex[j].Date })
		g.Exceptions = ex
	}
	if b.Off != nil {
		g.Off = *b.Off
	}
	return ""
}

// POST /api/greenlight (parents): a new clock.
func (s *Server) handleGreenCreate(w http.ResponseWriter, r *http.Request, me *Member) {
	if !s.moduleOn(w, me, "greenlight", true) {
		return
	}
	if !mayEditGreen(me) {
		writeError(w, http.StatusForbidden, "only parents set up a Green Light Clock")
		return
	}
	var b greenBody
	if !readJSON(w, r, &b) {
		return
	}
	g := GreenLight{ID: "g" + randomString(5), School: GreenTimes{"19:30", "07:00"}, Weekend: GreenTimes{"20:00", "07:30"}, GreenFor: 60}
	if b.For == nil {
		writeError(w, http.StatusBadRequest, "choose who the clock is for")
		return
	}
	members := s.store.Members()
	if msg := s.applyGreen(&g, b, members); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if g.Name == "" {
		for _, m := range members {
			if m.ID == g.For {
				g.Name = m.Name + "'s clock"
			}
		}
	}
	s.store.mu.Lock()
	if len(s.store.d.GreenLights) >= maxGreenLights {
		s.store.mu.Unlock()
		writeError(w, http.StatusBadRequest, "that's as many clocks as a family can have")
		return
	}
	s.store.d.GreenLights = append(s.store.d.GreenLights, g)
	_ = s.store.saveLocked()
	s.store.mu.Unlock()
	writeJSON(w, http.StatusOK, g.view(time.Now()))
}

// PUT /api/greenlight/{id} (parents): change a clock; DELETE removes it.
func (s *Server) handleGreenChange(w http.ResponseWriter, r *http.Request, me *Member) {
	if !s.moduleOn(w, me, "greenlight", true) {
		return
	}
	if !mayEditGreen(me) {
		writeError(w, http.StatusForbidden, "only parents change a Green Light Clock")
		return
	}
	id := r.PathValue("id")
	var b greenBody
	if r.Method == http.MethodPut && !readJSON(w, r, &b) {
		return
	}
	members := s.store.Members()
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	i := slices.IndexFunc(s.store.d.GreenLights, func(g GreenLight) bool { return g.ID == id })
	if i < 0 {
		writeError(w, http.StatusNotFound, "no such clock")
		return
	}
	if r.Method == http.MethodDelete {
		s.store.d.GreenLights = slices.Delete(s.store.d.GreenLights, i, i+1)
		_ = s.store.saveLocked()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	g := s.store.d.GreenLights[i]
	if msg := s.applyGreen(&g, b, members); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	s.store.d.GreenLights[i] = g
	_ = s.store.saveLocked()
	writeJSON(w, http.StatusOK, g.view(time.Now()))
}

// pruneGreenExceptions drops one-off changes for mornings more than a week past.
func (s *Store) pruneGreenExceptions(now time.Time) {
	cut := now.AddDate(0, 0, -7).Format("2006-01-02")
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for i := range s.d.GreenLights {
		g := &s.d.GreenLights[i]
		keep := g.Exceptions[:0]
		for _, e := range g.Exceptions {
			if e.Date >= cut {
				keep = append(keep, e)
			}
		}
		if len(keep) != len(g.Exceptions) {
			g.Exceptions = keep
			changed = true
		}
	}
	if changed {
		_ = s.saveLocked()
	}
}
