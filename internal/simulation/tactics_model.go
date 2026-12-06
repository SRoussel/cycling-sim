package simulation

import (
	"math"
	"math/rand"
	"sort"

	"cycling_sim/internal/model"
)

type RacePhase int

const (
	PhaseEarly RacePhase = iota
	PhaseMid
	PhaseFinal
)

type Action int

const (
	ActionHold Action = iota
	ActionAttack
	ActionChase
	ActionConserve
)

// ActionOverrideProvider can inject per-rider action overrides (e.g. from an interactive UI).
// The simulation checks this at segment boundaries.
type ActionOverrideProvider interface {
	// ActionOverride returns a persistent override for a rider.
	ActionOverride(riderID int64) (Action, bool)
	// ConsumeOneShot returns a one-shot override for a rider (and clears it).
	ConsumeOneShot(riderID int64) (Action, bool)
	// EffortMultiplier returns a per-rider effort multiplier (1.0 = neutral).
	EffortMultiplier(riderID int64) (float64, bool)
	// SprintTrainDirective returns a sprint-train tactical action for a rider.
	// teamGroup is his team's riders in his road group, fastest finisher
	// first: a lead-out only works in the group its sprinter is in.
	SprintTrainDirective(riderID int64, riderTeam string, kmRemaining float64, teamGroup []int64) (Action, bool)
	// SprintTrainState returns current sprint-train state for progress payloads.
	SprintTrainState(kmRemaining float64) *TeamState
}

// Dig is how deep a rider digs into his reserve to stay with his group (a
// player's setting, or the rider's own choice: riderDig).
type Dig int

const (
	DigAuto        Dig = iota // as the rider decides (riderDig): at any cost unless he has no reason to
	DigAnyCost                // spends his reserve to the last to hold the wheel
	DigKeepReserve            // holds on only while his reserve stays above keepReserveShare
	DigOwnPace                // never above threshold to follow: lets the wheel go
)

// keepReserveShare: the part of his reserve a rider told to keep one won't
// spend following a wheel.
const keepReserveShare = 0.3

// WorkPace is how hard a rider rides when he does the work (a turn on the
// front, a chase, a team's drive): a player's setting.
type WorkPace int

const (
	PaceAuto      WorkPace = iota // as the race situation calls for
	PaceTempo                     // tempoShare of his threshold
	PaceThreshold                 // his threshold
	PaceAllOut                    // all he has for the effort (threshold plus reserve)
)

// tempoShare: a tempo turn, as a share of threshold.
const tempoShare = 0.85

// RiderStyleProvider (optional, for ActionOverrideProvider) gives a player's
// rider's dig and work pace.
type RiderStyleProvider interface {
	RiderStyle(riderID int64) (Dig, WorkPace)
}

// Order is a player's standing team order on one question: leave it to the
// team (OrderAuto), do it (OrderYes) or don't (OrderNo).
type Order int

const (
	OrderAuto Order = iota
	OrderYes
	OrderNo
)

// TeamOrders are a player's standing orders for their team.
//   - Chase: Yes, the domestiques bring the groups ahead back before the line;
//     No, they sit in and leave it to others (chase.go decides otherwise).
//   - Break: Yes, the team sends riders after the break until one is in it;
//     No, its riders other than leaders don't go in breaks.
//   - Pace: Yes, the domestiques set the pace for the team leader in their
//     group (as a team driving on its own judgement does, drivingTeams);
//     No, they never drive.
//   - Protect: Yes, domestiques ahead of a dropped leader wait for them and
//     those with the leader pace them back to the main field (protectWaits,
//     protectChase).
//   - Leadout: Yes, the player's sprint train (the session's
//     SprintTrainDirective) runs the last 8 km in the group its sprinter is
//     in (the player's choice, or the team's fastest finisher there); No,
//     nobody leads out: the domestiques race the finale for themselves.
//   - Ambition (stage races): Yes, ride for the stage (the team hunts it, as
//     setHunting decides for AI teams); No, ride for GC (no stage hunting, no
//     chase for the team's sprinter).
//
// A command the player gives a rider directly always wins.
type TeamOrders struct {
	Chase, Break, Pace, Protect, Leadout, Ambition Order
}

// TeamOrderProvider is optionally implemented by an ActionOverrideProvider
// (the interactive session): team-level orders for one team.
type TeamOrderProvider interface {
	TeamOrders(team string) TeamOrders
}

