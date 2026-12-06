package season

// The player's staff: a coach, a doctor and a directeur sportif, each rated
// (50: what an average team has, so AI teams, which have no staff of their
// own, race as before) and paid from the same budget as the riders. A good
// one is worth having and costs what a domestique would:
//   - the coach: young riders grow up to 15% more, riders from 30 decline
//     up to 25% less;
//   - the doctor: injuries and illness keep riders out up to 25% fewer days,
//     riders fall ill up to 30% less often and come back closer to their best;
//   - the directeur sportif: race knowledge, the riders ride every race as
//     if they'd half reconned it (up to +4 Descending and Handling).
// A poor one does the opposite. Each role can change hands once a year.

import (
	"fmt"
	"math"
	"sort"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

// StaffRoles in the order the game shows them.
var StaffRoles = []string{model.StaffCoach, model.StaffDoctor, model.StaffDS}

// The effects at the best rating (the worst: the opposite).
const (
	coachGrowth    = 0.15 // growth to 25
	coachDecline   = 0.25 // decline from 30 (less)
	doctorDays     = 0.25 // days out
	doctorIllness  = 0.30 // illness chance
	doctorDetrain  = 0.25 // form lost while out
	dsKnowledge    = 4.0  // Descending and Handling at every race
	staffCands     = 4    // candidates per role on the market
	staffStartBase = 50   // a new season's staff are about average
)

// StaffLevel is a rating as -1 (worst) to 1 (best); 0 is an average team's.
func StaffLevel(rating int) float64 {
	return math.Max(-1, math.Min(1, float64(rating-50)/40))
}

// StaffSalary is what a staff member of a rating costs (thousand euro a
// year): ~€110k at 50, ~€260k at 70, ~€510k at 90.
func StaffSalary(rating int) int {
	d := float64(max(0, rating-30))
	return int(math.Round((60+d*d/8)/10) * 10)
}

// StaffName is the role's name in the game.
func StaffName(role string) string {
	switch role {
	case model.StaffCoach:
		return "Coach"
	case model.StaffDoctor:
		return "Doctor"
	}
	return "Directeur sportif"
}

// staffLevels: each role's level for the season's staff (0 for a role
// nobody holds).
func staffLevels(db *database.DB, s *model.Season) (map[string]float64, error) {
	staff, err := db.ListStaff(s.ID)
	if err != nil {
		return nil, err
	}
	out := map[string]float64{}
	for role, st := range staff {
		out[role] = StaffLevel(st.Rating)
	}
	return out, nil
}

// StaffBill is the staff's salaries (thousand euro a year).
func StaffBill(db *database.DB, s *model.Season) (int, error) {
	staff, err := db.ListStaff(s.ID)
	if err != nil {
		return 0, err
	}
	bill := 0
	for _, st := range staff {
		bill += st.Salary
	}
	return bill, nil
}

// RiderBudget is the budget left for riders' salaries once the staff are paid.
func RiderBudget(db *database.DB, s *model.Season) int {
	bill, _ := StaffBill(db, s)
	return s.Budget - bill
}

// EnsureStaff gives a season its staff: about average in each role, the
// budget raised by their salaries (so the riders' room is as it was).
func EnsureStaff(db *database.DB, s *model.Season) error {
	staff, err := db.ListStaff(s.ID)
	if err != nil {
		return err
	}
	if len(staff) > 0 {
		return nil
	}
	rng := rngFor(s, 41)
	taken := map[string]bool{}
	bill := 0
	for _, role := range StaffRoles {
		rating := staffStartBase - 5 + rng.Intn(11)
		nat, name := newName(rng, taken)
		st := model.Staff{SeasonID: s.ID, Role: role, Name: name, Nationality: nat, Rating: rating, Salary: StaffSalary(rating)}
		if err := db.SetStaff(st); err != nil {
			return err
		}
		bill += st.Salary
	}
	s.Budget += bill
	return db.UpdateSeason(s)
}

// StaffCandidates are the staff on the market for a role this year (the
// same all year; one already hired by the player is left out): one of the
// best, a good one, an average one and a cheap one.
func StaffCandidates(db *database.DB, s *model.Season, role string) ([]model.Staff, error) {
	staff, err := db.ListStaff(s.ID)
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	for _, st := range staff {
		taken[st.Name] = true
	}
	salt := int64(43)
	for i, r := range StaffRoles {
		if r == role {
			salt += int64(i)
		}
	}
	rng := rngFor(s, salt)
	bands := [staffCands][2]int{{78, 92}, {64, 76}, {50, 62}, {35, 48}}
	drawn := map[string]bool{}
	var out []model.Staff
	for _, b := range bands {
		rating := b[0] + rng.Intn(b[1]-b[0]+1)
		nat, name := newName(rng, drawn)
		if taken[name] {
			continue
		}
		out = append(out, model.Staff{SeasonID: s.ID, Role: role, Name: name, Nationality: nat, Rating: rating, Salary: StaffSalary(rating)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Rating > out[j].Rating })
	return out, nil
}

// HireStaff takes on a candidate in his role, in place of whoever held it
// (once a year per role, within the budget). Returns why not, if not.
func HireStaff(db *database.DB, s *model.Season, role, name string) (string, error) {
	cands, err := StaffCandidates(db, s, role)
	if err != nil {
		return "", err
	}
	var pick *model.Staff
	for i := range cands {
		if cands[i].Name == name {
			pick = &cands[i]
		}
	}
	if pick == nil {
		return "", fmt.Errorf("no %s candidate named %s", role, name)
	}
	staff, err := db.ListStaff(s.ID)
	if err != nil {
		return "", err
	}
	old := staff[role]
	year := s.Year // in the off-season, the year to come
	if old.Hired == year {
		return fmt.Sprintf("You have already changed your %s this year.", lower(StaffName(role))), nil
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return "", err
	}
	bill, _ := StaffBill(db, s)
	bill += WageBill(srs, s.Team) - old.Salary + pick.Salary
	if bill > s.Budget {
		return fmt.Sprintf("Over budget: %s a year would take the wage bill to %s of %s.", Money(pick.Salary), Money(bill), Money(s.Budget)), nil
	}
	pick.Hired = year
	if err := db.SetStaff(*pick); err != nil {
		return "", err
	}
	news := fmt.Sprintf("%s joins as %s (rating %d, %s a year)", pick.Name, lower(StaffName(role)), pick.Rating, Money(pick.Salary))
	if old.Name != "" {
		news += fmt.Sprintf(", in place of %s", old.Name)
	}
	if err := db.AddNews([]model.NewsItem{{SeasonID: s.ID, Year: s.Year, Date: s.Date, Mine: true, Text: news + "."}}); err != nil {
		return "", err
	}
	return "", nil
}

func lower(s string) string {
	if s == "" {
		return s
	}
	if s == "Directeur sportif" {
		return "directeur sportif"
	}
	return string(s[0]+'a'-'A') + s[1:]
}

// coachFactors: the coach's effect on growth (to 25) and decline (from 30).
func coachFactors(level float64) (grow, decline float64) {
	return 1 + coachGrowth*level, 1 - coachDecline*level
}

// withDS: the directeur sportif's race knowledge for one of the player's
// riders at a race.
func withDS(r model.Rider, level float64) model.Rider {
	d := int(math.Round(dsKnowledge * level))
	r.DescendingAbility = max(1, min(99, r.DescendingAbility+d))
	r.Handling = max(1, min(99, r.Handling+d))
	return r
}

// StaffEffect says what a staff member of a rating does, against an
// average team's.
func StaffEffect(role string, rating int) string {
	l := StaffLevel(rating)
	pct := func(x float64) string { return fmt.Sprintf("%+.0f%%", 100*x) }
	switch role {
	case model.StaffCoach:
		grow, decline := coachFactors(l)
		return fmt.Sprintf("young riders' growth %s, decline from 30 %s", pct(grow-1), pct(decline-1))
	case model.StaffDoctor:
		return fmt.Sprintf("days out injured or ill %s, illness %s", pct(-doctorDays*l), pct(-doctorIllness*l))
	}
	d := int(math.Round(dsKnowledge * l))
	return fmt.Sprintf("race knowledge: %+d Descending and Handling at every race", d)
}
