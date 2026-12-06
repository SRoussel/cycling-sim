package season

// Race plans for the races the player simulates (a live race has its own
// plan, made before the start). The plan says what the team rides for and
// becomes the same team orders the player gives in a live race:
//   - one-day races: the aim ("sprint": the team chases the break for a
//     sprint finish), the break (get a rider in, or stay out), the climbs
//     and sectors the team drives hard, and the one where the leader
//     attacks;
//   - stage races: the aim ("gc": the team protects the leader; "stages":
//     hunt stages; "gc_sprints": protect the leader and no stage hunting on
//     the hard stages, the sprinter's team on flat ones) and the break on
//     hilly and mountain stages.
// Without a plan (or with "leave it to the team") the team races as an AI
// team does; the leader is the one picked in the programme (SetLead).

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"cycling_sim/internal/database"
	"cycling_sim/internal/director"
	"cycling_sim/internal/model"
	"cycling_sim/internal/simulation"
)

// Plan aims and break choices.
const (
	PlanAuto      = "auto"
	PlanSprint    = "sprint"
	PlanGC        = "gc"
	PlanStages    = "stages"
	PlanGCSprints = "gc_sprints"
	PlanYes       = "yes"
	PlanNo        = "no"
)

// RacePlanOf returns the player's plan for an event this year (nil: none).
func RacePlanOf(db *database.DB, s *model.Season, eventID int64) (*model.RacePlan, error) {
	p, err := db.GetRacePlan(s.ID, eventID)
	if err != nil || p == nil || p.Year != s.Year {
		return nil, err
	}
	return p, nil
}

// PlanPoints are a one-day event's decisive climbs and sectors (nil for a
// stage race).
func PlanPoints(db *database.DB, e *model.SeasonEvent) ([]director.PlanPoint, error) {
	if e.Kind != model.EventOneDay {
		return nil, nil
	}
	race, err := db.GetRace(e.RefID)
	if err != nil {
		return nil, err
	}
	course, err := db.GetCourse(race.CourseID)
	if err != nil {
		return nil, err
	}
	return director.PlanPoints(simulation.BuildRouteProfile(course)), nil
}

// SetRacePlan saves the player's plan for one of his races to come (all
// "auto": the team decides, and he isn't asked again).
func SetRacePlan(db *database.DB, s *model.Season, plan model.RacePlan) error {
	e, err := Event(db, s, plan.EventID)
	if err != nil {
		return err
	}
	if e.Done {
		return fmt.Errorf("%s has been raced", e.Name)
	}
	if Championship(*e) {
		return fmt.Errorf("the nations plan %s", e.Name)
	}
	aims := []string{PlanAuto, PlanSprint}
	if e.Kind != model.EventOneDay {
		aims = []string{PlanAuto, PlanGC, PlanStages, PlanGCSprints}
	}
	if plan.Aim == "" {
		plan.Aim = PlanAuto
	}
	if plan.Break == "" {
		plan.Break = PlanAuto
	}
	if !slices.Contains(aims, plan.Aim) {
		return fmt.Errorf("no aim %q for %s", plan.Aim, e.Name)
	}
	if !slices.Contains([]string{PlanAuto, PlanYes, PlanNo}, plan.Break) {
		return fmt.Errorf("no break choice %q", plan.Break)
	}
	points, err := PlanPoints(db, e)
	if err != nil {
		return err
	}
	keys := map[string]bool{}
	for _, p := range points {
		keys[p.Key] = true
	}
	var hard []string
	for _, k := range plan.HardOn {
		if keys[k] && !slices.Contains(hard, k) {
			hard = append(hard, k)
		}
	}
	if !keys[plan.AttackOn] {
		plan.AttackOn = ""
	}
	plan.HardOn, plan.SeasonID, plan.Year = hard, s.ID, s.Year
	return db.SetRacePlan(plan)
}

