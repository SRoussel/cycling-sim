package season

// Training camps, set before a race in a rider's programme.
//
// Altitude (three weeks): living high raises red-cell mass; back at sea level
// a rider is stronger for a few weeks (about 1-2% in studies of trained
// athletes). Here: up to altitudeGain of threshold, highest altitudePeakDays
// after he comes down, a Gaussian altitudeWidthDays wide; the camp is placed
// so that the race's middle falls on the peak. Recon (a few days): he rides
// the race's climbs, descents and sectors beforehand and knows the roads:
// reconDescending and reconHandling points better in that race only.
//
// A rider at a camp races nothing that overlaps it. AI teams send their Grand
// Tour leaders (each team's best climber by W/kg among its riders planned for
// the race) to altitude before it; the player chooses for his own.

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

const (
	altitudeDays      = 21
	altitudeGain      = 0.015
	altitudePeakDays  = 18.0
	altitudeWidthDays = 12.0
	maxAltitudeCamps  = 3 // a year
	reconDays         = 4
	reconGapDays      = 3 // days between the recon's last day and the race
	reconDescending   = 5
	reconHandling     = 3
)

// campDates is where a camp of the kind before e goes.
func campDates(kind string, e model.SeasonEvent) (time.Time, time.Time) {
	if kind == model.CampAltitude {
		mid := e.Start.AddDate(0, 0, (e.Days()-1)/2)
		end := mid.AddDate(0, 0, -int(altitudePeakDays))
		return end.AddDate(0, 0, -(altitudeDays - 1)), end
	}
	end := e.Start.AddDate(0, 0, -reconGapDays)
	return end.AddDate(0, 0, -(reconDays - 1)), end
}

// AltitudeFactor is a rider's threshold multiplier on a day from his
// altitude camps (camps: his).
func AltitudeFactor(camps []model.Camp, at time.Time) float64 {
	gain := 0.0
	for _, c := range camps {
		if c.Kind != model.CampAltitude {
			continue
		}
		d := at.Sub(c.End).Hours() / 24
		if d <= 0 {
			continue
		}
		x := (d - altitudePeakDays) / altitudeWidthDays
		gain = math.Max(gain, altitudeGain*math.Exp(-x*x))
	}
	return 1 + gain
}

// awayAt: the camp he's at during [start, end] (nil: none).
func awayAt(camps []model.Camp, start, end time.Time) *model.Camp {
	for i, c := range camps {
		if !c.End.Before(start) && !c.Start.After(end) {
			return &camps[i]
		}
	}
	return nil
}

// campsBy groups a year's camps by rider.
func campsBy(camps []model.Camp) map[int64][]model.Camp {
	m := map[int64][]model.Camp{}
	for _, c := range camps {
		m[c.RiderID] = append(m[c.RiderID], c)
	}
	return m
}

// withRecon is the rider as he races e after a recon of it.
func withRecon(r model.Rider, camps []model.Camp, eventID int64) model.Rider {
	for _, c := range camps {
		if c.Kind == model.CampRecon && c.EventID == eventID {
			r.DescendingAbility = min(99, r.DescendingAbility+reconDescending)
			r.Handling = min(99, r.Handling+reconHandling)
		}
	}
	return r
}

// campName is how the game names a camp.
func campName(kind string) string {
	if kind == model.CampAltitude {
		return "an altitude camp"
	}
	return "a recon"
}

