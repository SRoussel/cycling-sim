package app

import (
	"fmt"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"cycling_sim/internal/director"
	"cycling_sim/internal/model"
	"cycling_sim/internal/season"
	"cycling_sim/internal/service"
	"cycling_sim/internal/simulation"
)

// Season mode for the frontend: one hub per season (calendar, objectives,
// standings, news), the squad for the next race, the roster, the transfer
// market and the year's end; races run simulated or live (the race screen,
// recorded into the season).

type SeasonInfo struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Team      string `json:"team"`
	Year      int    `json:"year"`
	StartYear int    `json:"startYear"`
	Phase     string `json:"phase"`
	Date      string `json:"date"`
	Budget    int    `json:"budget"`
	// Sponsor: the title sponsor's part of the budget; its contract runs
	// to the end of SponsorUntil.
	Sponsor      int `json:"sponsor"`
	SponsorUntil int `json:"sponsorUntil"`
}

type SeasonEventInfo struct {
	ID       int64    `json:"id"`
	Kind     string   `json:"kind"`
	RefID    int64    `json:"refId"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Start    string   `json:"start"`
	End      string   `json:"end"`
	Days     int      `json:"days"`
	Done     bool     `json:"done"`
	Podium   []string `json:"podium"`
	Mine     string   `json:"mine"`   // our best result ("3rd, Pedersen")
	Points   int      `json:"points"` // our points from it
	// Planned: the player has a race plan for it (or chose to leave it
	// to the team); Plannable: he may plan it (not a championship).
	Planned   bool `json:"planned"`
	Plannable bool `json:"plannable"`
}

type StandingRow struct {
	Pos     int    `json:"pos"`
	RiderID int64  `json:"riderId"`
	Name    string `json:"name"`
	Team    string `json:"team"`
	Points  int    `json:"points"`
	Wins    int    `json:"wins"`
	Mine    bool   `json:"mine"`
}

type ObjectiveInfo struct {
	Text    string `json:"text"`
	Kind    string `json:"kind"`
	Target  int    `json:"target"`
	Current int    `json:"current"`
	Met     bool   `json:"met"`
	Decided bool   `json:"decided"`
	Excused bool   `json:"excused"` // can't be met, not the team's fault (doesn't count)
	Sponsor bool   `json:"sponsor"` // the sponsor's goal (else the board's)
}

type NewsInfo struct {
	Date string `json:"date"`
	Text string `json:"text"`
	Mine bool   `json:"mine"`
}

type SeasonHub struct {
	Season        SeasonInfo        `json:"season"`
	Wages         int               `json:"wages"` // riders' and staff's salaries
	Staff         int               `json:"staff"` // staff's salaries
	NextCommitted int               `json:"nextCommitted"`
	OffersOut     int               `json:"offersOut"`  // salaries of the player's open offers (count against the budget)
	OffersOpen    int               `json:"offersOpen"` // riders with an open offer from the player
	Wishes        []WishInfo        `json:"wishes"`     // this year's riders' wishes, open ones first
	NextRiders    int               `json:"nextRiders"`
	Roster        int               `json:"roster"`
	Confidence    float64           `json:"confidence"`
	Objectives    []ObjectiveInfo   `json:"objectives"`
	Events        []SeasonEventInfo `json:"events"`
	Next          *SeasonEventInfo  `json:"next"`
	Riders        []StandingRow     `json:"riders"`
	Teams         []StandingRow     `json:"teams"`
	News          []NewsInfo        `json:"news"`
	YearOver      bool              `json:"yearOver"`
	// TransferOpen: other teams' riders may agree to join for next year
	// (from 1 August, the UCI transfer period; always in the off-season).
	TransferOpen bool `json:"transferOpen"`
	// ProjectedBudget: next year's budget if the board's confidence stays
	// where it is (the board sets it at the year's end).
	ProjectedBudget int `json:"projectedBudget"`
	// The sponsor's satisfaction with its goals (0-100), its money next year
	// as things stand, and whether it would leave (its contract ends this
	// year and it's unhappy).
	Satisfaction     float64 `json:"satisfaction"`
	ProjectedSponsor int     `json:"projectedSponsor"`
	SponsorLeaves    bool    `json:"sponsorLeaves"`
	// The manager: his reputation, how safe his job is this year (safe,
	// under pressure, at risk), whether he's been sacked, and the teams
	// offering him their job (in the off-season).
	Reputation  float64   `json:"reputation"`
	JobSecurity string    `json:"jobSecurity"`
	Sacked      bool      `json:"sacked"`
	Jobs        []JobInfo `json:"jobs"`
}

// JobInfo is a team offering the player its job.
type JobInfo struct {
	Team     string `json:"team"`
	Rank     int    `json:"rank"`     // its strength rank
	Budget   int    `json:"budget"`   // about what its budget would be
	Riders   int    `json:"riders"`   // under contract for the year
	Expected int    `json:"expected"` // the board's team-ranking target
}

type SeasonRiderInfo struct {
	RiderInfo
	Age         int      `json:"age"`
	Specialty   string   `json:"specialty"`
	WKg         float64  `json:"wkg"`
	SprintW     int      `json:"sprintW"`
	Value       float64  `json:"value"`
	Salary      int      `json:"salary"`
	ContractEnd int      `json:"contractEnd"`
	NextTeam    string   `json:"nextTeam"`
	NextSalary  int      `json:"nextSalary"`
	Morale      float64  `json:"morale"`
	Load        float64  `json:"load"`
	RaceDays    int      `json:"raceDays"`
	Points      int      `json:"points"`
	Wins        int      `json:"wins"`
	Programme   []string `json:"programme"` // events still to come he's planned for
	Ask         int      `json:"ask"`       // asking salary (renewal or signing)
	// Scouting (riders up to 25): the scout's grade of his potential and his
	// projected threshold W/kg at 26 with its range.
	Scout    string  `json:"scout"`
	PeakWKg  float64 `json:"peakWkg"`
	PeakLo   float64 `json:"peakLo"`
	PeakHi   float64 `json:"peakHi"`
	Prospect bool    `json:"prospect"` // an under-23 who turns pro next year
	// The transfer market (from 1 August): the open offers he's weighing,
	// the one he rates best first, and the day he decides.
	Offers   []MarketOffer `json:"offers"`
	DecideBy string        `json:"decideBy"`
	// Injury or illness keeping him out until InjuredUntil (empty: fit);
	// Detrain: how far below his best he is today (fraction of threshold).
	Injury       string  `json:"injury"`
	InjuredUntil string  `json:"injuredUntil"`
	Detrain      float64 `json:"detrain"`
	// Title: the jersey he wears ("World champion", "Belgian champion";
	// empty: none); Nation: his country's name.
	Title  string `json:"title"`
	Nation string `json:"nation"`
}

// MarketOffer is a team's open offer to a rider.
type MarketOffer struct {
	Team   string `json:"team"`
	Salary int    `json:"salary"`
	Years  int    `json:"years"`
	Mine   bool   `json:"mine"`
}

type SquadRider struct {
	SeasonRiderInfo
	Fit       float64 `json:"fit"`
	TeamRank  int     `json:"teamRank"`
	LoadPct   float64 `json:"loadPct"`
	FormPct   float64 `json:"formPct"`
	Planned   bool    `json:"planned"`
	Available bool    `json:"available"`
	Why       string  `json:"why"`
}

type SquadInfo struct {
	Event  SeasonEventInfo      `json:"event"`
	Size   int                  `json:"size"`
	Riders []SquadRider         `json:"riders"`
	Points []director.PlanPoint `json:"points"` // one-day races: the plan's decisive points
	Race   *RaceInfo            `json:"race"`   // one-day races: the race (for the race screen)
	// Championship: nations pick the riders (Planned: called up); simulated only.
	Championship bool `json:"championship"`
}

type OfferReply struct {
	OK      bool   `json:"ok"`      // he signed
	Pending bool   `json:"pending"` // the offer stands while he weighs rival offers
	Message string `json:"message"`
}

func seasonInfo(s *model.Season) SeasonInfo {
	return SeasonInfo{ID: s.ID, Name: s.Name, Team: s.Team, Year: s.Year, StartYear: s.StartYear, Phase: s.Phase,
		Date: s.Date.Format("2 Jan 2006"), Budget: s.Budget, Sponsor: s.Sponsor, SponsorUntil: s.SponsorUntil}
}

func (a *App) loadSeason(id int64) (*model.Season, error) {
	if a.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return a.db.GetSeason(id)
}

// ListSeasons returns the saved seasons, newest first.
func (a *App) ListSeasons() []SeasonInfo {
	out := []SeasonInfo{}
	if a.db == nil {
		return out
	}
	ss, _ := a.db.ListSeasons()
	for i := range ss {
		out = append(out, seasonInfo(&ss[i]))
	}
	return out
}

// GetTeamNames lists the teams a season can be started with (biggest
// squads first: WorldTeams, then ProTeams).
func (a *App) GetTeamNames() []string {
	out := []string{}
	if a.db == nil {
		return out
	}
	riders, _ := a.db.ListRiders()
	count := map[string]int{}
	for _, r := range riders {
		count[r.Team]++
	}
	for t, n := range count {
		if n >= 15 {
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

// NewSeason starts a season with a team.
func (a *App) NewSeason(team, name string) (SeasonInfo, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	if a.db == nil {
		return SeasonInfo{}, fmt.Errorf("no database")
	}
	s, err := season.New(a.db, team, name)
	if err != nil {
		return SeasonInfo{}, err
	}
	return seasonInfo(s), nil
}

// DeleteSeason removes a season.
func (a *App) DeleteSeason(id int64) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no database")
	}
	return a.db.DeleteSeason(id)
}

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

func seasonNames(srs []model.SeasonRider) map[int64]model.SeasonRider {
	m := make(map[int64]model.SeasonRider, len(srs))
	for _, sr := range srs {
		m[sr.ID] = sr
	}
	return m
}

func eventInfo(e model.SeasonEvent) SeasonEventInfo {
	return SeasonEventInfo{ID: e.ID, Kind: e.Kind, RefID: e.RefID, Name: e.Name, Category: e.Category,
		Start: e.Start.Format("2 Jan"), End: e.End.Format("2 Jan"), Days: e.Days(), Done: e.Done, Podium: []string{}}
}

// GetSeasonHub is everything the season's main screen shows.
func (a *App) GetSeasonHub(id int64) (SeasonHub, error) {
	// Load the season under the lock: two hubs opened at once would each
	// save the setup they did on a stale copy (a budget raise lost).
	a.seasonMu.Lock()
	s, err := a.loadSeason(id)
	if err != nil {
		a.seasonMu.Unlock()
		return SeasonHub{}, err
	}
	err = season.EnsureChampionships(a.db, s)
	if err == nil {
		err = season.EnsureCamps(a.db, s)
	}
	if err == nil {
		err = season.EnsureWishes(a.db, s)
	}
	if err == nil {
		err = season.EnsureStaff(a.db, s)
	}
	if err == nil {
		err = season.EnsureReputation(a.db, s)
	}
	if err == nil {
		err = season.EnsureWorld(a.db, s)
	}
	if err == nil {
		err = season.EnsureSponsor(a.db, s)
	}
	a.seasonMu.Unlock()
	if err != nil {
		return SeasonHub{}, err
	}
	srs, err := a.db.ListSeasonRiders(s.ID)
	if err != nil {
		return SeasonHub{}, err
	}
	byID := seasonNames(srs)
	hub := SeasonHub{Season: seasonInfo(s), Wages: season.WageBill(srs, s.Team), Objectives: []ObjectiveInfo{},
		Events: []SeasonEventInfo{}, Riders: []StandingRow{}, Teams: []StandingRow{}, News: []NewsInfo{}}
	hub.NextCommitted, hub.NextRiders = season.NextWageBill(srs, s.Team, s.Year)
	hub.Staff, _ = season.StaffBill(a.db, s)
	hub.Reputation, hub.Sacked, hub.Jobs = s.Reputation, s.Sacked, []JobInfo{}
	if s.Phase == model.PhaseOffseason {
		jobs, err := season.Jobs(a.db, s, srs)
		if err != nil {
			return hub, err
		}
		for _, j := range jobs {
			hub.Jobs = append(hub.Jobs, JobInfo{Team: j.Team, Rank: j.Rank, Budget: j.Budget, Riders: j.Riders, Expected: j.Expected})
		}
	}
	hub.Wages += hub.Staff
	hub.NextCommitted += hub.Staff
	if offers, err := a.db.ListOffers(s.ID); err == nil {
		for _, o := range offers {
			if o.Team == s.Team {
				hub.OffersOut += o.Salary
				hub.OffersOpen++
			}
		}
	}
	hub.Wishes = a.wishInfos(s, srs)
	hub.TransferOpen = s.Phase == model.PhaseOffseason || !s.Date.Before(season.TransferOpens(s.Year))
	for _, sr := range srs {
		if sr.Team == s.Team && !sr.Retired {
			hub.Roster++
		}
	}
	if s.Phase == model.PhaseRacing {
		ps, err := season.ObjectivesProgress(a.db, s)
		if err != nil {
			return hub, err
		}
		for _, p := range ps {
			hub.Objectives = append(hub.Objectives, ObjectiveInfo{Text: p.Text, Kind: p.Kind, Target: p.Target, Current: p.Current,
				Met: p.Met, Decided: p.Decided, Excused: p.Excused, Sponsor: p.Sponsor})
		}
		hub.Confidence = season.BoardConfidence(ps)
		hub.Satisfaction = season.SponsorSatisfaction(ps)
		hub.ProjectedBudget, hub.ProjectedSponsor, hub.SponsorLeaves = season.ProjectedBudget(s, hub.Confidence, hub.Satisfaction)
		if hub.JobSecurity, err = season.JobSecurity(a.db, s, hub.Confidence); err != nil {
			return hub, err
		}
	}
	// In the off-season the calendar is the year just raced (the next one
	// is drawn up when the year starts).
	shownYear := s.Year
	if s.Phase == model.PhaseOffseason {
		shownYear--
	}
	events, _ := a.db.ListSeasonEvents(s.ID, shownYear)
	results, _ := a.db.ListSeasonResults(s.ID, shownYear, 0)
	byEvent := map[int64][]model.SeasonResult{}
	for _, r := range results {
		byEvent[r.EventID] = append(byEvent[r.EventID], r)
	}
	planned, _ := a.db.ListRacePlans(s.ID, shownYear)
	for _, e := range events {
		info := eventInfo(e)
		info.Planned, info.Plannable = planned[e.ID], !e.Done && !season.Championship(e) && s.Phase == model.PhaseRacing
		var best *model.SeasonResult
		for i, r := range byEvent[e.ID] {
			final := r.Kind == model.ResultRace || r.Kind == model.ResultGC
			if final && r.Position <= 3 {
				info.Podium = append(info.Podium, byID[r.RiderID].Name)
			}
			if r.Team == s.Team {
				info.Points += r.Points
				if final && (best == nil || r.Position < best.Position) {
					best = &byEvent[e.ID][i]
				}
			}
		}
		if best != nil {
			info.Mine = fmt.Sprintf("%s, %s", ordinal(best.Position), byID[best.RiderID].Name)
		}
		hub.Events = append(hub.Events, info)
		if !e.Done && hub.Next == nil && s.Phase == model.PhaseRacing {
			next := info
			hub.Next = &next
		}
	}
	hub.YearOver = s.Phase == model.PhaseRacing && hub.Next == nil
	year := s.Year
	if s.Phase == model.PhaseOffseason {
		year-- // the standings of the year just raced
	}
	riders, teams, _ := season.Standings(a.db, s, year)
	for i, r := range riders {
		if i < 20 || r.Team == s.Team && i < 100 {
			hub.Riders = append(hub.Riders, StandingRow{Pos: i + 1, RiderID: r.RiderID, Name: byID[r.RiderID].Name, Team: r.Team, Points: r.Points, Wins: r.Wins, Mine: r.Team == s.Team})
		}
	}
	for i, t := range teams {
		hub.Teams = append(hub.Teams, StandingRow{Pos: i + 1, Team: t.Team, Points: t.Points, Wins: t.Wins, Mine: t.Team == s.Team})
	}
	news, _ := a.db.ListNews(s.ID, 25)
	for _, n := range news {
		hub.News = append(hub.News, NewsInfo{Date: n.Date.Format("2 Jan 2006"), Text: n.Text, Mine: n.Mine})
	}
	return hub, nil
}

// seasonRiderInfos describes riders with their season's points and
// programme; values rate them against the active field.
func (a *App) seasonRiderInfos(s *model.Season, srs []model.SeasonRider, pick func(model.SeasonRider) bool) []SeasonRiderInfo {
	var active []model.Rider
	for _, sr := range srs {
		if !sr.Retired && sr.Team != "" {
			active = append(active, sr.Rider)
		}
	}
	values := season.Values(a.db, active)
	ranks := season.TeamRanks(active, values)
	levels := season.PeakLevels(srs)
	offers, _ := a.db.ListOffers(s.ID)
	byRider := map[int64][]model.Offer{}
	for _, o := range offers {
		byRider[o.RiderID] = append(byRider[o.RiderID], o)
	}
	year := s.Year
	if s.Phase == model.PhaseOffseason {
		year--
	}
	standings, _, _ := season.Standings(a.db, s, year)
	pts := map[int64]season.Standing{}
	for _, r := range standings {
		pts[r.RiderID] = r
	}
	events, _ := a.db.ListSeasonEvents(s.ID, s.Year)
	entries, _ := a.db.ListSeasonEntries(s.ID)
	programme := map[int64][]string{}
	for _, e := range events {
		if e.Done {
			continue
		}
		for _, id := range entries[e.ID] {
			programme[id] = append(programme[id], e.Name)
		}
	}
	// Riders outside the field (free agents, prospects) are valued against
	// it all at once.
	var outside []model.Rider
	for _, sr := range srs {
		if _, ok := values[sr.ID]; !ok && pick(sr) {
			outside = append(outside, sr.Rider)
		}
	}
	if len(outside) > 0 {
		for id, v := range season.Values(a.db, append(append([]model.Rider{}, active...), outside...)) {
			if _, ok := values[id]; !ok {
				values[id] = v
			}
		}
	}
	titles, _ := season.Titles(a.db, s)
	out := []SeasonRiderInfo{}
	for _, sr := range srs {
		if !pick(sr) {
			continue
		}
		v := values[sr.ID]
		r := sr.Rider
		info := SeasonRiderInfo{
			RiderInfo: riderToInfo(r), Age: r.Age, Specialty: simulation.SpecialtyName(&r), WKg: float64(r.FTPWatts) / r.WeightKg,
			SprintW: r.MaxSprintWatts, Value: v, Salary: sr.Salary, ContractEnd: sr.ContractEnd, NextTeam: sr.NextTeam,
			NextSalary: sr.NextSalary, Morale: sr.Morale, Load: sr.Load, RaceDays: sr.RaceDays,
			Points: pts[sr.ID].Points, Wins: pts[sr.ID].Wins, Programme: programme[sr.ID],
			Ask: season.Ask(s, sr, v, ranks), Offers: []MarketOffer{},
			Title: titles[sr.ID], Nation: season.NationName(sr.Nationality),
		}
		if os := byRider[sr.ID]; len(os) > 0 {
			season.SortOffers(sr, os, ranks)
			for _, o := range os {
				info.Offers = append(info.Offers, MarketOffer{Team: o.Team, Salary: o.Salary, Years: o.Years, Mine: o.Team == s.Team})
			}
			info.DecideBy = os[0].DecideBy.Format("2006-01-02")
		}
		if info.Programme == nil {
			info.Programme = []string{}
		}
		if season.Unavailable(sr, s.Date) {
			info.Injury, info.InjuredUntil = sr.Injury, sr.InjuredUntil.Format("2006-01-02")
		}
		info.Detrain = season.DetrainAt(sr, s.Date)
		sc := season.Scout(s, sr, levels)
		info.Scout, info.PeakWKg, info.PeakLo, info.PeakHi, info.Prospect = sc.Grade, sc.PeakWKg, sc.PeakLo, sc.PeakHi, sr.Prospect
		out = append(out, info)
	}
	return out
}

// GetSeasonRoster is the player's riders.
func (a *App) GetSeasonRoster(id int64) ([]SeasonRiderInfo, error) {
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	srs, err := a.db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	out := a.seasonRiderInfos(s, srs, func(sr model.SeasonRider) bool { return sr.Team == s.Team && !sr.Retired })
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	return out, nil
}

// GetSeasonMarket lists riders the player can sign: in the racing season,
// other teams' riders whose contracts end this year (they join next year);
// in the off-season, the free agents (they join now).
func (a *App) GetSeasonMarket(id int64) ([]SeasonRiderInfo, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	// The AI teams renew before anyone can approach their riders, and
	// approach the best prospects when the transfer period opens.
	if err := season.EnsureRenewals(a.db, s); err != nil {
		return nil, err
	}
	if err := season.EnsurePool(a.db, s); err != nil {
		return nil, err
	}
	if err := season.EnsureProspects(a.db, s); err != nil {
		return nil, err
	}
	if err := season.UpdateMarket(a.db, s); err != nil {
		return nil, err
	}
	srs, err := a.db.ListSeasonRiders(s.ID)
	if err != nil {
		return nil, err
	}
	out := a.seasonRiderInfos(s, srs, func(sr model.SeasonRider) bool {
		if sr.Retired || sr.Team == s.Team || sr.NextTeam != "" {
			return false
		}
		if s.Phase == model.PhaseOffseason {
			return sr.FreeAgent()
		}
		return sr.Prospect || sr.Team != "" && sr.ContractEnd <= s.Year
	})
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	// The 150 most valued riders, and every prospect.
	var kept []SeasonRiderInfo
	n := 0
	for _, r := range out {
		if r.Prospect || n < 150 {
			kept = append(kept, r)
		}
		if !r.Prospect {
			n++
		}
	}
	if kept == nil {
		kept = []SeasonRiderInfo{}
	}
	return kept, nil
}

// OfferContract offers a rider a contract (salary in thousand euro a year).
func (a *App) OfferContract(id, riderID int64, salary, years int) (OfferReply, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return OfferReply{}, err
	}
	res, err := season.Offer(a.db, s, riderID, salary, years)
	return OfferReply{OK: res.Signed, Pending: res.Pending, Message: res.Message}, err
}

// WithdrawOffer takes back the player's open offer to a rider.
func (a *App) WithdrawOffer(id, riderID int64) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return err
	}
	return season.Withdraw(a.db, s, riderID)
}

// AutoRenewContracts renews the player's expiring contracts (best riders
// first) up to 26 riders for next year, as far as the budget goes.
func (a *App) AutoRenewContracts(id int64) ([]string, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	out, err := season.AutoRenew(a.db, s, 26)
	if out == nil {
		out = []string{}
	}
	return out, err
}

// GetSeasonSquad is the player's choice of riders for an event.
func (a *App) GetSeasonSquad(id, eventID int64) (SquadInfo, error) {
	s, err := a.loadSeason(id)
	if err != nil {
		return SquadInfo{}, err
	}
	return a.squadInfo(s, eventID)
}

func (a *App) squadInfo(s *model.Season, eventID int64) (SquadInfo, error) {
	e, err := season.Event(a.db, s, eventID)
	if err != nil {
		return SquadInfo{}, err
	}
	opts, err := season.Squad(a.db, s, eventID)
	if err != nil {
		return SquadInfo{}, err
	}
	srs, _ := a.db.ListSeasonRiders(s.ID)
	infos := a.seasonRiderInfos(s, srs, func(sr model.SeasonRider) bool { return sr.Team == s.Team && !sr.Retired })
	byID := map[int64]SeasonRiderInfo{}
	for _, in := range infos {
		byID[in.ID] = in
	}
	out := SquadInfo{Event: eventInfo(*e), Size: season.SquadSize(e), Riders: []SquadRider{}, Points: []director.PlanPoint{},
		Championship: season.Championship(*e)}
	for _, o := range opts {
		out.Riders = append(out.Riders, SquadRider{SeasonRiderInfo: byID[o.ID], Fit: o.Fit, TeamRank: o.TeamRank,
			LoadPct: o.LoadPct, FormPct: o.FormPct, Planned: o.Planned, Available: o.Available, Why: o.Why})
	}
	if e.Kind == model.EventOneDay {
		race, err := a.db.GetRace(e.RefID)
		if err == nil {
			if course, err := a.db.GetCourse(race.CourseID); err == nil {
				out.Points = director.PlanPoints(simulation.BuildRouteProfile(course))
				if out.Points == nil {
					out.Points = []director.PlanPoint{}
				}
			}
			for _, ri := range a.GetRaces() {
				if ri.ID == race.ID {
					r := ri
					out.Race = &r
				}
			}
		}
	}
	return out, nil
}

// SetSeasonSquad saves the player's squad for an event.
func (a *App) SetSeasonSquad(id, eventID int64, riderIDs []int64) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return err
	}
	return season.SetPicks(a.db, s, eventID, riderIDs)
}

// SimulateSeasonEvent races the next event without the player (his squad as
// planned) and records it. Returns the event with its result.
func (a *App) SimulateSeasonEvent(id, eventID int64) (SeasonEventInfo, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return SeasonEventInfo{}, err
	}
	if err := a.checkNext(s, eventID); err != nil {
		return SeasonEventInfo{}, err
	}
	p, err := season.Prepare(a.db, s, eventID, nil)
	if err != nil {
		return SeasonEventInfo{}, err
	}
	if err := season.Simulate(a.db, p, 0); err != nil {
		return SeasonEventInfo{}, err
	}
	hub, err := a.GetSeasonHub(id)
	if err != nil {
		return SeasonEventInfo{}, err
	}
	for _, e := range hub.Events {
		if e.ID == eventID {
			return e, nil
		}
	}
	return SeasonEventInfo{}, nil
}

// checkNext: events are raced in calendar order.
func (a *App) checkNext(s *model.Season, eventID int64) error {
	if s.Phase != model.PhaseRacing {
		return fmt.Errorf("the season is in its off-season")
	}
	next, err := season.NextEvent(a.db, s)
	if err != nil {
		return err
	}
	if next == nil || next.ID != eventID {
		return fmt.Errorf("that isn't the next race")
	}
	return nil
}

// StartSeasonRace races a one-day event live: the race screen with the
// player's squad, recorded into the season when it finishes.
func (a *App) StartSeasonRace(id, eventID int64, plan RacePlan) (InteractiveSessionInfo, error) {
	a.seasonMu.Lock()
	s, err := a.loadSeason(id)
	if err == nil {
		err = a.checkNext(s, eventID)
	}
	var p *season.Prepared
	if err == nil {
		p, err = season.Prepare(a.db, s, eventID, nil)
	}
	a.seasonMu.Unlock()
	if err != nil {
		return InteractiveSessionInfo{}, err
	}
	if p.Stages != nil {
		return InteractiveSessionInfo{}, fmt.Errorf("%s is a stage race", p.Event.Name)
	}
	if season.Championship(*p.Event) {
		return InteractiveSessionInfo{}, fmt.Errorf("the nations race %s: simulate it", p.Event.Name)
	}
	cfg := p.OneDay
	sess := newInteractiveSession(s.Team)
	sess.lead = p.Lead
	sess.SetPlan(plan, director.PlanPoints(simulation.BuildRouteProfile(cfg.Course)))
	a.putSession(sess)
	cfg.ActionOverrides = sess
	allInfos, teamInfos := splitTeam(cfg.Riders, s.Team)
	raceID := cfg.Race.ID
	go func() {
		defer a.deleteSession(sess.id)
		if a.ctx == nil {
			return
		}
		results := simulation.SimulateRoadRaceWithProgress(cfg, a.makeRaceProgressCallback(raceID, sess))
		if sess.IsStopped() {
			return
		}
		a.seasonMu.Lock()
		err := season.RecordOneDay(a.db, p, results)
		a.seasonMu.Unlock()
		if err != nil {
			runtime.LogErrorf(a.ctx, "recording %s: %v", p.Event.Name, err)
		}
		goal, breakMade := sess.Goal()
		runtime.EventsEmit(a.ctx, "interactive_simulation_complete", InteractiveComplete{SessionID: sess.id, RaceID: raceID, Goal: goal, BreakMade: breakMade})
	}()
	return InteractiveSessionInfo{SessionID: sess.id, RaceID: raceID, ControlledTeam: s.Team, AllRiders: allInfos, TeamRiders: teamInfos}, nil
}

// StartSeasonStageRace races a stage race live, recorded into the season.
func (a *App) StartSeasonStageRace(id, eventID int64) (InteractiveSessionInfo, error) {
	a.seasonMu.Lock()
	s, err := a.loadSeason(id)
	if err == nil {
		err = a.checkNext(s, eventID)
	}
	var p *season.Prepared
	if err == nil {
		p, err = season.Prepare(a.db, s, eventID, nil)
	}
	a.seasonMu.Unlock()
	if err != nil {
		return InteractiveSessionInfo{}, err
	}
	if p.Stages == nil {
		return InteractiveSessionInfo{}, fmt.Errorf("%s is a one-day race", p.Event.Name)
	}
	plan := p.Stages
	sess := newInteractiveSession(s.Team)
	sess.lead = p.Lead
	a.putSession(sess)
	allInfos, teamInfos := splitTeam(plan.Riders, s.Team)
	srID := plan.StageRace.ID
	go func() {
		defer a.deleteSession(sess.id)
		if a.ctx == nil {
			return
		}
		progress := a.makeStageRaceProgressCallback(srID, len(plan.Stages), sess)
		out := service.RunStageRace(plan, 0, progress, sess)
		if sess.IsStopped() {
			return
		}
		a.seasonMu.Lock()
		err := season.RecordStageRace(a.db, p, out)
		a.seasonMu.Unlock()
		if err != nil {
			runtime.LogErrorf(a.ctx, "recording %s: %v", p.Event.Name, err)
		}
		runtime.EventsEmit(a.ctx, "interactive_stage_race_complete", InteractiveComplete{SessionID: sess.id, StageRaceID: srID, Goal: sess.GCGoal()})
	}()
	return InteractiveSessionInfo{SessionID: sess.id, StageRaceID: srID, ControlledTeam: s.Team, AllRiders: allInfos, TeamRiders: teamInfos}, nil
}

// SeasonResultRow is one line of an event's results.
type SeasonResultRow struct {
	Kind     string  `json:"kind"`
	Stage    int     `json:"stage"`
	Position int     `json:"position"`
	RiderID  int64   `json:"riderId"`
	Name     string  `json:"name"`
	Team     string  `json:"team"`
	Gap      float64 `json:"gap"`
	Points   int     `json:"points"`
	Mine     bool    `json:"mine"`
}

// GetSeasonEventResults lists an event's results: the race (one-day) or the
// final GC and each stage's top 10 (stage races), our riders always.
func (a *App) GetSeasonEventResults(id, eventID int64) ([]SeasonResultRow, error) {
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	srs, _ := a.db.ListSeasonRiders(s.ID)
	byID := seasonNames(srs)
	year := s.Year
	events, _ := a.db.ListSeasonEvents(s.ID, year)
	found := false
	for _, e := range events {
		found = found || e.ID == eventID
	}
	if !found {
		year--
	}
	rs, err := a.db.ListSeasonResults(s.ID, year, eventID)
	if err != nil {
		return nil, err
	}
	out := []SeasonResultRow{}
	for _, r := range rs {
		mine := r.Team == s.Team
		limit := 30
		if r.Kind == model.ResultStage {
			limit = 10
		}
		if r.Position > limit && !mine {
			continue
		}
		out = append(out, SeasonResultRow{Kind: r.Kind, Stage: r.Stage, Position: r.Position, RiderID: r.RiderID,
			Name: byID[r.RiderID].Name, Team: r.Team, Gap: r.GapS, Points: r.Points, Mine: mine})
	}
	return out, nil
}

// GetSeasonRaceResults is a season one-day race's result in the race
// screen's shape.
func (a *App) GetSeasonRaceResults(id, eventID int64) (RaceResults, error) {
	rows, err := a.GetSeasonEventResults(id, eventID)
	if err != nil {
		return RaceResults{}, err
	}
	s, _ := a.loadSeason(id)
	e, _ := season.Event(a.db, s, eventID)
	out := RaceResults{Results: []SimulationResult{}}
	if e != nil {
		out.RaceID, out.RaceName = e.RefID, e.Name
	}
	for _, r := range rows {
		if r.Kind == model.ResultRace {
			out.Results = append(out.Results, SimulationResult{Position: r.Position, RiderID: r.RiderID, RiderName: r.Name, Team: r.Team, Gap: r.Gap})
		}
	}
	return out, nil
}

// EndSeasonYear closes the year: the board's verdict, contracts, ageing,
// retirements, new riders; the transfer window opens.
func (a *App) EndSeasonYear(id int64) ([]NewsInfo, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	news, err := season.EndYear(a.db, s)
	return newsInfos(news), err
}

// StartSeasonYear closes the transfer window and starts the next year.
func (a *App) StartSeasonYear(id int64) ([]NewsInfo, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	news, err := season.StartYear(a.db, s)
	return newsInfos(news), err
}

func newsInfos(items []model.NewsItem) []NewsInfo {
	out := []NewsInfo{}
	for _, n := range items {
		if strings.TrimSpace(n.Text) != "" {
			out = append(out, NewsInfo{Date: n.Date.Format("2 Jan 2006"), Text: n.Text, Mine: n.Mine})
		}
	}
	return out
}

// RiderPlanInfo is one of the player's riders' races to come: which he
// rides and which he peaks for.
type RiderPlanInfo struct {
	RiderID   int64           `json:"riderId"`
	Name      string          `json:"name"`
	Specialty string          `json:"specialty"`
	MaxPeaks  int             `json:"maxPeaks"`
	Events    []PlanEventInfo `json:"events"`
	// Young riders (25 or under): the year's racing so far and the share of
	// a normal year's growth it gives (nil: he no longer grows).
	Development *DevelopmentInfo `json:"development"`
}

type DevelopmentInfo struct {
	Age      int     `json:"age"`
	RaceDays int     `json:"raceDays"`
	Leads    int     `json:"leads"`
	Top10s   int     `json:"top10s"`
	Factor   float64 `json:"factor"`
}

type PlanEventInfo struct {
	Event   SeasonEventInfo `json:"event"`
	Planned bool            `json:"planned"`
	Peak    bool            `json:"peak"`
	FormPct float64         `json:"formPct"`
	Squad   int             `json:"squad"`
	Size    int             `json:"size"`
	// Training camps before it, and the camp he's at during it (empty: none).
	Altitude bool   `json:"altitude"`
	Recon    bool   `json:"recon"`
	Away     string `json:"away"`
	// Lead: he leads the team there; LeadBy: the teammate who does.
	Lead   bool   `json:"lead"`
	LeadBy string `json:"leadBy"`
	// Championship: his nation picks the riders.
	Championship bool `json:"championship"`
}

// GetRiderPlan returns a rider's plan for the rest of the year.
func (a *App) GetRiderPlan(id, riderID int64) (RiderPlanInfo, error) {
	s, err := a.loadSeason(id)
	if err != nil {
		return RiderPlanInfo{}, err
	}
	sr, plan, err := season.RiderPlan(a.db, s, riderID)
	if err != nil {
		return RiderPlanInfo{}, err
	}
	out := RiderPlanInfo{RiderID: sr.ID, Name: sr.Name, Specialty: simulation.SpecialtyName(&sr.Rider),
		MaxPeaks: model.MaxPeaks, Events: []PlanEventInfo{}}
	for _, p := range plan {
		out.Events = append(out.Events, PlanEventInfo{Event: eventInfo(p.Event), Planned: p.Planned, Peak: p.Peak,
			FormPct: p.FormPct, Squad: p.Squad, Size: p.Size, Altitude: p.Altitude, Recon: p.Recon, Away: p.Away,
			Lead: p.Lead, LeadBy: p.LeadBy, Championship: p.Championship})
	}
	devs, err := season.Developments(a.db, s, []model.SeasonRider{*sr})
	if err != nil {
		return RiderPlanInfo{}, err
	}
	if d, ok := devs[sr.ID]; ok && sr.Age < 25 {
		out.Development = &DevelopmentInfo{Age: sr.Age, RaceDays: d.RaceDays, Leads: d.Leads, Top10s: d.Top10s, Factor: d.Factor}
	}
	return out, nil
}

// SetRiderCamp sends a rider to a training camp (kind "altitude" or
// "recon") before an event, or calls it off.
func (a *App) SetRiderCamp(id, riderID, eventID int64, kind string, on bool) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return err
	}
	return season.SetCamp(a.db, s, riderID, eventID, kind, on)
}

// SetRiderLead makes a rider the team's leader in a race he's planned for,
// or calls it off.
func (a *App) SetRiderLead(id, riderID, eventID int64, on bool) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return err
	}
	return season.SetLead(a.db, s, riderID, eventID, on)
}

// SetRiderPlan sets which races to come a rider rides and peaks for (no
// peaks: his specialty's).
func (a *App) SetRiderPlan(id, riderID int64, planned, peaks []int64) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return err
	}
	return season.SetRiderPlan(a.db, s, riderID, planned, peaks)
}

// StaffInfo is a staff member (the player's, or a candidate).
type StaffInfo struct {
	Name        string `json:"name"`
	Nationality string `json:"nationality"`
	Rating      int    `json:"rating"`
	Salary      int    `json:"salary"`
	Hired       int    `json:"hired"`
}

// StaffRole is one role: who holds it, what he does for the team, and who
// could take it.
type StaffRole struct {
	Role       string      `json:"role"`
	Title      string      `json:"title"`
	Current    StaffInfo   `json:"current"`
	Effect     string      `json:"effect"`  // what the current one does, against an average team's
	Changed    bool        `json:"changed"` // already changed this year
	Candidates []StaffInfo `json:"candidates"`
}

func staffInfo(st model.Staff) StaffInfo {
	return StaffInfo{Name: st.Name, Nationality: st.Nationality, Rating: st.Rating, Salary: st.Salary, Hired: st.Hired}
}

// GetSeasonStaff is the player's staff and the candidates for each role.
func (a *App) GetSeasonStaff(id int64) ([]StaffRole, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	if err := season.EnsureStaff(a.db, s); err != nil {
		return nil, err
	}
	staff, err := a.db.ListStaff(s.ID)
	if err != nil {
		return nil, err
	}
	out := []StaffRole{}
	for _, role := range season.StaffRoles {
		cands, err := season.StaffCandidates(a.db, s, role)
		if err != nil {
			return nil, err
		}
		st := staff[role]
		r := StaffRole{Role: role, Title: season.StaffName(role), Current: staffInfo(st), Effect: season.StaffEffect(role, st.Rating),
			Changed: st.Hired == s.Year, Candidates: []StaffInfo{}}
		for _, c := range cands {
			r.Candidates = append(r.Candidates, staffInfo(c))
		}
		out = append(out, r)
	}
	return out, nil
}

// HireSeasonStaff takes on a candidate; returns why not, if not ("" when hired).
func (a *App) HireSeasonStaff(id int64, role, name string) (string, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return "", err
	}
	return season.HireStaff(a.db, s, role, name)
}

// AcceptSeasonJob moves the player to a team that offered him its job.
func (a *App) AcceptSeasonJob(id int64, team string) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return err
	}
	return season.AcceptJob(a.db, s, team)
}

// ManagerRow is who runs a team: its manager (the player's team: him) and
// its staff's average rating.
type ManagerRow struct {
	Team       string  `json:"team"`
	Name       string  `json:"name"` // "" while the job is vacant
	Since      int     `json:"since"`
	Reputation float64 `json:"reputation"`
	Staff      int     `json:"staff"`
	Player     bool    `json:"player"`
}

// GetSeasonManagers lists every team's manager, by strength.
func (a *App) GetSeasonManagers(id int64) ([]ManagerRow, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return nil, err
	}
	if err := season.EnsureWorld(a.db, s); err != nil {
		return nil, err
	}
	ms, err := season.Managers(a.db, s)
	if err != nil {
		return nil, err
	}
	out := []ManagerRow{}
	for _, m := range ms {
		out = append(out, ManagerRow{Team: m.Team, Name: m.Name, Since: m.Since, Reputation: m.Reputation, Staff: m.Staff, Player: m.Player})
	}
	return out, nil
}

// RacePlanInfo is the player's plan for one of his races to come, with
// what it can be made of: his riders there and the route's decisive points.
type RacePlanInfo struct {
	EventID  int64                `json:"eventId"`
	Name     string               `json:"name"`
	Kind     string               `json:"kind"`
	Set      bool                 `json:"set"` // a plan was made (or left to the team)
	LeaderID int64                `json:"leaderId"`
	Aim      string               `json:"aim"`
	Break    string               `json:"break"`
	HardOn   []string             `json:"hardOn"`
	AttackOn string               `json:"attackOn"`
	Points   []director.PlanPoint `json:"points"`
	Riders   []SquadRider         `json:"riders"` // his riders planned for it
	Summary  string               `json:"summary"`
}

// GetSeasonRacePlan returns the plan for one of the player's races.
func (a *App) GetSeasonRacePlan(id, eventID int64) (RacePlanInfo, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return RacePlanInfo{}, err
	}
	e, err := season.Event(a.db, s, eventID)
	if err != nil {
		return RacePlanInfo{}, err
	}
	out := RacePlanInfo{EventID: e.ID, Name: e.Name, Kind: string(e.Kind), Aim: season.PlanAuto, Break: season.PlanAuto,
		HardOn: []string{}, Points: []director.PlanPoint{}, Riders: []SquadRider{}}
	plan, err := season.RacePlanOf(a.db, s, eventID)
	if err != nil {
		return out, err
	}
	if plan != nil {
		out.Set, out.Aim, out.Break, out.AttackOn = true, plan.Aim, plan.Break, plan.AttackOn
		out.HardOn = append(out.HardOn, plan.HardOn...)
	}
	leads, err := a.db.ListLeads(s.ID, s.Year)
	if err != nil {
		return out, err
	}
	out.LeaderID = leads[eventID]
	if pts, err := season.PlanPoints(a.db, e); err == nil && pts != nil {
		out.Points = pts
	}
	sq, err := a.squadInfo(s, eventID)
	if err != nil {
		return out, err
	}
	for _, r := range sq.Riders {
		if r.Planned {
			out.Riders = append(out.Riders, r)
		}
	}
	out.Summary = season.PlanSummary(plan, out.Points)
	return out, nil
}

// RacePlanInput is a plan the player sets (leaderId 0: the team decides).
type RacePlanInput struct {
	LeaderID int64    `json:"leaderId"`
	Aim      string   `json:"aim"`
	Break    string   `json:"break"`
	HardOn   []string `json:"hardOn"`
	AttackOn string   `json:"attackOn"`
}

// SetSeasonRacePlan saves the player's plan for one of his races (and its
// leader, as the programme's).
func (a *App) SetSeasonRacePlan(id, eventID int64, in RacePlanInput) error {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return err
	}
	leads, err := a.db.ListLeads(s.ID, s.Year)
	if err != nil {
		return err
	}
	if cur := leads[eventID]; in.LeaderID != cur {
		if in.LeaderID == 0 {
			err = season.SetLead(a.db, s, cur, eventID, false)
		} else {
			err = season.SetLead(a.db, s, in.LeaderID, eventID, true)
		}
		if err != nil {
			return err
		}
	}
	return season.SetRacePlan(a.db, s, model.RacePlan{EventID: eventID, Aim: in.Aim, Break: in.Break, HardOn: in.HardOn, AttackOn: in.AttackOn})
}
