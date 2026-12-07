package season

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"sort"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

// Prospects: each year's neo-pros exist a season early as under-23 riders
// (Prospect, no team, not racing). Any team may sign one for next year from
// 1 August; the AI teams approach the best that day (EnsureProspects). At the
// year's end the signed ones join their teams and the rest turn pro as free
// agents. Their potential is hidden: teams see a scout's estimate (Scout).

// Talent tiers of a new prospect: a rare star modelled on one of today's best
// young riders, a good one from the better young riders, or an ordinary one.
const (
	starChance = 0.01
	goodChance = 0.15
)

// prospectLo: an ordinary new rider is drawn at prospectLo to
// prospectLo+0.06 of his template as it was at his age.
var prospectLo = 0.94

// newProspects makes n riders aged from minAge (+0-2), modelled by talent
// tier on the young riders (24 and under) the save started with (refs: the
// reference riders; modelling them on the save's own young riders, once
// those are new riders themselves, compounded the draw's handicap every
// generation and the peloton weakened year by year, Dec 2026).
func newProspects(srs []model.SeasonRider, refs []model.Rider, n int, rng *rand.Rand, minAge int, prospect bool) []model.SeasonRider {
	var young []model.SeasonRider
	var maxID int64
	for _, sr := range srs {
		maxID = max(maxID, sr.ID)
	}
	for _, r := range refs {
		if r.Age <= 24 && r.WeightKg > 0 {
			young = append(young, model.SeasonRider{Rider: r})
		}
	}
	if len(young) == 0 || n <= 0 {
		return nil
	}
	// Young riders by climbing power, best first (the tiers' templates).
	sort.SliceStable(young, func(i, j int) bool {
		return float64(young[i].FTPWatts)/young[i].WeightKg > float64(young[j].FTPWatts)/young[j].WeightKg
	})
	taken := map[string]bool{}
	for _, sr := range srs {
		taken[sr.Name] = true
	}
	best := refBest(refs)
	var out []model.SeasonRider
	for i := 0; i < n; i++ {
		u := rng.Float64()
		var t model.SeasonRider
		lo, span, pot := prospectLo, 0.06, potential(rng)
		switch {
		case u < starChance:
			t = young[rng.Intn(min(5, len(young)))]
			pot = 1.5 + 0.3*rng.Float64()
		case u < starChance+goodChance:
			t = young[rng.Intn(max(1, len(young)/4))]
			pot = math.Min(1.8, pot+0.1)
		default:
			t = young[rng.Intn(len(young))]
		}
		r := t.Rider
		r.ID = maxID + int64(i) + 1
		r.Team = ""
		r.Age = minAge + rng.Intn(3)
		// The template as he was at this age (average development since).
		younger := 1.0
		for a := r.Age + 1; a <= t.Age; a++ {
			younger *= 1 + math.Max(0, ageChange(a))
		}
		r.PeakDays = [model.MaxPeaks]float64{}
		r.Nationality, r.Name = newName(rng, taken)
		scale := (lo + rng.Float64()*span) / younger
		r.FTPWatts = clampInt(int(float64(r.FTPWatts)*scale), 200, 500)
		r.VO2MaxWatts = clampInt(int(float64(r.VO2MaxWatts)*scale), 300, 600)
		r.MaxSprintWatts = clampInt(int(float64(r.MaxSprintWatts)*(0.95+rng.Float64()*0.06)), 800, 2500)
		r.WeightKg = math.Round(r.WeightKg*(0.97+rng.Float64()*0.06)*10) / 10
		if best > 0 {
			// Nobody is born better than the save's founding best: a peak
			// above 103% of it comes down to it.
			sr := model.SeasonRider{Rider: r}
			if pk := projectedPeak(sr, pot); pk > peakCeiling*best {
				r.FTPWatts = clampInt(int(float64(r.FTPWatts)*peakCeiling*best/pk), 200, 500)
			}
		}
		if u < starChance && best > 0 {
			// A star peaks at about today's best riders' level.
			sr := model.SeasonRider{Rider: r}
			grow := projectedPeak(sr, pot) / (float64(r.FTPWatts) / r.WeightKg)
			target := best * (0.95 + 0.07*rng.Float64())
			r.FTPWatts = clampInt(int(math.Round(target/grow*r.WeightKg)), 200, 500)
			r.VO2MaxWatts = clampInt(int(math.Round(float64(r.FTPWatts)*float64(t.VO2MaxWatts)/float64(max(1, t.FTPWatts)))), 300, 600)
		}
		for _, a := range []*int{&r.ClimbingAbility, &r.SprintAbility, &r.TTAbility, &r.DescendingAbility, &r.Handling, &r.Recovery, &r.Consistency} {
			*a = clampInt(*a+rng.Intn(11)-5, 1, 100)
		}
		r.Endurance = clampInt(r.Endurance-4, 1, 100)
		r.TacticalAwareness = clampInt(r.TacticalAwareness-6, 1, 100)
		out = append(out, model.SeasonRider{Rider: r, Morale: MoraleNeutral, Potential: pot, Prospect: prospect})
	}
	return out
}

