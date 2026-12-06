package season

import (
	"strings"
	"testing"

	"cycling_sim/internal/model"
	"cycling_sim/internal/simulation"
)

// A plan is saved and checked, becomes the team's orders in the race, and
// says how it went in the news.
func TestRacePlan(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	events, _ := db.ListSeasonEvents(s.ID, s.Year)
	var oneDay, stages *model.SeasonEvent
	for i := range events {
		e := &events[i]
		switch {
		case Championship(*e):
		case e.Kind == model.EventOneDay && oneDay == nil:
			oneDay = e
		case e.Kind != model.EventOneDay && stages == nil:
			stages = e
		}
	}
	if oneDay == nil || stages == nil {
		t.Fatal("no one-day race or stage race")
	}
	if p, _ := RacePlanOf(db, s, oneDay.ID); p != nil {
		t.Fatal("a plan before any was made")
	}
	if err := SetRacePlan(db, s, model.RacePlan{EventID: oneDay.ID, Aim: PlanGC}); err == nil {
		t.Error("a one-day race planned for GC")
	}
	if err := SetRacePlan(db, s, model.RacePlan{EventID: stages.ID, Aim: PlanSprint}); err == nil {
		t.Error("a stage race planned as a sprint")
	}

	// A stage race: GC on every stage, the break on the hard ones.
	if err := SetRacePlan(db, s, model.RacePlan{EventID: stages.ID, Aim: PlanGC, Break: PlanNo}); err != nil {
		t.Fatal(err)
	}
	p, err := Prepare(db, s, stages.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := p.Overrides().(*planRunner)
	if !ok || len(r.orders) != len(p.Stages.Stages) {
		t.Fatalf("stage orders %+v", r)
	}
	for i, st := range p.Stages.Stages {
		r.StartStage(i)
		o := r.TeamOrders(team)
		terrain := simulation.StageTerrain(st.Course, st.Race.RaceType)
		hard := terrain == "hilly" || terrain == "mountain"
		if o.Ambition != simulation.OrderAuto || o.Protect != simulation.OrderYes || (o.Break == simulation.OrderNo) != hard {
			t.Errorf("stage %d (%s): %+v", i+1, terrain, o)
		}
		if r.TeamOrders("someone else") != (simulation.TeamOrders{}) {
			t.Error("orders for another team")
		}
	}

	// A one-day race: hard on its first decisive point, attack on the last.
	pts, err := PlanPoints(db, oneDay)
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) == 0 {
		t.Skipf("%s has no decisive points", oneDay.Name)
	}
	first, last := pts[0], pts[len(pts)-1]
	if err := SetRacePlan(db, s, model.RacePlan{EventID: oneDay.ID, Aim: PlanSprint, HardOn: []string{first.Key, "nowhere"}, AttackOn: last.Key}); err != nil {
		t.Fatal(err)
	}
	plan, _ := RacePlanOf(db, s, oneDay.ID)
	if len(plan.HardOn) != 1 || plan.AttackOn != last.Key {
		t.Fatalf("saved %+v", plan)
	}
	p, err = Prepare(db, s, oneDay.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	var lead int64
	for _, rd := range p.Riders {
		if rd.Team == team {
			lead = rd.ID
		}
	}
	p.Lead = lead
	r = p.Overrides().(*planRunner)
	r.AtKm(first.HardFromKm() + 5)
	if o := r.TeamOrders(team); o.Pace != simulation.OrderAuto || o.Chase != simulation.OrderYes {
		t.Errorf("before the hard section: %+v", o)
	}
	r.AtKm(first.HardFromKm() - 0.1)
	if o := r.TeamOrders(team); o.Pace != simulation.OrderYes {
		t.Errorf("on the hard section: %+v", o)
	}
	r.AtKm(last.AttackAtKm() + 1)
	if _, ok := r.ConsumeOneShot(lead); ok {
		t.Error("attacked early")
	}
	r.AtKm(last.AttackAtKm() - 0.1)
	if a, ok := r.ConsumeOneShot(lead); !ok || a != simulation.ActionAttack {
		t.Error("no attack")
	}
	if _, ok := r.ConsumeOneShot(lead); ok {
		t.Error("attacked twice")
	}

	p, _ = Prepare(db, s, oneDay.ID, nil)
	p.Lead = lead
	if err := Simulate(db, p, 3); err != nil {
		t.Fatal(err)
	}
	news, _ := db.ListNews(s.ID, 100)
	found := false
	for _, n := range news {
		if strings.HasPrefix(n.Text, "Plan for "+oneDay.Name) {
			found = true
			t.Log(n.Text)
		}
	}
	if !found {
		t.Error("no news of the plan")
	}
}
