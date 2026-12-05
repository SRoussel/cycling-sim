package simulation

import "cycling_sim/internal/model"

// TeamRole represents a rider's role within their team for a race.
type TeamRole int

const (
	RoleDomestique TeamRole = iota
	RoleLeader              // best GC rider on the team
	RoleSprinter            // designated sprint finisher
)

// RiderState tracks a rider's current state during a race simulation.
type RiderState struct {
	Rider            *model.Rider
	WPrime           *WPrimeState
	FormFactor       float64 // daily form multiplier (from randomness)
	TotalTime        float64 // accumulated time in seconds
	GroupID          int     // which group the rider is in
	GroupPosition    int     // position within group
	Dropped          bool    // can't stay with group
	EffectiveFTP     int     // FTP after fatigue adjustment
	LastSegmentPower float64 // power used for the current segment (after tactics)
	LastSpeed        float64 // m/s over the last step (accordion costs)
	DNF              bool    // did not finish (e.g., crash)
	Crashed          bool    // crashed in this race (reported in the result; the season's injuries)
	Hurt             bool    // crashed and rode on hurt (well down on power for the day)
	// ChaseBack: a crash or puncture held him up (1); he is chasing to get
	// back into the main field (2) until he's in it.
	ChaseBack    int
	TotalPenalty float64  // cumulative penalty time from incidents
	TeamRole     TeamRole // role within team (leader, sprinter, domestique)
	WorkKJ       float64  // work done so far this race (for durability)
	FuelKJ       float64  // carbohydrate left (metabolic kJ, see fuel.go)
	fuelSet      bool
	// reserveRecent: recent W' changes by cause (effort_why.go; telemetry only).
	reserveRecent [nCauses]float64
}

// Calculate each rider's sustainable power for this segment.
type riderPower struct {
	state     *RiderState
	power     float64 // effective power for this segment
	wpw       float64 // watts per kg
	breakaway bool
	action    Action
	sheltered bool // sits in the group instead of taking turns
	dig       Dig  // how deep he digs to hold the group (player's riders)
	// placings: racing for places behind a front that can't be caught
	// (winGone): riders out-conserve each other (see paceLineSpeed).
	placings bool
}

// Group represents a cluster of riders traveling together.
type Group struct {
	ID          int
	Riders      []*RiderState
	Speed       float64              // group speed in m/s
	GapTime     float64              // cumulative time gap from the race leader
	IsBreakaway bool                 // whether this is a breakaway group
	LinedOut    bool                 // riding single file (hard pace): no deep bunch shelter
	Workers     map[*RiderState]bool // riders sharing the front in rotation
	Rotation    int                  // how many riders rotate (≤ maxRotation)
}
