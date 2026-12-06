package season

// The manager's career. The board judges the year on its confidence: a
// second poor year in a row (below 50%, then below 35%) or a disastrous one
// (10% or less) gets the player sacked. His reputation (0-100, starting
// from the standing of the team he takes over) moves with the board's
// verdict and with where the team finished against where its strength put
// it; it decides who wants him. Each off-season stronger teams may offer
// him their job; a sacked manager gets offers from teams below his level
// and must take one before the next year starts. Moving, he takes over the
// new team's riders, budget, sponsor and staff; the old team goes on under
// the AI.

import (
	"fmt"
	"math"
	"sort"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

const (
	sackPrevious  = 50.0 // a poor year
	sackSecond    = 35.0 // a second poor year below this: sacked
	sackDisaster  = 10.0 // a year this bad: sacked at once
	repSacked     = 10.0 // reputation lost to a sacking
	repMaxChange  = 8.0  // reputation moves at most this much a year
	jobChance     = 0.25 // chance a stronger team that rates him offers its manager's job
	vacancyChance = 0.8  // chance a team without a manager that rates him offers
	maxJobs       = 3
)

// teamNeed is the reputation a team wants in its manager, by its strength
// rank: 90 for the best team, 3 less per place, at least 20.
func teamNeed(rank int) float64 {
	return math.Max(20, 90-3*float64(rank-1))
}

// strengthRanks ranks the teams by their riders as they stand.
func strengthRanks(db *database.DB, srs []model.SeasonRider) map[string]int {
	riders := activeRiders(srs)
	return teamStrength(riders, Values(db, riders))
}

// EnsureReputation gives a season (a new one, or an older save) the
// reputation of a manager trusted with its team.
func EnsureReputation(db *database.DB, s *model.Season) error {
	if s.Reputation > 0 {
		return nil
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	rank := strengthRanks(db, srs)[s.Team]
	if rank == 0 {
		rank = 15
	}
	s.Reputation = teamNeed(rank)
	return db.UpdateSeason(s)
}

// JobSecurity says how the board stands on the manager this year, given its
// confidence now: "safe", "under pressure" (a poor year last year) or "at
// risk" (as things stand he'd be sacked).
func JobSecurity(db *database.DB, s *model.Season, conf float64) (string, error) {
	prev, err := lastConfidence(db, s)
	if err != nil {
		return "", err
	}
	switch {
	case sacks(conf, prev):
		return "at risk", nil
	case prev >= 0 && prev < sackPrevious:
		return "under pressure", nil
	}
	return "safe", nil
}

// lastConfidence is the board's confidence at the end of last year with
// this team (-1: no such year).
func lastConfidence(db *database.DB, s *model.Season) (float64, error) {
	career, err := db.ListCareer(s.ID)
	if err != nil {
		return 0, err
	}
	for _, c := range career {
		if c.Year == s.Year-1 && c.Team == s.Team {
			return c.Confidence, nil
		}
	}
	return -1, nil
}

func sacks(conf, prev float64) bool {
	return conf <= sackDisaster || conf < sackSecond && prev >= 0 && prev < sackPrevious
}

// careerVerdict records the year at its end (before the year turns): the
// board decides whether the manager stays, and his reputation moves.
func careerVerdict(db *database.DB, s *model.Season, progress []Progress, say func(bool, string, ...any)) error {
	if err := EnsureReputation(db, s); err != nil {
		return err
	}
	conf, sat := BoardConfidence(progress), SponsorSatisfaction(progress)
	prev, err := lastConfidence(db, s)
	if err != nil {
		return err
	}
	expected, actual := 0, 0
	for _, p := range progress {
		if p.Kind == model.ObjectiveTeamRank && !p.Sponsor {
			expected, actual = max(1, p.Target-2), p.Current
		}
	}
	delta := 0.15 * (conf - 50)
	if expected > 0 && actual > 0 {
		delta += float64(expected - actual)
	}
	delta = math.Max(-repMaxChange, math.Min(repMaxChange, delta))
	s.Sacked = sacks(conf, prev)
	outcome := "stayed"
	if s.Sacked {
		delta -= repSacked
		outcome = "sacked"
	}
	s.Reputation = math.Max(15, math.Min(95, s.Reputation+delta))
	switch {
	case s.Sacked:
		say(true, "The board of %s has sacked you. Your reputation: %.0f. Take one of the jobs offered before the %d season starts.", s.Team, s.Reputation, s.Year+1)
	case conf < sackPrevious:
		say(true, "The board is unhappy with %d: another poor year and you'll be sacked.", s.Year)
	}
	return db.SaveCareerYear(model.CareerYear{SeasonID: s.ID, Year: s.Year, Team: s.Team, TeamRank: actual,
		Confidence: conf, Satisfaction: sat, Reputation: s.Reputation, Outcome: outcome})
}

// drawJobs: the teams that offer the manager their job for the coming year
// (s.Year, after the year has turned), by the rosters as they now stand.
func drawJobs(db *database.DB, s *model.Season, srs []model.SeasonRider, say func(bool, string, ...any)) error {
	ranks := strengthRanks(db, srs)
	teams := make([]string, 0, len(ranks))
	for t := range ranks {
		if t != s.Team {
			teams = append(teams, t)
		}
	}
	sort.Slice(teams, func(i, j int) bool { return ranks[teams[i]] < ranks[teams[j]] })
	rng := rngFor(s, 47)
	open, err := vacancies(db, s, ranks)
	if err != nil {
		return err
	}
	var jobs []string
	has := map[string]bool{}
	offer := func(t string) {
		if !has[t] && len(jobs) < maxJobs {
			has[t] = true
			jobs = append(jobs, t)
		}
	}
	// Teams whose manager has gone want one they rate (a sacked manager is
	// rated a little lower).
	reach := s.Reputation + 5
	if s.Sacked {
		reach = s.Reputation
	}
	for _, t := range open {
		if teamNeed(ranks[t]) <= reach && teamNeed(ranks[t]) >= s.Reputation-25 && rng.Float64() < vacancyChance {
			offer(t)
		}
	}
	if s.Sacked {
		for _, t := range teams {
			if teamNeed(ranks[t]) <= s.Reputation-5 {
				offer(t)
			}
		}
		for i := len(teams) - 1; len(jobs) == 0 && i >= 0 && i >= len(teams)-2; i-- {
			offer(teams[i]) // nobody rates him: the weakest teams
		}
	} else {
		// Stronger teams may want him in place of their manager.
		own := ranks[s.Team]
		for _, t := range teams {
			if ranks[t] < own && teamNeed(ranks[t]) <= s.Reputation+3 && rng.Float64() < jobChance {
				offer(t)
			}
		}
	}
	if len(jobs) > 0 {
		say(true, "%s want you as their manager for %d (the Overview has the offers).", joinAnd(jobs), s.Year)
	}
	return db.SaveJobs(s.ID, s.Year, jobs)
}

// AcceptJob moves the manager to a team that offered him its job (in the
// off-season): its riders, a budget from its wage bill, a new sponsor deal
// and average staff; his open contract offers for the old team lapse.
func AcceptJob(db *database.DB, s *model.Season, team string) error {
	if s.Phase != model.PhaseOffseason {
		return fmt.Errorf("teams change managers in the off-season")
	}
	jobs, err := db.ListJobs(s.ID, s.Year)
	if err != nil {
		return err
	}
	offered := false
	for _, j := range jobs {
		offered = offered || j == team
	}
	if !offered {
		return fmt.Errorf("%s hasn't offered you a job", team)
	}
	old := s.Team
	offers, err := db.ListOffers(s.ID)
	if err != nil {
		return err
	}
	var keep []model.Offer
	for _, o := range offers {
		if o.Team != old {
			keep = append(keep, o)
		}
	}
	if err := db.SaveOffers(s.ID, keep); err != nil {
		return err
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	career, err := db.ListCareer(s.ID)
	if err != nil {
		return err
	}
	for _, c := range career {
		if c.Year == s.Year-1 {
			if c.Outcome == "sacked" {
				c.Outcome = "sacked; joined " + team
			} else {
				c.Outcome = "left for " + team
			}
			if err := db.SaveCareerYear(c); err != nil {
				return err
			}
		}
	}
	managers, err := db.ListManagers(s.ID)
	if err != nil {
		return err
	}
	var news []string
	if m, ok := managers[team]; ok {
		news = append(news, fmt.Sprintf("%s part with %s to make room for you.", team, m.Name))
		if err := db.DeleteManager(s.ID, team); err != nil {
			return err
		}
	}
	if err := swapStaff(db, s, old, team); err != nil {
		return err
	}
	s.Team, s.Sacked = team, false
	if err := EnsureStaff(db, s); err != nil { // a team without staff: average ones
		return err
	}
	bill, err := StaffBill(db, s)
	if err != nil {
		return err
	}
	s.Budget = int(math.Round(float64(WageBill(srs, team))*1.08/10)*10) + bill
	// A new sponsor deal, three years from now.
	s.Sponsor = int(math.Round(float64(s.Budget)*sponsorShare/10) * 10)
	s.SponsorUntil = s.Year + sponsorTerm - 1
	if err := db.UpdateSeason(s); err != nil {
		return err
	}
	if err := db.SaveJobs(s.ID, s.Year, nil); err != nil {
		return err
	}
	items := []model.NewsItem{{SeasonID: s.ID, Year: s.Year, Date: s.Date, Mine: true,
		Text: fmt.Sprintf("You leave %s to manage %s. Budget for %d: %s.", old, team, s.Year, Money(s.Budget))}}
	for _, n := range news {
		items = append(items, model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: s.Date, Text: n})
	}
	return db.AddNews(items)
}

// Job is a team's offer as the player sees it.
type Job struct {
	Team                 string
	Rank, Budget, Riders int
	Expected             int // the board's team-ranking target there
}

// Jobs are the teams offering the player their job for the coming year.
func Jobs(db *database.DB, s *model.Season, srs []model.SeasonRider) ([]Job, error) {
	teams, err := db.ListJobs(s.ID, s.Year)
	if err != nil || len(teams) == 0 {
		return nil, err
	}
	ranks := strengthRanks(db, srs)
	var out []Job
	for _, t := range teams {
		n := 0
		for _, sr := range srs {
			if sr.Team == t && !sr.Retired {
				n++
			}
		}
		budget := int(math.Round(float64(WageBill(srs, t))*1.08/10)*10) + 3*StaffSalary(staffStartBase)
		out = append(out, Job{Team: t, Rank: ranks[t], Budget: budget, Riders: n, Expected: min(len(ranks), ranks[t]+2)})
	}
	return out, nil
}
