package app

import (
	"fmt"

	"cycling_sim/internal/model"
	"cycling_sim/internal/season"
)

// WishInfo is one of the player's riders asking for something.
type WishInfo struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`   // lead, ride, rivalry, raise
	Status    string `json:"status"` // open, promised, refused, kept, broken, excused, ignored, granted
	RiderID   int64  `json:"riderId"`
	RiderName string `json:"riderName"`
	OtherID   int64  `json:"otherId"`
	OtherName string `json:"otherName"`
	EventID   int64  `json:"eventId"`
	EventName string `json:"eventName"`
	EventDate string `json:"eventDate"`
	Amount    int    `json:"amount"`
	Salary    int    `json:"salary"`
	Text      string `json:"text"`
}

// wishInfos describes the year's wishes, the open ones first.
func (a *App) wishInfos(s *model.Season, srs []model.SeasonRider) []WishInfo {
	out := []WishInfo{}
	ws, err := a.db.ListWishes(s.ID, s.Year)
	if err != nil {
		return out
	}
	byID := map[int64]model.SeasonRider{}
	for _, sr := range srs {
		byID[sr.ID] = sr
	}
	events, _ := a.db.ListSeasonEvents(s.ID, s.Year)
	ev := map[int64]model.SeasonEvent{}
	for _, e := range events {
		ev[e.ID] = e
	}
	var open, rest []WishInfo
	for _, w := range ws {
		r, o, e := byID[w.RiderID], byID[w.OtherID], ev[w.EventID]
		info := WishInfo{ID: w.ID, Kind: w.Kind, Status: w.Status, RiderID: w.RiderID, RiderName: r.Name, OtherID: w.OtherID,
			OtherName: o.Name, EventID: w.EventID, EventName: e.Name, Amount: w.Amount, Salary: r.Salary}
		if e.ID != 0 {
			info.EventDate = e.Start.Format("2 Jan")
		}
		switch w.Kind {
		case model.WishLead:
			info.Text = fmt.Sprintf("%s wants to lead the team at %s.", r.Name, e.Name)
		case model.WishRide:
			info.Text = fmt.Sprintf("%s wants to ride his home race, %s.", r.Name, e.Name)
		case model.WishRivalry:
			if w.Status == model.WishOpen || w.Status == model.WishRefused || w.Status == model.WishIgnored {
				info.Text = fmt.Sprintf("%s and %s both want to lead at %s. Only one can.", r.Name, o.Name, e.Name)
			} else {
				info.Text = fmt.Sprintf("%s leads at %s, ahead of %s.", r.Name, e.Name, o.Name)
			}
		case model.WishRaise:
			info.Text = fmt.Sprintf("%s wants a raise to %s a year (he earns %s).", r.Name, season.Money(w.Amount), season.Money(r.Salary))
		}
		if w.Status == model.WishOpen {
			open = append(open, info)
		} else {
			rest = append(rest, info)
		}
	}
	return append(append(out, open...), rest...)
}

// RespondWish answers a rider's wish: "promise", "promise_other" (a
// rivalry's second rider) or "refuse". Returns what happened.
func (a *App) RespondWish(id, wishID int64, choice string) (string, error) {
	a.seasonMu.Lock()
	defer a.seasonMu.Unlock()
	s, err := a.loadSeason(id)
	if err != nil {
		return "", err
	}
	return season.RespondWish(a.db, s, wishID, choice)
}

// HonourInfo is one edition's winner.
type HonourInfo struct {
	Year    int    `json:"year"`
	RiderID int64  `json:"riderId"`
	Name    string `json:"name"`
	Team    string `json:"team"`
	Real    bool   `json:"real"` // a real result from before the save began
}

type HonourRollInfo struct {
	Event    string       `json:"event"`
	Category string       `json:"category"`
	Winners  []HonourInfo `json:"winners"`
}

type FameInfo struct {
	RiderID    int64  `json:"riderId"`
	Name       string `json:"name"`
	Team       string `json:"team"`
	GrandTours int    `json:"grandTours"`
	Monuments  int    `json:"monuments"`
	OtherWins  int    `json:"otherWins"`
	StageWins  int    `json:"stageWins"`
	Real       int    `json:"real"`
}

type RecordInfo struct {
	Title   string `json:"title"`
	Holder  string `json:"holder"`
	RiderID int64  `json:"riderId"`
	Value   int    `json:"value"`
	Detail  string `json:"detail"`
}

type AwardInfo struct {
	Title   string `json:"title"`
	Name    string `json:"name"`
	Team    string `json:"team"`
	RiderID int64  `json:"riderId"`
	Detail  string `json:"detail"`
	Mine    bool   `json:"mine"`
}

type YearInfo struct {
	Year       int         `json:"year"`
	Team       string      `json:"team"`    // the team the player managed
	Outcome    string      `json:"outcome"` // stayed, sacked, left for ...
	TeamRank   int         `json:"teamRank"`
	Teams      int         `json:"teams"`
	Points     int         `json:"points"`
	Wins       int         `json:"wins"`
	BestResult string      `json:"bestResult"`
	Done       bool        `json:"done"`
	Awards     []AwardInfo `json:"awards"`
}

type HistoryInfo struct {
	StartYear int              `json:"startYear"`
	Rolls     []HonourRollInfo `json:"rolls"`
	Fame      []FameInfo       `json:"fame"`
	Records   []RecordInfo     `json:"records"`
	Years     []YearInfo       `json:"years"`
}

// GetSeasonHistory is the History tab: honour rolls (real winners before the
// save began, then the save's), the hall of fame, records and each year.
func (a *App) GetSeasonHistory(id int64) (HistoryInfo, error) {
	s, err := a.loadSeason(id)
	if err != nil {
		return HistoryInfo{}, err
	}
	h, err := season.SeasonHistory(a.db, s)
	if err != nil {
		return HistoryInfo{}, err
	}
	out := HistoryInfo{StartYear: s.StartYear, Rolls: []HonourRollInfo{}, Fame: []FameInfo{}, Records: []RecordInfo{}, Years: []YearInfo{}}
	for _, r := range h.Rolls {
		ri := HonourRollInfo{Event: r.Event, Category: r.Category, Winners: []HonourInfo{}}
		for _, w := range r.Winners {
			ri.Winners = append(ri.Winners, HonourInfo{Year: w.Year, RiderID: w.RiderID, Name: w.Name, Team: w.Team, Real: w.Real})
		}
		out.Rolls = append(out.Rolls, ri)
	}
	for _, f := range h.Fame {
		out.Fame = append(out.Fame, FameInfo{RiderID: f.RiderID, Name: f.Name, Team: f.Team, GrandTours: f.GrandTours,
			Monuments: f.Monuments, OtherWins: f.OtherWins, StageWins: f.StageWins, Real: f.Real})
	}
	for _, r := range h.Records {
		out.Records = append(out.Records, RecordInfo{Title: r.Title, Holder: r.Holder, RiderID: r.RiderID, Value: r.Value, Detail: r.Detail})
	}
	for _, y := range h.Years {
		yi := YearInfo{Year: y.Year, Team: y.Team, Outcome: y.Outcome, TeamRank: y.TeamRank, Teams: y.Teams, Points: y.Points, Wins: y.Wins,
			BestResult: y.BestResult, Done: y.Done, Awards: []AwardInfo{}}
		for _, aw := range y.Awards {
			yi.Awards = append(yi.Awards, AwardInfo{Title: aw.Title, Name: aw.Name, Team: aw.Team, RiderID: aw.RiderID, Detail: aw.Detail, Mine: aw.Team == y.Team})
		}
		out.Years = append(out.Years, yi)
	}
	return out, nil
}

// PalmaresInfo is one line of a rider's palmarès.
type PalmaresInfo struct {
	Year  int    `json:"year"`
	Event string `json:"event"`
	What  string `json:"what"`
	Real  bool   `json:"real"`
	Major bool   `json:"major"`
}

func (a *App) palmares(seasonID, riderID int64) []PalmaresInfo {
	out := []PalmaresInfo{}
	s, err := a.loadSeason(seasonID)
	if err != nil {
		return out
	}
	ls, err := season.Palmares(a.db, s, riderID)
	if err != nil {
		return out
	}
	for _, l := range ls {
		out = append(out, PalmaresInfo{Year: l.Year, Event: l.Event, What: l.What, Real: l.Real, Major: l.Major})
	}
	return out
}
