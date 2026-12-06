package season

// The championships. National championships (late June): one road race
// per nation among its riders (every rider of the nation who's fit and not
// racing elsewhere), in their trade teams, as real nationals are ridden;
// nations with fewer than nationalsMinRiders riders in the game hold none.
// The Worlds (late September): national teams, each nation's quota by its
// riders' points this year (the best eight nations eight riders, and so on
// down), picked by how well they suit the course. Champions wear the
// jersey until the next edition (Titles). Teams don't plan riders for
// either: the nations call them up; the player's riders go when called.

import (
	"fmt"
	"sort"
	"time"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
	"cycling_sim/internal/service"
	"cycling_sim/internal/simulation"
)

const nationalsMinRiders = 3

// worldsQuota is a nation's Worlds squad by its rank (from 1).
func worldsQuota(rank int) int {
	switch {
	case rank <= 8:
		return 8
	case rank <= 15:
		return 6
	case rank <= 20:
		return 4
	case rank <= 30:
		return 2
	}
	return 1
}

// Points tables: the Worlds (between a Monument and a Grand Tour, as the
// UCI ranks it) and a national title (half in a nation with a small field).
var (
	worldsPoints    = []int{600, 475, 400, 325, 275, 225, 175, 150, 125, 100, 85, 70, 60, 50, 40}
	nationalsPoints = []int{100, 50, 25}
)

// nationalsSmallField: a national race with fewer starters gives half points.
const nationalsSmallField = 20

// Championship: the event is a championship (nations pick the riders).
func Championship(e model.SeasonEvent) bool {
	return e.Category == model.CategoryWorlds || e.Category == model.CategoryNationals
}

// NationalRace is one nation's championship.
type NationalRace struct {
	Nation string
	Config simulation.RaceConfig
}

// prepareChampionship builds a championship's fields: every nation's fit
// riders (not injured, ill, at a camp or racing elsewhere), as they are on
// the day.
func prepareChampionship(db *database.DB, s *model.Season, e *model.SeasonEvent) (*Prepared, error) {
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	busy, err := busyRiders(db, s, e)
	if err != nil {
		return nil, err
	}
	allCamps, err := db.ListCamps(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	camps := campsBy(allCamps)
	race, err := db.GetRace(e.RefID)
	if err != nil {
		return nil, err
	}
	course, err := db.GetCourse(race.CourseID)
	if err != nil {
		return nil, err
	}
	race.Date = e.Start
	days := e.Start.Sub(s.Date).Hours() / 24
	byNation := map[string][]model.Rider{}
	p := &Prepared{Season: s, Event: e, trade: map[int64]string{}}
	for _, sr := range srs {
		n := nationOf(sr.Nationality)
		if sr.Retired || sr.Team == "" || sr.Prospect || n == "" || busy[sr.ID] ||
			Unavailable(sr, e.Start) || awayAt(camps[sr.ID], e.Start, e.End) != nil {
			continue
		}
		byNation[n] = append(byNation[n], atEvent(sr, days, e, camps[sr.ID]))
		p.trade[sr.ID] = sr.Team
	}
	cfg := func(riders []model.Rider) simulation.RaceConfig {
		return simulation.RaceConfig{Race: race, Course: course, Riders: riders, FormDate: e.Start, IncidentsEnabled: true}
	}
	if e.Category == model.CategoryNationals {
		for _, n := range sortedKeys(byNation) {
			if len(byNation[n]) < nationalsMinRiders {
				continue
			}
			p.Nationals = append(p.Nationals, NationalRace{Nation: n, Config: cfg(byNation[n])})
			p.Riders = append(p.Riders, byNation[n]...)
		}
		return p, nil
	}
	// The Worlds: nations ranked by their riders' points this year.
	riders, _, err := Standings(db, s, s.Year)
	if err != nil {
		return nil, err
	}
	nat := map[int64]string{}
	for _, sr := range srs {
		nat[sr.ID] = nationOf(sr.Nationality)
	}
	points := map[string]int{}
	for _, r := range riders {
		points[nat[r.RiderID]] += r.Points
	}
	order := sortedKeys(byNation)
	sort.SliceStable(order, func(i, j int) bool { return points[order[i]] > points[order[j]] })
	for i, n := range order {
		pool := make([]model.Rider, len(byNation[n]))
		for j, r := range byNation[n] {
			r.Team = NationName(n)
			pool[j] = r
		}
		picked, err := pickField(db, *e, pool, 1, worldsQuota(i+1))
		if err != nil {
			return nil, err
		}
		p.Riders = append(p.Riders, picked...)
	}
	p.OneDay = cfg(p.Riders)
	return p, nil
}

// RecordNationals saves each nation's result (results: in p.Nationals'
// order) with its points.
func RecordNationals(db *database.DB, p *Prepared, results [][]model.RaceResult) error {
	p.crashes = map[int64]crash{}
	var out []model.SeasonResult
	for _, rs := range results {
		for _, r := range rs {
			if r.Crashed {
				p.crashes[r.RiderID] = crash{out: r.Abandoned, hurt: r.Hurt, day: p.Event.Start}
			}
			pts := 0
			if r.Position >= 1 && r.Position <= len(nationalsPoints) {
				pts = nationalsPoints[r.Position-1]
				if len(rs) < nationalsSmallField {
					pts /= 2
				}
			}
			out = append(out, model.SeasonResult{
				SeasonID: p.Season.ID, EventID: p.Event.ID, Year: p.Season.Year, RiderID: r.RiderID, Team: p.teamOf(r.RiderID),
				Kind: model.ResultRace, Position: r.Position, GapS: r.TimeGapSeconds, Points: pts,
			})
		}
	}
	return finish(db, p, out)
}

// simulateNationals races every nation's championship.
func simulateNationals(db *database.DB, p *Prepared, seed int64) error {
	var results [][]model.RaceResult
	for i, nr := range p.Nationals {
		cfg := nr.Config
		if seed != 0 {
			cfg.Seed = seed + int64(i)
		}
		results = append(results, service.RunRace(cfg, nil))
	}
	return RecordNationals(db, p, results)
}

// teamOf is a rider's trade team (at the Worlds he races for his nation).
func (p *Prepared) teamOf(id int64) string {
	if t, ok := p.trade[id]; ok {
		return t
	}
	for _, r := range p.Riders {
		if r.ID == id {
			return r.Team
		}
	}
	return ""
}

// championNews reports a championship: the new champions (the player's,
// and other teams' well-paid riders at the nationals), the player's
// riders called up and his best placed at the Worlds.
func championNews(p *Prepared, results []model.SeasonResult, srs []model.SeasonRider, date time.Time) []model.NewsItem {
	s := p.Season
	byID := map[int64]model.SeasonRider{}
	for _, sr := range srs {
		byID[sr.ID] = sr
	}
	item := func(mine bool, format string, args ...any) model.NewsItem {
		return model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: date, Mine: mine, Text: fmt.Sprintf(format, args...)}
	}
	var news []model.NewsItem
	if p.Event.Category == model.CategoryNationals {
		for _, r := range results {
			sr := byID[r.RiderID]
			mine := r.Team == s.Team
			if r.Position == 1 && (mine || sr.Salary >= newsSalaryInjuries) {
				news = append(news, item(mine, "%s is %s champion (%s).", sr.Name, nationAdj(sr.Nationality), r.Team))
			}
		}
		return news
	}
	var called []string
	var best *model.SeasonResult
	for i := range results {
		r := &results[i]
		sr := byID[r.RiderID]
		if r.Position == 1 {
			news = append(news, item(r.Team == s.Team, "%s (%s, %s) is world champion.", sr.Name, NationName(sr.Nationality), r.Team))
		}
		if r.Team == s.Team {
			called = append(called, fmt.Sprintf("%s (%s)", sr.Name, NationName(sr.Nationality)))
			if r.Position > 0 && (best == nil || r.Position < best.Position) {
				best = r
			}
		}
	}
	if len(called) > 0 {
		news = append(news, item(true, "Our riders at the Worlds: %s.", joinAnd(called)))
	}
	if best != nil && best.Position > 1 {
		news = append(news, item(true, "Our best at the Worlds: %s, %s.", byID[best.RiderID].Name, ordinal(best.Position)))
	}
	return news
}