// hardWindow: the team drives from From km to go for For km.
type hardWindow struct {
	from, length float64
	name         string
}

// planRunner races the player's plan in a simulated race: his leader, the
// orders for the race (or each stage) and the timed ones (hard sections,
// the attack). A simulation.ActionOverrideProvider that commands no rider
// but the leader's planned attack.
type planRunner struct {
	team   string
	lead   int64
	orders []simulation.TeamOrders // per stage (one for a one-day race)
	hard   []hardWindow
	attack hardWindow // its from: where he goes (0: no attack)
	stage  int
	km     float64
	// What happened, for the report.
	attacked   float64 // km to go when he went (0: he didn't)
	hardRidden map[string]bool
}

func (r *planRunner) LeaderChoice(team string) (int64, bool) {
	return r.lead, team == r.team && r.lead != 0
}
func (r *planRunner) AtKm(km float64)                              { r.km = km }
func (r *planRunner) StartStage(i int)                             { r.stage, r.km = i, 0 }
func (*planRunner) ActionOverride(int64) (simulation.Action, bool) { return 0, false }
func (r *planRunner) ConsumeOneShot(id int64) (simulation.Action, bool) {
	if id != r.lead || r.attack.from <= 0 || r.attacked > 0 || r.km <= 0 || r.km > r.attack.from {
		return 0, false
	}
	r.attacked = r.km
	return simulation.ActionAttack, true
}
func (*planRunner) EffortMultiplier(int64) (float64, bool)         { return 0, false }
func (*planRunner) SprintTrainState(float64) *simulation.TeamState { return nil }
func (*planRunner) SprintTrainDirective(int64, string, float64, []int64) (simulation.Action, bool) {
	return 0, false
}

// TeamOrders: the plan's orders for the race (or stage), with the team on
// the front over the hard sections.
func (r *planRunner) TeamOrders(team string) simulation.TeamOrders {
	if team != r.team || len(r.orders) == 0 {
		return simulation.TeamOrders{}
	}
	o := r.orders[min(r.stage, len(r.orders)-1)]
	for _, h := range r.hard {
		if r.km > 0 && r.km <= h.from && r.km > h.from-h.length {
			o.Pace = simulation.OrderYes
			r.hardRidden[h.name] = true
		}
	}
	return o
}

func order(choice string) simulation.Order {
	switch choice {
	case PlanYes:
		return simulation.OrderYes
	case PlanNo:
		return simulation.OrderNo
	}
	return simulation.OrderAuto
}

// newPlanRunner turns a prepared event's plan into a runner (nil: no plan
// and no leader, the team races as the AI's).
func (p *Prepared) newPlanRunner() *planRunner {
	plan := p.Plan
	if plan == nil && p.Lead == 0 {
		return nil
	}
	r := &planRunner{team: p.Season.Team, lead: p.Lead, hardRidden: map[string]bool{}}
	if plan == nil {
		return r
	}
	brk := order(plan.Break)
	if p.Stages == nil {
		o := simulation.TeamOrders{Break: brk}
		if plan.Aim == PlanSprint {
			o.Chase = simulation.OrderYes
		}
		r.orders = []simulation.TeamOrders{o}
		byKey := map[string]director.PlanPoint{}
		for _, pt := range p.points {
			byKey[pt.Key] = pt
		}
		for _, k := range plan.HardOn {
			if pt, ok := byKey[k]; ok {
				r.hard = append(r.hard, hardWindow{from: pt.HardFromKm(), length: pt.HardForKm(), name: planPointName(pt)})
			}
		}
		if pt, ok := byKey[plan.AttackOn]; ok && p.Lead != 0 {
			r.attack = hardWindow{from: pt.AttackAtKm(), name: planPointName(pt)}
		}
		return r
	}
	for _, st := range p.Stages.Stages {
		terrain := simulation.StageTerrain(st.Course, st.Race.RaceType)
		var o simulation.TeamOrders
		if terrain == "hilly" || terrain == "mountain" {
			o.Break = brk
		}
		switch plan.Aim {
		case PlanGC:
			// The team waits for him and paces him back; stages are still
			// raced for their bonuses (also stopping that measured no
			// better, Dec 2026).
			o.Protect = simulation.OrderYes
		case PlanStages:
			if terrain != "tt" {
				o.Ambition = simulation.OrderYes
			}
		case PlanGCSprints:
			o.Protect = simulation.OrderYes
			if terrain != "flat" {
				o.Ambition = simulation.OrderNo
			}
		}
		r.orders = append(r.orders, o)
	}
	return r
}