// KmTicker is an optional ActionOverrideProvider interface: told the km
// remaining before each step's decisions (a plan made before the race times
// its orders by it). It must not change the race itself.
type KmTicker interface {
	AtKm(kmRemaining float64)
}

// StageTicker is an optional ActionOverrideProvider interface: told when
// each stage of a stage race starts (0-based).
type StageTicker interface {
	StartStage(index int)
}

// LeaderChoiceProvider is an optional ActionOverrideProvider interface: the
// player's choice of leader for their team (the race plan).
type LeaderChoiceProvider interface {
	LeaderChoice(team string) (riderID int64, ok bool)
}

// applyLeaderChoices makes a chosen rider his team's leader: he becomes
// RoleLeader and the team's other leaders domestiques (its sprinter stays
// the sprinter). A chosen sprinter stays the sprinter, and the team's
// leaders work for him (a leader's role would have him race as a climber
// or puncheur, not for the sprint). Teams without a choice keep the
// engine's roles.
func applyLeaderChoices(states []*RiderState, p ActionOverrideProvider) {
	lp, ok := p.(LeaderChoiceProvider)
	if !ok {
		return
	}
	chosen := map[string]int64{}
	for _, rs := range states {
		if _, seen := chosen[rs.Rider.Team]; seen {
			continue
		}
		if id, ok := lp.LeaderChoice(rs.Rider.Team); ok {
			chosen[rs.Rider.Team] = id
		} else {
			chosen[rs.Rider.Team] = 0
		}
	}
	for _, rs := range states {
		id := chosen[rs.Rider.Team]
		if id == 0 {
			continue
		}
		switch {
		case rs.Rider.ID == id && rs.TeamRole == RoleSprinter:
		case rs.Rider.ID == id:
			rs.TeamRole = RoleLeader
		case rs.TeamRole == RoleLeader:
			rs.TeamRole = RoleDomestique
		}
	}
}

// teamOrders returns a team's standing orders (all OrderAuto without any).
func (s *RaceState) teamOrders(team string) TeamOrders {
	if s == nil || s.Overrides == nil {
		return TeamOrders{}
	}
	if tp, ok := s.Overrides.(TeamOrderProvider); ok {
		return tp.TeamOrders(team)
	}
	return TeamOrders{}
}

type TeamState struct {
	SprintTrainOrder []int64          `json:"sprintTrainOrder"`
	FollowMap        map[int64]*int64 `json:"followMap"`
	SprintTrainPhase string           `json:"sprintTrainPhase"`
	LaunchingRiderID *int64           `json:"launchingRiderId,omitempty"`
}

type RaceState struct {
	KmRemaining     float64
	Phase           RacePhase
	Segment         *model.Segment
	IsStageRace     bool
	LastActions     map[int64]Action
	HasBreakaway    bool
	BreakawayGap    float64
	BreakawayRiders map[int64]bool // riders in road groups ahead of the main group
	SegmentKmLeft   float64        // distance to the end of the current course segment
	// OnStep, when set (a watched race), is called after each step with the
	// km ridden into the current segment. It must not change the race.
	OnStep func(doneKm float64)
	// Ahead lists riders in road groups ahead of the group being decided, with
	// their lead over it in seconds (set per road group each step).
	Ahead map[*RiderState]float64
	// Road is the road group being decided; Chasers the next road group
	// behind it and ChaseGap its deficit in seconds (nil/0 for the last).
	Road     []*RiderState
	Chasers  []*RiderState
	ChaseGap float64
	// Course is the prepared course and SegIndex the current segment, so
	// riders can look ahead to the line (see escape.go).
	Course []model.Segment
	// OpenKm: one-day races: km to go at which the race opens (openingKm).
	OpenKm                float64
	SegIndex              int
	lineTime              map[lineKey]float64      // per-step cache of timeToLine
	reach                 float64                  // per-step cache of breakReach
	lineSpeeds            map[lineSpeedKey]float64 // per-step cache of fast-line paces
	gcLead                float64                  // smallest GCGaps value (set once per stage)
	gcLeadSet             bool
	canFollow             map[*RiderState]bool    // per-step cache of sprinterCanFollow
	survivesFinale        map[*RiderState]bool    // per-step cache of sprinterSurvivesFinale
	finishTimes           map[*RiderState]float64 // per-step cache of finishTime
	gcPlaces              map[int64]int           // GC places before the stage (gcPlace)
	gcPlacesFor           int
	fastLines             map[fastKey][]*RiderState // per-step cache of fastestLine
	Climb                 float64                   // ClimbFactor of the current step
	BreakawayHasDangerous bool
	SprintChaseActive     bool
	BreakawayActive       bool
	LastSprintChase       bool
	TeamContexts          map[string]*TeamContext
	Rival                 RivalAssessment
	Events                []TacticsEvent
	Overrides             ActionOverrideProvider
	// GCGaps maps rider ID → cumulative GC deficit in seconds vs. leader (0 = race leader).
	// Populated at the start of each stage race stage. Nil for one-day races.
	GCGaps map[int64]float64
	// WantsBreak: riders who want to be in today's break (setBreakIntent).
	WantsBreak map[int64]bool
	// Hunting: teams riding for today's stage win (stage races; setHunting).
	Hunting map[string]bool
	// Clusters are the road groups of the last step, front first.
	Clusters [][]*RiderState
	// Favourites are the riders the bunch marks (see markFavourites).
	Favourites map[int64]bool
	// CourseRank ranks every starter by time over the course at threshold
	// (1 = fastest), the measure favourites are picked by. Read-only for the
	// game layer; tactics use Favourites.
	CourseRank map[int64]int
	HardRank   map[int64]int // by time over the hard sections (read-only, for the game)
}

