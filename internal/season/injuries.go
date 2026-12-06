package season

// Injuries and illness. Season races are run with crashes on (as the
// validation runs them). A rider who crashes out is hurt: a few days, weeks
// or, now and then, months; one who rode on hurt (the race decides, see
// simulation.crashHurtShare) misses a few days. Riders also fall ill now and
// then (about one and a half times a year, a few days to two weeks). An injured or ill rider rides no race that
// starts before he's back, on any team; back, he's below his best by 0.2%
// of threshold per day out (at most 8%), fading over about two weeks.

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"cycling_sim/internal/model"
)

const (
	illnessPerYear     = 1.5 // bouts of illness a rider has a year
	detrainPerDay      = 0.002
	detrainMax         = 0.08
	detrainFadeDays    = 14.0
	moraleInjury       = 5.0  // morale lost to an injury of weeks or more
	newsSalaryInjuries = 1500 // other teams' injuries make the news from this salary (thousand euro)
)

// crash: a rider crashed in an event, on a day; out: he didn't finish;
// hurt: he rode on hurt.
type crash struct {
	out, hurt bool
	day       time.Time
}

// injury is a kind of injury or illness and how long it keeps a rider out.
type injury struct {
	what   string
	lo, hi int // days out
}

var (
	minorInjuries    = []injury{{"cuts and bruises", 4, 8}, {"a sprained wrist", 5, 10}, {"a knee injury", 5, 12}, {"concussion", 7, 12}}
	moderateInjuries = []injury{{"a broken collarbone", 21, 35}, {"a broken wrist", 21, 40}, {"broken ribs", 14, 28}, {"a fractured hand", 14, 30}}
	seriousInjuries  = []injury{{"a fractured pelvis", 45, 75}, {"a broken hip", 60, 90}, {"a fractured vertebra", 50, 84}}
	illnesses        = []injury{{"a fever", 4, 7}, {"a stomach bug", 4, 8}, {"a chest infection", 7, 14}}
)

// Unavailable: he is injured or ill on that day.
func Unavailable(sr model.SeasonRider, at time.Time) bool {
	return !sr.InjuredUntil.IsZero() && at.Before(sr.InjuredUntil)
}

// DetrainAt is how far below his best a rider is on a day after an injury.
func DetrainAt(sr model.SeasonRider, at time.Time) float64 {
	if sr.Detrain == 0 || sr.InjuredUntil.IsZero() {
		return 0
	}
	days := at.Sub(sr.InjuredUntil).Hours() / 24
	if days < 0 {
		return sr.Detrain
	}
	return sr.Detrain * math.Exp(-days/detrainFadeDays)
}

// hurt puts a rider out from a day with an injury drawn from kinds; it
// returns the injury and the day he's back.
//
// care scales the days out and the form lost (the player's doctor; 1 for
// an average team's).
func hurt(sr *model.SeasonRider, kinds []injury, from time.Time, rng *rand.Rand, care float64) (string, time.Time) {
	k := kinds[rng.Intn(len(kinds))]
	days := max(1, int(math.Round(float64(k.lo+rng.Intn(k.hi-k.lo+1))*care)))
	until := from.AddDate(0, 0, days)
	if until.After(sr.InjuredUntil) {
		sr.Detrain = math.Min(detrainMax, DetrainAt(*sr, from)+detrainPerDay*float64(days)*care)
		sr.InjuredUntil, sr.Injury = until, k.what
	}
	if days >= 14 {
		bump(sr, -moraleInjury)
	}
	return k.what, until
}

// applyInjuries hurts the riders who crashed in the event (crashes: rider ->
// crashed out) and makes riders ill over the days since the last event.
// levels: each team's staff levels (the doctor's; see teamLevels). Changes
// srs; returns the news.
func applyInjuries(p *Prepared, srs []model.SeasonRider, since time.Time, levels map[string]map[string]float64) []model.NewsItem {
	s := p.Season
	rng := rand.New(rand.NewSource(s.ID*7_919_003 + p.Event.ID*104_729 + int64(s.Year)))
	end := p.Event.End
	var news []model.NewsItem
	say := func(sr model.SeasonRider, f string, a ...any) {
		mine := sr.Team == s.Team
		if mine || sr.Salary >= newsSalaryInjuries {
			news = append(news, model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: end, Mine: mine, Text: fmt.Sprintf(f, a...)})
		}
	}
	back := func(t time.Time) string { return t.Format("2 January") }
	care := func(sr *model.SeasonRider) float64 {
		return 1 - doctorDays*levels[sr.Team][model.StaffDoctor]
	}
	for i := range srs {
		sr := &srs[i]
		c, crashed := p.crashes[sr.ID]
		switch {
		case !crashed:
		case c.out:
			kinds := minorInjuries
			switch x := rng.Float64(); {
			case x < 0.2:
				kinds = seriousInjuries
			case x < 0.6:
				kinds = moderateInjuries
			}
			what, until := hurt(sr, kinds, c.day, rng, care(sr))
			if until.After(end) {
				say(*sr, "%s crashed out of %s with %s: out until %s.", sr.Name, p.Event.Name, what, back(until))
			} else {
				say(*sr, "%s crashed out of %s with %s.", sr.Name, p.Event.Name, what)
			}
		case c.hurt:
			what, until := hurt(sr, minorInjuries, c.day, rng, care(sr))
			if sr.Team == s.Team && until.After(end) {
				say(*sr, "%s crashed at %s and rode on, but has %s: out until %s.", sr.Name, p.Event.Name, what, back(until))
			}
		}
	}
	// Illness over the days since the last event (a rider already out
	// isn't drawn again).
	days := end.Sub(since).Hours() / 24
	if days > 0 {
		chance := 1 - math.Exp(-illnessPerYear*days/365)
		for i := range srs {
			sr := &srs[i]
			ch := chance * (1 - doctorIllness*levels[sr.Team][model.StaffDoctor])
			if sr.Retired || sr.Team == "" || sr.Prospect || Unavailable(*sr, end) || rng.Float64() >= ch {
				continue
			}
			start := since.AddDate(0, 0, rng.Intn(int(days)+1))
			what, until := hurt(sr, illnesses, start, rng, care(sr))
			if until.After(end) && sr.Team == s.Team {
				say(*sr, "%s is ill (%s): out until %s.", sr.Name, what, back(until))
			}
		}
	}
	return news
}
