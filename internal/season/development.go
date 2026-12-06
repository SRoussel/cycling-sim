package season

// Young riders' development. A rider grows until 25 (ageChange, scaled by
// his potential); how much of it comes depends on his year's racing:
// WorldTour race days (the season races only the WorldTour, so a rider with
// none is taken to race lower down and grows a little slower), chances to
// lead (the player picks a leader per race in the programme: he leads the
// team there, see leadChoice) and top-10 finishes. Too heavy a programme
// for a rider of 22 or less holds him back. Normalised so a typical young
// rider grows about as before (half of them race under 15 WorldTour days).

import (
	"fmt"
	"math"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
	"cycling_sim/internal/simulation"
)

const (
	devBase        = 0.9  // growth with no WorldTour racing
	devRacing      = 0.2  // more with devDays race days
	devDays        = 50.0 // race days for the full racing share
	devLead        = 0.05 // per race he led
	devMaxLeads    = 4
	devTop10       = 0.03 // per race with a top-10 (a stage, the GC or the race)
	devMaxTop10s   = 5
	devHeavyAge    = 22   // up to this age...
	devHeavyDays   = 70   // ...race days beyond this hold him back
	devHeavy       = 0.01 // per day
	devMin, devMax = 0.7, 1.4
	devMaxAge      = 25 // he grows until this age (ageChange)
)

// Development is a young rider's year so far and what it does for his growth.
type Development struct {
	RaceDays, Leads, Top10s int
	Factor                  float64 // his growth this year × this
}

// devFactor is the growth factor of a year's racing.
func devFactor(age, days, leads, top10s int) float64 {
	f := devBase + devRacing*math.Min(1, float64(days)/devDays) +
		devLead*float64(min(leads, devMaxLeads)) + devTop10*float64(min(top10s, devMaxTop10s))
	if age <= devHeavyAge && days > devHeavyDays {
		f -= devHeavy * float64(days-devHeavyDays)
	}
	return math.Max(devMin, math.Min(devMax, f))
}

// Developments is every young rider's (25 or under) year so far.
func Developments(db *database.DB, s *model.Season, srs []model.SeasonRider) (map[int64]Development, error) {
	res, err := db.ListSeasonResults(s.ID, s.Year, 0)
	if err != nil {
		return nil, err
	}
	leads, err := db.ListLeads(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	started := map[[2]int64]bool{} // rider, event
	top := map[[2]int64]bool{}
	for _, r := range res {
		k := [2]int64{r.RiderID, r.EventID}
		started[k] = true
		if r.Position >= 1 && r.Position <= 10 {
			top[k] = true
		}
	}
	out := map[int64]Development{}
	for _, sr := range srs {
		if sr.Retired || sr.Prospect || sr.Age > devMaxAge {
			continue
		}
		d := Development{RaceDays: sr.RaceDays}
		for e, id := range leads {
			if id == sr.ID && started[[2]int64{sr.ID, e}] {
				d.Leads++
			}
		}
		for k := range top {
			if k[0] == sr.ID {
				d.Top10s++
			}
		}
		d.Factor = devFactor(sr.Age, d.RaceDays, d.Leads, d.Top10s)
		out[sr.ID] = d
	}
	return out, nil
}

// SetLead makes one of the player's riders the team's leader in a race he's
// planned for (on), or calls it off. One leader per race: a new one replaces
// a teammate.
func SetLead(db *database.DB, s *model.Season, riderID, eventID int64, on bool) error {
	sr, err := ourRider(db, s, riderID)
	if err != nil {
		return err
	}
	e, err := Event(db, s, eventID)
	if err != nil {
		return err
	}
	if e.Done {
		return fmt.Errorf("%s has been raced", e.Name)
	}
	if on && Championship(*e) {
		return fmt.Errorf("the nations pick their leaders at %s", e.Name)
	}
	leads, err := db.ListLeads(s.ID, s.Year)
	if err != nil {
		return err
	}
	if !on {
		if leads[eventID] == riderID {
			return db.SetLead(s.ID, s.Year, eventID, 0)
		}
		return nil
	}
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return err
	}
	if !idSet(entries[eventID])[riderID] {
		return fmt.Errorf("%s isn't in the squad for %s: add him first", sr.Name, e.Name)
	}
	return db.SetLead(s.ID, s.Year, eventID, riderID)
}

// leadChoice makes the player's chosen rider his team's leader in a race
// run without the player (a simulation.LeaderChoiceProvider that gives no
// other orders: every other hook answers "none").
type leadChoice struct {
	team  string
	rider int64
}

func (l leadChoice) LeaderChoice(team string) (int64, bool) {
	return l.rider, team == l.team
}
func (leadChoice) ActionOverride(int64) (simulation.Action, bool) { return 0, false }
func (leadChoice) ConsumeOneShot(int64) (simulation.Action, bool) { return 0, false }
func (leadChoice) EffortMultiplier(int64) (float64, bool)         { return 0, false }
func (leadChoice) SprintTrainState(float64) *simulation.TeamState { return nil }
func (leadChoice) SprintTrainDirective(int64, string, float64, []int64) (simulation.Action, bool) {
	return 0, false
}

// Overrides is what a simulated race is run with: the player's chosen
// leader and race plan (nil: neither; plans.go). Each call starts the plan
// afresh.
func (p *Prepared) Overrides() simulation.ActionOverrideProvider {
	p.runner = p.newPlanRunner()
	if p.runner == nil {
		return nil
	}
	return p.runner
}

// Summary says what the year did for him.
func (d Development) Summary() string {
	s := fmt.Sprintf("%d WorldTour race days", d.RaceDays)
	if d.Leads > 0 {
		s += fmt.Sprintf(", led %d %s", d.Leads, plural(d.Leads, "race", "races"))
	}
	if d.Top10s > 0 {
		s += fmt.Sprintf(", top 10 in %d %s", d.Top10s, plural(d.Top10s, "race", "races"))
	}
	return fmt.Sprintf("%s: growth %.0f%% of normal", s, 100*d.Factor)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