// refBest is the best threshold W/kg among the pros the save started with
// (the reference riders): new riders and growth are held to it, never to
// the season's current best, which ratcheted up with every rider who grew
// past it (8.1 W/kg after ten years, Dec 2026).
func refBest(refs []model.Rider) float64 {
	best := 0.0
	for _, r := range refs {
		if r.Team != "" && r.WeightKg > 0 {
			best = math.Max(best, float64(r.FTPWatts)/r.WeightKg)
		}
	}
	return best
}

// peakCeiling: no rider grows past this share of refBest.
const peakCeiling = 1.03

// ProspectPool: how many prospects a season starts with (later pools match
// the year's retirements).
const ProspectPool = 40

// Scouting is what a team can tell of a young rider's development: his
// potential plus a scouting error that shrinks as he gets older (more races
// seen) and is smaller for the team's own riders.
type Scouting struct {
	Grade          string  // Exceptional, High, Average, Limited ("" over 25)
	PeakWKg        float64 // projected threshold W/kg at 26
	PeakLo, PeakHi float64
}

// Levels are the peloton's threshold W/kg at the 97th, 85th and 40th
// percentiles: what a young rider's projected peak is graded against.
type Levels [3]float64

// PeakLevels measures the levels from a season's pros.
func PeakLevels(srs []model.SeasonRider) Levels {
	var ws []float64
	for _, sr := range srs {
		if !sr.Retired && !sr.Prospect && sr.Team != "" && sr.WeightKg > 0 {
			ws = append(ws, float64(sr.FTPWatts)/sr.WeightKg)
		}
	}
	if len(ws) == 0 {
		return Levels{}
	}
	sort.Float64s(ws)
	q := func(f float64) float64 { return ws[int(f*float64(len(ws)-1))] }
	return Levels{q(0.97), q(0.85), q(0.40)}
}

// Scout estimates a rider's potential and peak, the same for the whole
// year; the grade is his projected peak against the peloton (lv):
// exceptional (top 3%), high (top 15%), average, limited (bottom 40%).
func Scout(s *model.Season, sr model.SeasonRider, lv Levels) Scouting {
	if sr.Age > 25 || sr.WeightKg <= 0 {
		return Scouting{}
	}
	sigma := math.Max(0.08, 0.30-0.04*float64(sr.Age-18))
	if sr.Team == s.Team {
		sigma *= 0.6
	}
	h := fnv.New64a()
	fmt.Fprintf(h, "%d/%d/%d", s.ID, sr.ID, s.Year)
	est := math.Max(0.3, sr.Potential+sigma*rand.New(rand.NewSource(int64(h.Sum64()))).NormFloat64())
	out := Scouting{PeakWKg: projectedPeak(sr, est), PeakLo: projectedPeak(sr, math.Max(0.3, est-sigma)), PeakHi: projectedPeak(sr, est+sigma)}
	switch {
	case out.PeakWKg >= lv[0]:
		out.Grade = "Exceptional"
	case out.PeakWKg >= lv[1]:
		out.Grade = "High"
	case out.PeakWKg >= lv[2]:
		out.Grade = "Average"
	default:
		out.Grade = "Limited"
	}
	return out
}

