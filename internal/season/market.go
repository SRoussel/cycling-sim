package season

// The transfer market for riders whose contracts end this year.
//
// Before 1 August only a rider's own team may talk to him: the player renews
// his riders at their asking salary, more for a rider the market wants (he
// gives up his chance to test it). From 1 August (TransferOpens) the AI
// teams make offers for every rider still out of contract after this year,
// the player's included, more of them the better he is (EnsureMarket). A
// courted rider doesn't sign on the spot: he weighs every offer and decides
// on a set day. He rates an offer by its salary against what it takes to
// make him change teams (15% more to leave, 3% more per place of team
// strength he'd drop, his own team's pull rising with his morale) and, from
// 29, the years it guarantees. The player sees the offers and may raise his
// until then; an AI team may answer by raising its own up to its limit. An
// offer far ahead of the others closes the deal at once. At the year's end
// every courted rider decides.

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
)

// suitorRate is the number of AI teams expected to make a rider an offer,
// by his value: under one for an ordinary pro, three or four for a star.
func suitorRate(value float64) float64 {
	return math.Max(0, math.Min(4, 0.4+value))
}

// earlyPremium: what a rider asks on top to renew before the market opens,
// per suitor he'd expect (a star with four suitors asks ~20% more).
const earlyPremium = 0.05

// closeMargin: an offer this much better (in the rider's eyes) than every
// rival closes the deal at once.
const closeMargin = 1.15

// pullFactor is what a team's offer must pay, against his value's salary,
// for the rider to rate it level with others: his own team's needs less the
// happier he is; another team 15% more, and 3% more per place of team
// strength he'd drop (ranks: 1 = strongest).
func pullFactor(sr model.SeasonRider, team string, ranks map[string]int) float64 {
	if team == sr.Team {
		return 1 + (MoraleNeutral-sr.Morale)/200
	}
	steps := 0
	if sr.Team != "" {
		steps = ranks[team] - ranks[sr.Team]
	}
	return 1.15 * (1 + stepDownPremium*float64(max(0, steps)))
}

// yearsWorth: from 29 a rider values security, 3% per year beyond the first.
func yearsWorth(sr model.SeasonRider, years int) float64 {
	if sr.Age < 29 {
		return 1
	}
	return 1 + 0.03*float64(years-1)
}

// OfferScore is how a rider rates an offer (salary-equivalent, thousand euro).
func OfferScore(sr model.SeasonRider, o model.Offer, ranks map[string]int) float64 {
	return float64(o.Salary) * yearsWorth(sr, o.Years) / pullFactor(sr, o.Team, ranks)
}

// marketRider: out of contract after this year, unsigned, and on a team.
func marketRider(sr model.SeasonRider, year int) bool {
	return !sr.Retired && !sr.Prospect && sr.Team != "" && sr.ContractEnd <= year && sr.NextTeam == "" && sr.Age < 36
}

// Ask is a rider's asking salary to sign for the player's team (thousand
// euro/year): his value's salary, more if he's unhappy, more again to leave
// his team; before the market opens, his own rider asks more the more teams
// would want him.
func Ask(s *model.Season, sr model.SeasonRider, value float64, ranks map[string]int) int {
	leaving := sr.Team != s.Team && sr.Team != ""
	steps := 0
	if leaving {
		steps = ranks[s.Team] - ranks[sr.Team]
	}
	ask := AskingSalaryTo(sr, value, leaving, steps)
	if !leaving && sr.Team == s.Team && s.Phase == model.PhaseRacing && s.Date.Before(TransferOpens(s.Year)) {
		ask = int(math.Round(float64(ask)*(1+earlyPremium*suitorRate(value))/10) * 10)
	}
	return ask
}

func round10(x float64) int { return int(math.Round(x/10) * 10) }

// aiBudgetFactor: an AI team's wage budget is its wage bill this year
// times this (the player's team starts on the same rule, see New).
const aiBudgetFactor = 1.08

// fillReserve: what an AI team keeps back per place still to fill on its
// roster for next year (thousand euro).
const fillReserve = 200

// aiRoom is what each AI team can still offer for next year: its budget
// less what it has committed, its open offers (but to the rider except)
// and a reserve for filling its roster. Also returns the places it has left.
func aiRoom(s *model.Season, srs []model.SeasonRider, offers []model.Offer, except int64) (room, places map[string]int) {
	room, places = map[string]int{}, map[string]int{}
	bill := map[string]int{}
	for _, sr := range srs {
		if !sr.Retired && sr.Team != "" && sr.Team != s.Team {
			bill[sr.Team] += sr.Salary
		}
	}
	for t, b := range bill {
		next, n := NextWageBill(srs, t, s.Year)
		for _, o := range offers {
			if o.Team == t && o.RiderID != except {
				next += o.Salary
				n++
			}
		}
		places[t] = MaxRoster - n
		room[t] = int(float64(b)*aiBudgetFactor) - next - fillReserve*max(0, RosterTarget-n-1)
	}
	return room, places
}

