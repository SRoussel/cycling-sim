package model

import "time"

// Season is one save game: the player's team and a year of racing. A season
// keeps its own copy of every rider (SeasonRider), so ageing, transfers and
// form never touch the reference riders table.
type Season struct {
	ID        int64
	Name      string
	Team      string // the player's team
	Year      int    // the year being raced
	StartYear int
	Date      time.Time // the season's current date (after the last event)
	Phase     string    // PhaseRacing, or PhaseOffseason between years
	Budget    int       // the player's team's wage budget for the year (thousand euro)
	// RenewedYear: the year whose expiring contracts the AI teams have
	// already renewed (they do it at the start of the year).
	RenewedYear int
	// ProspectsYear: the year whose prospects the AI teams have already
	// approached (they do it when the transfer period opens).
	ProspectsYear int
	// MarketYear: the year whose transfer market has opened (from 1 August
	// AI teams make offers for riders whose contracts end).
	MarketYear int
	// WishesYear: the year whose riders' wishes have been drawn.
	WishesYear int
	// CampsYear: the year AI teams' training camps have been planned for.
	CampsYear int
	// Sponsor: the title sponsor's share of the budget (thousand euro); its
	// contract runs to the end of SponsorUntil.
	Sponsor      int
	SponsorUntil int
	// Reputation (0-100): the player's standing as a manager, which decides
	// which teams want him; Sacked: the board has sacked him and he must
	// take one of the jobs offered before the next year starts.
	Reputation float64
	Sacked     bool
}

// Wish kinds: what one of the player's riders asks for.
const (
	WishLead    = "lead"    // to lead the team at an event
	WishRide    = "ride"    // to ride an event (his home race)
	WishRivalry = "rivalry" // two riders want to lead at the same event
	WishRaise   = "raise"   // a pay rise after a breakthrough
)

// Wish states: open (awaiting the player's answer), promised or refused,
// then settled when the event is over: kept, broken or excused (he
// crashed out); a raise is settled when answered (granted or refused).
const (
	WishOpen     = "open"
	WishPromised = "promised"
	WishRefused  = "refused"
	WishKept     = "kept"
	WishBroken   = "broken"
	WishExcused  = "excused"
	WishIgnored  = "ignored"
	WishGranted  = "granted"
)

// Wish is one of the player's riders asking for something. For a rivalry,
// RiderID and OtherID both want to lead at the event; once the player
// promises one, RiderID is the one promised.
type Wish struct {
	ID       int64
	SeasonID int64
	Year     int
	RiderID  int64
	OtherID  int64
	Kind     string
	EventID  int64
	Amount   int // a raise: the salary he asks (thousand euro/year)
	Status   string
	Made     time.Time
}

// Offer is a team's open contract offer to a rider whose contract ends
// this year (for next year). A courted rider weighs his offers and decides
// on DecideBy. MaxSalary: the most an AI team will go to (0 for the player).
type Offer struct {
	SeasonID  int64
	RiderID   int64
	Team      string
	Salary    int
	Years     int
	MaxSalary int
	DecideBy  time.Time
}

// Season phases: racing through the calendar, or the off-season transfer
// window between two years.
const (
	PhaseRacing    = "racing"
	PhaseOffseason = "offseason"
)

// SeasonRider is a rider as he stands in a season: his attributes (which
// change with age), his team and contract, and how worn he is.
type SeasonRider struct {
	Rider
	ContractEnd int     // last year of his contract
	Salary      int     // thousand euro per year
	Morale      float64 // 0-100, 60 neutral
	Load        float64 // recent racing load in race days, decaying (see season.LoadDecayDays)
	RaceDays    int     // race days this year
	Retired     bool
	Potential   float64 // how much he still develops (1 typical; drawn once)
	// Signed for next year (a renewal or a transfer), applied at the year's end.
	NextTeam        string
	NextSalary      int
	NextContractEnd int
	// Prospect: an under-23 rider who turns pro next year (any team may sign
	// him for it from 1 August); he doesn't race in the season.
	Prospect bool
	// Injury: what keeps him out (a crash injury or illness) until
	// InjuredUntil; back, he is Detrain (a fraction of threshold) below his
	// best, fading over the following weeks.
	Injury       string
	InjuredUntil time.Time
	Detrain      float64
}

// FreeAgent: a pro without a team (his contract ran out unrenewed).
func (r SeasonRider) FreeAgent() bool { return r.Team == "" && !r.Retired && !r.Prospect }

// Event kinds and categories of a season's calendar.
const (
	EventOneDay    = "oneday"
	EventStageRace = "stagerace"

	CategoryMonument  = "monument"
	CategoryClassic   = "classic"
	CategoryGrandTour = "grandtour"
	CategoryWeekLong  = "weeklong"
	CategoryWorlds    = "worlds"    // national teams, quotas by nation
	CategoryNationals = "nationals" // one race per nation, in trade teams
)

