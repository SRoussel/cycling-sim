package season

import (
	"fmt"
	"math"
	"sort"
	"time"

	"cycling_sim/internal/database"
	"cycling_sim/internal/director"
	"cycling_sim/internal/model"
	"cycling_sim/internal/service"
	"cycling_sim/internal/simulation"
)

// LoadDecayDays: racing load fades with this time constant (days). A Grand
// Tour (21 race days) still weighs ~13 a week later and ~2 a month later.
const LoadDecayDays = 14.0

// loadFree is the load a rider carries without losing anything; above it,
// each race day of load costs loadCost of threshold, down to loadFloor.
const (
	loadFree  = 6.0
	loadCost  = 0.004
	loadFloor = 0.94
	// RestLoad: AI teams rest a rider carrying more than this load (straight
	// after a Grand Tour, or after two weeks of racing).
	RestLoad = 10.0
	// MaxGrandTours an AI team gives one rider in a year.
	MaxGrandTours = 2
	// RaceDayBudget: teams keep a domestique under about this many race days
	// (leaders race fewer, see riderBudget).
	RaceDayBudget = 75
)

// LoadFactor is the threshold a rider keeps with his racing load.
func LoadFactor(load float64) float64 {
	return math.Max(loadFloor, 1-loadCost*math.Max(0, load-loadFree))
}

// MoraleFactor: a happy rider finds ~1% more, an unhappy one loses ~1%.
func MoraleFactor(morale float64) float64 {
	return 1 + (morale-MoraleNeutral)*0.0003
}

// SquadSize is the number of riders a team starts an event with.
func SquadSize(e *model.SeasonEvent) int {
	if e.Category == model.CategoryGrandTour {
		return 8
	}
	return 7
}

// loadAt is a rider's load days after the season's date. Load decays
// exponentially, so a race starting before the season's date (one that
// overlaps the last one raced) gets the load back by a negative days.
func loadAt(sr model.SeasonRider, days float64) float64 {
	return sr.Load * math.Exp(-days/LoadDecayDays)
}

// raceRider is the rider as he starts the race on day start (days after the
// season's date): his threshold scaled by his load, his morale and what an
// injury has left him short of.
func raceRider(sr model.SeasonRider, days float64, start time.Time) model.Rider {
	r := sr.Rider
	load := loadAt(sr, days)
	r.FTPWatts = int(math.Round(float64(r.FTPWatts) * LoadFactor(load) * MoraleFactor(sr.Morale) * (1 - DetrainAt(sr, start))))
	return r
}

// atEvent is the rider as he starts event e: raceRider, plus what his
// training camps gave him (altitude at the race's middle, a recon of it).
func atEvent(sr model.SeasonRider, days float64, e *model.SeasonEvent, camps []model.Camp) model.Rider {
	r := raceRider(sr, days, e.Start)
	if len(camps) == 0 {
		return r
	}
	mid := e.Start.AddDate(0, 0, (e.Days()-1)/2)
	r.FTPWatts = int(math.Round(float64(r.FTPWatts) * AltitudeFactor(camps, mid)))
	return withRecon(r, camps, e.ID)
}

// Prepared is an event ready to race: the start list (season riders as they
// start), and the one-day config or stage-race plan.
type Prepared struct {
	Season *model.Season
	Event  *model.SeasonEvent
	Riders []model.Rider
	OneDay simulation.RaceConfig
	Stages *service.StageRacePlan
	// Lead: the player's chosen leader (0: the team decides; see SetLead).
	Lead int64
	// Plan: the player's plan for a simulated race (nil: none; plans.go),
	// points the one-day route's plan points, runner the plan as raced.
	Plan   *model.RacePlan
	points []director.PlanPoint
	runner *planRunner
	// Nationals: the national championships, one race per nation (OneDay
	// unused); trade: riders' trade teams at a championship (at the Worlds
	// riders race for their nations).
	Nationals []NationalRace
	trade     map[int64]string
	// crashes: riders who crashed in it, whether they crashed out and on
	// which day (set when the result is recorded; injuries follow).
	crashes map[int64]crash
}