type TacticsParams struct {
	ChasePowerBoost      float64
	ConservePowerPenalty float64
	AttackAggression     float64
	ConserveWPrimeThresh float64
}

func DefaultTacticsParams() TacticsParams {
	return TacticsParams{
		ChasePowerBoost:      1.03,
		ConservePowerPenalty: 0.97,
		AttackAggression:     1.1,
		ConserveWPrimeThresh: 0.18,
	}
}

type TeamStrategy struct {
	AggressionBias float64
	RiskTolerance  float64
	EnergyBudget   float64
}

type TeamContext struct {
	Team        string
	LeaderID    int64
	SprinterID  int64
	Domestiques []int64
	Strategy    TeamStrategy
}

type RivalAssessment struct {
	SprintTeamsChasing bool
}

type TacticsEvent struct {
	Type   string
	Km     float64
	Reason string
	// RiderID and Key are set on rider events (attacks): Key marks a rider
	// the race reacts to (favourite, GC contender, team leader).
	RiderID int64
	Key     bool
}

func NewRaceState(states []*RiderState, rng *rand.Rand, isStageRace bool) *RaceState {
	contexts, rival := BuildTeamContexts(states)
	return &RaceState{
		TeamContexts: contexts,
		Rival:        rival,
		IsStageRace:  isStageRace,
		LastActions:  make(map[int64]Action),
	}
}

func (rs *RaceState) LogEvent(eventType string, reason string) {
	rs.Events = append(rs.Events, TacticsEvent{Type: eventType, Km: rs.KmRemaining, Reason: reason})
}

// logCondition logs a race-condition event once while it persists across
// simulation steps (e.g. "technical sector").
func (rs *RaceState) logCondition(eventType string, reason string) {
	if n := len(rs.Events); n > 0 && rs.Events[n-1].Type == eventType && rs.Events[n-1].Reason == reason {
		return
	}
	rs.LogEvent(eventType, reason)
}

// decisionRefKm is the distance over which tactical probabilities apply:
// a probability p means "chance per 5 km", independent of how the course is
// cut into segments or steps.
const decisionRefKm = 5.0

// ScaleToDistance converts a per-decisionRefKm probability to one for km.
func ScaleToDistance(p, km float64) float64 {
	if p <= 0 || km <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	return 1 - math.Pow(1-p, km/decisionRefKm)
}

func perStep(p float64, state *RaceState) float64 {
	if state == nil || state.Segment == nil {
		return p
	}
	return ScaleToDistance(p, state.Segment.DistanceKm)
}

// openShare: a one-day race opens (PhaseMid) where its remaining hard
// sections (climbs, cobbles, gravel) make up this share of the course's
// hard riding: Flanders, Roubaix and Liège ~80 km out, Strade ~100,
// Lombardia 2024 ~115; never later than PhaseFromKm's 60 km (Milan-San Remo
// keeps it). Before Nov 2026 every one-day race stayed in its calm early
// phase until 60 km to go: fields of 110-130 riders with all their
// domestiques reached the finale.
const openShare = 0.5

