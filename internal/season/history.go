package season

// History: each race's honour roll (real winners before the save began,
// from data/history_results.csv, then the save's own), riders' palmarès, a
// hall of fame, records and each year's awards.

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
	"cycling_sim/internal/seed"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"unicode"
)

// realWorlds: the real men's world road champions before the save (English
// Wikipedia; surnames as in history_results.csv).
var realWorlds = map[int]string{2016: "Sagan", 2017: "Sagan", 2018: "Valverde", 2019: "Pedersen", 2020: "Alaphilippe",
	2021: "Alaphilippe", 2022: "Evenepoel", 2023: "van der Poel", 2024: "Pogacar", 2025: "Pogacar"}

// historyNames: calendar names the history file knows under another name.
var historyNames = map[string]string{"Criterium du Dauphine": "Tour Auvergne-Rhone-Alpes"}

var (
	realOnce    sync.Once
	realWinners map[string]map[int]string // history race name -> year -> surname
)

// loadRealWinners reads the real winners (surnames) by race and year.
func loadRealWinners() map[string]map[int]string {
	realOnce.Do(func() {
		realWinners = map[string]map[int]string{seed.WorldsName: realWorlds}
		f, err := os.Open(seed.DataPath("history_results.csv"))
		if err != nil {
			return
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.Comment = '#'
		r.FieldsPerRecord = -1
		rows, err := r.ReadAll()
		if err != nil {
			return
		}
		for _, row := range rows { // Kind,Race,Year,Winner,...
			if len(row) < 4 || row[0] == "Kind" || row[3] == "" {
				continue
			}
			y, err := strconv.Atoi(row[2])
			if err != nil {
				continue
			}
			if realWinners[row[1]] == nil {
				realWinners[row[1]] = map[int]string{}
			}
			realWinners[row[1]][y] = row[3]
		}
	})
	return realWinners
}

// fold lowercases and strips accents ("Pogačar" -> "pogacar").
func fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.ToLower(out)
}

// matchWinner finds the one rider a real winner's surname ("Pogacar",
// "van der Poel", "S. Yates") names, or 0 if none or several.
func matchWinner(name string, srs []model.SeasonRider) int64 {
	n := fold(name)
	initial := ""
	if len(n) > 3 && n[1] == '.' && n[2] == ' ' {
		initial, n = n[:1], n[3:]
	}
	var found int64
	for _, sr := range srs {
		if sr.Prospect {
			continue
		}
		full := fold(sr.Name)
		if !strings.HasSuffix(full, " "+n) {
			continue
		}
		if initial != "" && !strings.HasPrefix(full, initial) {
			continue
		}
		if found != 0 {
			return 0
		}
		found = sr.ID
	}
	return found
}

// HonourEntry is one edition's winner: a rider of the save (RiderID) or a
// real winner from before it (Real; RiderID set if he's in the save).
type HonourEntry struct {
	Year    int
	RiderID int64
	Name    string
	Team    string
	Real    bool
}

// HonourRoll is a race's winners, newest first.
type HonourRoll struct {
	Event    string
	Category string
	Winners  []HonourEntry
}

// History is everything the History tab shows.
type History struct {
	Rolls   []HonourRoll
	Fame    []FameEntry
	Records []Record
	Years   []YearRecord
}

// FameEntry is a rider's major wins, real ones before the save included.
type FameEntry struct {
	RiderID                    int64
	Name, Team                 string
	GrandTours, Monuments      int
	OtherWins, StageWins, Real int // Real: how many of the wins are from before the save
	Score                      int
}

// Record is a record and who holds it.
type Record struct {
	Title, Holder, Detail string
	RiderID               int64
	Value                 int
}

// YearRecord is one year of the save: the player's team and the awards.
type YearRecord struct {
	Year         int
	Team         string // the team the player managed
	Outcome      string // how his year ended: stayed, sacked, left for ...
	TeamRank     int
	Teams        int
	Points, Wins int
	Awards       []Award
	BestResult   string
	Done         bool
}

// Award is a season award.
type Award struct {
	Title, Name, Team, Detail string
	RiderID                   int64
}

// winRow is one final win (a race, or a stage race's GC) or stage win.
type winRow struct {
	year     int
	event    model.SeasonEvent
	riderID  int64
	team     string
	stage    bool
	position int
}