// planPointName is a plan point's name without its details.
func planPointName(p director.PlanPoint) string {
	if i := strings.Index(p.Label, " ("); i > 0 {
		return p.Label[:i]
	}
	return p.Label
}

// planNews says what the plan was and how it went (nil: no plan).
func (p *Prepared) planNews(results []model.SeasonResult, day time.Time) []model.NewsItem {
	r, plan := p.runner, p.Plan
	if r == nil || plan == nil {
		return nil
	}
	summary := PlanSummary(plan, p.points)
	if summary == "the team decides" {
		return nil
	}
	name := "the leader"
	for _, rd := range p.Riders {
		if rd.ID == p.Lead {
			name = rd.Name
		}
	}
	text := fmt.Sprintf("Plan for %s: %s.", p.Event.Name, summary)
	var missed []string
	for _, h := range r.hard {
		if !r.hardRidden[h.name] {
			missed = append(missed, h.name)
		}
	}
	if len(missed) > 0 {
		text += fmt.Sprintf(" Nobody was left to drive %s.", strings.Join(missed, ", "))
	}
	if r.attack.from > 0 {
		if r.attacked > 0 {
			text += fmt.Sprintf(" %s attacked there, %.0f km out.", name, r.attacked)
		} else {
			text += fmt.Sprintf(" %s never got to attack there.", name)
		}
	}
	who := name
	if r.attack.from > 0 {
		who = "He" // just named
	}
	if p.Lead != 0 {
		pos := 0
		for _, res := range results {
			if res.RiderID == p.Lead && res.Kind != model.ResultStage {
				pos = res.Position
			}
		}
		if pos > 0 {
			text += fmt.Sprintf(" %s finished %s.", who, ordinal(pos))
		} else {
			text += fmt.Sprintf(" %s didn't finish.", who)
		}
	}
	return []model.NewsItem{{SeasonID: p.Season.ID, Year: p.Season.Year, Date: day, Mine: true, Text: text}}
}

// PlanSummary says a plan in a line ("" for none, "the team decides" for
// one left to the team).
func PlanSummary(plan *model.RacePlan, points []director.PlanPoint) string {
	if plan == nil {
		return ""
	}
	var parts []string
	switch plan.Aim {
	case PlanSprint:
		parts = append(parts, "a sprint finish")
	case PlanGC:
		parts = append(parts, "ride for GC")
	case PlanStages:
		parts = append(parts, "hunt stages")
	case PlanGCSprints:
		parts = append(parts, "GC and the sprints")
	}
	switch plan.Break {
	case PlanYes:
		parts = append(parts, "a rider in the break")
	case PlanNo:
		parts = append(parts, "stay out of breaks")
	}
	name := map[string]string{}
	for _, p := range points {
		name[p.Key] = planPointName(p)
	}
	var hard []string
	for _, k := range plan.HardOn {
		hard = append(hard, name[k])
	}
	if len(hard) > 0 {
		parts = append(parts, "hard on "+strings.Join(hard, ", "))
	}
	if plan.AttackOn != "" {
		parts = append(parts, "attack on "+name[plan.AttackOn])
	}
	if len(parts) == 0 {
		return "the team decides"
	}
	return strings.Join(parts, "; ")
}
