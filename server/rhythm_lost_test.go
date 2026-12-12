package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A routine schedule ("type: rhythm") naming only people who aren't in the family now is for
// nobody, not for everyone the routine is for. Made-up family only.
func TestRhythmWithLostNamesIsForNobody(t *testing.T) {
	f := newChatFamily(t)
	app := f.e.app
	members := app.store.Members()
	if len(members) == 0 {
		t.Fatal("no members")
	}
	dir := filepath.Join(app.vault.dir, "Schedules")
	os.MkdirAll(dir, 0o755)
	write := func(who string) {
		os.WriteFile(filepath.Join(dir, "Test rhythm.md"), []byte("---\ntype: rhythm\ndays: [Mon, Tue, Wed, Thu, Fri, Sat, Sun]\nwho: ["+who+"]\n---\n- 07:00 [[Morning]]\n"), 0o644)
	}
	routines := []List{{ID: "r1", Title: "Morning", Who: []string{members[0].ID}}}
	slotsFor := func() (n int, who []string) {
		for _, s := range app.routineSlots(routines, members) {
			if s.routineID == "r1" {
				n++
				who = s.who
			}
		}
		return
	}

	write("Nobody Synthetic")
	if n, who := slotsFor(); n != 0 {
		t.Fatalf("lost names: got %d slot(s) for %v, want none", n, who)
	}
	write(members[0].Name)
	if n, who := slotsFor(); n != 1 || len(who) != 1 || who[0] != members[0].ID {
		t.Fatalf("known name: got %d slot(s) for %v", n, who)
	}
}