// SetCamp sends one of the player's riders to a camp of the kind before an
// event (on) or calls it off. A camp can't overlap a race he's planned for
// or another camp, nor start before today.
func SetCamp(db *database.DB, s *model.Season, riderID, eventID int64, kind string, on bool) error {
	if kind != model.CampAltitude && kind != model.CampRecon {
		return fmt.Errorf("no such camp: %s", kind)
	}
	sr, err := ourRider(db, s, riderID)
	if err != nil {
		return err
	}
	camps, err := db.ListCamps(s.ID, s.Year)
	if err != nil {
		return err
	}
	var mine []model.Camp
	for _, c := range camps {
		if c.RiderID != riderID {
			continue
		}
		if c.EventID == eventID && c.Kind == kind {
			if on {
				return nil
			}
			if !c.Start.After(s.Date) {
				return fmt.Errorf("%s is already at the camp", sr.Name)
			}
			return db.DeleteCamp(s.ID, c.ID)
		}
		mine = append(mine, c)
	}
	if !on {
		return nil
	}
	e, err := Event(db, s, eventID)
	if err != nil {
		return err
	}
	start, end := campDates(kind, *e)
	if !start.After(s.Date) {
		return fmt.Errorf("too late for %s before %s: it would have started on %s", campName(kind), e.Name, start.Format("2 January"))
	}
	if kind == model.CampAltitude {
		n := 0
		for _, c := range mine {
			if c.Kind == model.CampAltitude {
				n++
			}
		}
		if n >= maxAltitudeCamps {
			return fmt.Errorf("%s has %d altitude camps this year already", sr.Name, n)
		}
	}
	if c := awayAt(mine, start, end); c != nil {
		return fmt.Errorf("it would overlap his %s camp (%s to %s)", c.Kind, c.Start.Format("2 Jan"), c.End.Format("2 Jan"))
	}
	events, err := db.ListSeasonEvents(s.ID, s.Year)
	if err != nil {
		return err
	}
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return err
	}
	var clash []string
	for _, ev := range events {
		if ev.Done || ev.End.Before(start) || ev.Start.After(end) {
			continue
		}
		for _, id := range entries[ev.ID] {
			if id == riderID {
				clash = append(clash, ev.Name)
			}
		}
	}
	if len(clash) > 0 {
		return fmt.Errorf("the camp (%s to %s) clashes with %s in his programme: take him out of it first",
			start.Format("2 Jan"), end.Format("2 Jan"), strings.Join(clash, ", "))
	}
	return db.AddCamp(&model.Camp{SeasonID: s.ID, Year: s.Year, RiderID: riderID, EventID: eventID, Kind: kind, Start: start, End: end})
}

// EnsureCamps plans the AI teams' altitude camps for the year's Grand Tours
// still to come, once a year (a camp goes up to two weeks off its ideal
// dates to fit around the leader's races).
func EnsureCamps(db *database.DB, s *model.Season) error {
	if s.Phase != model.PhaseRacing || s.CampsYear >= s.Year {
		return nil
	}
	if saved, err := db.GetSeason(s.ID); err != nil {
		return err
	} else if saved.CampsYear >= s.Year {
		s.CampsYear = saved.CampsYear
		return nil
	}
	events, err := db.ListSeasonEvents(s.ID, s.Year)
	if err != nil {
		return err
	}
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil // the year isn't planned yet
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	camps, err := db.ListCamps(s.ID, s.Year)
	if err != nil {
		return err
	}
	byID := map[int64]model.SeasonRider{}
	for _, sr := range srs {
		byID[sr.ID] = sr
	}
	planned := map[int64][]model.SeasonEvent{} // rider -> events he's planned for
	for _, e := range events {
		for _, id := range entries[e.ID] {
			planned[id] = append(planned[id], e)
		}
	}
	held := campsBy(camps)
	for _, e := range events {
		if e.Done || e.Category != model.CategoryGrandTour {
			continue
		}
		ideal, _ := campDates(model.CampAltitude, e)
		leaders := map[string]model.SeasonRider{}
		for _, id := range entries[e.ID] {
			sr, ok := byID[id]
			if !ok || sr.Team == s.Team || sr.Team == "" || sr.Retired {
				continue
			}
			if l, ok := leaders[sr.Team]; !ok || wkg(sr) > wkg(l) {
				leaders[sr.Team] = sr
			}
		}
		teams := make([]string, 0, len(leaders))
		for t := range leaders {
			teams = append(teams, t)
		}
		sort.Strings(teams)
		for _, t := range teams {
			l := leaders[t]
			// The ideal window, else up to two weeks earlier or later (his
			// gain at the race is still most of it), around his races.
			var start, end time.Time
			for _, shift := range []int{0, -7, 7, -14, 14} {
				st := ideal.AddDate(0, 0, shift)
				en := st.AddDate(0, 0, altitudeDays-1)
				free := st.After(s.Date) && !en.After(e.Start.AddDate(0, 0, -reconGapDays)) && awayAt(held[l.ID], st, en) == nil
				for _, ev := range planned[l.ID] {
					if !ev.End.Before(st) && !ev.Start.After(en) {
						free = false
					}
				}
				if free {
					start, end = st, en
					break
				}
			}
			if start.IsZero() {
				continue
			}
			c := model.Camp{SeasonID: s.ID, Year: s.Year, RiderID: l.ID, EventID: e.ID, Kind: model.CampAltitude, Start: start, End: end}
			if err := db.AddCamp(&c); err != nil {
				return err
			}
			held[l.ID] = append(held[l.ID], c)
		}
	}
	s.CampsYear = s.Year
	return db.UpdateSeason(s)
}

func wkg(sr model.SeasonRider) float64 {
	return float64(sr.FTPWatts) / sr.WeightKg
}