// openingKm: km to go at which a one-day course opens (see openShare), timed
// for a median rider of the field at threshold on each hard section.
func openingKm(segments []model.Segment, states []*RiderState) float64 {
	if len(states) == 0 {
		return 0
	}
	ws := make([]float64, 0, len(states))
	for _, rs := range states {
		ws = append(ws, float64(rs.Rider.FTPWatts)/rs.Rider.WeightKg)
	}
	sort.Float64s(ws)
	ref := states[0].Rider
	for _, rs := range states {
		if float64(rs.Rider.FTPWatts)/rs.Rider.WeightKg == ws[len(ws)/2] {
			ref = rs.Rider
			break
		}
	}
	hard := make([]float64, len(segments))
	total := 0.0
	for i := range segments {
		seg := &segments[i]
		if !seg.SurfaceType.Unpaved() && climbOf(seg) < terrainClimb {
			continue
		}
		v := segmentSpeed(EffectivePower(ref, float64(ref.FTPWatts), seg, false), ref.TotalMassKg(), ref.CdA, seg, ref.Handling)
		hard[i] = SegmentTime(v, seg.DistanceKm)
		total += hard[i]
	}
	if total == 0 {
		return 0
	}
	acc, km := 0.0, 0.0
	for i := len(segments) - 1; i >= 0; i-- {
		km += segments[i].DistanceKm
		acc += hard[i]
		if acc >= openShare*total {
			return km
		}
	}
	return km
}

// phaseAt is the race phase with km to go: one-day races open where their
// decisive hard sections begin (OpenKm), otherwise by distance.
func (s *RaceState) phaseAt(remainingKm float64) RacePhase {
	p := PhaseFromKm(remainingKm)
	if s != nil && !s.IsStageRace && p == PhaseEarly && remainingKm < s.OpenKm {
		return PhaseMid
	}
	return p
}

func PhaseFromKm(remainingKm float64) RacePhase {
	switch {
	case remainingKm < 20:
		return PhaseFinal
	case remainingKm < 60:
		return PhaseMid
	default:
		return PhaseEarly
	}
}

func DecideAction(rs *RiderState, state *RaceState, hasLeader bool, rng *rand.Rand, params TacticsParams) Action {
	if rs.DNF {
		return ActionConserve
	}
	localParams := params
	if state != nil && state.TeamContexts != nil {
		if ctx, ok := state.TeamContexts[rs.Rider.Team]; ok {
			localParams.AttackAggression *= ctx.Strategy.AggressionBias
			localParams.ConserveWPrimeThresh *= 1.0 + (1.0-ctx.Strategy.EnergyBudget)*0.25
		}
	}

	wFrac := rs.WPrime.FractionRemaining()
	if wFrac < localParams.ConserveWPrimeThresh {
		return ActionConserve
	}
	// Leaders go when the race (or time on GC) can be won from here (escape.go).
	if state != nil && state.Segment != nil && state.attackPays(rs, state.Segment) {
		return ActionAttack
	}
	// One-day races: a favourite who gains from a hard race presses on hard
	// sections (escape.go), surging to drain rivals' W'.
	if state != nil && state.Segment != nil && state.sprintLoserAttacks(rs, state.Segment) {
		return ActionAttack
	}
	if state != nil && state.Segment != nil && state.pressPays(rs, state.Segment) {
		return ActionAttack
	}

	// ------------------------------------------------------------------
	// Stage-race GC leader on flat/rolling terrain: conserve energy.
	// This block only fires when gradient < 3.5 (never on real mountains).
	// ------------------------------------------------------------------
	if state != nil && state.IsStageRace && rs.TeamRole == RoleLeader && state.Segment != nil {
		if !state.Segment.SurfaceType.Unpaved() && climbOf(state.Segment) < terrainRolling {
			if !state.HasBreakaway || (!state.BreakawayHasDangerous && state.Phase != PhaseFinal) {
				if state.Phase != PhaseFinal || rng.Float64() < 0.85 {
					return ActionConserve
				}
			}
		}
	}

	// ------------------------------------------------------------------
	// Phase and objective-based decisions (sprinters, team strategy).
	// ------------------------------------------------------------------
	if state != nil {
		if state.Phase == PhaseFinal && rs.TeamRole == RoleSprinter {
			return ActionChase
		}
		// Breaks are chased to a plan (chase.go, applied in FormGroups): teams
		// with an interest chase at the pace that brings the break back in
		// time, not by rule. One-day races: once the race is on, the race is
		// the result, so every group behind a move races for placings.
		if !state.IsStageRace && state.HasBreakaway && state.Phase != PhaseEarly && !state.BreakawayRiders[rs.Rider.ID] {
			return ActionChase
		}
		// One-day races: a rider dropped behind the main field chases to get
		// back into the race (in a stage race the gruppetto rides to the cut).
		// In a stage race a rider held up by a crash or puncture chases back
		// too, until he's in the main field again.
		if !state.IsStageRace && state.behindMainField() {
			return ActionChase
		}
		if rs.ChaseBack > 0 {
			if state.behindMainField() {
				rs.ChaseBack = 2
				return ActionChase
			}
			if rs.ChaseBack == 2 {
				rs.ChaseBack = 0
			}
		}
		// What a team rides for follows from its roster, not a random
		// objective: a team with a sprinter drives the final for the sprint;
		// a leader saves themselves on flat and rolling roads until the final.
		if ctx := state.TeamContexts[rs.Rider.Team]; ctx != nil && ctx.SprinterID != 0 && state.Phase == PhaseFinal && !state.IsStageRace {
			return ActionChase
		}
		if rs.TeamRole == RoleLeader {
			if state.Segment != nil && !state.Segment.SurfaceType.Unpaved() && climbOf(state.Segment) < terrainRolling && state.Phase != PhaseFinal {
				return ActionConserve
			}
		}
	}

	// ------------------------------------------------------------------
	// Generic breakaway attempt (all riders, via tactical awareness roll).
	// ------------------------------------------------------------------
	// Favourites and GC contenders don't take the opportunistic roll: their
	// attacks are deliberate (attackPays above), and a marked rider's move
	// makes the whole bunch respond.
	if state != nil && state.Segment != nil && !state.isDangerous(rs) && !state.gcContender(rs) {
		if BreakawayAttemptWithParams(rs, state.Segment, state.KmRemaining, rng, hasLeader, localParams) {
			return ActionAttack
		}
	}

	return ActionHold
}