func joinAnd(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	}
	out := xs[0]
	for _, x := range xs[1 : len(xs)-1] {
		out += ", " + x
	}
	return out + " and " + xs[len(xs)-1]
}

// Titles are the jerseys riders wear: the world champion and the national
// champions, from the latest edition raced (this year's or last year's).
// rider -> "World champion" or "Belgian champion".
func Titles(db *database.DB, s *model.Season) (map[int64]string, error) {
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	nat := map[int64]string{}
	for _, sr := range srs {
		nat[sr.ID] = sr.Nationality
	}
	out := map[int64]string{}
	for _, cat := range []string{model.CategoryNationals, model.CategoryWorlds} { // the rainbow jersey wins
		for _, y := range []int{s.Year, s.Year - 1} {
			events, err := db.ListSeasonEvents(s.ID, y)
			if err != nil {
				return nil, err
			}
			var held *model.SeasonEvent
			for i, e := range events {
				if e.Category == cat && e.Done {
					held = &events[i]
				}
			}
			if held == nil {
				continue
			}
			res, err := db.ListSeasonResults(s.ID, y, held.ID)
			if err != nil {
				return nil, err
			}
			for _, r := range res {
				if r.Position != 1 || r.Kind != model.ResultRace {
					continue
				}
				if cat == model.CategoryWorlds {
					out[r.RiderID] = "World champion"
				} else {
					out[r.RiderID] = nationAdj(nat[r.RiderID]) + " champion"
				}
			}
			break
		}
	}
	return out, nil
}

// EnsureChampionships brings an older save up to date: riders without a
// nationality get the game's, and this year's calendar gets the
// championships it lacks that are still to come (once seeded).
func EnsureChampionships(db *database.DB, s *model.Season) error {
	if err := db.FillSeasonNationalities(s.ID); err != nil {
		return err
	}
	if s.Phase != model.PhaseRacing {
		return nil
	}
	have, err := db.ListSeasonEvents(s.ID, s.Year)
	if err != nil {
		return err
	}
	named := map[string]bool{}
	for _, e := range have {
		named[e.Name] = true
	}
	all, err := calendarEvents(db, s)
	if err != nil {
		return err
	}
	var add []model.SeasonEvent
	for _, e := range all {
		if Championship(e) && !named[e.Name] && e.Start.After(s.Date) {
			add = append(add, e)
		}
	}
	if len(add) == 0 {
		return nil
	}
	return db.SaveSeasonEvents(add)
}
