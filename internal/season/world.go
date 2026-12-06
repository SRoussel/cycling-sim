package season

// The AI teams run like the player's: each has a manager and staff. Staff
// are better at the stronger (richer) teams, about 50 on average across the
// peloton, and act on their riders as the player's staff act on his (the
// coach at the year's end, the doctor on injuries and illness, the
// directeur sportif at races). A manager whose team finishes well below
// where its riders should put it has a poor year; after two in a row, or
// one disaster, he's sacked, and the vacancy may be offered to the player
// (otherwise the team appoints someone when the year starts). Now and then
// a manager leaves of his own accord, and a team replaces a staff member.

import (
	"math"
	"math/rand"
	"sort"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

const (
	aiPoorPlaces     = 4    // a poor year: this many places below its strength rank
	aiDisasterPlaces = 9    // a disaster: this many (sacked at once)
	aiPoorYears      = 2    // poor years in a row that get a manager sacked
	aiLeaveChance    = 0.04 // a manager leaves of his own accord
	aiStaffChange    = 0.2  // a team replaces its weakest staff member
)

// aiStaffRating: what an AI team's staff are rated, by its strength rank:
// about 62 at the best team, 0.8 less per place (so ~50 across the field).
func aiStaffRating(rank int, rng *rand.Rand) int {
	return max(25, min(90, int(math.Round(62-0.8*float64(rank-1)+rng.NormFloat64()*7))))
}

// newManager: a manager for a team of a strength rank.
func newManager(s *model.Season, team string, rank int, rng *rand.Rand, taken map[string]bool) model.Manager {
	nat, name := newName(rng, taken)
	return model.Manager{SeasonID: s.ID, Team: team, Name: name, Nationality: nat,
		Reputation: math.Max(20, math.Min(95, teamNeed(rank)+rng.NormFloat64()*4)), Since: s.Year}
}

// aiStaffMember: a staff member for an AI team.
func aiStaffMember(s *model.Season, role string, rank int, rng *rand.Rand, taken map[string]bool) model.Staff {
	rating := aiStaffRating(rank, rng)
	nat, name := newName(rng, taken)
	return model.Staff{SeasonID: s.ID, Role: role, Name: name, Nationality: nat, Rating: rating, Salary: StaffSalary(rating), Hired: s.Year}
}

// EnsureWorld gives every AI team a manager and staff (a new season, or an
// older save).
func EnsureWorld(db *database.DB, s *model.Season) error {
	managers, err := db.ListManagers(s.ID)
	if err != nil {
		return err
	}
	staff, err := db.ListTeamStaff(s.ID)
	if err != nil {
		return err
	}
	if len(managers) > 0 || len(staff) > 0 {
		return nil
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	ranks := strengthRanks(db, srs)
	rng := rngFor(s, 53)
	taken := map[string]bool{}
	for _, team := range sortedTeams(ranks) {
		if team == s.Team {
			continue
		}
		m := newManager(s, team, ranks[team], rng, taken)
		m.Since = s.Year - rng.Intn(5)
		if err := db.SetManager(m); err != nil {
			return err
		}
		for _, role := range StaffRoles {
			st := aiStaffMember(s, role, ranks[team], rng, taken)
			st.Hired = s.Year - rng.Intn(4)
			if err := db.SetTeamStaff(team, st); err != nil {
				return err
			}
		}
	}
	return nil
}

// sortedTeams: teams by strength rank.
func sortedTeams(ranks map[string]int) []string {
	teams := make([]string, 0, len(ranks))
	for t := range ranks {
		teams = append(teams, t)
	}
	sort.Slice(teams, func(i, j int) bool { return ranks[teams[i]] < ranks[teams[j]] })
	return teams
}

// teamLevels: every team's staff levels (see StaffLevel): the player's from
// his staff, the AI teams' from theirs (0, average, for a role nobody holds).
func teamLevels(db *database.DB, s *model.Season) (map[string]map[string]float64, error) {
	mine, err := staffLevels(db, s)
	if err != nil {
		return nil, err
	}
	staff, err := db.ListTeamStaff(s.ID)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]float64{s.Team: mine}
	for team, roles := range staff {
		if team == s.Team {
			continue
		}
		out[team] = map[string]float64{}
		for role, st := range roles {
			out[team][role] = StaffLevel(st.Rating)
		}
	}
	return out, nil
}

// judgeManagers: at the year's end (rosters as raced), each AI manager is
// judged on where his team finished against its strength rank; a sacked
// manager (or one who leaves) leaves a vacancy. Teams also replace staff.
func judgeManagers(db *database.DB, s *model.Season, srs []model.SeasonRider, say func(bool, string, ...any)) error {
	managers, err := db.ListManagers(s.ID)
	if err != nil {
		return err
	}
	staff, err := db.ListTeamStaff(s.ID)
	if err != nil {
		return err
	}
	expected := strengthRanks(db, srs)
	_, teams, err := Standings(db, s, s.Year)
	if err != nil {
		return err
	}
	actual := map[string]int{}
	for i, t := range teams {
		actual[t.Team] = i + 1
	}
	rng := rngFor(s, 59)
	taken := map[string]bool{}
	for _, team := range sortedTeams(expected) {
		m, ok := managers[team]
		if team == s.Team || !ok {
			continue
		}
		exp, act := expected[team], actual[team]
		if act == 0 {
			act = len(teams) + 1
		}
		m.Reputation = math.Max(20, math.Min(95, m.Reputation+math.Max(-6, math.Min(6, 0.5*float64(exp-act)))))
		if act-exp >= aiPoorPlaces {
			m.Poor++
		} else {
			m.Poor = 0
		}
		switch {
		case act-exp >= aiDisasterPlaces || m.Poor >= aiPoorYears:
			say(false, "%s sack their manager %s (%s in the team ranking, their riders good enough for %s).", team, m.Name, ordinal(act), ordinal(exp))
			if err := db.DeleteManager(s.ID, team); err != nil {
				return err
			}
		case rng.Float64() < aiLeaveChance:
			say(false, "The manager of %s, %s, steps down after %d years.", team, m.Name, s.Year-m.Since+1)
			if err := db.DeleteManager(s.ID, team); err != nil {
				return err
			}
		default:
			if err := db.SetManager(m); err != nil {
				return err
			}
		}
		// Staff: now and then the weakest one is replaced.
		if roles := staff[team]; len(roles) > 0 && rng.Float64() < aiStaffChange {
			var weakest model.Staff
			for _, role := range StaffRoles {
				if st, ok := roles[role]; ok && (weakest.Role == "" || st.Rating < weakest.Rating) {
					weakest = st
				}
			}
			if weakest.Role != "" {
				st := aiStaffMember(s, weakest.Role, exp, rng, taken)
				if st.Rating > weakest.Rating {
					st.Hired = s.Year + 1
					if err := db.SetTeamStaff(team, st); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// fillVacancies: when the year starts, AI teams without a manager (the
// player didn't take the job) appoint one.
func fillVacancies(db *database.DB, s *model.Season, srs []model.SeasonRider, say func(bool, string, ...any)) error {
	managers, err := db.ListManagers(s.ID)
	if err != nil {
		return err
	}
	if len(managers) == 0 {
		return nil // a save without AI managers (EnsureWorld makes them)
	}
	ranks := strengthRanks(db, srs)
	rng := rngFor(s, 61)
	taken := map[string]bool{}
	for _, m := range managers {
		taken[m.Name] = true
	}
	for _, team := range sortedTeams(ranks) {
		if _, ok := managers[team]; ok || team == s.Team {
			continue
		}
		m := newManager(s, team, ranks[team], rng, taken)
		if err := db.SetManager(m); err != nil {
			return err
		}
		say(false, "%s appoint %s as their manager.", team, m.Name)
	}
	return nil
}

// vacancies: AI teams without a manager.
func vacancies(db *database.DB, s *model.Season, ranks map[string]int) ([]string, error) {
	managers, err := db.ListManagers(s.ID)
	if err != nil || len(managers) == 0 {
		return nil, err
	}
	var out []string
	for _, team := range sortedTeams(ranks) {
		if _, ok := managers[team]; !ok && team != s.Team {
			out = append(out, team)
		}
	}
	return out, nil
}

// swapStaff: the player leaves old for team; his staff stay with old, and
// he takes over team's (average ones if it has none).
func swapStaff(db *database.DB, s *model.Season, old, team string) error {
	mine, err := db.ListStaff(s.ID)
	if err != nil {
		return err
	}
	for _, st := range mine {
		if err := db.SetTeamStaff(old, st); err != nil {
			return err
		}
	}
	if err := db.DeleteStaff(s.ID); err != nil {
		return err
	}
	theirs, err := db.ListTeamStaff(s.ID)
	if err != nil {
		return err
	}
	for _, st := range theirs[team] {
		st.Hired = 0 // the player may change each of them this year
		if err := db.SetStaff(st); err != nil {
			return err
		}
	}
	return db.DeleteTeamStaff(s.ID, team)
}

// ManagerInfo: who runs a team (the player's own team: him).
type ManagerInfo struct {
	Team       string
	Name       string
	Since      int
	Reputation float64
	Staff      int // the staff's average rating
	Player     bool
}

// Managers lists every team's manager and staff level, by strength rank
// ("" name: a vacancy).
func Managers(db *database.DB, s *model.Season) ([]ManagerInfo, error) {
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	ranks := strengthRanks(db, srs)
	managers, err := db.ListManagers(s.ID)
	if err != nil {
		return nil, err
	}
	staff, err := db.ListTeamStaff(s.ID)
	if err != nil {
		return nil, err
	}
	mine, err := db.ListStaff(s.ID)
	if err != nil {
		return nil, err
	}
	avg := func(roles map[string]model.Staff) int {
		sum, n := 0, 0
		for _, st := range roles {
			sum += st.Rating
			n++
		}
		if n == 0 {
			return 0
		}
		return int(math.Round(float64(sum) / float64(n)))
	}
	since := s.StartYear
	if career, err := db.ListCareer(s.ID); err == nil {
		for _, c := range career {
			if c.Team != s.Team {
				since = c.Year + 1
			}
		}
	}
	var out []ManagerInfo
	for _, team := range sortedTeams(ranks) {
		if team == s.Team {
			out = append(out, ManagerInfo{Team: team, Name: "You", Since: since, Reputation: s.Reputation, Staff: avg(mine), Player: true})
			continue
		}
		m := managers[team]
		out = append(out, ManagerInfo{Team: team, Name: m.Name, Since: m.Since, Reputation: m.Reputation, Staff: avg(staff[team])})
	}
	return out, nil
}