// seasonFinals reads every year's final results and stage wins in the save.
func seasonFinals(db *database.DB, s *model.Season) ([]winRow, map[int][]model.SeasonEvent, error) {
	var out []winRow
	events := map[int][]model.SeasonEvent{}
	for y := s.StartYear; y <= s.Year; y++ {
		evs, err := db.ListSeasonEvents(s.ID, y)
		if err != nil {
			return nil, nil, err
		}
		events[y] = evs
		byID := map[int64]model.SeasonEvent{}
		for _, e := range evs {
			byID[e.ID] = e
		}
		res, err := db.ListSeasonResults(s.ID, y, 0)
		if err != nil {
			return nil, nil, err
		}
		for _, r := range res {
			e, ok := byID[r.EventID]
			if !ok {
				continue
			}
			switch {
			case r.Kind == model.ResultStage && r.Position == 1:
				out = append(out, winRow{y, e, r.RiderID, r.Team, true, 1})
			case (r.Kind == model.ResultRace || r.Kind == model.ResultGC) && r.Position <= 3:
				out = append(out, winRow{y, e, r.RiderID, r.Team, false, r.Position})
			}
		}
	}
	return out, events, nil
}

// SeasonHistory builds the History tab.
func SeasonHistory(db *database.DB, s *model.Season) (*History, error) {
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	rider := map[int64]model.SeasonRider{}
	for _, sr := range srs {
		rider[sr.ID] = sr
	}
	rows, events, err := seasonFinals(db, s)
	if err != nil {
		return nil, err
	}
	// Honour rolls in the calendar's order (the latest year's).
	cal := events[s.Year]
	if len(cal) == 0 {
		cal = events[s.Year-1]
	}
	real := loadRealWinners()
	winners := map[string][]HonourEntry{}
	for _, r := range rows {
		if r.stage || r.position != 1 {
			continue
		}
		name := baseName(r.event.Name)
		winners[name] = append(winners[name], HonourEntry{Year: r.year, RiderID: r.riderID, Name: rider[r.riderID].Name, Team: r.team})
	}
	h := &History{}
	for _, e := range cal {
		if e.Category == model.CategoryNationals {
			continue // a champion per nation: on riders' palmarès, not a roll
		}
		name := baseName(e.Name)
		roll := HonourRoll{Event: name, Category: e.Category}
		hn := name
		if alt, ok := historyNames[name]; ok {
			hn = alt
		}
		ws := append([]HonourEntry{}, winners[name]...)
		for y, w := range real[hn] {
			if y < s.StartYear {
				ws = append(ws, HonourEntry{Year: y, RiderID: matchWinner(w, srs), Name: w, Real: true})
			}
		}
		for i := range ws {
			if ws[i].Real && ws[i].RiderID != 0 {
				ws[i].Name = rider[ws[i].RiderID].Name
			}
		}
		sort.SliceStable(ws, func(i, j int) bool { return ws[i].Year > ws[j].Year })
		roll.Winners = ws
		h.Rolls = append(h.Rolls, roll)
	}

	// Hall of fame: Grand Tours 10, monuments 6, other wins 2, stages 1.
	fame := map[string]*FameEntry{}
	key := func(id int64, name string) string {
		if id != 0 {
			return fmt.Sprint(id)
		}
		return "real:" + name
	}
	get := func(id int64, name string) *FameEntry {
		k := key(id, name)
		if fame[k] == nil {
			f := &FameEntry{RiderID: id, Name: name}
			if sr, ok := rider[id]; ok {
				f.Name, f.Team = sr.Name, sr.Team
			}
			fame[k] = f
		}
		return fame[k]
	}
	add := func(f *FameEntry, cat string, stage bool) {
		switch {
		case stage:
			f.StageWins++
		case cat == model.CategoryGrandTour:
			f.GrandTours++
		case cat == model.CategoryMonument:
			f.Monuments++
		default:
			f.OtherWins++
		}
	}
	for _, r := range rows {
		if r.position == 1 {
			add(get(r.riderID, ""), r.event.Category, r.stage)
		}
	}
	for _, roll := range h.Rolls {
		for _, w := range roll.Winners {
			if w.Real {
				f := get(w.RiderID, w.Name)
				add(f, roll.Category, false)
				f.Real++
			}
		}
	}
	for _, f := range fame {
		f.Score = 10*f.GrandTours + 6*f.Monuments + 2*f.OtherWins + f.StageWins
		if f.Score > 0 {
			h.Fame = append(h.Fame, *f)
		}
	}
	sort.SliceStable(h.Fame, func(i, j int) bool {
		if h.Fame[i].Score != h.Fame[j].Score {
			return h.Fame[i].Score > h.Fame[j].Score
		}
		return h.Fame[i].Name < h.Fame[j].Name
	})
	if len(h.Fame) > 20 {
		h.Fame = h.Fame[:20]
	}

	// Records.
	best := func(title string, holder FameEntry, v int, detail string) {
		h.Records = append(h.Records, Record{Title: title, Holder: holder.Name, RiderID: holder.RiderID, Value: v, Detail: detail})
	}
	top := func(get func(FameEntry) int) (FameEntry, int) {
		var b FameEntry
		v := 0
		for _, f := range fame {
			if x := get(*f); x > v || x == v && x > 0 && f.Name < b.Name {
				b, v = *f, x
			}
		}
		return b, v
	}
	if f, v := top(func(f FameEntry) int { return f.GrandTours }); v > 0 {
		best("Most Grand Tours", f, v, "real wins before the save included")
	}
	if f, v := top(func(f FameEntry) int { return f.Monuments }); v > 0 {
		best("Most monuments", f, v, "real wins before the save included")
	}
	// Most wins of one race.
	{
		var holder HonourEntry
		race, v := "", 0
		for _, roll := range h.Rolls {
			n := map[string]int{}
			for _, w := range roll.Winners {
				k := key(w.RiderID, w.Name)
				n[k]++
				if n[k] > v {
					holder, race, v = w, roll.Event, n[k]
				}
			}
		}
		if v > 1 {
			h.Records = append(h.Records, Record{Title: "Most wins of one race", Holder: holder.Name, RiderID: holder.RiderID, Value: v, Detail: race})
		}
	}
	// Most wins in a year, in the save.
	{
		var holder model.SeasonRider
		year, v := 0, 0
		n := map[[2]int64]int{}
		for _, r := range rows {
			if r.position != 1 {
				continue
			}
			k := [2]int64{int64(r.year), r.riderID}
			n[k]++
			if n[k] > v || n[k] == v && int64(r.year) < int64(year) {
				holder, year, v = rider[r.riderID], r.year, n[k]
			}
		}
		if v > 0 {
			h.Records = append(h.Records, Record{Title: "Most wins in a year", Holder: holder.Name, RiderID: holder.ID, Value: v, Detail: fmt.Sprint(year)})
		}
	}

	// The years of the save.
	for y := s.StartYear; y <= s.Year; y++ {
		if len(events[y]) == 0 {
			continue
		}
		yr, err := yearRecord(db, s, y, rows, rider, events[y])
		if err != nil {
			return nil, err
		}
		h.Years = append(h.Years, yr)
	}
	sort.SliceStable(h.Years, func(i, j int) bool { return h.Years[i].Year > h.Years[j].Year })
	return h, nil
}