// SeasonEvent is a race on a season's calendar: a one-day race (RefID: race
// ID) or a stage race (RefID: stage race ID).
type SeasonEvent struct {
	ID       int64
	SeasonID int64
	Year     int
	Kind     string
	RefID    int64
	Name     string
	Category string
	Start    time.Time
	End      time.Time
	Done     bool
}

// Days is the number of race days of the event.
func (e SeasonEvent) Days() int {
	return int(e.End.Sub(e.Start).Hours()/24) + 1
}

// Season result kinds.
const (
	ResultRace  = "race"  // a one-day race's result
	ResultStage = "stage" // a stage of a stage race
	ResultGC    = "gc"    // a stage race's final GC
)

// SeasonResult is one rider's place in an event (a one-day race, one stage
// or a final GC) and the points it earned.
type SeasonResult struct {
	SeasonID int64
	EventID  int64
	Year     int
	RiderID  int64
	Team     string
	Kind     string
	Stage    int
	Position int
	GapS     float64
	Points   int
}

// Objective kinds.
const (
	ObjectiveTeamRank = "team_rank" // finish the year in the top Target of the team ranking
	ObjectiveWins     = "wins"      // win Target races (stages and GCs count)
	ObjectivePlace    = "place"     // a top-Target place in an event (one-day result or final GC)
	ObjectiveStageWin = "stage_win" // win a stage of an event
	ObjectivePodiums  = "podiums"   // Target podium places in the year (races, stages and GCs)
	ObjectiveTopTens  = "top_tens"  // Target top-10 places in the year
	ObjectiveStagePod = "stage_pod" // a podium place on a stage of an event
	ObjectiveRide     = "ride"      // the rider starts the event
)

// Objective is a goal the team's board sets for a year.
type Objective struct {
	ID       int64
	SeasonID int64
	Year     int
	Kind     string
	EventID  int64 // for place and stage_win
	RiderID  int64 // the rider expected to deliver it (0: the team)
	Target   int
	Text     string
	Weight   float64 // how much the board cares (1 normal)
	Sponsor  bool    // the title sponsor's goal (else the board's)
}

// NewsItem is a line in a season's news feed (transfers, retirements,
// objectives, results).
type NewsItem struct {
	SeasonID int64
	Year     int
	Date     time.Time
	Text     string
	Mine     bool // about the player's team
}

// Camp kinds.
const (
	CampAltitude = "altitude" // three weeks at altitude: stronger for a few weeks after
	CampRecon    = "recon"    // a few days riding a race's roads before it
)

// Camp is a rider's training camp before an event (EventID): away from
// Start to End (inclusive), racing nothing in between.
type Camp struct {
	ID       int64
	SeasonID int64
	Year     int
	RiderID  int64
	EventID  int64
	Kind     string
	Start    time.Time
	End      time.Time
}

// Staff roles.
const (
	StaffCoach  = "coach"  // development and ageing
	StaffDoctor = "doctor" // injuries and illness
	StaffDS     = "ds"     // directeur sportif: race knowledge
)

// Staff is one of the player's staff: a rating (50 is an average team's)
// and a salary paid from the budget; Hired: the year he was taken on.
type Staff struct {
	SeasonID    int64
	Role        string
	Name        string
	Nationality string
	Rating      int
	Salary      int
	Hired       int
}

// CareerYear is a year of the player's career: the team he managed, how it
// went and how it ended (Outcome: "" while racing, then "stayed", "sacked"
// or "left for <team>").
type CareerYear struct {
	SeasonID     int64
	Year         int
	Team         string
	TeamRank     int
	Confidence   float64
	Satisfaction float64
	Reputation   float64
	Outcome      string
}

// Manager is an AI team's manager: his reputation (as the player's), the
// year he took over and how many poor years in a row he has had.
type Manager struct {
	SeasonID    int64
	Team        string
	Name        string
	Nationality string
	Reputation  float64
	Since       int
	Poor        int
}

// RacePlan is the player's plan for one of his races, used when it's
// simulated (the leader is kept with the leads, Season leads):
//   - Aim: one-day races "auto" or "sprint" (chase and lead out); stage
//     races "auto", "gc" (ride for GC, no stage hunting), "stages" (hunt
//     stages) or "gc_sprints" (GC, and lead out the sprinter on flat stages);
//   - Break: "auto", "yes" or "no" (stage races: on hilly and mountain stages);
//   - HardOn, AttackOn: one-day races, the route's plan points (director
//     keys) the team drives hard and the leader attacks on.
type RacePlan struct {
	SeasonID int64
	EventID  int64
	Year     int
	Aim      string
	Break    string
	HardOn   []string
	AttackOn string
}
