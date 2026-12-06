package season

import (
	"math/rand"
	"testing"
	"time"

	"cycling_sim/internal/model"
)

// Staff: a new season has about average staff paid from a budget raised by
// their salaries; the player may replace each once a year within budget;
// the coach, doctor and directeur sportif scale growth, days out and race
// knowledge.
func TestStaff(t *testing.T) {
	db := seededDB(t)
	s, err := New(db, someTeam(t, db), "")
	if err != nil {
		t.Fatal(err)
	}
	staff, _ := db.ListStaff(s.ID)
	if len(staff) != 3 {
		t.Fatalf("%d staff", len(staff))
	}
	bill, _ := StaffBill(db, s)
	srs, _ := db.ListSeasonRiders(s.ID)
	if room := s.Budget - bill - WageBill(srs, s.Team); room <= 0 {
		t.Errorf("no room after staff: budget %d, staff %d", s.Budget, bill)
	}
	cands, _ := StaffCandidates(db, s, model.StaffDoctor)
	if len(cands) != staffCands || cands[0].Rating < 78 || cands[0].Salary <= cands[len(cands)-1].Salary {
		t.Fatalf("candidates %+v", cands)
	}
	if why, err := HireStaff(db, s, model.StaffDoctor, cands[0].Name); err != nil || why != "" {
		t.Fatalf("hire: %q %v", why, err)
	}
	if staff, _ = db.ListStaff(s.ID); staff[model.StaffDoctor].Name != cands[0].Name {
		t.Errorf("doctor %+v", staff[model.StaffDoctor])
	}
	if why, _ := HireStaff(db, s, model.StaffDoctor, cands[1].Name); why == "" {
		t.Error("a second doctor the same year")
	}
	s.Budget = WageBill(srs, s.Team) // no room left
	c, _ := StaffCandidates(db, s, model.StaffCoach)
	if why, _ := HireStaff(db, s, model.StaffCoach, c[0].Name); why == "" {
		t.Error("hired over budget")
	}

	// Effects.
	if StaffLevel(50) != 0 || StaffLevel(90) != 1 || StaffLevel(10) != -1 {
		t.Error("levels")
	}
	if g, d := coachFactors(1); g != 1+coachGrowth || d != 1-coachDecline {
		t.Errorf("coach %v %v", g, d)
	}
	r := withDS(model.Rider{DescendingAbility: 70, Handling: 60}, 1)
	if r.DescendingAbility != 74 || r.Handling != 64 {
		t.Errorf("DS: %d %d", r.DescendingAbility, r.Handling)
	}
	from := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	out := func(care float64) int {
		total := 0
		for i := 0; i < 200; i++ {
			sr := model.SeasonRider{}
			_, until := hurt(&sr, moderateInjuries, from, rand.New(rand.NewSource(int64(i))), care)
			total += int(until.Sub(from).Hours() / 24)
		}
		return total
	}
	if avg, best := out(1), out(1-doctorDays); best > avg*80/100 || best < avg*70/100 {
		t.Errorf("days out: %d average doctor, %d best", avg, best)
	}
}