func TacticsPowerMultiplier(action Action, params TacticsParams) float64 {
	switch action {
	case ActionAttack:
		return 1.0 // attacks ride at full threshold; the extra comes from W'
	case ActionChase:
		return params.ChasePowerBoost
	case ActionConserve:
		return params.ConservePowerPenalty
	default:
		return 1.0
	}
}

func ApplyEventModifiers(params TacticsParams, state *RaceState) TacticsParams {
	if state == nil || state.Segment == nil {
		return params
	}
	segment := state.Segment
	if segment.SurfaceType.Unpaved() || segment.IsTechnical {
		params.AttackAggression *= 1.15
		state.logCondition("cobbles", "technical sector")
	}
	if climbOf(segment) > terrainClimb && state.KmRemaining < 15 {
		params.AttackAggression *= 1.1
		state.logCondition("summit", "climb near finish")
	}
	if state.KmRemaining < 10 {
		state.logCondition("final", "final 10 km")
	}
	return params
}

func BuildTeamContexts(states []*RiderState) (map[string]*TeamContext, RivalAssessment) {
	contexts := make(map[string]*TeamContext)
	teams := make(map[string][]*RiderState)
	for _, rs := range states {
		teams[rs.Rider.Team] = append(teams[rs.Rider.Team], rs)
	}

	// Sorted for a deterministic order (Go maps iterate in random order).
	teamNames := make([]string, 0, len(teams))
	for team := range teams {
		teamNames = append(teamNames, team)
	}
	sort.Strings(teamNames)

	for _, team := range teamNames {
		members := teams[team]
		ctx := &TeamContext{Team: team}
		for _, rs := range members {
			switch rs.TeamRole {
			case RoleLeader:
				ctx.LeaderID = rs.Rider.ID
			case RoleSprinter:
				ctx.SprinterID = rs.Rider.ID
			default:
				ctx.Domestiques = append(ctx.Domestiques, rs.Rider.ID)
			}
		}

		ctx.Strategy = TeamStrategy{
			AggressionBias: clamp(0.85+avgAbility(members, func(r *RiderState) int { return r.Rider.TacticalAwareness })*0.003, 0.75, 1.25),
			RiskTolerance:  clamp(0.8+avgAbility(members, func(r *RiderState) int { return r.Rider.Handling })*0.002, 0.7, 1.2),
			EnergyBudget:   clamp(0.7+avgAbility(members, func(r *RiderState) int { return r.Rider.Endurance })*0.003, 0.6, 1.1),
		}
		contexts[team] = ctx
	}

	rival := BuildRivalAssessment(states)
	return contexts, rival
}

