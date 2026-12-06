package season

import (
	"strings"
	"testing"

	"cycling_sim/internal/model"
)

func TestSacking(t *testing.T) {
	for _, c := range []struct {
		conf, prev float64
		want       bool
	}{
		{20, -1, false}, // a first poor year
		{8, -1, true},   // a disaster
		{30, 45, true},  // a second poor year
		{40, 45, false},
		{30, 60, false},
	} {
		if got := sacks(c.conf, c.prev); got != c.want {
			t.Errorf("sacks(%v, %v) = %v", c.conf, c.prev, got)
		}
	}
	if teamNeed(1) != 90 || teamNeed(11) != 60 || teamNeed(40) != 20 {
		t.Error("teamNeed")
	}
}

// A sacked manager gets offers, can't start the year until he takes one,
// and takes over the new team's riders, budget, sponsor and staff; his
// career keeps the old team's year.
func TestCareerMove(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, err := New(db, team, "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Reputation <= 0 {
		t.Fatalf("reputation %v", s.Reputation)
	}
	rep := s.Reputation
	var news []string
	say := func(_ bool, f string, a ...any) { news = append(news, f) }
	missed := []Progress{{Objective: model.Objective{Weight: 4}, Decided: true}}
	if err := careerVerdict(db, s, missed, say); err != nil {
		t.Fatal(err)
	}
	if !s.Sacked || s.Reputation >= rep {
		t.Fatalf("sacked %v, reputation %v (was %v)", s.Sacked, s.Reputation, rep)
	}
	s.Phase, s.Year = model.PhaseOffseason, s.Year+1
	if err := db.UpdateSeason(s); err != nil {
		t.Fatal(err)
	}
	srs, _ := db.ListSeasonRiders(s.ID)
	if err := drawJobs(db, s, srs, say); err != nil {
		t.Fatal(err)
	}
	jobs, _ := Jobs(db, s, srs)
	if len(jobs) == 0 {
		t.Fatal("no job offers after a sacking")
	}
	if _, err := StartYear(db, s); err == nil {
		t.Error("started the year while sacked")
	}
	if err := AcceptJob(db, s, "nobody"); err == nil {
		t.Error("took a job nobody offered")
	}
	if err := AcceptJob(db, s, jobs[0].Team); err != nil {
		t.Fatal(err)
	}
	s, _ = db.GetSeason(s.ID)
	staff, _ := db.ListStaff(s.ID)
	if s.Team != jobs[0].Team || s.Sacked || s.Budget <= 0 || s.Sponsor*2 < s.Budget-10 || len(staff) != 3 {
		t.Errorf("after the move: %+v, %d staff", s, len(staff))
	}
	if old, outcome := managed(db, s, s.Year-1); old != team || !strings.HasPrefix(outcome, "sacked; joined") {
		t.Errorf("career: %s, %q", old, outcome)
	}
}
