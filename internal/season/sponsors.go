package season

// The title sponsor. Half the player's budget is the sponsor's money; each
// year the sponsor sets its own goals, about being seen rather than the
// board's results: podiums all year, a result in its home country, the
// Tour de France, and the team's star at the Tour. Its satisfaction moves
// its share of next year's budget (88% at none, 106% at full, level at a
// typical year's ~67%), and when its
// contract ends an unhappy sponsor leaves: a new one pays a quarter less.
// The sponsor's goals pull against the board's (which follow the leaders'
// targets) and the riders' wishes (a star who'd rather ride the Giro).

import (
	"fmt"
	"math"
	"time"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

const (
	sponsorShare = 0.5  // the sponsor's part of a new season's budget
	sponsorTerm  = 3    // years a sponsor signs for
	sponsorKeeps = 50.0 // satisfaction at which it renews
	sponsorNew   = 0.75 // a new sponsor's money, of the old one's
	tourName     = "Tour de France"
)

// teamCountry: where each team is registered (the sponsor's home market).
var teamCountry = map[string]string{
	"Alpecin-Premier Tech": "BEL", "Bardiani CSF 7 Saber": "ITA", "Burgos-Burpellet-BH": "ESP",
	"Caja Rural-Seguros RGA": "ESP", "Cofidis": "FRA", "Decathlon-CMA CGM": "FRA",
	"EF Education-EasyPost": "USA", "Equipo Kern Pharma": "ESP", "Euskaltel-Euskadi": "ESP",
	"Groupama-FDJ": "FRA", "INEOS Grenadiers": "GBR", "Lidl-Trek": "USA", "Lotto-Intermarché": "BEL",
	"MBH Bank CSB Telecom Fort": "HUN", "Modern Adventure Pro Cycling": "USA", "Movistar Team": "ESP",
	"NSN Cycling Team": "SUI", "Pinarello-Q36.5 Pro Cycling Team": "SUI", "Red Bull-BORA-Hansgrohe": "GER",
	"Solution Tech NIPPO Rali": "ITA", "Soudal-QuickStep": "BEL", "Team Bahrain Victorious": "BRN",
	"Team Flanders - Baloise": "BEL", "Team Jayco-AlUla": "AUS", "Team Novo Nordisk": "USA",
	"Team Picnic-PostNL": "NED", "Team Polti VisitMalta": "ITA", "TotalEnergies": "FRA",
	"Tudor Pro Cycling Team": "SUI", "UAE Team Emirates": "UAE", "Unibet Rose Rockets": "NED",
	"Uno-X Mobility": "NOR", "Visma-Lease a Bike": "NED", "XDS Astana Team": "KAZ",
}

// sponsorPodiums is the sponsor's podium target for a whole year by the
// team's strength rank (about what such a team reaches in a simulated year).
func sponsorPodiums(rank int) int {
	switch {
	case rank <= 2:
		return 50
	case rank <= 4:
		return 40
	case rank <= 7:
		return 25
	case rank <= 11:
		return 18
	case rank <= 16:
		return 12
	case rank <= 22:
		return 7
	}
	return 0 // a small team: top-10s instead
}

// sponsorTopTens: a small team's target (top-10 places in a year).
const sponsorTopTens = 3

// sponsorMinEvents: a team planned for fewer events this year (a small
// team the big races don't invite) gets no results goal.
const sponsorMinEvents = 3

// NextSponsor is the sponsor's money next year at a satisfaction (0-100).
func NextSponsor(amount int, satisfaction float64) int {
	return int(math.Round(float64(amount)*(0.88+0.18*satisfaction/100)/10) * 10)
}

// ProjectedBudget is next year's budget if the board's confidence and the
// sponsor's satisfaction stay where they are: the board's part moves with
// its confidence, the sponsor's with its satisfaction (or a new sponsor's,
// if the contract ends and it's unhappy). leaves: the sponsor would go.
func ProjectedBudget(s *model.Season, conf, sat float64) (budget, sponsor int, leaves bool) {
	board := NextBudget(s.Budget-s.Sponsor, conf)
	leaves = s.Year >= s.SponsorUntil && sat < sponsorKeeps
	if leaves {
		sponsor = int(math.Round(float64(s.Sponsor)*sponsorNew/10) * 10)
	} else {
		sponsor = NextSponsor(s.Sponsor, sat)
	}
	return board + sponsor, sponsor, leaves
}

// sponsorYearEnd settles the budget at the year's end and reports it.
func sponsorYearEnd(s *model.Season, progress []Progress, say func(bool, string, ...any)) {
	conf, sat := BoardConfidence(progress), SponsorSatisfaction(progress)
	met, all := map[bool]int{}, map[bool]int{}
	for _, p := range progress {
		all[p.Sponsor]++
		if p.Met {
			met[p.Sponsor]++
		}
	}
	old := s.Budget
	budget, sponsor, leaves := ProjectedBudget(s, conf, sat)
	say(true, "The board's verdict on %d: %d of %d objectives met, confidence %.0f%%.", s.Year, met[false], all[false], conf)
	say(true, "The sponsor's verdict: %d of %d goals met, satisfaction %.0f%%.", met[true], all[true], sat)
	switch {
	case leaves:
		say(true, "The title sponsor doesn't renew. A new sponsor signs for %d years at %s a year (was %s).", sponsorTerm, Money(sponsor), Money(s.Sponsor))
		s.SponsorUntil = s.Year + sponsorTerm
	case s.Year >= s.SponsorUntil:
		say(true, "The title sponsor renews for %d years at %s a year.", sponsorTerm, Money(sponsor))
		s.SponsorUntil = s.Year + sponsorTerm
	}
	s.Budget, s.Sponsor = budget, sponsor
	say(true, "Budget for %d: %s (was %s), %s of it from the sponsor.", s.Year+1, Money(s.Budget), Money(old), Money(s.Sponsor))
}

// EnsureSponsor gives a season its sponsor (an older save: half the budget,
// a contract with one or two years left) and this year's sponsor goals.
func EnsureSponsor(db *database.DB, s *model.Season) error {
	if s.SponsorUntil == 0 {
		s.Sponsor = int(math.Round(float64(s.Budget)*sponsorShare/10) * 10)
		s.SponsorUntil = s.Year + 1 + int(s.ID%2)
		if s.Year == s.StartYear && !s.Date.After(time.Date(s.Year, 1, 1, 0, 0, 0, 0, time.UTC)) {
			s.SponsorUntil = s.Year + sponsorTerm - 1
		}
		if err := db.UpdateSeason(s); err != nil {
			return err
		}
	}
	if s.Phase != model.PhaseRacing {
		return nil
	}
	objs, err := db.ListObjectives(s.ID, s.Year)
	if err != nil {
		return err
	}
	for _, o := range objs {
		if o.Sponsor {
			return nil
		}
	}
	goals, err := sponsorGoals(db, s, objs)
	if err != nil {
		return err
	}
	return db.SaveObjectives(s.ID, s.Year, true, goals)
}

// sponsorGoals draws the sponsor's goals for the rest of the year (all
// of it at the start; an older save gets them for what's left): podiums,
// a result at home, one at the Tour, and the star at the Tour. board: the
// board's objectives, which the sponsor doesn't repeat.
func sponsorGoals(db *database.DB, s *model.Season, board []model.Objective) ([]model.Objective, error) {
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	riders := activeRiders(srs)
	values := Values(db, riders)
	rank := teamStrength(riders, values)[s.Team]
	events, err := db.ListSeasonEvents(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return nil, err
	}
	teamOf := map[int64]string{}
	for _, sr := range srs {
		teamOf[sr.ID] = sr.Team
	}
	var objs []model.Objective
	add := func(o model.Objective) {
		o.SeasonID, o.Year, o.Sponsor = s.ID, s.Year, true
		objs = append(objs, o)
	}

	// Podiums (a small team: top-10s): the year's target, for the share of
	// race days still to come.
	left, total, planned := 0, 0, 0
	for _, e := range events {
		total += e.Days()
		if !e.Done && !e.Start.Before(s.Date) {
			left += e.Days()
			for _, id := range entries[e.ID] {
				if teamOf[id] == s.Team {
					planned++
					break
				}
			}
		}
	}
	if total > 0 && left > 0 && planned >= sponsorMinEvents {
		// Places already won this year count (an older save mid-year).
		results, err := db.ListSeasonResults(s.ID, s.Year, 0)
		if err != nil {
			return nil, err
		}
		share := float64(left) / float64(total)
		kind, top, n, what := model.ObjectivePodiums, 3, sponsorPodiums(rank), "podium"
		if n == 0 {
			kind, top, n, what = model.ObjectiveTopTens, 10, sponsorTopTens, "top-10"
		}
		n = max(1, int(math.Round(float64(n)*share)))
		for _, r := range results {
			if r.Team == s.Team && r.Position >= 1 && r.Position <= top {
				n++
			}
		}
		add(model.Objective{Kind: kind, Target: n, Weight: 1,
			Text: fmt.Sprintf("%d %s places this year (races, stages and GCs)", n, what)})
	}

	// The riders as candidates in an event: its planned field (the sponsor
	// asks of the riders the team sends; the star at the Tour aside).
	byID := map[int64]model.Rider{}
	for _, sr := range srs {
		if !sr.Retired && sr.Team != "" {
			byID[sr.ID] = sr.Rider
		}
	}
	type chance struct {
		e           model.SeasonEvent
		ev          *eventCourses
		place, best model.Rider
		gc, stage   int // the team's best GC (or one-day) place and best stage place
	}
	// chanceAt: the team's best chance in an event among its riders planned
	// for it (nil: none planned).
	chanceAt := func(e model.SeasonEvent) (*chance, error) {
		var field, ours []model.Rider
		for _, id := range entries[e.ID] {
			if r, ok := byID[id]; ok {
				field = append(field, r)
				if r.Team == s.Team {
					ours = append(ours, r)
				}
			}
		}
		if len(ours) == 0 {
			return nil, nil
		}
		ev, err := eventProfiles(db, e)
		if err != nil {
			return nil, err
		}
		c := &chance{e: e, ev: ev}
		gc := rankIn(field, gcFits(ev, field))
		for _, r := range ours {
			if c.gc == 0 || gc[r.ID] < c.gc {
				c.gc, c.place = gc[r.ID], r
			}
		}
		if ev.stageRace {
			st := rankIn(field, fits(ev, field))
			for _, r := range ours {
				if c.stage == 0 || st[r.ID] < c.stage {
					c.stage, c.best = st[r.ID], r
				}
			}
		}
		return c, nil
	}
	placeGoal := func(c *chance, home bool) (model.Objective, bool) {
		e := c.e
		where := ""
		if home {
			where = ", at home"
		}
		if c.ev.stageRace && c.stage <= 4 && c.stage < c.gc {
			// A stage hunter (a classics rider at the Tour): a stage.
			return model.Objective{Kind: model.ObjectiveStageWin, EventID: e.ID, RiderID: c.best.ID, Target: 1,
				Text: fmt.Sprintf("Win a stage of %s (%s%s)", e.Name, c.best.Name, where)}, true
		}
		if c.gc <= 8 {
			target := max(3, min(15, 2*c.gc+2))
			text := fmt.Sprintf("Top %d at %s (%s%s)", target, e.Name, c.place.Name, where)
			if c.ev.stageRace {
				text = fmt.Sprintf("Top %d in the GC of %s (%s%s)", target, e.Name, c.place.Name, where)
			}
			return model.Objective{Kind: model.ObjectivePlace, EventID: e.ID, RiderID: c.place.ID, Target: target, Text: text}, true
		}
		if c.ev.stageRace && c.stage <= 4 {
			return model.Objective{Kind: model.ObjectiveStageWin, EventID: e.ID, RiderID: c.best.ID, Target: 1,
				Text: fmt.Sprintf("Win a stage of %s (%s%s)", e.Name, c.best.Name, where)}, true
		}
		if c.ev.stageRace && c.stage <= 15 {
			return model.Objective{Kind: model.ObjectiveStagePod, EventID: e.ID, RiderID: c.best.ID, Target: 3,
				Text: fmt.Sprintf("A stage podium at %s (%s%s)", e.Name, c.best.Name, where)}, true
		}
		if !c.ev.stageRace && c.gc <= 15 {
			return model.Objective{Kind: model.ObjectivePlace, EventID: e.ID, RiderID: c.place.ID, Target: 15,
				Text: fmt.Sprintf("Top 15 at %s (%s%s)", e.Name, c.place.Name, where)}, true
		}
		return model.Objective{}, false
	}
	boardHas := map[int64]string{}
	for _, o := range board {
		if o.EventID != 0 && !o.Sponsor {
			boardHas[o.EventID] = o.Kind
		}
	}
	upcoming := func(e model.SeasonEvent) bool { return !e.Done && !e.Start.Before(s.Date) && !Championship(e) }

	// The Tour (if the team rides it): the star there, and a result.
	for _, e := range events {
		invited := false
		for _, id := range entries[e.ID] {
			invited = invited || teamOf[id] == s.Team
		}
		if baseName(e.Name) != tourName || !upcoming(e) || !invited {
			continue
		}
		var star model.SeasonRider
		for _, sr := range srs {
			if sr.Team == s.Team && !sr.Retired && !sr.Prospect && (star.ID == 0 || values[sr.ID] > values[star.ID]) {
				star = sr
			}
		}
		if star.ID != 0 {
			add(model.Objective{Kind: model.ObjectiveRide, EventID: e.ID, RiderID: star.ID, Target: 1, Weight: 1,
				Text: fmt.Sprintf("%s rides the Tour de France", star.Name)})
		}
		c, err := chanceAt(e)
		if err != nil {
			return nil, err
		}
		if c == nil {
			continue
		}
		if boardHas[e.ID] == model.ObjectivePlace {
			c.gc = 99 // the board wants the GC: the sponsor a stage
		}
		if o, ok := placeGoal(c, teamCountry[s.Team] == "FRA"); ok {
			o.Weight = 1.2
			add(o)
		}
	}

	// Home: the best chance in a race in the sponsor's country.
	if country := teamCountry[s.Team]; country != "" {
		var best *chance
		score := 0.0
		for _, e := range events {
			if !upcoming(e) || baseName(e.Name) == tourName || eventCountry[baseName(e.Name)] != country || boardHas[e.ID] != "" {
				continue
			}
			c, err := chanceAt(e)
			if err != nil {
				return nil, err
			}
			if c == nil {
				continue
			}
			p := c.gc
			if c.ev.stageRace && c.stage < p {
				p = c.stage
			}
			if sc := Prestige(e) / float64(p); sc > score {
				best, score = c, sc
			}
		}
		if best != nil {
			if o, ok := placeGoal(best, true); ok {
				o.Weight = 1.2
				add(o)
			}
		}
	}
	return objs, nil
}