// EnsureMarket opens the year's market once the transfer period has begun:
// AI teams make their offers. Once a year.
func EnsureMarket(db *database.DB, s *model.Season) error {
	if s.Phase != model.PhaseRacing || s.MarketYear >= s.Year || s.Date.Before(TransferOpens(s.Year)) {
		return nil
	}
	// Another caller may have opened it since s was read.
	if saved, err := db.GetSeason(s.ID); err != nil {
		return err
	} else if saved.MarketYear >= s.Year {
		s.MarketYear = saved.MarketYear
		return nil
	}
	if err := EnsureRenewals(db, s); err != nil {
		return err
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	offers, err := db.ListOffers(s.ID)
	if err != nil {
		return err
	}
	values := Values(db, activeRiders(srs))
	ranks := teamStrength(activeRiders(srs), values)
	rng := rngFor(s, 6)
	opens := TransferOpens(s.Year)
	if s.Date.After(opens) {
		opens = s.Date
	}
	news := openMarket(s, srs, values, ranks, &offers, rng, opens)
	if err := db.SaveOffers(s.ID, offers); err != nil {
		return err
	}
	s.MarketYear = s.Year
	if err := db.UpdateSeason(s); err != nil {
		return err
	}
	return db.AddNews(news)
}

func openMarket(s *model.Season, srs []model.SeasonRider, values map[int64]float64, ranks map[string]int,
	offers *[]model.Offer, rng *rand.Rand, date time.Time) []model.NewsItem {
	// AI teams with money and places left next year; each bid takes its
	// share (the best riders are bid for first).
	room, places := aiRoom(s, srs, *offers, 0)
	var teams []string
	for t := range room {
		teams = append(teams, t)
	}
	sort.Strings(teams)
	idx := make([]int, 0, len(srs))
	for i := range srs {
		if marketRider(srs[i], s.Year) {
			idx = append(idx, i)
		}
	}
	sort.SliceStable(idx, func(a, b int) bool { return values[srs[idx[a]].ID] > values[srs[idx[b]].ID] })
	var news []model.NewsItem
	for _, i := range idx {
		sr := srs[i]
		v := values[sr.ID]
		n := int(suitorRate(v) + rng.Float64())
		// A team bids what he's worth plus the 15% it takes to move him; a
		// weaker team doesn't pay his premium for stepping down, so its
		// offer weighs less with him. Only teams that can afford it bid.
		worth := float64(SalaryFor(v, sr.Age+1)) * 1.15
		// Suitors drawn without repeats, the stronger teams more often
		// (weight rank^-0.75).
		var pool []string
		for _, t := range teams {
			if t != sr.Team && places[t] > 0 && float64(room[t]) >= 0.95*worth {
				pool = append(pool, t)
			}
		}
		decide := date.AddDate(0, 0, 14+rng.Intn(29))
		var got []string
		for k := 0; k < n && len(pool) > 0; k++ {
			total := 0.0
			for _, t := range pool {
				total += math.Pow(float64(ranks[t]), -0.75)
			}
			x, j := rng.Float64()*total, len(pool)-1
			for q, t := range pool {
				if x -= math.Pow(float64(ranks[t]), -0.75); x <= 0 {
					j = q
					break
				}
			}
			t := pool[j]
			pool = append(pool[:j], pool[j+1:]...)
			sal := min(round10(worth*(0.95+0.2*rng.Float64())), room[t])
			years := 1 + rng.Intn(3)
			if sr.Age >= 32 {
				years = 1 + rng.Intn(2)
			}
			*offers = append(*offers, model.Offer{SeasonID: s.ID, RiderID: sr.ID, Team: t, Salary: sal, Years: years,
				MaxSalary: round10(float64(sal) * (1.05 + 0.25*rng.Float64())), DecideBy: decide})
			room[t] -= sal
			places[t]--
			got = append(got, t)
		}
		if len(got) == 0 {
			continue
		}
		mine := sr.Team == s.Team
		if mine || len(got) >= 3 {
			news = append(news, model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: date, Mine: mine,
				Text: fmt.Sprintf("%s (%s) is on the market: offers from %s. He decides by %s.", sr.Name, sr.Team, joinTeams(got), decide.Format("2 January"))})
		}
	}
	return news
}

func joinTeams(ts []string) string {
	switch len(ts) {
	case 0:
		return ""
	case 1:
		return ts[0]
	}
	out := ts[0]
	for _, t := range ts[1 : len(ts)-1] {
		out += ", " + t
	}
	return out + " and " + ts[len(ts)-1]
}

// UpdateMarket opens the market when due and lets courted riders whose day
// has come decide.
func UpdateMarket(db *database.DB, s *model.Season) error {
	if err := EnsureMarket(db, s); err != nil {
		return err
	}
	offers, err := db.ListOffers(s.ID)
	if err != nil || len(offers) == 0 {
		return err
	}
	due := false
	for _, o := range offers {
		if !o.DecideBy.After(s.Date) {
			due = true
		}
	}
	if !due {
		return nil
	}
	srs, err := db.ListSeasonRiders(s.ID)
	if err != nil {
		return err
	}
	ranks := teamStrength(activeRiders(srs), Values(db, activeRiders(srs)))
	news, left := decide(s, srs, offers, ranks, s.Date, RiderBudget(db, s))
	if err := db.SaveSeasonRiders(s.ID, srs); err != nil {
		return err
	}
	if err := db.SaveOffers(s.ID, left); err != nil {
		return err
	}
	return db.AddNews(news)
}