// BuildRivalAssessment notes whether sprint teams are present to chase. Who
// is dangerous is a role, not a ranking: team leaders (see isDangerous).
func BuildRivalAssessment(states []*RiderState) RivalAssessment {
	sprintTeams := false
	for _, rs := range states {
		if rs.TeamRole == RoleSprinter || rs.Rider.SprintAbility >= 88 {
			sprintTeams = true
			break
		}
	}

	return RivalAssessment{SprintTeamsChasing: sprintTeams}
}

func avgAbility(members []*RiderState, getter func(*RiderState) int) float64 {
	if len(members) == 0 {
		return 70
	}
	sum := 0
	for _, r := range members {
		sum += getter(r)
	}
	return float64(sum) / float64(len(members))
}

func clamp(value float64, min float64, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// rivalAhead reports whether a rider has a rival up the road and so must
// race instead of sitting in (they chase to the line and take turns):
//   - stage race: a leader, with a leader ahead who would pass them on GC if
//     the gap held;
//   - one-day race, after the early phase: any rider (sprinters excepted)
//     with another team's leader ahead and no leader of their own team up the
//     road, since placings are decided now. Riders don't chase their own
//     leader.
func (s *RaceState) rivalAhead(rs *RiderState) bool {
	if s == nil || len(s.Ahead) == 0 || rs.TeamRole == RoleSprinter {
		return false
	}
	if s.IsStageRace {
		// Only a GC contender races for GC places; a leader out of contention
		// lets a rival far down on GC go.
		if rs.TeamRole != RoleLeader || !s.gcContender(rs) {
			return false
		}
		mine := s.GCGaps[rs.Rider.ID]
		for other, lead := range s.Ahead {
			if other.TeamRole == RoleLeader && other.Rider.Team != rs.Rider.Team && s.GCGaps[other.Rider.ID] < mine+lead {
				return true
			}
		}
		return false
	}
	if s.Phase == PhaseEarly {
		return false
	}
	rival := false
	for other := range s.Ahead {
		if other.TeamRole != RoleLeader {
			continue
		}
		if other.Rider.Team == rs.Rider.Team {
			return false // own leader up the road: don't chase them
		}
		rival = true
	}
	return rival
}

// favouriteCount: how many riders the bunch marks as favourites. A move or
// break containing one is followed or chased at once; others are let go.
// (Marking every team leader instead made the bunch ride every attack and
// shattered races: gap sum 3849 s vs 2413 s.)
const favouriteCount = 5

// markFavourites ranks the riders by time over this course at threshold (the
// physics behind AssignCourseLeaders) and marks the fastest as favourites.
func (s *RaceState) markFavourites(states []*RiderState, segments []model.Segment) {
	type ranked struct {
		id int64
		t  float64
	}
	var all []ranked
	for _, rs := range states {
		if !rs.DNF {
			all = append(all, ranked{rs.Rider.ID, courseTime(rs, segments)})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].t < all[j].t })
	s.Favourites = map[int64]bool{}
	s.CourseRank = make(map[int64]int, len(all))
	for i := 0; i < len(all); i++ {
		if i < favouriteCount {
			s.Favourites[all[i].id] = true
		}
		s.CourseRank[all[i].id] = i + 1
	}
	// HardRank: by time over the hard sections (how one-day leaders are
	// picked), the better one-day measure of who can win.
	var hard []ranked
	for _, rs := range states {
		if !rs.DNF {
			hard = append(hard, ranked{rs.Rider.ID, decisiveTime(rs, segments)})
		}
	}
	sort.Slice(hard, func(i, j int) bool { return hard[i].t < hard[j].t })
	s.HardRank = make(map[int64]int, len(hard))
	for i, h := range hard {
		s.HardRank[h.id] = i + 1
	}
}

// isDangerous reports whether a rider is one of the race favourites.
func (s *RaceState) isDangerous(rs *RiderState) bool {
	return s != nil && s.Favourites[rs.Rider.ID]
}

// behindMainField reports whether the road group being decided (s.Road) is
// behind the main field: the largest road group is further up the road.
func (s *RaceState) behindMainField() bool {
	if s == nil || len(s.Road) == 0 || len(s.Clusters) < 2 {
		return false
	}
	main, mine := -1, -1
	for i, c := range s.Clusters {
		if main < 0 || len(c) > len(s.Clusters[main]) {
			main = i
		}
		if len(c) > 0 && c[0] == s.Road[0] {
			mine = i
		}
	}
	return mine > main
}
