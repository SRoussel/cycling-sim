package season

import (
	"testing"

	"cycling_sim/internal/model"
)

// The sponsor: half a new season's budget for three years, its own goals
// next to the board's, and next year's money moving with its satisfaction
// (a new, poorer sponsor when an unhappy one's contract ends).
func TestSponsor(t *testing.T) {
	db := seededDB(t)
	s, err := New(db, someTeam(t, db), "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Sponsor*2 < s.Budget-10 || s.Sponsor*2 > s.Budget+10 || s.SponsorUntil != s.Year+2 {
		t.Errorf("sponsor %d of %d to %d", s.Sponsor, s.Budget, s.SponsorUntil)
	}
	objs, _ := db.ListObjectives(s.ID, s.Year)
	board, sponsor := 0, 0
	for _, o := range objs {
		if o.Sponsor {
			sponsor++
		} else {
			board++
		}
	}
	if board < 2 || sponsor < 1 {
		t.Errorf("%d board objectives, %d sponsor goals", board, sponsor)
	}
	ps, _ := ObjectivesProgress(db, s)
	if SponsorSatisfaction(ps) != 50 || BoardConfidence(ps) != 50 {
		t.Errorf("nothing decided: satisfaction %v, confidence %v", SponsorSatisfaction(ps), BoardConfidence(ps))
	}
	// A second call keeps the goals.
	if err := EnsureSponsor(db, s); err != nil {
		t.Fatal(err)
	}
	if again, _ := db.ListObjectives(s.ID, s.Year); len(again) != len(objs) {
		t.Errorf("%d objectives after EnsureSponsor, was %d", len(again), len(objs))
	}

	c := &model.Season{Year: 2026, Budget: 20000, Sponsor: 10000, SponsorUntil: 2027}
	if b, sp, leaves := ProjectedBudget(c, 50, 100); b != 9750+10600 || sp != 10600 || leaves {
		t.Errorf("happy sponsor: %d %d %v", b, sp, leaves)
	}
	c.Year = 2027
	if _, sp, leaves := ProjectedBudget(c, 50, 30); sp != 7500 || !leaves {
		t.Errorf("unhappy sponsor at the contract's end: %d %v", sp, leaves)
	}
	var news []string
	sponsorYearEnd(c, []Progress{{Objective: model.Objective{Sponsor: true, Weight: 2}, Decided: true}}, func(_ bool, f string, a ...any) { news = append(news, f) })
	if c.Sponsor != 7500 || c.SponsorUntil != 2030 || len(news) != 4 {
		t.Errorf("after the year: sponsor %d to %d, news %v", c.Sponsor, c.SponsorUntil, news)
	}
}