// decide: every rider with offers due by date takes the one he rates best
// (the player's only if his team can still pay it within budget and has a
// place). Changes srs; returns the news and the offers still open.
func decide(s *model.Season, srs []model.SeasonRider, offers []model.Offer, ranks map[string]int, date time.Time, budget int) ([]model.NewsItem, []model.Offer) {
	byRider := map[int64][]model.Offer{}
	var order []int64
	for _, o := range offers {
		if _, ok := byRider[o.RiderID]; !ok {
			order = append(order, o.RiderID)
		}
		byRider[o.RiderID] = append(byRider[o.RiderID], o)
	}
	at := map[int64]int{}
	for i := range srs {
		at[srs[i].ID] = i
	}
	var news []model.NewsItem
	var left []model.Offer
	for _, id := range order {
		os := byRider[id]
		i, ok := at[id]
		if !ok || os[0].DecideBy.After(date) {
			left = append(left, os...)
			continue
		}
		sr := &srs[i]
		if !marketRider(*sr, s.Year) {
			continue // signed or retired meanwhile
		}
		SortOffers(*sr, os, ranks)
		for _, o := range os {
			if o.Team == s.Team {
				bill, count := NextWageBill(srs, s.Team, s.Year)
				if sr.Team == s.Team {
					count--
				}
				if bill+o.Salary > budget || count+1 > MaxRoster {
					news = append(news, model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: date, Mine: true,
						Text: fmt.Sprintf("%s would have signed, but %s no longer has the budget or a place for him.", sr.Name, s.Team)})
					continue
				}
				sr.Morale = math.Min(100, sr.Morale+5)
			}
			sr.NextTeam, sr.NextSalary, sr.NextContractEnd = o.Team, o.Salary, s.Year+o.Years
			mine := o.Team == s.Team || sr.Team == s.Team
			what := "signs for"
			if o.Team == sr.Team {
				what = "stays with"
			}
			news = append(news, model.NewsItem{SeasonID: s.ID, Year: s.Year, Date: date, Mine: mine,
				Text: fmt.Sprintf("%s %s %s: %d years at %s (%d offers).", sr.Name, what, o.Team, o.Years, Money(o.Salary), len(os))})
			break
		}
	}
	return news, left
}

// SortOffers orders a rider's offers by how he rates them, best first.
func SortOffers(sr model.SeasonRider, os []model.Offer, ranks map[string]int) {
	sort.SliceStable(os, func(a, b int) bool {
		sa, sb := OfferScore(sr, os[a], ranks), OfferScore(sr, os[b], ranks)
		if sa != sb {
			return sa > sb
		}
		return os[a].Team < os[b].Team
	})
}

// counter: the player's offer o leads; each rival AI team may raise its own
// to beat it (by 3-10% in the rider's eyes) up to its limit and what its
// budget has room for (room: without its offer to this rider). Returns
// what they did.
func counter(sr model.SeasonRider, offers []model.Offer, mine model.Offer, ranks map[string]int, room map[string]int, rng *rand.Rand) []string {
	var out []string
	best := OfferScore(sr, mine, ranks)
	for k := range offers {
		o := &offers[k]
		if o.RiderID != sr.ID || o.Team == mine.Team || OfferScore(sr, *o, ranks) >= best || rng.Float64() > 0.6 {
			continue
		}
		need := best * (1.03 + 0.07*rng.Float64()) * pullFactor(sr, o.Team, ranks) / yearsWorth(sr, o.Years)
		sal := min(round10(need), o.MaxSalary, room[o.Team])
		if float64(sal)*yearsWorth(sr, o.Years)/pullFactor(sr, o.Team, ranks) <= best {
			continue // can't go that high
		}
		o.Salary = sal
		best = OfferScore(sr, *o, ranks)
		out = append(out, fmt.Sprintf("%s raises to %s.", o.Team, Money(sal)))
	}
	return out
}

// Withdraw takes back the player's open offer to a rider.
func Withdraw(db *database.DB, s *model.Season, riderID int64) error {
	offers, err := db.ListOffers(s.ID)
	if err != nil {
		return err
	}
	var left []model.Offer
	for _, o := range offers {
		if !(o.RiderID == riderID && o.Team == s.Team) {
			left = append(left, o)
		}
	}
	return db.SaveOffers(s.ID, left)
}

// pendingBill: the salaries of the player's open offers, but for one rider.
func pendingBill(offers []model.Offer, team string, except int64) (bill, n int) {
	for _, o := range offers {
		if o.Team == team && o.RiderID != except {
			bill += o.Salary
			n++
		}
	}
	return bill, n
}