// EnsurePool gives a season made before prospects its pool of next year's
// neo-pros (during the racing year, once).
func EnsurePool(db *database.DB, s *model.Season) error {
	if s.Phase != model.PhaseRacing {
		return nil
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	for _, sr := range srs {
		if sr.Prospect {
			return nil
		}
	}
	refs, err := db.ListRiders()
	if err != nil {
		return err
	}
	return db.SaveSeasonRiders(s.ID, newProspects(srs, refs, ProspectPool, rngFor(s, 5), 18, true))
}

// EnsureProspects: when the transfer period opens (1 August) the AI teams
// sign some of the best prospects for next year, the stronger teams more
// often; the player competes for the rest. Once a year.
func EnsureProspects(db *database.DB, s *model.Season) error {
	if s.Phase != model.PhaseRacing || s.ProspectsYear >= s.Year || s.Date.Before(TransferOpens(s.Year)) {
		return nil
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	rng := rngFor(s, 4)
	values := Values(db, activeRiders(srs))
	ranks := teamStrength(activeRiders(srs), values)
	var teams []string
	for t := range ranks {
		if t != s.Team && t != "" {
			teams = append(teams, t)
		}
	}
	sort.Strings(teams)
	pick := func() string { // stronger teams more often (weight 1/sqrt(rank))
		total := 0.0
		for _, t := range teams {
			total += 1 / math.Sqrt(float64(ranks[t]))
		}
		x := rng.Float64() * total
		for _, t := range teams {
			if x -= 1 / math.Sqrt(float64(ranks[t])); x <= 0 {
				return t
			}
		}
		return teams[len(teams)-1]
	}
	var idx []int
	for i := range srs {
		if srs[i].Prospect && srs[i].NextTeam == "" && !srs[i].Retired {
			idx = append(idx, i)
		}
	}
	// Best prospects first by the peak their (true) potential promises.
	peakOf := func(sr model.SeasonRider) float64 { return projectedPeak(sr, sr.Potential) }
	sort.SliceStable(idx, func(a, b int) bool { return peakOf(srs[idx[a]]) > peakOf(srs[idx[b]]) })
	date := TransferOpens(s.Year)
	var news []model.NewsItem
	for rank, i := range idx {
		chance := 0.0
		switch {
		case rank < len(idx)/10:
			chance = 0.7
		case rank < len(idx)/4:
			chance = 0.45
		}
		if len(teams) == 0 || rng.Float64() >= chance {
			continue
		}
		sr := &srs[i]
		sr.NextTeam = pick()
		sr.NextSalary = max(SalaryFor(1, sr.Age+1)/2, 100)
		sr.NextContractEnd = s.Year + 2
		if rank < len(idx)/10 {
			news = append(news, model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: date,
				Text: fmt.Sprintf("%s (%d), one of the best prospects, signs for %s from %d.", sr.Name, sr.Age, sr.NextTeam, s.Year+1)})
		}
	}
	if err := db.SaveSeasonRiders(s.ID, srs); err != nil {
		return err
	}
	s.ProspectsYear = s.Year
	if err := db.UpdateSeason(s); err != nil {
		return err
	}
	return db.AddNews(news)
}

// projectedPeak is a rider's threshold W/kg at 26 with potential p.
func projectedPeak(sr model.SeasonRider, p float64) float64 {
	if sr.WeightKg <= 0 {
		return 0
	}
	ftp := float64(sr.FTPWatts)
	for a := sr.Age + 1; a <= 26; a++ {
		ch := ageChange(a)
		if ch > 0 {
			ch *= p
		}
		ftp *= 1 + ch
	}
	return ftp / sr.WeightKg
}
