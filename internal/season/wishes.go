package season

// Riders' wishes: the player's riders ask for things, and the player
// promises or refuses.
//
// At the start of each year (or the first time a season made before wishes
// is opened) the team's stars each may want to lead at their biggest target
// (two stars after the same race make a rivalry: the player picks one, the
// other sulks), and riders want to ride their home race. A rider who wins
// a big race while under contract for next year may ask for a raise. A
// promise lifts a rider a little now and a lot when kept; a broken promise
// costs more than a refusal. Morale feeds the racing (MoraleFactor) and the
// market (an unhappy rider won't renew early and leaves more easily).
//
// A lead is kept when he starts and finishes as the team's best placed
// (the race, or the GC of a stage race); crashing out excuses it.

import (
	"fmt"
	"math"
	"math/rand"
	"sort"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

// eventCountry: where each calendar event is raced (riders' home races).
var eventCountry = map[string]string{
	"Tour Down Under": "AUS", "Cadel Evans Great Ocean Road Race": "AUS", "UAE Tour": "UAE",
	"Omloop Het Nieuwsblad": "BEL", "Strade Bianche": "ITA", "Paris-Nice": "FRA", "Tirreno-Adriatico": "ITA",
	"Volta a Catalunya": "ESP", "Milan-San Remo": "ITA", "Tour of Bruges": "BEL", "E3 Saxo Classic": "BEL",
	"Gent-Wevelgem": "BEL", "Dwars door Vlaanderen": "BEL", "Tour of Flanders": "BEL",
	"Tour of the Basque Country": "ESP", "Paris-Roubaix": "FRA", "Amstel Gold Race": "NED",
	"La Fleche Wallonne": "BEL", "Liege-Bastogne-Liege": "BEL", "Tour de Romandie": "SUI",
	"Eschborn-Frankfurt": "GER", "Giro d'Italia": "ITA", "Criterium du Dauphine": "FRA",
	"Copenhagen Sprint": "DEN", "Tour de Suisse": "SUI", "Tour de France": "FRA",
	"Clasica San Sebastian": "ESP", "Tour de Pologne": "POL", "Hamburg Cyclassics": "GER",
	"Renewi Tour": "BEL", "Vuelta a Espana": "ESP", "Bretagne Classic": "FRA",
	"Grand Prix Cycliste de Quebec": "CAN", "Il Lombardia": "ITA", "Tour of Guangxi": "CHN",
}

// Morale moves for wishes (points on 0-100).
const (
	moralePromise      = 3  // a promise made
	moraleLeadKept     = 12 // he led as promised
	moraleRideKept     = 8  // he rode as promised
	moraleLeadBroken   = 15 // promised the lead, didn't get it
	moraleRideBroken   = 12 // promised the race, left at home
	moraleLeadRefused  = 6
	moraleRideRefused  = 3
	moraleRivalryLoser = 8 // the star not chosen
	moraleIgnored      = 5 // a wish left unanswered
	moraleRaiseGranted = 6
	moraleRaiseRefused = 12
)

// Drawing wishes.
const (
	leadWishChance      = 0.75 // a star wants to lead at his biggest target
	leadWishMinPrestige = 45
	rideWishChance      = 0.5 // a rider wants his home race
	rideWishMax         = 3   // home-race wishes a year
	raiseWishShare      = 1.4 // a winner asks for a raise when his worth is this much over his pay
)

// EnsureWishes draws the year's wishes once (for the events still to come).
func EnsureWishes(db *database.DB, s *model.Season) error {
	if s.Phase != model.PhaseRacing || s.WishesYear >= s.Year {
		return nil
	}
	// Another caller may have drawn them since s was read.
	if saved, err := db.GetSeason(s.ID); err != nil {
		return err
	} else if saved.WishesYear >= s.Year {
		s.WishesYear = saved.WishesYear
		return nil
	}
	ws, err := drawWishes(db, s, rngFor(s, 8))
	if err != nil {
		return err
	}
	if err := db.SaveWishes(ws); err != nil {
		return err
	}
	s.WishesYear = s.Year
	if err := db.UpdateSeason(s); err != nil {
		return err
	}
	if len(ws) == 0 {
		return nil
	}
	return db.AddNews([]model.NewsItem{{SeasonID: s.ID, Year: s.Year, Date: s.Date, Mine: true,
		Text: fmt.Sprintf("%d of your riders have asked for something this season: answer them on the Overview.", riderCount(ws))}})
}

func riderCount(ws []model.Wish) int {
	seen := map[int64]bool{}
	for _, w := range ws {
		seen[w.RiderID] = true
		if w.OtherID != 0 {
			seen[w.OtherID] = true
		}
	}
	return len(seen)
}

func drawWishes(db *database.DB, s *model.Season, rng *rand.Rand) ([]model.Wish, error) {
	events, err := db.ListSeasonEvents(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	var todo []model.SeasonEvent
	for _, e := range events {
		if !e.Done && e.Start.After(s.Date) && !Championship(e) {
			todo = append(todo, e)
		}
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	active := activeRiders(srs)
	values := Values(db, active)
	entries, err := db.ListSeasonEntries(s.ID)
	if err != nil {
		return nil, err
	}
	var mine []model.SeasonRider
	for _, sr := range srs {
		if sr.Team == s.Team && !sr.Retired {
			mine = append(mine, sr)
		}
	}
	sort.SliceStable(mine, func(i, j int) bool { return values[mine[i].ID] > values[mine[j].ID] })
	// fitOn: how a rider suits an event; gcOn: its GC (a lead at a stage
	// race is the GC lead, so stage hunters don't ask for it).
	fitCache, gcCache := map[int64]map[int64]float64{}, map[int64]map[int64]float64{}
	cached := func(cache map[int64]map[int64]float64, e model.SeasonEvent, f func(*eventCourses, []model.Rider) map[int64]float64) (map[int64]float64, error) {
		if m, ok := cache[e.ID]; ok {
			return m, nil
		}
		ps, err := eventProfiles(db, e)
		if err != nil {
			return nil, err
		}
		cache[e.ID] = f(ps, active)
		return cache[e.ID], nil
	}
	fitOn := func(e model.SeasonEvent) (map[int64]float64, error) { return cached(fitCache, e, fits) }
	gcOn := func(e model.SeasonEvent) (map[int64]float64, error) { return cached(gcCache, e, gcFits) }
	mk := func(kind string, rider, other int64, e model.SeasonEvent) model.Wish {
		return model.Wish{SeasonID: s.ID, Year: s.Year, RiderID: rider, OtherID: other, Kind: kind, EventID: e.ID, Status: model.WishOpen, Made: s.Date}
	}

	// Leads: each star's biggest target.
	var out []model.Wish
	wanted := map[int64][]int64{} // event -> stars, best first
	byID := map[int64]model.SeasonEvent{}
	// Each star's best GC fit over the whole year: he wants to lead only
	// where he suits it nearly as well (targetShare, as in planYear).
	top := map[int64]float64{}
	for _, e := range events {
		if Championship(e) {
			continue
		}
		f, err := gcOn(e)
		if err != nil {
			return nil, err
		}
		for id, v := range f {
			top[id] = math.Max(top[id], v)
		}
	}
	for _, sr := range mine {
		if values[sr.ID] < leaderValue {
			break
		}
		best, bestScore := model.SeasonEvent{}, 0.0
		for _, e := range todo {
			if Prestige(e) < leadWishMinPrestige {
				continue
			}
			f, err := gcOn(e)
			if err != nil {
				return nil, err
			}
			if sc := Prestige(e) * f[sr.ID]; f[sr.ID] > wantFrom && f[sr.ID] >= targetShare*top[sr.ID] && sc > bestScore {
				best, bestScore = e, sc
			}
		}
		if best.ID == 0 || rng.Float64() >= leadWishChance {
			continue
		}
		byID[best.ID] = best
		wanted[best.ID] = append(wanted[best.ID], sr.ID)
	}
	var evs []int64
	for id := range wanted {
		evs = append(evs, id)
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i] < evs[j] })
	for _, id := range evs {
		ids := wanted[id]
		if len(ids) >= 2 {
			out = append(out, mk(model.WishRivalry, ids[0], ids[1], byID[id]))
		} else {
			out = append(out, mk(model.WishLead, ids[0], 0, byID[id]))
		}
	}

	// Home races: riders other than the stars (they have their targets),
	// not planned for them, who'd have a part to play.
	type cand struct {
		sr model.SeasonRider
		e  model.SeasonEvent
	}
	var cands []cand
	for _, e := range todo {
		country := eventCountry[baseName(e.Name)]
		if country == "" {
			continue
		}
		planned := idSet(entries[e.ID])
		for _, sr := range mine {
			if nationOf(sr.Nationality) != country || planned[sr.ID] || values[sr.ID] >= leaderValue {
				continue
			}
			f, err := fitOn(e)
			if err != nil {
				return nil, err
			}
			if f[sr.ID] >= 0 {
				cands = append(cands, cand{sr, e})
			}
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return Prestige(cands[i].e) > Prestige(cands[j].e) })
	asked := map[int64]bool{}
	n := 0
	for _, c := range cands {
		if n >= rideWishMax || asked[c.sr.ID] || rng.Float64() >= rideWishChance {
			continue
		}
		asked[c.sr.ID] = true
		out = append(out, mk(model.WishRide, c.sr.ID, 0, c.e))
		n++
	}
	return out, nil
}

// RespondWish answers a wish: "promise" or "refuse"; for a rivalry
// "promise" promises the lead to RiderID, "promise_other" to OtherID; for a
// raise "promise" grants it. Returns what happened.
func RespondWish(db *database.DB, s *model.Season, wishID int64, choice string) (string, error) {
	ws, err := db.ListWishes(s.ID, s.Year)
	if err != nil {
		return "", err
	}
	var w *model.Wish
	for i := range ws {
		if ws[i].ID == wishID {
			w = &ws[i]
		}
	}
	if w == nil {
		return "", fmt.Errorf("no wish %d this year", wishID)
	}
	if w.Status != model.WishOpen {
		return "That has already been answered.", nil
	}
	if w.EventID != 0 {
		e, err := Event(db, s, w.EventID)
		if err != nil {
			return "", err
		}
		if e.Done {
			return fmt.Sprintf("%s is over.", e.Name), nil
		}
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return "", err
	}
	at := map[int64]*model.SeasonRider{}
	for i := range srs {
		at[srs[i].ID] = &srs[i]
	}
	r, o := at[w.RiderID], at[w.OtherID]
	if r == nil {
		return "", fmt.Errorf("no rider %d", w.RiderID)
	}
	moved := []*model.SeasonRider{r}
	var msg string
	switch {
	case w.Kind == model.WishRaise && choice == "promise":
		if budget := RiderBudget(db, s); WageBill(srs, s.Team)-r.Salary+w.Amount > budget {
			return fmt.Sprintf("Over budget: a raise to %s would take the riders' wages past %s (after staff).", Money(w.Amount), Money(budget)), nil
		}
		msg = fmt.Sprintf("%s's salary goes from %s to %s.", r.Name, Money(r.Salary), Money(w.Amount))
		r.Salary = w.Amount
		bump(r, moraleRaiseGranted)
		w.Status = model.WishGranted
	case w.Kind == model.WishRaise:
		bump(r, -moraleRaiseRefused)
		w.Status = model.WishRefused
		msg = fmt.Sprintf("%s is unhappy: he'll listen to other teams when his contract ends.", r.Name)
	case w.Kind == model.WishRivalry && o == nil:
		return "", fmt.Errorf("no rider %d", w.OtherID)
	case w.Kind == model.WishRivalry && (choice == "promise" || choice == "promise_other"):
		if choice == "promise_other" {
			r, o = o, r
			w.RiderID, w.OtherID = r.ID, o.ID
		}
		bump(r, moralePromise)
		bump(o, -moraleRivalryLoser)
		moved = []*model.SeasonRider{r, o}
		w.Status = model.WishPromised
		msg = fmt.Sprintf("%s will lead; %s isn't happy about it.", r.Name, o.Name)
	case w.Kind == model.WishRivalry:
		bump(r, -moraleLeadRefused)
		bump(o, -moraleLeadRefused)
		moved = []*model.SeasonRider{r, o}
		w.Status = model.WishRefused
		msg = fmt.Sprintf("Neither %s nor %s gets a promise.", r.Name, o.Name)
	case choice == "promise":
		bump(r, moralePromise)
		w.Status = model.WishPromised
		msg = fmt.Sprintf("Promised. %s is pleased.", r.Name)
	default:
		if w.Kind == model.WishLead {
			bump(r, -moraleLeadRefused)
		} else {
			bump(r, -moraleRideRefused)
		}
		w.Status = model.WishRefused
		msg = fmt.Sprintf("Refused. %s is disappointed.", r.Name)
	}
	var save []model.SeasonRider
	for _, m := range moved {
		save = append(save, *m)
	}
	if err := db.SaveSeasonRiders(s.ID, save); err != nil {
		return "", err
	}
	return msg, db.SaveWishes([]model.Wish{*w})
}

func bump(sr *model.SeasonRider, d float64) {
	sr.Morale = math.Max(0, math.Min(100, sr.Morale+d))
}

// settleWishes judges the wishes for a finished event, and asks for a raise
// for a rider who has just won a big race. Changes srs; returns the news.
func settleWishes(db *database.DB, p *Prepared, srs []model.SeasonRider, results []model.SeasonResult) ([]model.NewsItem, error) {
	s := p.Season
	ws, err := db.ListWishes(s.ID, s.Year)
	if err != nil {
		return nil, err
	}
	at := map[int64]*model.SeasonRider{}
	for i := range srs {
		at[srs[i].ID] = &srs[i]
	}
	rode := map[int64]bool{}
	for _, r := range p.Riders {
		rode[r.ID] = true
	}
	final := model.ResultRace
	if p.Stages != nil {
		final = model.ResultGC
	}
	place, teamBest := map[int64]int{}, 0
	for _, r := range results {
		if r.Kind != final {
			continue
		}
		place[r.RiderID] = r.Position
		if r.Team == s.Team && (teamBest == 0 || r.Position < teamBest) {
			teamBest = r.Position
		}
	}
	var news []model.NewsItem
	say := func(f string, a ...any) {
		news = append(news, model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: p.Event.End, Mine: true, Text: fmt.Sprintf(f, a...)})
	}
	var changed []model.Wish
	for i := range ws {
		w := &ws[i]
		if w.EventID != p.Event.ID || (w.Status != model.WishOpen && w.Status != model.WishPromised) {
			continue
		}
		r := at[w.RiderID]
		if r == nil {
			continue
		}
		lead := w.Kind == model.WishLead || w.Kind == model.WishRivalry
		outcome := model.WishKept
		switch {
		case !rode[r.ID] && Unavailable(*r, p.Event.Start):
			outcome = model.WishExcused // injured or ill
		case !rode[r.ID]:
			outcome = model.WishBroken
		case !lead:
		case place[r.ID] == 0:
			outcome = model.WishExcused
		case place[r.ID] != teamBest:
			outcome = model.WishBroken
		}
		name := p.Event.Name
		switch {
		case outcome == model.WishExcused && w.Status == model.WishOpen:
			w.Status = model.WishExcused
		case w.Status == model.WishOpen && lead:
			bump(r, -moraleIgnored)
			if o := at[w.OtherID]; o != nil {
				bump(o, -moraleIgnored)
			}
			w.Status = model.WishIgnored
		case w.Status == model.WishOpen && outcome == model.WishKept:
			bump(r, moralePromise)
			w.Status = model.WishKept
		case w.Status == model.WishOpen:
			bump(r, -moraleIgnored)
			w.Status = model.WishIgnored
			say("%s wanted to ride %s and wasn't picked.", r.Name, name)
		case outcome == model.WishExcused:
			w.Status = model.WishExcused
			if rode[r.ID] {
				say("%s was to lead at %s but didn't finish: the promise stands excused.", r.Name, name)
			} else {
				say("%s couldn't ride %s (%s): the promise stands excused.", r.Name, name, r.Injury)
			}
		case outcome == model.WishKept && lead:
			bump(r, moraleLeadKept)
			w.Status = model.WishKept
			say("Promise kept: %s led at %s (%s).", r.Name, name, ordinal(place[r.ID]))
		case outcome == model.WishKept:
			bump(r, moraleRideKept)
			w.Status = model.WishKept
			say("Promise kept: %s rode his home race, %s.", r.Name, name)
		case lead:
			bump(r, -moraleLeadBroken)
			w.Status = model.WishBroken
			if rode[r.ID] {
				say("Promise broken: %s was to lead at %s, but a teammate finished ahead of him.", r.Name, name)
			} else {
				say("Promise broken: %s was to lead at %s and didn't ride it.", r.Name, name)
			}
		default:
			bump(r, -moraleRideBroken)
			w.Status = model.WishBroken
			say("Promise broken: %s was promised %s and left at home.", r.Name, name)
		}
		changed = append(changed, *w)
	}

	// A big win under contract for next year: he may want a raise.
	if Prestige(*p.Event) >= leadWishMinPrestige {
		asked := map[int64]bool{}
		for _, w := range ws {
			if w.Kind == model.WishRaise {
				asked[w.RiderID] = true
			}
		}
		var values map[int64]float64
		for _, res := range results {
			r := at[res.RiderID]
			if res.Position != 1 || res.Team != s.Team || r == nil || asked[r.ID] || r.ContractEnd <= s.Year {
				continue
			}
			if res.Kind != final && p.Event.Category != model.CategoryGrandTour {
				continue // stage wins count at Grand Tours only
			}
			if values == nil {
				values = Values(db, activeRiders(srs))
			}
			worth := SalaryFor(values[r.ID], r.Age)
			if float64(worth) < raiseWishShare*float64(r.Salary) {
				continue
			}
			asked[r.ID] = true
			changed = append(changed, model.Wish{SeasonID: s.ID, Year: s.Year, RiderID: r.ID, Kind: model.WishRaise,
				Amount: worth, Status: model.WishOpen, Made: p.Event.End})
			say("After his win at %s, %s wants a raise: %s a year (he earns %s).", p.Event.Name, r.Name, Money(worth), Money(r.Salary))
		}
	}
	if len(changed) > 0 {
		if err := db.SaveWishes(changed); err != nil {
			return nil, err
		}
	}
	return news, nil
}