func yearRecord(db *database.DB, s *model.Season, y int, rows []winRow, rider map[int64]model.SeasonRider, evs []model.SeasonEvent) (YearRecord, error) {
	yr := YearRecord{Year: y, Done: true}
	yr.Team, yr.Outcome = managed(db, s, y)
	for _, e := range evs {
		yr.Done = yr.Done && e.Done
	}
	_, teams, err := Standings(db, s, y)
	if err != nil {
		return yr, err
	}
	yr.Teams = len(teams)
	for i, t := range teams {
		if t.Team == yr.Team {
			yr.TeamRank, yr.Points, yr.Wins = i+1, t.Points, t.Wins
		}
	}
	// The team's best result: the biggest race it won, or its best podium.
	bestP, bestScore := "", -1.0
	for _, r := range rows {
		if r.year != y || r.team != yr.Team || r.stage {
			continue
		}
		sc := Prestige(r.event) / float64(r.position)
		if sc > bestScore {
			bestScore = sc
			what := "won"
			if r.position > 1 {
				what = ordinal(r.position) + " at"
			}
			bestP = fmt.Sprintf("%s %s %s", rider[r.riderID].Name, what, baseName(r.event.Name))
		}
	}
	yr.BestResult = bestP
	yr.Awards, err = Awards(db, s, y)
	return yr, err
}

