package season

import (
	"math"
	"sort"
	"testing"
	"time"

	"cycling_sim/internal/database"
	"cycling_sim/internal/model"
	"cycling_sim/internal/seed"
	"cycling_sim/internal/service"
)

func seededDB(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := seed.Seed(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func someTeam(t *testing.T, db *database.DB) string {
	riders, _ := db.ListRiders()
	count := map[string]int{}
	for _, r := range riders {
		count[r.Team]++
	}
	best := ""
	for team, n := range count {
		if n > count[best] || n == count[best] && team < best {
			best = team
		}
	}
	return best
}

func TestNewSeasonCalendar(t *testing.T) {
	db := seededDB(t)
	s, err := New(db, someTeam(t, db), "")
	if err != nil {
		t.Fatal(err)
	}
	events, _ := db.ListSeasonEvents(s.ID, s.Year)
	if len(events) < 10 {
		t.Fatalf("calendar has %d events", len(events))
	}
	gts := 0
	for i, e := range events {
		if referenceEdition(e.Name) {
			t.Errorf("reference edition %s on the calendar", e.Name)
		}
		if e.Start.Year() != s.Year || e.End.Before(e.Start) {
			t.Errorf("%s dated %v-%v", e.Name, e.Start, e.End)
		}
		if i > 0 && e.Start.Before(events[i-1].Start) {
			t.Errorf("calendar out of order at %s", e.Name)
		}
		if e.Category == model.CategoryGrandTour {
			gts++
			if e.Days() < 21 {
				t.Errorf("%s lasts %d days", e.Name, e.Days())
			}
		}
	}
	if gts != 3 {
		t.Errorf("%d Grand Tours", gts)
	}
	srs, _ := db.ListSeasonRiders(s.ID)
	riders, _ := db.ListRiders()
	pros, prospects := 0, 0
	for _, sr := range srs {
		if sr.Prospect {
			prospects++
		} else {
			pros++
		}
	}
	if pros != len(riders) || prospects != ProspectPool {
		t.Fatalf("%d pros and %d prospects for %d riders", pros, prospects, len(riders))
	}
	for _, sr := range srs {
		if sr.Prospect {
			if sr.Team != "" || sr.Age < 18 || sr.Age > 20 {
				t.Fatalf("prospect %s: %d, team %q", sr.Name, sr.Age, sr.Team)
			}
			continue
		}
		if sr.ContractEnd < s.Year || sr.Salary <= 0 {
			t.Fatalf("%s: contract to %d at %dk", sr.Name, sr.ContractEnd, sr.Salary)
		}
	}
}

func TestRaceAndRecordOneDay(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	next, _ := NextEvent(db, s)
	if next == nil || next.Kind != model.EventOneDay {
		t.Skipf("first event %v is not a one-day race", next)
	}
	auto, err := AutoPicks(db, s, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(auto) != SquadSize(next) {
		t.Fatalf("auto squad %d riders", len(auto))
	}
	picks := auto[:3]
	p, err := Prepare(db, s, next.ID, picks)
	if err != nil {
		t.Fatal(err)
	}
	mine := 0
	in := map[int64]bool{}
	for _, r := range p.Riders {
		if in[r.ID] {
			t.Fatalf("rider %d twice in the field", r.ID)
		}
		in[r.ID] = true
		if r.Team == team {
			mine++
		}
	}
	for _, id := range picks {
		if !in[id] {
			t.Errorf("picked rider %d not in the field", id)
		}
	}
	if mine != SquadSize(next) {
		t.Errorf("our squad has %d riders", mine)
	}
	if err := Simulate(db, p, 7); err != nil {
		t.Fatal(err)
	}
	after, _ := NextEvent(db, s)
	if after != nil && after.ID == next.ID {
		t.Fatal("event not marked raced")
	}
	riders, teams, _ := Standings(db, s, s.Year)
	if len(riders) == 0 || len(teams) == 0 || riders[0].Points != Points(next.Category, model.ResultRace, 1) {
		t.Fatalf("standings after one race: %+v", riders[:min(3, len(riders))])
	}
	srs, _ := db.ListSeasonRiders(s.ID)
	for _, sr := range srs {
		if in[sr.ID] && (sr.Load != 1 || sr.RaceDays != 1) {
			t.Fatalf("%s rode: load %.2f, %d days", sr.Name, sr.Load, sr.RaceDays)
		}
		if !in[sr.ID] && sr.Load != 0 {
			t.Fatalf("%s didn't ride but carries %.2f", sr.Name, sr.Load)
		}
	}
	if !s.Date.Equal(next.End) {
		t.Errorf("season date %v, race %v", s.Date, next.End)
	}
}

func TestLoadFactor(t *testing.T) {
	if LoadFactor(0) != 1 || LoadFactor(loadFree) != 1 {
		t.Error("a fresh rider loses nothing")
	}
	if f := LoadFactor(21); f >= 0.95 || f < loadFloor {
		t.Errorf("straight after a Grand Tour: %.3f", f)
	}
}

func TestYearEndAndStart(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	events, _ := db.ListSeasonEvents(s.ID, s.Year)
	if _, err := EndYear(db, s); err == nil {
		t.Fatal("ended a year with races left")
	}
	for i := range events {
		events[i].Done = true
	}
	if err := db.SaveSeasonEvents(events); err != nil {
		t.Fatal(err)
	}
	before, _ := db.ListSeasonRiders(s.ID)
	if _, err := AutoRenew(db, s, 26); err != nil {
		t.Fatal(err)
	}
	if _, err := EndYear(db, s); err != nil {
		t.Fatal(err)
	}
	if s.Phase != model.PhaseOffseason || s.Year != FirstYear+1 {
		t.Fatalf("after the year's end: %s %d", s.Phase, s.Year)
	}
	after, _ := db.ListSeasonRiders(s.ID)
	age := map[int64]int{}
	for _, sr := range before {
		age[sr.ID] = sr.Age
	}
	retired, free, neo := 0, 0, 0
	for _, sr := range after {
		switch {
		case sr.Retired:
			retired++
		case age[sr.ID] == 0:
			neo++ // next year's prospects
			if sr.Age < 18 || sr.Age > 20 || sr.Team != "" || !sr.Prospect {
				t.Errorf("new prospect %s: %d, team %q, prospect %v", sr.Name, sr.Age, sr.Team, sr.Prospect)
			}
		default:
			if sr.Age != age[sr.ID]+1 {
				t.Errorf("%s aged %d -> %d", sr.Name, age[sr.ID], sr.Age)
			}
		}
		if sr.FreeAgent() {
			free++
		}
		if !sr.Retired && sr.Team != "" && sr.ContractEnd < s.Year {
			t.Errorf("%s on %s with a contract to %d", sr.Name, sr.Team, sr.ContractEnd)
		}
	}
	if retired == 0 || neo < retired || free == 0 {
		t.Fatalf("retired %d, new pros %d, free agents %d", retired, neo, free)
	}
	// The year was marked raced without results, so the board may have
	// sacked the manager; this test is about the year's turn: he stays.
	s.Sacked = false
	if err := db.UpdateSeason(s); err != nil {
		t.Fatal(err)
	}
	if _, err := StartYear(db, s); err != nil {
		t.Fatal(err)
	}
	final, _ := db.ListSeasonRiders(s.ID)
	roster := map[string]int{}
	for _, sr := range final {
		if !sr.Retired && sr.Team != "" {
			roster[sr.Team]++
		}
	}
	if roster[team] < 22 {
		t.Errorf("our roster: %d riders", roster[team])
	}
	next, _ := db.ListSeasonEvents(s.ID, s.Year)
	if len(next) != len(events) || next[0].Start.Year() != s.Year {
		t.Fatalf("next year's calendar: %d events", len(next))
	}
	objs, _ := db.ListObjectives(s.ID, s.Year)
	if len(objs) < 2 {
		t.Errorf("%d objectives", len(objs))
	}
}

func TestRaceNews(t *testing.T) {
	p := &Prepared{Season: &model.Season{ID: 1, Year: 2026, Team: "EF"}, Event: &model.SeasonEvent{Name: "Strade Bianche"}}
	names := map[int64]string{1: "Tadej Pogačar", 2: "Madis Mihkels"}
	res := []model.SeasonResult{
		{RiderID: 1, Team: "UAE", Kind: model.ResultRace, Position: 1},
		{RiderID: 2, Team: "EF", Kind: model.ResultRace, Position: 66},
	}
	news := raceNews(p, res, names, time.Time{})
	if len(news) != 2 || news[0].Text != "Tadej Pogačar (UAE) wins Strade Bianche." || news[0].Mine ||
		news[1].Text != "Our best at Strade Bianche: Madis Mihkels, 66th." || !news[1].Mine {
		t.Errorf("news %+v", news)
	}
	for n, want := range map[int]string{1: "1st", 2: "2nd", 11: "11th", 12: "12th", 21: "21st", 103: "103rd"} {
		if got := ordinal(n); got != want {
			t.Errorf("ordinal(%d) = %s, want %s", n, got, want)
		}
	}
}

// Transfers: AI teams renew their best riders at the start of the year; the
// riders left can only agree to join from 1 August, and ask more to drop to
// a weaker team.
func TestTransfers(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	if s.RenewedYear != s.Year {
		t.Fatalf("a new season's AI renewals: year %d, want %d", s.RenewedYear, s.Year)
	}
	srs, _ := db.ListSeasonRiders(s.ID)
	values := Values(db, activeRiders(srs))
	ranks := TeamRanks(activeRiders(srs), values)
	// The best AI rider whose contract ends this year and wasn't renewed.
	var target *model.SeasonRider
	renewed, expiring := 0, 0
	for i := range srs {
		sr := &srs[i]
		if sr.Retired || sr.Team == "" || sr.Team == team || sr.ContractEnd > s.Year {
			continue
		}
		expiring++
		if sr.NextTeam == sr.Team {
			renewed++
			continue
		}
		if target == nil || values[sr.ID] > values[target.ID] {
			target = sr
		}
	}
	if expiring == 0 || renewed*2 < expiring {
		t.Fatalf("AI teams renewed %d of %d expiring contracts", renewed, expiring)
	}
	if target == nil {
		t.Skip("every expiring AI rider was renewed")
	}
	res, err := Offer(db, s, target.ID, 99999, 2)
	if err != nil || res.Signed || res.Pending {
		t.Fatalf("signed before the transfer period: %v %q", err, res.Message)
	}
	s.Date = TransferOpens(s.Year)
	steps := ranks[team] - ranks[target.Team]
	ask := AskingSalaryTo(*target, values[target.ID], true, steps)
	if steps > 0 && ask <= AskingSalary(*target, values[target.ID], true) {
		t.Errorf("no premium for a step down of %d places", steps)
	}
	if res, _ := Offer(db, s, target.ID, ask-10, 2); res.Signed || res.Pending {
		t.Errorf("signed below his asking salary: %q", res.Message)
	}
}

// The player plans a rider's races and form targets.
func TestRiderPlan(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	srs, _ := db.ListSeasonRiders(s.ID)
	var rid int64
	for _, sr := range srs {
		if sr.Team == team {
			rid = sr.ID
			break
		}
	}
	_, plan, err := RiderPlan(db, s, rid)
	if err != nil || len(plan) == 0 {
		t.Fatalf("plan: %v (%d events)", err, len(plan))
	}
	// Ride and peak for one race only: the last with room for him.
	var last model.SeasonEvent
	for _, p := range plan {
		if !p.Championship && (p.Planned || p.Squad < p.Size) {
			last = p.Event
		}
	}
	if last.ID == 0 {
		t.Skip("every squad is full")
	}
	if err := SetRiderPlan(db, s, rid, []int64{last.ID}, []int64{last.ID}); err != nil {
		t.Fatal(err)
	}
	_, plan, _ = RiderPlan(db, s, rid)
	for _, p := range plan {
		if p.Planned != (p.Event.ID == last.ID) || p.Peak != (p.Event.ID == last.ID) {
			t.Errorf("%s: planned %v peak %v", p.Event.Name, p.Planned, p.Peak)
		}
	}
	for _, p := range plan {
		if p.Event.ID == last.ID && p.FormPct < 99.9 {
			t.Errorf("form at his target %.1f%%, want 100%%", p.FormPct)
		}
	}
	if err := SetRiderPlan(db, s, rid, nil, []int64{1, 2, 3, 4, 5}); err == nil {
		t.Error("five peaks accepted")
	}
}

// Prospects: scouted, signable from 1 August, the best approached by AI teams
// that day; now and then a star.
func TestProspects(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	srs, _ := db.ListSeasonRiders(s.ID)
	var pool []model.SeasonRider
	for _, sr := range srs {
		if sr.Prospect {
			pool = append(pool, sr)
		}
	}
	if len(pool) != ProspectPool {
		t.Fatalf("%d prospects", len(pool))
	}
	sc := Scout(s, pool[0], PeakLevels(srs))
	if sc.Grade == "" || sc.PeakLo > sc.PeakWKg || sc.PeakWKg > sc.PeakHi {
		t.Errorf("scouting %+v", sc)
	}
	if res, _ := Offer(db, s, pool[0].ID, 99999, 2); res.Signed {
		t.Errorf("signed a prospect before 1 August: %q", res.Message)
	}
	s.Date = TransferOpens(s.Year)
	if err := EnsureProspects(db, s); err != nil {
		t.Fatal(err)
	}
	srs, _ = db.ListSeasonRiders(s.ID)
	signed := 0
	var free model.SeasonRider
	for _, sr := range srs {
		if sr.Prospect && sr.NextTeam != "" {
			signed++
		}
		if sr.Prospect && sr.NextTeam == "" {
			free = sr
		}
	}
	if signed == 0 || signed > ProspectPool/2 {
		t.Errorf("AI teams signed %d of %d prospects", signed, ProspectPool)
	}
	values := Values(db, append(activeRiders(srs), free.Rider))
	if res, _ := Offer(db, s, free.ID, AskingSalary(free, values[free.ID], false)+50, 2); !res.Signed {
		t.Errorf("couldn't sign a prospect from 1 August: %q", res.Message)
	}
	// Stars (about 1%) peak around today's best; few prospects promise that.
	best := 0.0
	for _, sr := range srs {
		if !sr.Prospect && sr.Team != "" {
			best = math.Max(best, float64(sr.FTPWatts)/sr.WeightKg)
		}
	}
	refs, _ := db.ListRiders()
	big := newProspects(srs, refs, 2000, rngFor(s, 9), 18, true)
	stars := 0
	for _, p := range big {
		if projectedPeak(p, p.Potential) >= 0.95*best {
			stars++
		}
		if pk := projectedPeak(p, p.Potential); pk > 1.08*best {
			t.Errorf("prospect peaking at %.2f W/kg, today's best %.2f", pk, best)
			break
		}
	}
	if stars < 10 || stars > 120 {
		t.Errorf("%d of 2000 prospects peak near today's best (%.2f W/kg)", stars, best)
	}
}

// The transfer market: from 1 August AI teams make offers for riders out of
// contract; a courted rider weighs them and decides on his day; an offer far
// ahead closes the deal.
func TestMarket(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	s.Budget = 1_000_000 // budget isn't what's tested
	_ = db.UpdateSeason(s)
	s.Date = TransferOpens(s.Year)
	if err := EnsureMarket(db, s); err != nil {
		t.Fatal(err)
	}
	offers, _ := db.ListOffers(s.ID)
	srs, _ := db.ListSeasonRiders(s.ID)
	byID := map[int64]model.SeasonRider{}
	for _, sr := range srs {
		byID[sr.ID] = sr
	}
	courted := map[int64][]model.Offer{}
	for _, o := range offers {
		sr := byID[o.RiderID]
		if !marketRider(sr, s.Year) || o.Team == team || o.Team == sr.Team || o.Salary <= 0 || o.MaxSalary < o.Salary {
			t.Fatalf("bad offer %+v to %s (%s, contract to %d)", o, sr.Name, sr.Team, sr.ContractEnd)
		}
		courted[o.RiderID] = append(courted[o.RiderID], o)
	}
	if len(courted) < 10 {
		t.Fatalf("only %d riders courted", len(courted))
	}
	var ids []int64
	for id := range courted {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool { return ids[a] < ids[b] })
	values := Values(db, activeRiders(srs))
	ranks := teamStrength(activeRiders(srs), values)
	// At his ask the offer stands; far above every rival it signs at once.
	a := byID[ids[0]]
	res, err := Offer(db, s, a.ID, Ask(s, a, values[a.ID], ranks), 2)
	if err != nil || res.Signed || !res.Pending {
		t.Fatalf("offer at the ask to a courted rider: %v %+v", err, res)
	}
	top := 0
	offers, _ = db.ListOffers(s.ID)
	for _, o := range offers {
		if o.RiderID == a.ID && o.Team != team {
			top = max(top, o.MaxSalary)
		}
	}
	if res, _ = Offer(db, s, a.ID, top*2, 2); !res.Signed {
		t.Fatalf("an offer twice any rival's limit didn't sign: %+v", res)
	}
	// Past his day a courted rider signs for a suitor.
	b := byID[ids[1]]
	s.Date = courted[b.ID][0].DecideBy
	if err := UpdateMarket(db, s); err != nil {
		t.Fatal(err)
	}
	srs, _ = db.ListSeasonRiders(s.ID)
	for _, sr := range srs {
		if sr.ID != b.ID {
			continue
		}
		ok := false
		for _, o := range courted[b.ID] {
			ok = ok || o.Team == sr.NextTeam
		}
		if !ok {
			t.Errorf("%s decided for %q, suitors %+v", sr.Name, sr.NextTeam, courted[b.ID])
		}
	}
}

// Riders' wishes: drawn for the player's riders and upcoming events; a
// promise lifts a rider, keeping it lifts him more, breaking it costs more.
func TestWishes(t *testing.T) {
	db := seededDB(t)
	// The team with the most stars, so leads and rivalries come up.
	riders, _ := db.ListRiders()
	values := Values(db, riders)
	stars := map[string]int{}
	for _, r := range riders {
		if values[r.ID] >= leaderValue {
			stars[r.Team]++
		}
	}
	team := ""
	for tm, n := range stars {
		if n > stars[team] || n == stars[team] && tm < team {
			team = tm
		}
	}
	s, _ := New(db, team, "")
	if err := EnsureWishes(db, s); err != nil {
		t.Fatal(err)
	}
	ws, _ := db.ListWishes(s.ID, s.Year)
	srs, _ := db.ListSeasonRiders(s.ID)
	at := map[int64]model.SeasonRider{}
	for _, sr := range srs {
		at[sr.ID] = sr
	}
	var lead *model.Wish
	for i, w := range ws {
		if at[w.RiderID].Team != team || w.OtherID != 0 && (at[w.OtherID].Team != team || w.OtherID == w.RiderID) {
			t.Fatalf("wish %+v isn't about two of %s's riders", w, team)
		}
		if lead == nil && (w.Kind == model.WishLead || w.Kind == model.WishRivalry) {
			lead = &ws[i]
		}
	}
	if lead == nil {
		t.Fatalf("no lead wish for %s (%d stars): %+v", team, stars[team], ws)
	}
	before := at[lead.RiderID].Morale
	if _, err := RespondWish(db, s, lead.ID, "promise"); err != nil {
		t.Fatal(err)
	}
	srs, _ = db.ListSeasonRiders(s.ID)
	var r model.SeasonRider
	for _, sr := range srs {
		if sr.ID == lead.RiderID {
			r = sr
		}
	}
	if r.Morale <= before {
		t.Errorf("a promise didn't lift %s (%.0f -> %.0f)", r.Name, before, r.Morale)
	}
	// He rides and finishes as the team's best: kept.
	e, _ := Event(db, s, lead.EventID)
	kind := model.ResultRace
	p := &Prepared{Season: s, Event: e, Riders: []model.Rider{r.Rider}}
	if e.Kind == model.EventStageRace {
		kind = model.ResultGC
		p.Stages = &service.StageRacePlan{}
	}
	results := []model.SeasonResult{{RiderID: r.ID, Team: team, Kind: kind, Position: 3}}
	m := r.Morale
	if _, err := settleWishes(db, p, srs, results); err != nil {
		t.Fatal(err)
	}
	for _, sr := range srs {
		if sr.ID == r.ID && sr.Morale < m+moraleLeadKept-0.01 {
			t.Errorf("kept promise: morale %.0f -> %.0f", m, sr.Morale)
		}
	}
	ws, _ = db.ListWishes(s.ID, s.Year)
	for _, w := range ws {
		if w.ID == lead.ID && w.Status != model.WishKept {
			t.Errorf("status %s, want kept", w.Status)
		}
	}
}

// Injuries: a rider who crashes out is out for a while, misses the races in
// that time and comes back below his best.
func TestInjuries(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	events, _ := db.ListSeasonEvents(s.ID, s.Year)
	e := events[0]
	srs, _ := db.ListSeasonRiders(s.ID)
	var mine model.SeasonRider
	for _, sr := range srs {
		if sr.Team == team {
			mine = sr
			break
		}
	}
	p := &Prepared{Season: s, Event: &e, crashes: map[int64]crash{mine.ID: {out: true, day: e.Start}}}
	news := applyInjuries(p, srs, s.Date, nil)
	var hurtR model.SeasonRider
	for _, sr := range srs {
		if sr.ID == mine.ID {
			hurtR = sr
		}
	}
	if hurtR.Injury == "" || !hurtR.InjuredUntil.After(e.Start) || len(news) == 0 {
		t.Fatalf("crashed out but not hurt: %+v, news %v", hurtR.Injury, news)
	}
	_ = db.SaveSeasonRiders(s.ID, srs)
	// He misses a race before he's back.
	for _, next := range events[1:] {
		if !next.Start.Before(hurtR.InjuredUntil) {
			break
		}
		sq, err := Squad(db, s, next.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range sq {
			if o.ID == mine.ID && o.Available {
				t.Errorf("%s available for %s while out until %s", o.Name, next.Name, hurtR.InjuredUntil.Format("2 Jan"))
			}
		}
		break
	}
	// Back, he's below his best; weeks later nearly at it.
	back := raceRider(hurtR, 0, hurtR.InjuredUntil)
	later := raceRider(hurtR, 0, hurtR.InjuredUntil.AddDate(0, 0, 60))
	if back.FTPWatts >= later.FTPWatts {
		t.Errorf("threshold back %d, two months later %d", back.FTPWatts, later.FTPWatts)
	}
}

// Training camps: an altitude camp lifts a rider at its race and keeps him
// out of races while he's away; AI teams send Grand Tour leaders; a recon
// improves his descending there.
func TestCamps(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	events, _ := db.ListSeasonEvents(s.ID, s.Year)
	var gt model.SeasonEvent
	for _, e := range events {
		if e.Category == model.CategoryGrandTour && e.Start.After(s.Date.AddDate(0, 2, 0)) {
			gt = e
			break
		}
	}
	if gt.ID == 0 {
		t.Skip("no Grand Tour far enough ahead")
	}
	srs, _ := db.ListSeasonRiders(s.ID)
	entries, _ := db.ListSeasonEntries(s.ID)
	inSquad := idSet(entries[gt.ID])
	var me model.SeasonRider
	for _, sr := range srs {
		// One of the team's riders already in the Grand Tour squad (the
		// squad may be full), else any of them.
		if sr.Team == team && (me.ID == 0 || inSquad[sr.ID] && !inSquad[me.ID]) {
			me = sr
		}
	}
	// Free him from anything around the Grand Tour, then plan it.
	_, plan, err := RiderPlan(db, s, me.ID)
	if err != nil {
		t.Fatal(err)
	}
	var keep []int64
	for _, p := range plan {
		if p.Planned && p.Event.End.Before(gt.Start.AddDate(0, 0, -45)) {
			keep = append(keep, p.Event.ID)
		}
	}
	if err := SetRiderPlan(db, s, me.ID, append(keep, gt.ID), nil); err != nil {
		t.Fatal(err)
	}
	formAt := func() float64 {
		_, plan, _ := RiderPlan(db, s, me.ID)
		for _, p := range plan {
			if p.Event.ID == gt.ID {
				return p.FormPct
			}
		}
		return 0
	}
	before := formAt()
	if err := SetCamp(db, s, me.ID, gt.ID, model.CampAltitude, true); err != nil {
		t.Fatal(err)
	}
	after := formAt()
	if after < before*1.01 {
		t.Errorf("form at %s %.1f%% -> %.1f%% after an altitude camp", gt.Name, before, after)
	}
	// A race during the camp can't take him.
	camps, _ := db.ListCamps(s.ID, s.Year)
	var mine model.Camp
	for _, c := range camps {
		if c.RiderID == me.ID {
			mine = c
		}
	}
	for _, e := range events {
		if !e.End.Before(mine.Start) && !e.Start.After(mine.End) {
			if err := SetRiderPlan(db, s, me.ID, []int64{gt.ID, e.ID}, nil); err == nil {
				t.Errorf("planned %s during his camp", e.Name)
			}
			break
		}
	}
	// AI teams' Grand Tour leaders go to altitude.
	if err := EnsureCamps(db, s); err != nil {
		t.Fatal(err)
	}
	camps, _ = db.ListCamps(s.ID, s.Year)
	ai := 0
	for _, c := range camps {
		if c.RiderID != me.ID && c.EventID == gt.ID {
			ai++
		}
	}
	if ai == 0 {
		t.Errorf("no AI team sent its leader to altitude before %s", gt.Name)
	}
	// A recon: better descending in that race.
	r := withRecon(me.Rider, []model.Camp{{Kind: model.CampRecon, EventID: gt.ID}}, gt.ID)
	if r.DescendingAbility <= me.DescendingAbility && me.DescendingAbility < 99 {
		t.Errorf("descending %d -> %d after a recon", me.DescendingAbility, r.DescendingAbility)
	}
	t.Logf("%s: form at %s %.1f%% -> %.1f%%; %d AI leaders at altitude", me.Name, gt.Name, before, after, ai)
}

func TestDevelopment(t *testing.T) {
	for _, c := range []struct {
		age, days, leads, tops int
		want                   float64
	}{
		{21, 0, 0, 0, 0.9},
		{21, 25, 0, 0, 1.0},
		{23, 50, 2, 1, 1.23},
		{23, 120, 9, 9, 1.4},
		{21, 90, 0, 0, 0.9}, // too heavy a programme at 21
		{24, 90, 0, 0, 1.1},
	} {
		if got := devFactor(c.age, c.days, c.leads, c.tops); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("devFactor(%d, %d, %d, %d) = %.3f, want %.3f", c.age, c.days, c.leads, c.tops, got, c.want)
		}
	}

	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	next, _ := NextEvent(db, s)
	auto, err := AutoPicks(db, s, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetPicks(db, s, next.ID, auto); err != nil {
		t.Fatal(err)
	}
	entries, _ := db.ListSeasonEntries(s.ID)
	in := idSet(entries[next.ID])
	srs, _ := db.ListSeasonRiders(s.ID)
	var out model.SeasonRider // one of ours not planned for it
	var lead int64            // and one who is, the last of the squad
	for _, sr := range srs {
		if sr.Team != team || sr.Retired {
			continue
		}
		if !in[sr.ID] {
			out = sr
		}
	}
	for _, id := range auto {
		if in[id] {
			lead = id
		}
	}
	if err := SetLead(db, s, out.ID, next.ID, true); err == nil {
		t.Errorf("%s leads a race he isn't planned for", out.Name)
	}
	if err := SetLead(db, s, lead, next.ID, true); err != nil {
		t.Fatal(err)
	}
	p, err := Prepare(db, s, next.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Lead != lead || p.Overrides() == nil {
		t.Fatalf("prepared lead %d, want %d", p.Lead, lead)
	}
	// The lead hook gives no other orders: a lead for a team not in the
	// race changes nothing.
	if p.Stages != nil {
		a := service.RunStageRace(p.Stages, 7, nil, nil)
		b := service.RunStageRace(p.Stages, 7, nil, leadChoice{team: "nobody", rider: 1})
		last := len(a.GC) - 1
		for i := range a.GC[last] {
			if a.GC[last][i] != b.GC[last][i] {
				t.Fatalf("a no-op lead changed the GC at %d", i)
			}
		}
	} else {
		base := p.OneDay
		base.Seed, base.ActionOverrides = 7, nil
		other := base
		other.ActionOverrides = leadChoice{team: "nobody", rider: 1}
		a, b := service.RunRace(base, nil), service.RunRace(other, nil)
		for i := range a {
			if a[i].RiderID != b[i].RiderID || a[i].FinishTimeSeconds != b[i].FinishTimeSeconds {
				t.Fatalf("a no-op lead changed the result at %d", i)
			}
		}
	}
	if err := Simulate(db, p, 1); err != nil {
		t.Fatal(err)
	}
	s, _ = db.GetSeason(s.ID)
	srs, _ = db.ListSeasonRiders(s.ID)
	devs, err := Developments(db, s, srs)
	if err != nil {
		t.Fatal(err)
	}
	for _, sr := range srs {
		if sr.ID == lead && sr.Age <= devMaxAge && devs[lead].Leads != 1 {
			t.Errorf("%s led once, development says %d", sr.Name, devs[lead].Leads)
		}
	}
	// Taking a rider out of a race drops his lead there.
	if next2, _ := NextEvent(db, s); next2 != nil {
		entries, _ = db.ListSeasonEntries(s.ID)
		if ids := entries[next2.ID]; len(ids) > 0 {
			var r int64
			for _, id := range ids {
				for _, sr := range srs {
					if sr.ID == id && sr.Team == team {
						r = id
					}
				}
			}
			if r != 0 {
				if err := SetLead(db, s, r, next2.ID, true); err != nil {
					t.Fatal(err)
				}
				_, plan, _ := RiderPlan(db, s, r)
				var keep []int64
				for _, pe := range plan {
					if pe.Planned && pe.Event.ID != next2.ID {
						keep = append(keep, pe.Event.ID)
					}
				}
				if err := SetRiderPlan(db, s, r, keep, nil); err != nil {
					t.Fatal(err)
				}
				if leads, _ := db.ListLeads(s.ID, s.Year); leads[next2.ID] != 0 {
					t.Errorf("lead kept after he was taken out of %s", next2.Name)
				}
			}
		}
	}
}

func TestChampionships(t *testing.T) {
	db := seededDB(t)
	team := someTeam(t, db)
	s, _ := New(db, team, "")
	events, _ := db.ListSeasonEvents(s.ID, s.Year)
	var nats, worlds *model.SeasonEvent
	for i, e := range events {
		switch e.Category {
		case model.CategoryNationals:
			nats = &events[i]
		case model.CategoryWorlds:
			worlds = &events[i]
		}
	}
	if nats == nil || worlds == nil {
		t.Fatalf("calendar lacks the championships (nationals %v, worlds %v)", nats, worlds)
	}
	entries, _ := db.ListSeasonEntries(s.ID)
	if len(entries[nats.ID]) > 0 || len(entries[worlds.ID]) > 0 {
		t.Errorf("teams planned riders for a championship")
	}
	srs, _ := db.ListSeasonRiders(s.ID)
	nat := map[int64]string{}
	for _, sr := range srs {
		nat[sr.ID] = nationOf(sr.Nationality)
	}

	p, err := Prepare(db, s, nats.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Nationals) < 15 {
		t.Fatalf("%d national championships", len(p.Nationals))
	}
	for _, nr := range p.Nationals {
		for _, r := range nr.Config.Riders {
			if nat[r.ID] != nr.Nation {
				t.Fatalf("%s (%s) in the %s championship", r.Name, nat[r.ID], nr.Nation)
			}
		}
	}
	start := time.Now()
	if err := Simulate(db, p, 1); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d national championships, %d riders, raced in %v", len(p.Nationals), len(p.Riders), time.Since(start).Round(time.Millisecond))
	titles, _ := Titles(db, s)
	if len(titles) != len(p.Nationals) {
		t.Errorf("%d national champions for %d races", len(titles), len(p.Nationals))
	}

	s, _ = db.GetSeason(s.ID)
	p, err = Prepare(db, s, worlds.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	squads := map[string]int{}
	for _, r := range p.Riders {
		if r.Team != NationName(nat[r.ID]) {
			t.Fatalf("%s races for %s at the Worlds", r.Name, r.Team)
		}
		squads[r.Team]++
	}
	for n, k := range squads {
		if k > 8 {
			t.Errorf("%s has %d riders at the Worlds", n, k)
		}
	}
	t.Logf("Worlds: %d riders from %d nations; Belgium %d, Italy %d, Slovenia %d", len(p.Riders), len(squads), squads["Belgium"], squads["Italy"], squads["Slovenia"])
	if err := Simulate(db, p, 1); err != nil {
		t.Fatal(err)
	}
	res, _ := db.ListSeasonResults(s.ID, s.Year, worlds.ID)
	for _, r := range res {
		if r.Position == 1 {
			for _, sr := range srs {
				if sr.ID == r.RiderID {
					t.Logf("world champion %s (%s, %s), %d points", sr.Name, NationName(sr.Nationality), r.Team, r.Points)
					if r.Team != sr.Team {
						t.Errorf("result team %s, his trade team %s", r.Team, sr.Team)
					}
				}
			}
		}
	}
	titles, _ = Titles(db, s)
	worldChamps := 0
	for _, v := range titles {
		if v == "World champion" {
			worldChamps++
		}
	}
	if worldChamps != 1 {
		t.Errorf("%d world champions", worldChamps)
	}
}
