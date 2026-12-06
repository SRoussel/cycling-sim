package season

import (
	"fmt"
	"sort"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
	"cycling_sim/internal/simulation"
)

// SquadOption is one of the player's riders as a choice for an event.
type SquadOption struct {
	model.SeasonRider
	Fit       float64 // standard deviations above the field on this event
	TeamRank  int     // 1 = the team's best fit for it
	Load      float64 // racing load at the start
	LoadPct   float64 // threshold kept with that load and what an injury left him short (100 = fresh)
	FormPct   float64 // seasonal form at the start (100 = at his peak)
	Planned   bool    // in the team's plan (the squad as it stands)
	Available bool
	Why       string // why he isn't available
}

// Squad lists the player's riders for an event: how each suits it, his load
// and form at the start, whether he's planned and whether he can ride.
func Squad(db *database.DB, s *model.Season, eventID int64) ([]SquadOption, error) {
	e, err := Event(db, s, eventID)
	if err != nil {
		return nil, err
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return nil, err
	}
	busy, err := busyRiders(db, s, e)
	if err != nil {
		return nil, err
	}
	planned := idSet(entries[e.ID])
	profiles, err := eventProfiles(db, *e)
	if err != nil {
		return nil, err
	}
	fit := fits(profiles, activeRiders(srs))
	days := e.Start.Sub(s.Date).Hours() / 24
	allCamps, err := db.ListCamps(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	camps := campsBy(allCamps)
	mid := e.Start.AddDate(0, 0, (e.Days()-1)/2)
	var out []SquadOption
	for _, sr := range srs {
		if sr.Team != s.Team || sr.Retired {
			continue
		}
		load := loadAt(sr, days)
		o := SquadOption{
			SeasonRider: sr, Fit: fit[sr.ID], Load: load, LoadPct: 100 * LoadFactor(load) * (1 - DetrainAt(sr, e.Start)),
			FormPct: 100 * simulation.SeasonForm(&sr.Rider, e.Start) * AltitudeFactor(camps[sr.ID], mid), Planned: planned[sr.ID], Available: true,
		}
		switch {
		case Unavailable(sr, e.Start):
			o.Available, o.Why = false, fmt.Sprintf("%s, out until %s", sr.Injury, sr.InjuredUntil.Format("2 Jan"))
		case busy[sr.ID]:
			o.Available, o.Why = false, "racing elsewhere"
		case awayAt(camps[sr.ID], e.Start, e.End) != nil:
			c := awayAt(camps[sr.ID], e.Start, e.End)
			o.Available, o.Why = false, fmt.Sprintf("at %s until %s", campName(c.Kind), c.End.Format("2 Jan"))
		}
		out = append(out, o)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Fit > out[j].Fit })
	for i := range out {
		out[i].TeamRank = i + 1
	}
	if Championship(*e) {
		if err := calledUp(db, s, e, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// calledUp marks which of the player's riders their nations call up for a
// championship (Planned; the rest can't ride it, and why).
func calledUp(db *database.DB, s *model.Season, e *model.SeasonEvent, out []SquadOption) error {
	p, err := prepareChampionship(db, s, e)
	if err != nil {
		return err
	}
	in := map[int64]bool{}
	for _, r := range p.Riders {
		in[r.ID] = true
	}
	held := map[string]bool{}
	for _, nr := range p.Nationals {
		held[nr.Nation] = true
	}
	for i := range out {
		o := &out[i]
		n := nationOf(o.Nationality)
		o.Planned = in[o.ID]
		switch {
		case o.Planned && e.Category == model.CategoryWorlds:
			o.Why = "for " + NationName(n)
		case o.Planned:
			o.Why = "the " + nationAdj(n) + " championship"
		case !o.Available:
		case n == "":
			o.Available, o.Why = false, "no nationality"
		case e.Category == model.CategoryNationals && !held[n]:
			o.Available, o.Why = false, fmt.Sprintf("too few %s riders for a championship", nationAdj(n))
		default:
			o.Available, o.Why = false, "not selected by "+NationName(n)
		}
	}
	return nil
}