// Awards are a year's awards: rider of the year (most points), best young
// rider (25 and under), breakthrough (most points gained on the year
// before), team of the year and the player's own rider of the year.
func Awards(db *database.DB, s *model.Season, year int) ([]Award, error) {
	riders, teams, err := Standings(db, s, year)
	if err != nil || len(riders) == 0 {
		return nil, err
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	rider := map[int64]model.SeasonRider{}
	for _, sr := range srs {
		rider[sr.ID] = sr
	}
	ageIn := func(sr model.SeasonRider) int { return sr.Age - (s.Year - year) }
	award := func(title string, st Standing, detail string) Award {
		return Award{Title: title, Name: rider[st.RiderID].Name, Team: st.Team, RiderID: st.RiderID, Detail: detail}
	}
	pts := func(st Standing) string { return fmt.Sprintf("%d points, %d wins", st.Points, st.Wins) }
	out := []Award{award("Rider of the year", riders[0], pts(riders[0]))}
	for _, st := range riders {
		if ageIn(rider[st.RiderID]) <= 25 {
			out = append(out, award("Best young rider", st, fmt.Sprintf("%d, %s", ageIn(rider[st.RiderID]), pts(st))))
			break
		}
	}
	if year > s.StartYear {
		prev, _, err := Standings(db, s, year-1)
		if err != nil {
			return nil, err
		}
		before := map[int64]int{}
		for _, st := range prev {
			before[st.RiderID] = st.Points
		}
		var b Standing
		gain := 0
		for _, st := range riders {
			if g := st.Points - before[st.RiderID]; g > gain {
				b, gain = st, g
			}
		}
		if gain > 0 {
			out = append(out, award("Breakthrough", b, fmt.Sprintf("%d points, up from %d", b.Points, before[b.RiderID])))
		}
	}
	if len(teams) > 0 {
		out = append(out, Award{Title: "Team of the year", Team: teams[0].Team, Detail: fmt.Sprintf("%d points, %d wins", teams[0].Points, teams[0].Wins)})
	}
	mine, _ := managed(db, s, year)
	for _, st := range riders {
		if st.Team == mine {
			out = append(out, award("Your rider of the year", st, pts(st)))
			break
		}
	}
	return out, nil
}

// PalmaresLine is one result in a rider's palmarès.
type PalmaresLine struct {
	Year  int
	Event string
	What  string // "Winner", "2nd", "Stage 4"
	Real  bool   // a real result from before the save
	Major bool   // a Grand Tour or monument
}

// Palmares lists a rider's wins and big podiums, newest first: the save's,
// then real wins from before it.
func Palmares(db *database.DB, s *model.Season, riderID int64) ([]PalmaresLine, error) {
	rows, _, err := seasonFinals(db, s)
	if err != nil {
		return nil, err
	}
	var out []PalmaresLine
	stages := map[[2]int64]int{} // year, event -> stage wins
	for _, r := range rows {
		if r.riderID == riderID && r.stage {
			stages[[2]int64{int64(r.year), r.event.ID}]++
		}
	}
	for _, r := range rows {
		if r.riderID != riderID {
			continue
		}
		k := [2]int64{int64(r.year), r.event.ID}
		if r.stage && stages[k] == 0 {
			continue // already listed
		}
		major := r.event.Category == model.CategoryGrandTour || r.event.Category == model.CategoryMonument
		l := PalmaresLine{Year: r.year, Event: baseName(r.event.Name), Major: major}
		switch {
		case r.stage && stages[k] > 1:
			l.What = fmt.Sprintf("%d stage wins", stages[k])
			stages[k] = 0
		case r.stage:
			l.What = "Stage win"
			stages[k] = 0
		case r.position == 1:
			l.What = "Winner"
		case Prestige(r.event) >= leadWishMinPrestige:
			l.What = ordinal(r.position)
		default:
			continue
		}
		out = append(out, l)
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	cats := map[string]string{}
	if evs, err := db.ListSeasonEvents(s.ID, s.StartYear); err == nil {
		for _, e := range evs {
			n := baseName(e.Name)
			if alt, ok := historyNames[n]; ok {
				n = alt
			}
			cats[n] = e.Category
		}
	}
	for race, years := range loadRealWinners() {
		for y, w := range years {
			if y < s.StartYear && matchWinner(w, srs) == riderID {
				name := race
				for k, v := range historyNames {
					if v == race {
						name = k
					}
				}
				out = append(out, PalmaresLine{Year: y, Event: name, What: "Winner", Real: true,
					Major: cats[race] == model.CategoryGrandTour || cats[race] == model.CategoryMonument})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Year != out[j].Year {
			return out[i].Year > out[j].Year
		}
		return out[i].Event < out[j].Event
	})
	return out, nil
}

// managed is the team the player managed in a year and how his year ended
// (this year: his team now, no outcome yet).
func managed(db *database.DB, s *model.Season, year int) (team, outcome string) {
	career, err := db.ListCareer(s.ID)
	if err == nil {
		for _, c := range career {
			if c.Year == year {
				return c.Team, c.Outcome
			}
		}
	}
	return s.Team, ""
}