// Prepare builds an event's field from the season's plan (see planYear):
// each team's planned riders, less any retired or still racing an
// overlapping event; the player's squad is his picks (without picks: his
// planned riders), filled up by the team's own choice. Riders race with
// their load and morale, in their seasonal form.
func Prepare(db *database.DB, s *model.Season, eventID int64, picks []int64) (*Prepared, error) {
	e, err := Event(db, s, eventID)
	if err != nil {
		return nil, err
	}
	if e.Done {
		return nil, fmt.Errorf("%s has been raced", e.Name)
	}
	if Championship(*e) {
		return prepareChampionship(db, s, e)
	}
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		if err := planYear(db, s); err != nil {
			return nil, err
		}
		if entries, err = db.ListSeasonEntries(s.ID); err != nil {
			return nil, err
		}
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	busy, err := busyRiders(db, s, e)
	if err != nil {
		return nil, err
	}
	planned := idSet(entries[e.ID])
	if err := EnsureCamps(db, s); err != nil {
		return nil, err
	}
	allCamps, err := db.ListCamps(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	camps := campsBy(allCamps)
	levels, err := teamLevels(db, s)
	if err != nil {
		return nil, err
	}
	picked := idSet(picks)
	days := e.Start.Sub(s.Date).Hours() / 24
	var field, mine, spare []model.Rider
	short := map[string]int{}          // AI teams' planned riders who are injured or ill
	subs := map[string][]model.Rider{} // and the riders who could stand in
	for _, sr := range srs {
		if sr.Retired || sr.Team == "" || busy[sr.ID] {
			continue
		}
		if Unavailable(sr, e.Start) || awayAt(camps[sr.ID], e.Start, e.End) != nil {
			if sr.Team != s.Team && planned[sr.ID] {
				short[sr.Team]++
			}
			continue
		}
		r := withDS(atEvent(sr, days, e, camps[sr.ID]), levels[sr.Team][model.StaffDS])
		switch {
		case sr.Team != s.Team:
			if planned[sr.ID] {
				field = append(field, r)
			} else {
				subs[sr.Team] = append(subs[sr.Team], r)
			}
		case len(picks) > 0 && picked[sr.ID], len(picks) == 0 && planned[sr.ID]:
			mine = append(mine, r)
		default:
			spare = append(spare, r)
		}
	}
	// An AI team sends a substitute for each planned rider who's out.
	for _, team := range sortedKeys(short) {
		n := min(short[team], len(subs[team]))
		if n == 0 {
			continue
		}
		fill, err := pickField(db, *e, subs[team], 1, n)
		if err != nil {
			return nil, err
		}
		field = append(field, fill...)
	}
	squad := SquadSize(e)
	if len(mine) > squad {
		mine = mine[:squad]
	}
	if len(mine) < squad && len(spare) > 0 {
		fill, err := pickField(db, *e, spare, 1, squad-len(mine))
		if err != nil {
			return nil, err
		}
		mine = append(mine, fill...)
	}
	p := &Prepared{Season: s, Event: e, Riders: append(field, mine...)}
	leads, err := db.ListLeads(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	for _, r := range mine {
		if r.ID == leads[e.ID] {
			p.Lead = r.ID
		}
	}
	if !Championship(*e) {
		if p.Plan, err = RacePlanOf(db, s, e.ID); err != nil {
			return nil, err
		}
		if p.Plan != nil {
			if p.points, err = PlanPoints(db, e); err != nil {
				return nil, err
			}
		}
	}
	if e.Kind == model.EventOneDay {
		race, err := db.GetRace(e.RefID)
		if err != nil {
			return nil, err
		}
		course, err := db.GetCourse(race.CourseID)
		if err != nil {
			return nil, err
		}
		race.Date = e.Start
		p.OneDay = simulation.RaceConfig{Race: race, Course: course, Riders: p.Riders, FormDate: e.Start, IncidentsEnabled: true}
		return p, nil
	}
	sr, err := db.GetStageRace(e.RefID)
	if err != nil {
		return nil, err
	}
	stages, infos, err := service.BuildStageConfigs(db, sr, false)
	if err != nil {
		return nil, err
	}
	for i := range stages {
		stages[i].SeasonalForm = true
		stages[i].Incidents = true
		stages[i].Race.Date = inYear(stages[i].Race.Date, s.Year)
	}
	p.Stages = &service.StageRacePlan{StageRace: sr, Stages: stages, StageInfos: infos, Riders: p.Riders}
	return p, nil
}

func idSet(ids []int64) map[int64]bool {
	m := make(map[int64]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return m
}

// busyRiders: riders already racing on the event's days (in an overlapping
// event raced before it).
func busyRiders(db *database.DB, s *model.Season, e *model.SeasonEvent) (map[int64]bool, error) {
	events, err := db.ListSeasonEvents(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return nil, err
	}
	busy := map[int64]bool{}
	for _, ev := range events {
		if ev.ID == e.ID || !ev.Done || ev.End.Before(e.Start) || ev.Start.After(e.End) {
			continue
		}
		for _, id := range entries[ev.ID] {
			busy[id] = true
		}
	}
	return busy, nil
}

// SetPicks saves the player's squad for an event as the plan.
func SetPicks(db *database.DB, s *model.Season, eventID int64, picks []int64) error {
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return err
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	team := map[int64]bool{}
	for _, sr := range srs {
		team[sr.ID] = sr.Team == s.Team
	}
	var ids []int64
	for _, id := range entries[eventID] {
		if !team[id] {
			ids = append(ids, id)
		}
	}
	for _, id := range picks {
		if team[id] {
			ids = append(ids, id)
		}
	}
	return db.SaveEventEntries(s.ID, eventID, ids)
}

// AutoPicks is the player's squad for an event as planned (filled up by the
// team's choice where riders are missing).
func AutoPicks(db *database.DB, s *model.Season, eventID int64) ([]int64, error) {
	p, err := Prepare(db, s, eventID, nil)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, r := range p.Riders {
		if r.Team == s.Team {
			ids = append(ids, r.ID)
		}
	}
	return ids, nil
}

// Simulate races a prepared event without the player (seed 0: random) and
// records it.
func Simulate(db *database.DB, p *Prepared, seed int64) error {
	if p.Event.Category == model.CategoryNationals {
		return simulateNationals(db, p, seed)
	}
	if p.Stages != nil {
		out := service.RunStageRace(p.Stages, seed, nil, p.Overrides())
		return RecordStageRace(db, p, out)
	}
	cfg := p.OneDay
	cfg.Seed = seed
	cfg.ActionOverrides = p.Overrides()
	return RecordOneDay(db, p, service.RunRace(cfg, nil))
}

// RecordOneDay saves a one-day race's result, its points, and the riders'
// racing load, and moves the season on to the race's date.
func RecordOneDay(db *database.DB, p *Prepared, results []model.RaceResult) error {
	teams := teamsOf(p.Riders)
	for id, t := range p.trade {
		teams[id] = t
	}
	p.crashes = map[int64]crash{}
	var out []model.SeasonResult
	for _, r := range results {
		if r.Crashed {
			p.crashes[r.RiderID] = crash{out: r.Abandoned, hurt: r.Hurt, day: p.Event.Start}
		}
		out = append(out, model.SeasonResult{
			SeasonID: p.Season.ID, EventID: p.Event.ID, Year: p.Season.Year, RiderID: r.RiderID, Team: teams[r.RiderID],
			Kind: model.ResultRace, Position: r.Position, GapS: r.TimeGapSeconds,
			Points: Points(p.Event.Category, model.ResultRace, r.Position),
		})
	}
	return finish(db, p, out)
}

// RecordStageRace saves every stage result and the final GC with their points.
func RecordStageRace(db *database.DB, p *Prepared, out service.StageRaceOutput) error {
	teams := teamsOf(p.Riders)
	p.crashes = map[int64]crash{}
	var rs []model.SeasonResult
	for i, stage := range out.Results {
		day := p.Event.Start.AddDate(0, 0, i)
		if p.Stages != nil && i < len(p.Stages.Stages) && !p.Stages.Stages[i].Race.Date.IsZero() {
			day = p.Stages.Stages[i].Race.Date
		}
		for _, r := range stage {
			if c, seen := p.crashes[r.RiderID]; r.Crashed && (!seen || !c.out && (r.Abandoned || r.Hurt && !c.hurt)) {
				p.crashes[r.RiderID] = crash{out: r.Abandoned, hurt: r.Hurt, day: day}
			}
			rs = append(rs, model.SeasonResult{
				SeasonID: p.Season.ID, EventID: p.Event.ID, Year: p.Season.Year, RiderID: r.RiderID, Team: teams[r.RiderID],
				Kind: model.ResultStage, Stage: i + 1, Position: r.Position, GapS: r.TimeGapSeconds,
				Points: Points(p.Event.Category, model.ResultStage, r.Position),
			})
		}
	}
	if n := len(out.GC); n > 0 {
		gc := append([]model.GCStanding(nil), out.GC[n-1]...)
		sort.SliceStable(gc, func(i, j int) bool { return gc[i].GCPosition < gc[j].GCPosition })
		for _, g := range gc {
			rs = append(rs, model.SeasonResult{
				SeasonID: p.Season.ID, EventID: p.Event.ID, Year: p.Season.Year, RiderID: g.RiderID, Team: teams[g.RiderID],
				Kind: model.ResultGC, Position: g.GCPosition, GapS: g.TotalTimeSeconds - gc[0].TotalTimeSeconds,
				Points: Points(p.Event.Category, model.ResultGC, g.GCPosition),
			})
		}
	}
	return finish(db, p, rs)
}

func teamsOf(riders []model.Rider) map[int64]string {
	m := make(map[int64]string, len(riders))
	for _, r := range riders {
		m[r.ID] = r.Team
	}
	return m
}

// finish saves the results, marks the event raced, decays every rider's load
// to the event's end and adds the race days to those who rode it.
func finish(db *database.DB, p *Prepared, results []model.SeasonResult) error {
	if err := db.SaveSeasonResults(p.Event.ID, results); err != nil {
		return err
	}
	var starters []int64
	for _, r := range p.Riders {
		starters = append(starters, r.ID)
	}
	if err := db.SaveEventEntries(p.Season.ID, p.Event.ID, starters); err != nil {
		return err
	}
	srs, err := db.ListSeasonRiders(p.Season.ID)
	if err != nil {
		return err
	}
	rode := map[int64]bool{}
	for _, r := range p.Riders {
		rode[r.ID] = true
	}
	end := p.Event.End
	if end.Before(p.Season.Date) {
		end = p.Season.Date
	}
	days := end.Sub(p.Season.Date).Hours() / 24
	for i := range srs {
		srs[i].Load *= math.Exp(-days / LoadDecayDays)
		if rode[srs[i].ID] {
			srs[i].Load += float64(p.Event.Days())
			srs[i].RaceDays += p.Event.Days()
		}
	}
	applyMorale(srs, p, results)
	wishNews, err := settleWishes(db, p, srs, results)
	if err != nil {
		return err
	}
	levels, err := teamLevels(db, p.Season)
	if err != nil {
		return err
	}
	wishNews = append(wishNews, applyInjuries(p, srs, p.Season.Date, levels)...)
	if err := db.SaveSeasonRiders(p.Season.ID, srs); err != nil {
		return err
	}
	names := make(map[int64]string, len(srs))
	for _, sr := range srs {
		names[sr.ID] = sr.Name
	}
	news := raceNews(p, results, names, end)
	if Championship(*p.Event) {
		news = championNews(p, results, srs, end)
	}
	news = append(news, p.planNews(results, end)...)
	if err := db.AddNews(append(news, wishNews...)); err != nil {
		return err
	}
	p.Event.Done = true
	if err := db.SaveSeasonEvents([]model.SeasonEvent{*p.Event}); err != nil {
		return err
	}
	p.Season.Date = end
	if err := db.UpdateSeason(p.Season); err != nil {
		return err
	}
	// The transfer market moves on: it opens on 1 August, courted riders
	// decide on their day.
	return UpdateMarket(db, p.Season)
}

// applyMorale: results lift a rider, being left at home when he's fresh and
// the race suits him dents it a little; everything drifts back to neutral.
func applyMorale(srs []model.SeasonRider, p *Prepared, results []model.SeasonResult) {
	points := map[int64]int{}
	for _, r := range results {
		points[r.RiderID] += r.Points
	}
	rode := map[int64]bool{}
	for _, r := range p.Riders {
		rode[r.ID] = true
	}
	for i := range srs {
		sr := &srs[i]
		sr.Morale += (MoraleNeutral - sr.Morale) * 0.1
		if pts := points[sr.ID]; pts > 0 {
			sr.Morale += math.Min(15, 2*math.Sqrt(float64(pts)/10))
		}
		if rode[sr.ID] && p.Event.Category == model.CategoryGrandTour {
			sr.Morale += 2 // picked for a Grand Tour
		}
		sr.Morale = math.Max(0, math.Min(100, sr.Morale))
	}
}

// raceNews reports a finished event: who won it (the GC for a stage race),
// our stage wins, and our best result.
func raceNews(p *Prepared, results []model.SeasonResult, names map[int64]string, date time.Time) []model.NewsItem {
	ours := p.Season.Team
	item := func(mine bool, format string, args ...any) model.NewsItem {
		return model.NewsItem{SeasonID: p.Season.ID, Year: p.Season.Year, Date: date, Mine: mine, Text: fmt.Sprintf(format, args...)}
	}
	final := model.ResultRace
	if p.Stages != nil {
		final = model.ResultGC
	}
	var news []model.NewsItem
	var best *model.SeasonResult
	for i := range results {
		r := &results[i]
		switch {
		case r.Kind == final && r.Position == 1:
			news = append(news, item(r.Team == ours, "%s (%s) wins %s.", names[r.RiderID], r.Team, p.Event.Name))
		case r.Kind == model.ResultStage && r.Position == 1 && r.Team == ours:
			news = append(news, item(true, "%s wins stage %d of %s.", names[r.RiderID], r.Stage, p.Event.Name))
		}
		if r.Kind == final && r.Team == ours && r.Position > 0 && (best == nil || r.Position < best.Position) {
			best = r
		}
	}
	if best != nil && best.Position > 1 {
		what := "at"
		if final == model.ResultGC {
			what = "on GC at"
		}
		news = append(news, item(true, "Our best %s %s: %s, %s.", what, p.Event.Name, names[best.RiderID], ordinal(best.Position)))
	}
	return news
}

// ordinal is 1st, 2nd, 3rd, 4th... 11th, 21st.
func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
