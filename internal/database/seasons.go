package database

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"cycling_sim/internal/model"
)

const seasonSchema = `
CREATE TABLE IF NOT EXISTS seasons (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	team TEXT NOT NULL,
	year INTEGER NOT NULL,
	start_year INTEGER NOT NULL,
	date TEXT NOT NULL,
	phase TEXT NOT NULL DEFAULT 'racing',
	budget INTEGER NOT NULL DEFAULT 0,
	renewed_year INTEGER NOT NULL DEFAULT 0,
	prospects_year INTEGER NOT NULL DEFAULT 0,
	market_year INTEGER NOT NULL DEFAULT 0,
	wishes_year INTEGER NOT NULL DEFAULT 0,
	camps_year INTEGER NOT NULL DEFAULT 0,
	sponsor INTEGER NOT NULL DEFAULT 0,
	sponsor_until INTEGER NOT NULL DEFAULT 0,
	reputation REAL NOT NULL DEFAULT 0,
	sacked INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS season_career (
	season_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	team TEXT NOT NULL,
	team_rank INTEGER NOT NULL DEFAULT 0,
	confidence REAL NOT NULL DEFAULT 0,
	satisfaction REAL NOT NULL DEFAULT 0,
	reputation REAL NOT NULL DEFAULT 0,
	outcome TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (season_id, year)
);

CREATE TABLE IF NOT EXISTS season_jobs (
	season_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	team TEXT NOT NULL,
	PRIMARY KEY (season_id, year, team)
);

CREATE TABLE IF NOT EXISTS season_riders (
	season_id INTEGER NOT NULL,
	rider_id INTEGER NOT NULL,
	name TEXT NOT NULL,
	team TEXT NOT NULL,
	nationality TEXT NOT NULL DEFAULT '',
	age INTEGER NOT NULL,
	weight_kg REAL NOT NULL,
	height_cm REAL NOT NULL,
	ftp_watts INTEGER NOT NULL,
	max_sprint_watts INTEGER NOT NULL,
	vo2max_watts INTEGER NOT NULL,
	cda REAL NOT NULL,
	climbing_ability INTEGER NOT NULL,
	sprint_ability INTEGER NOT NULL,
	tt_ability INTEGER NOT NULL,
	descending_ability INTEGER NOT NULL,
	handling INTEGER NOT NULL,
	endurance INTEGER NOT NULL,
	recovery INTEGER NOT NULL,
	consistency INTEGER NOT NULL,
	tactical_awareness INTEGER NOT NULL,
	punch INTEGER NOT NULL DEFAULT 70,
	repeatability INTEGER NOT NULL DEFAULT 70,
	contract_end INTEGER NOT NULL,
	salary INTEGER NOT NULL,
	morale REAL NOT NULL,
	load REAL NOT NULL DEFAULT 0,
	race_days INTEGER NOT NULL DEFAULT 0,
	retired INTEGER NOT NULL DEFAULT 0,
	potential REAL NOT NULL DEFAULT 1,
	next_team TEXT NOT NULL DEFAULT '',
	next_salary INTEGER NOT NULL DEFAULT 0,
	next_contract_end INTEGER NOT NULL DEFAULT 0,
	peaks TEXT NOT NULL DEFAULT '',
	prospect INTEGER NOT NULL DEFAULT 0,
	injury TEXT NOT NULL DEFAULT '',
	injured_until TEXT NOT NULL DEFAULT '',
	detrain REAL NOT NULL DEFAULT 0,
	PRIMARY KEY (season_id, rider_id),
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS season_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	season_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	kind TEXT NOT NULL,
	ref_id INTEGER NOT NULL,
	name TEXT NOT NULL,
	category TEXT NOT NULL,
	start_date TEXT NOT NULL,
	end_date TEXT NOT NULL,
	done INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_season_events ON season_events(season_id, year);

CREATE TABLE IF NOT EXISTS season_results (
	season_id INTEGER NOT NULL,
	event_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	rider_id INTEGER NOT NULL,
	team TEXT NOT NULL,
	kind TEXT NOT NULL,
	stage INTEGER NOT NULL DEFAULT 0,
	position INTEGER NOT NULL,
	gap_s REAL NOT NULL,
	points INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_season_results ON season_results(season_id, year);
CREATE INDEX IF NOT EXISTS idx_season_results_event ON season_results(event_id);

CREATE TABLE IF NOT EXISTS season_objectives (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	season_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	kind TEXT NOT NULL,
	event_id INTEGER NOT NULL DEFAULT 0,
	rider_id INTEGER NOT NULL DEFAULT 0,
	target INTEGER NOT NULL,
	text TEXT NOT NULL,
	weight REAL NOT NULL DEFAULT 1,
	sponsor INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS season_news (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	season_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	date TEXT NOT NULL,
	text TEXT NOT NULL,
	mine INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS season_offers (
	season_id INTEGER NOT NULL,
	rider_id INTEGER NOT NULL,
	team TEXT NOT NULL,
	salary INTEGER NOT NULL,
	years INTEGER NOT NULL,
	max_salary INTEGER NOT NULL DEFAULT 0,
	decide_by TEXT NOT NULL,
	PRIMARY KEY (season_id, rider_id, team),
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS season_camps (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	season_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	rider_id INTEGER NOT NULL,
	event_id INTEGER NOT NULL,
	kind TEXT NOT NULL,
	start TEXT NOT NULL,
	end_date TEXT NOT NULL,
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS season_staff (
	season_id INTEGER NOT NULL,
	role TEXT NOT NULL,
	name TEXT NOT NULL,
	nationality TEXT NOT NULL DEFAULT '',
	rating INTEGER NOT NULL,
	salary INTEGER NOT NULL,
	hired INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (season_id, role)
);

CREATE TABLE IF NOT EXISTS season_team_staff (
	season_id INTEGER NOT NULL,
	team TEXT NOT NULL,
	role TEXT NOT NULL,
	name TEXT NOT NULL,
	nationality TEXT NOT NULL DEFAULT '',
	rating INTEGER NOT NULL,
	salary INTEGER NOT NULL,
	hired INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (season_id, team, role)
);

CREATE TABLE IF NOT EXISTS season_managers (
	season_id INTEGER NOT NULL,
	team TEXT NOT NULL,
	name TEXT NOT NULL,
	nationality TEXT NOT NULL DEFAULT '',
	reputation REAL NOT NULL,
	since INTEGER NOT NULL,
	poor INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (season_id, team)
);

CREATE TABLE IF NOT EXISTS season_plans (
	season_id INTEGER NOT NULL,
	event_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	aim TEXT NOT NULL DEFAULT 'auto',
	brk TEXT NOT NULL DEFAULT 'auto',
	hard_on TEXT NOT NULL DEFAULT '',
	attack_on TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (season_id, event_id)
);

CREATE TABLE IF NOT EXISTS season_leads (
	season_id INTEGER NOT NULL,
	event_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	rider_id INTEGER NOT NULL,
	PRIMARY KEY (season_id, event_id),
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS season_wishes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	season_id INTEGER NOT NULL,
	year INTEGER NOT NULL,
	rider_id INTEGER NOT NULL,
	other_id INTEGER NOT NULL DEFAULT 0,
	kind TEXT NOT NULL,
	event_id INTEGER NOT NULL DEFAULT 0,
	amount INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL,
	made TEXT NOT NULL,
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS season_entries (
	season_id INTEGER NOT NULL,
	event_id INTEGER NOT NULL,
	rider_id INTEGER NOT NULL,
	PRIMARY KEY (event_id, rider_id),
	FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE
);
`

const dateLayout = "2006-01-02"

func parseDate(s string) time.Time {
	t, _ := time.Parse(dateLayout, s)
	return t
}

// CreateSeason inserts a season and assigns its ID.
func (db *DB) CreateSeason(s *model.Season) error {
	res, err := db.Exec(`INSERT INTO seasons (name, team, year, start_year, date, phase, budget, renewed_year, prospects_year, market_year, wishes_year, camps_year, sponsor, sponsor_until, reputation, sacked) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.Name, s.Team, s.Year, s.StartYear, s.Date.Format(dateLayout), s.Phase, s.Budget, s.RenewedYear, s.ProspectsYear, s.MarketYear, s.WishesYear, s.CampsYear, s.Sponsor, s.SponsorUntil, s.Reputation, boolInt(s.Sacked))
	if err != nil {
		return fmt.Errorf("inserting season: %w", err)
	}
	s.ID, err = res.LastInsertId()
	return err
}

// UpdateSeason saves a season's year, date and team.
func (db *DB) UpdateSeason(s *model.Season) error {
	_, err := db.Exec(`UPDATE seasons SET name = ?, team = ?, year = ?, date = ?, phase = ?, budget = ?, renewed_year = ?, prospects_year = ?, market_year = ?, wishes_year = ?, camps_year = ?, sponsor = ?, sponsor_until = ?, reputation = ?, sacked = ? WHERE id = ?`,
		s.Name, s.Team, s.Year, s.Date.Format(dateLayout), s.Phase, s.Budget, s.RenewedYear, s.ProspectsYear, s.MarketYear, s.WishesYear, s.CampsYear, s.Sponsor, s.SponsorUntil, s.Reputation, boolInt(s.Sacked), s.ID)
	return err
}

// GetSeason loads one season.
func (db *DB) GetSeason(id int64) (*model.Season, error) {
	var s model.Season
	var date string
	err := db.QueryRow(`SELECT id, name, team, year, start_year, date, phase, budget, renewed_year, prospects_year, market_year, wishes_year, camps_year, sponsor, sponsor_until, reputation, sacked FROM seasons WHERE id = ?`, id).
		Scan(&s.ID, &s.Name, &s.Team, &s.Year, &s.StartYear, &date, &s.Phase, &s.Budget, &s.RenewedYear, &s.ProspectsYear, &s.MarketYear, &s.WishesYear, &s.CampsYear, &s.Sponsor, &s.SponsorUntil, &s.Reputation, &s.Sacked)
	if err != nil {
		return nil, fmt.Errorf("getting season %d: %w", id, err)
	}
	s.Date = parseDate(date)
	return &s, nil
}

// ListSeasons returns every season, newest first.
func (db *DB) ListSeasons() ([]model.Season, error) {
	rows, err := db.Query(`SELECT id, name, team, year, start_year, date, phase, budget, renewed_year, prospects_year, market_year, wishes_year, camps_year, sponsor, sponsor_until, reputation, sacked FROM seasons ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Season
	for rows.Next() {
		var s model.Season
		var date string
		if err := rows.Scan(&s.ID, &s.Name, &s.Team, &s.Year, &s.StartYear, &date, &s.Phase, &s.Budget, &s.RenewedYear, &s.ProspectsYear, &s.MarketYear, &s.WishesYear, &s.CampsYear, &s.Sponsor, &s.SponsorUntil, &s.Reputation, &s.Sacked); err != nil {
			return nil, err
		}
		s.Date = parseDate(date)
		out = append(out, s)
	}
	return out, rows.Err()
}

// DeleteSeason removes a season and everything in it.
func (db *DB) DeleteSeason(id int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM season_results WHERE season_id = ?`,
		`DELETE FROM season_entries WHERE season_id = ?`,
		`DELETE FROM season_objectives WHERE season_id = ?`,
		`DELETE FROM season_news WHERE season_id = ?`,
		`DELETE FROM season_offers WHERE season_id = ?`,
		`DELETE FROM season_wishes WHERE season_id = ?`,
		`DELETE FROM season_camps WHERE season_id = ?`,
		`DELETE FROM season_leads WHERE season_id = ?`,
		`DELETE FROM season_plans WHERE season_id = ?`,
		`DELETE FROM season_staff WHERE season_id = ?`,
		`DELETE FROM season_career WHERE season_id = ?`,
		`DELETE FROM season_jobs WHERE season_id = ?`,
		`DELETE FROM season_team_staff WHERE season_id = ?`,
		`DELETE FROM season_managers WHERE season_id = ?`,
		`DELETE FROM season_events WHERE season_id = ?`,
		`DELETE FROM season_riders WHERE season_id = ?`,
		`DELETE FROM seasons WHERE id = ?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveSeasonRiders inserts or replaces riders of a season, in one transaction.
func (db *DB) SaveSeasonRiders(seasonID int64, riders []model.SeasonRider) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO season_riders (season_id, rider_id, name, team, nationality, age,
		weight_kg, height_cm, ftp_watts, max_sprint_watts, vo2max_watts, cda, climbing_ability, sprint_ability,
		tt_ability, descending_ability, handling, endurance, recovery, consistency, tactical_awareness, punch, repeatability,
		contract_end, salary, morale, load, race_days, retired, potential, next_team, next_salary, next_contract_end, peaks, prospect,
		injury, injured_until, detrain)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, sr := range riders {
		r := sr.Rider
		if _, err := stmt.Exec(seasonID, r.ID, r.Name, r.Team, r.Nationality, r.Age, r.WeightKg, r.HeightCm,
			r.FTPWatts, r.MaxSprintWatts, r.VO2MaxWatts, r.CdA, r.ClimbingAbility, r.SprintAbility, r.TTAbility,
			r.DescendingAbility, r.Handling, r.Endurance, r.Recovery, r.Consistency, r.TacticalAwareness,
			r.PunchRating(), r.RepeatabilityRating(), sr.ContractEnd, sr.Salary, sr.Morale, sr.Load, sr.RaceDays, boolInt(sr.Retired), sr.Potential,
			sr.NextTeam, sr.NextSalary, sr.NextContractEnd, joinDays(r.Peaks()), boolInt(sr.Prospect),
			sr.Injury, dateOrEmpty(sr.InjuredUntil), sr.Detrain); err != nil {
			return fmt.Errorf("saving season rider %d: %w", r.ID, err)
		}
	}
	return tx.Commit()
}

// ListSeasonRiders returns a season's riders (retired ones too), by ID.
func (db *DB) ListSeasonRiders(seasonID int64) ([]model.SeasonRider, error) {
	rows, err := db.Query(`SELECT rider_id, name, team, nationality, age, weight_kg, height_cm, ftp_watts,
		max_sprint_watts, vo2max_watts, cda, climbing_ability, sprint_ability, tt_ability, descending_ability,
		handling, endurance, recovery, consistency, tactical_awareness, punch, repeatability, contract_end, salary, morale, load,
		race_days, retired, potential, next_team, next_salary, next_contract_end, peaks, prospect,
		injury, injured_until, detrain
		FROM season_riders WHERE season_id = ? ORDER BY rider_id`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SeasonRider
	for rows.Next() {
		var sr model.SeasonRider
		var retired int
		var peaks string
		var prospect int
		var injuredUntil string
		r := &sr.Rider
		if err := rows.Scan(&r.ID, &r.Name, &r.Team, &r.Nationality, &r.Age, &r.WeightKg, &r.HeightCm,
			&r.FTPWatts, &r.MaxSprintWatts, &r.VO2MaxWatts, &r.CdA, &r.ClimbingAbility, &r.SprintAbility,
			&r.TTAbility, &r.DescendingAbility, &r.Handling, &r.Endurance, &r.Recovery, &r.Consistency,
			&r.TacticalAwareness, &r.Punch, &r.Repeatability, &sr.ContractEnd, &sr.Salary, &sr.Morale, &sr.Load, &sr.RaceDays, &retired,
			&sr.Potential, &sr.NextTeam, &sr.NextSalary, &sr.NextContractEnd, &peaks, &prospect,
			&sr.Injury, &injuredUntil, &sr.Detrain); err != nil {
			return nil, err
		}
		sr.Retired = retired != 0
		copy(r.PeakDays[:], splitDays(peaks))
		sr.Prospect = prospect != 0
		if injuredUntil != "" {
			sr.InjuredUntil = parseDate(injuredUntil)
		}
		out = append(out, sr)
	}
	return out, rows.Err()
}

// SaveSeasonEvents inserts new events (ID 0) or updates existing ones.
func (db *DB) SaveSeasonEvents(events []model.SeasonEvent) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range events {
		e := &events[i]
		if e.ID == 0 {
			res, err := tx.Exec(`INSERT INTO season_events (season_id, year, kind, ref_id, name, category, start_date, end_date, done)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, e.SeasonID, e.Year, e.Kind, e.RefID, e.Name, e.Category,
				e.Start.Format(dateLayout), e.End.Format(dateLayout), boolInt(e.Done))
			if err != nil {
				return err
			}
			if e.ID, err = res.LastInsertId(); err != nil {
				return err
			}
			continue
		}
		if _, err := tx.Exec(`UPDATE season_events SET done = ? WHERE id = ?`, boolInt(e.Done), e.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListSeasonEvents returns a season's calendar for a year, in date order.
func (db *DB) ListSeasonEvents(seasonID int64, year int) ([]model.SeasonEvent, error) {
	rows, err := db.Query(`SELECT id, season_id, year, kind, ref_id, name, category, start_date, end_date, done
		FROM season_events WHERE season_id = ? AND year = ? ORDER BY start_date, id`, seasonID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SeasonEvent
	for rows.Next() {
		var e model.SeasonEvent
		var start, end string
		var done int
		if err := rows.Scan(&e.ID, &e.SeasonID, &e.Year, &e.Kind, &e.RefID, &e.Name, &e.Category, &start, &end, &done); err != nil {
			return nil, err
		}
		e.Start, e.End, e.Done = parseDate(start), parseDate(end), done != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

// SaveSeasonResults replaces an event's results with the given ones.
func (db *DB) SaveSeasonResults(eventID int64, results []model.SeasonResult) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM season_results WHERE event_id = ?`, eventID); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO season_results (season_id, event_id, year, rider_id, team, kind, stage, position, gap_s, points)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, r := range results {
		if _, err := stmt.Exec(r.SeasonID, eventID, r.Year, r.RiderID, r.Team, r.Kind, r.Stage, r.Position, r.GapS, r.Points); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListSeasonResults returns a season's results for a year (eventID 0: all
// events), ordered by event, kind, stage and position.
func (db *DB) ListSeasonResults(seasonID int64, year int, eventID int64) ([]model.SeasonResult, error) {
	var rows *sql.Rows
	var err error
	q := `SELECT season_id, event_id, year, rider_id, team, kind, stage, position, gap_s, points FROM season_results WHERE season_id = ? AND year = ?`
	if eventID != 0 {
		rows, err = db.Query(q+` AND event_id = ? ORDER BY kind, stage, position`, seasonID, year, eventID)
	} else {
		rows, err = db.Query(q+` ORDER BY event_id, kind, stage, position`, seasonID, year)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SeasonResult
	for rows.Next() {
		var r model.SeasonResult
		if err := rows.Scan(&r.SeasonID, &r.EventID, &r.Year, &r.RiderID, &r.Team, &r.Kind, &r.Stage, &r.Position, &r.GapS, &r.Points); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// SaveEventEntries replaces an event's planned starters.
func (db *DB) SaveEventEntries(seasonID, eventID int64, riderIDs []int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM season_entries WHERE event_id = ?`, eventID); err != nil {
		return err
	}
	for _, id := range riderIDs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO season_entries (season_id, event_id, rider_id) VALUES (?, ?, ?)`, seasonID, eventID, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListSeasonEntries returns every planned start of a season: event ID ->
// rider IDs.
func (db *DB) ListSeasonEntries(seasonID int64) (map[int64][]int64, error) {
	rows, err := db.Query(`SELECT event_id, rider_id FROM season_entries WHERE season_id = ? ORDER BY event_id, rider_id`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]int64{}
	for rows.Next() {
		var e, r int64
		if err := rows.Scan(&e, &r); err != nil {
			return nil, err
		}
		out[e] = append(out[e], r)
	}
	return out, rows.Err()
}

// seasonMigrations add columns to season tables made by older builds.
var seasonMigrations = []string{
	`ALTER TABLE season_riders ADD COLUMN punch INTEGER NOT NULL DEFAULT 70`,
	`ALTER TABLE season_riders ADD COLUMN repeatability INTEGER NOT NULL DEFAULT 70`,
	`ALTER TABLE seasons ADD COLUMN phase TEXT NOT NULL DEFAULT 'racing'`,
	`ALTER TABLE seasons ADD COLUMN budget INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE season_riders ADD COLUMN potential REAL NOT NULL DEFAULT 1`,
	`ALTER TABLE season_riders ADD COLUMN next_team TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE season_riders ADD COLUMN next_salary INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE season_riders ADD COLUMN next_contract_end INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE season_riders ADD COLUMN peaks TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE seasons ADD COLUMN renewed_year INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE season_riders ADD COLUMN prospect INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN prospects_year INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN market_year INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN wishes_year INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE season_riders ADD COLUMN injury TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE season_riders ADD COLUMN injured_until TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE season_riders ADD COLUMN detrain REAL NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN camps_year INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN sponsor INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN sponsor_until INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE season_objectives ADD COLUMN sponsor INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN reputation REAL NOT NULL DEFAULT 0`,
	`ALTER TABLE seasons ADD COLUMN sacked INTEGER NOT NULL DEFAULT 0`,
}

func dateOrEmpty(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(dateLayout)
}

// ListWishes returns a season's riders' wishes (year 0: every year), oldest first.
func (db *DB) ListWishes(seasonID int64, year int) ([]model.Wish, error) {
	q := `SELECT id, season_id, year, rider_id, other_id, kind, event_id, amount, status, made FROM season_wishes WHERE season_id = ?`
	args := []any{seasonID}
	if year != 0 {
		q += ` AND year = ?`
		args = append(args, year)
	}
	rows, err := db.Query(q+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Wish
	for rows.Next() {
		var w model.Wish
		var made string
		if err := rows.Scan(&w.ID, &w.SeasonID, &w.Year, &w.RiderID, &w.OtherID, &w.Kind, &w.EventID, &w.Amount, &w.Status, &made); err != nil {
			return nil, err
		}
		w.Made = parseDate(made)
		out = append(out, w)
	}
	return out, rows.Err()
}

// SaveWishes inserts new wishes (ID 0, assigned) and updates the others.
func (db *DB) SaveWishes(ws []model.Wish) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range ws {
		w := &ws[i]
		if w.ID == 0 {
			res, err := tx.Exec(`INSERT INTO season_wishes (season_id, year, rider_id, other_id, kind, event_id, amount, status, made)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, w.SeasonID, w.Year, w.RiderID, w.OtherID, w.Kind, w.EventID, w.Amount, w.Status, w.Made.Format(dateLayout))
			if err != nil {
				return err
			}
			if w.ID, err = res.LastInsertId(); err != nil {
				return err
			}
			continue
		}
		if _, err := tx.Exec(`UPDATE season_wishes SET rider_id = ?, other_id = ?, amount = ?, status = ? WHERE id = ?`,
			w.RiderID, w.OtherID, w.Amount, w.Status, w.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListOffers returns a season's open contract offers, by rider and team.
func (db *DB) ListOffers(seasonID int64) ([]model.Offer, error) {
	rows, err := db.Query(`SELECT season_id, rider_id, team, salary, years, max_salary, decide_by
		FROM season_offers WHERE season_id = ? ORDER BY rider_id, team`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Offer
	for rows.Next() {
		var o model.Offer
		var date string
		if err := rows.Scan(&o.SeasonID, &o.RiderID, &o.Team, &o.Salary, &o.Years, &o.MaxSalary, &date); err != nil {
			return nil, err
		}
		o.DecideBy = parseDate(date)
		out = append(out, o)
	}
	return out, rows.Err()
}

// SaveOffers replaces a season's open contract offers.
func (db *DB) SaveOffers(seasonID int64, offers []model.Offer) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM season_offers WHERE season_id = ?`, seasonID); err != nil {
		return err
	}
	for _, o := range offers {
		if _, err := tx.Exec(`INSERT INTO season_offers (season_id, rider_id, team, salary, years, max_salary, decide_by)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, seasonID, o.RiderID, o.Team, o.Salary, o.Years, o.MaxSalary, o.DecideBy.Format(dateLayout)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveObjectives replaces a year's objectives from one source (the board's
// or the sponsor's).
func (db *DB) SaveObjectives(seasonID int64, year int, sponsor bool, objs []model.Objective) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM season_objectives WHERE season_id = ? AND year = ? AND sponsor = ?`, seasonID, year, boolInt(sponsor)); err != nil {
		return err
	}
	for _, o := range objs {
		if _, err := tx.Exec(`INSERT INTO season_objectives (season_id, year, kind, event_id, rider_id, target, text, weight, sponsor)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, seasonID, year, o.Kind, o.EventID, o.RiderID, o.Target, o.Text, o.Weight, boolInt(sponsor)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListObjectives returns a year's objectives.
func (db *DB) ListObjectives(seasonID int64, year int) ([]model.Objective, error) {
	rows, err := db.Query(`SELECT id, season_id, year, kind, event_id, rider_id, target, text, weight, sponsor
		FROM season_objectives WHERE season_id = ? AND year = ? ORDER BY id`, seasonID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Objective
	for rows.Next() {
		var o model.Objective
		if err := rows.Scan(&o.ID, &o.SeasonID, &o.Year, &o.Kind, &o.EventID, &o.RiderID, &o.Target, &o.Text, &o.Weight, &o.Sponsor); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// AddNews appends lines to a season's news feed.
func (db *DB) AddNews(items []model.NewsItem) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, n := range items {
		if _, err := tx.Exec(`INSERT INTO season_news (season_id, year, date, text, mine) VALUES (?, ?, ?, ?, ?)`,
			n.SeasonID, n.Year, n.Date.Format(dateLayout), n.Text, boolInt(n.Mine)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListNews returns a season's latest news, newest first.
func (db *DB) ListNews(seasonID int64, limit int) ([]model.NewsItem, error) {
	rows, err := db.Query(`SELECT season_id, year, date, text, mine FROM season_news WHERE season_id = ? ORDER BY id DESC LIMIT ?`, seasonID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.NewsItem
	for rows.Next() {
		var n model.NewsItem
		var date string
		var mine int
		if err := rows.Scan(&n.SeasonID, &n.Year, &date, &n.Text, &mine); err != nil {
			return nil, err
		}
		n.Date, n.Mine = parseDate(date), mine != 0
		out = append(out, n)
	}
	return out, rows.Err()
}

// joinDays and splitDays store a rider's peak days ("95,111").
func joinDays(ds []float64) string {
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = strconv.FormatFloat(d, 'f', -1, 64)
	}
	return strings.Join(parts, ",")
}

func splitDays(s string) []float64 {
	var out []float64
	for _, p := range strings.Split(s, ",") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(p), 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

// ListCamps returns a season's training camps in a year, by start date.
func (db *DB) ListCamps(seasonID int64, year int) ([]model.Camp, error) {
	rows, err := db.Query(`SELECT id, season_id, year, rider_id, event_id, kind, start, end_date FROM season_camps
		WHERE season_id = ? AND year = ? ORDER BY start, id`, seasonID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Camp
	for rows.Next() {
		var c model.Camp
		var start, end string
		if err := rows.Scan(&c.ID, &c.SeasonID, &c.Year, &c.RiderID, &c.EventID, &c.Kind, &start, &end); err != nil {
			return nil, err
		}
		c.Start, c.End = parseDate(start), parseDate(end)
		out = append(out, c)
	}
	return out, rows.Err()
}

// AddCamp saves a new training camp (its ID is set).
func (db *DB) AddCamp(c *model.Camp) error {
	res, err := db.Exec(`INSERT INTO season_camps (season_id, year, rider_id, event_id, kind, start, end_date) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.SeasonID, c.Year, c.RiderID, c.EventID, c.Kind, c.Start.Format(dateLayout), c.End.Format(dateLayout))
	if err != nil {
		return err
	}
	c.ID, err = res.LastInsertId()
	return err
}

// DeleteCamp removes a training camp.
func (db *DB) DeleteCamp(seasonID, id int64) error {
	_, err := db.Exec(`DELETE FROM season_camps WHERE season_id = ? AND id = ?`, seasonID, id)
	return err
}

// ListLeads returns the player's chosen leaders in a year: event -> rider.
func (db *DB) ListLeads(seasonID int64, year int) (map[int64]int64, error) {
	rows, err := db.Query(`SELECT event_id, rider_id FROM season_leads WHERE season_id = ? AND year = ?`, seasonID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int64{}
	for rows.Next() {
		var e, r int64
		if err := rows.Scan(&e, &r); err != nil {
			return nil, err
		}
		out[e] = r
	}
	return out, rows.Err()
}

// SetLead sets the player's leader for an event (riderID 0: none).
func (db *DB) SetLead(seasonID int64, year int, eventID, riderID int64) error {
	if riderID == 0 {
		_, err := db.Exec(`DELETE FROM season_leads WHERE season_id = ? AND event_id = ?`, seasonID, eventID)
		return err
	}
	_, err := db.Exec(`INSERT INTO season_leads (season_id, event_id, year, rider_id) VALUES (?, ?, ?, ?)
		ON CONFLICT(season_id, event_id) DO UPDATE SET rider_id = excluded.rider_id`, seasonID, eventID, year, riderID)
	return err
}

// FillSeasonNationalities gives a season's riders without a nationality
// the game's (saves made before riders had one).
func (db *DB) FillSeasonNationalities(seasonID int64) error {
	_, err := db.Exec(`UPDATE season_riders SET nationality = COALESCE((SELECT r.nationality FROM riders r WHERE r.id = season_riders.rider_id), '')
		WHERE season_id = ? AND nationality = ''`, seasonID)
	return err
}

// ListStaff returns the player's staff: role -> staff member.
func (db *DB) ListStaff(seasonID int64) (map[string]model.Staff, error) {
	rows, err := db.Query(`SELECT role, name, nationality, rating, salary, hired FROM season_staff WHERE season_id = ?`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]model.Staff{}
	for rows.Next() {
		st := model.Staff{SeasonID: seasonID}
		if err := rows.Scan(&st.Role, &st.Name, &st.Nationality, &st.Rating, &st.Salary, &st.Hired); err != nil {
			return nil, err
		}
		out[st.Role] = st
	}
	return out, rows.Err()
}

// SetStaff puts a staff member in his role (replacing whoever held it).
func (db *DB) SetStaff(st model.Staff) error {
	_, err := db.Exec(`INSERT INTO season_staff (season_id, role, name, nationality, rating, salary, hired) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(season_id, role) DO UPDATE SET name = excluded.name, nationality = excluded.nationality,
		rating = excluded.rating, salary = excluded.salary, hired = excluded.hired`,
		st.SeasonID, st.Role, st.Name, st.Nationality, st.Rating, st.Salary, st.Hired)
	return err
}

// ListCareer returns the player's years as a manager, oldest first.
func (db *DB) ListCareer(seasonID int64) ([]model.CareerYear, error) {
	rows, err := db.Query(`SELECT year, team, team_rank, confidence, satisfaction, reputation, outcome
		FROM season_career WHERE season_id = ? ORDER BY year`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.CareerYear
	for rows.Next() {
		c := model.CareerYear{SeasonID: seasonID}
		if err := rows.Scan(&c.Year, &c.Team, &c.TeamRank, &c.Confidence, &c.Satisfaction, &c.Reputation, &c.Outcome); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SaveCareerYear records (or replaces) a year of the player's career.
func (db *DB) SaveCareerYear(c model.CareerYear) error {
	_, err := db.Exec(`INSERT INTO season_career (season_id, year, team, team_rank, confidence, satisfaction, reputation, outcome)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(season_id, year) DO UPDATE SET team = excluded.team,
		team_rank = excluded.team_rank, confidence = excluded.confidence, satisfaction = excluded.satisfaction,
		reputation = excluded.reputation, outcome = excluded.outcome`,
		c.SeasonID, c.Year, c.Team, c.TeamRank, c.Confidence, c.Satisfaction, c.Reputation, c.Outcome)
	return err
}

// ListJobs returns the teams offering the player a job for a year.
func (db *DB) ListJobs(seasonID int64, year int) ([]string, error) {
	rows, err := db.Query(`SELECT team FROM season_jobs WHERE season_id = ? AND year = ? ORDER BY rowid`, seasonID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// SaveJobs replaces the job offers for a year.
func (db *DB) SaveJobs(seasonID int64, year int, teams []string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM season_jobs WHERE season_id = ? AND year = ?`, seasonID, year); err != nil {
		return err
	}
	for _, t := range teams {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO season_jobs (season_id, year, team) VALUES (?, ?, ?)`, seasonID, year, t); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteStaff removes the player's staff (he has moved to another team).
func (db *DB) DeleteStaff(seasonID int64) error {
	_, err := db.Exec(`DELETE FROM season_staff WHERE season_id = ?`, seasonID)
	return err
}

// ListTeamStaff returns the AI teams' staff: team -> role -> staff member.
func (db *DB) ListTeamStaff(seasonID int64) (map[string]map[string]model.Staff, error) {
	rows, err := db.Query(`SELECT team, role, name, nationality, rating, salary, hired FROM season_team_staff WHERE season_id = ?`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]model.Staff{}
	for rows.Next() {
		var team string
		st := model.Staff{SeasonID: seasonID}
		if err := rows.Scan(&team, &st.Role, &st.Name, &st.Nationality, &st.Rating, &st.Salary, &st.Hired); err != nil {
			return nil, err
		}
		if out[team] == nil {
			out[team] = map[string]model.Staff{}
		}
		out[team][st.Role] = st
	}
	return out, rows.Err()
}

// SetTeamStaff puts a staff member in a role at an AI team.
func (db *DB) SetTeamStaff(team string, st model.Staff) error {
	_, err := db.Exec(`INSERT INTO season_team_staff (season_id, team, role, name, nationality, rating, salary, hired) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(season_id, team, role) DO UPDATE SET name = excluded.name, nationality = excluded.nationality,
		rating = excluded.rating, salary = excluded.salary, hired = excluded.hired`,
		st.SeasonID, team, st.Role, st.Name, st.Nationality, st.Rating, st.Salary, st.Hired)
	return err
}

// DeleteTeamStaff removes an AI team's staff (the player has taken it over).
func (db *DB) DeleteTeamStaff(seasonID int64, team string) error {
	_, err := db.Exec(`DELETE FROM season_team_staff WHERE season_id = ? AND team = ?`, seasonID, team)
	return err
}

// ListManagers returns the AI teams' managers by team (a team missing has
// a vacancy).
func (db *DB) ListManagers(seasonID int64) (map[string]model.Manager, error) {
	rows, err := db.Query(`SELECT team, name, nationality, reputation, since, poor FROM season_managers WHERE season_id = ?`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]model.Manager{}
	for rows.Next() {
		m := model.Manager{SeasonID: seasonID}
		if err := rows.Scan(&m.Team, &m.Name, &m.Nationality, &m.Reputation, &m.Since, &m.Poor); err != nil {
			return nil, err
		}
		out[m.Team] = m
	}
	return out, rows.Err()
}

// SetManager puts (or updates) an AI team's manager.
func (db *DB) SetManager(m model.Manager) error {
	_, err := db.Exec(`INSERT INTO season_managers (season_id, team, name, nationality, reputation, since, poor) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(season_id, team) DO UPDATE SET name = excluded.name, nationality = excluded.nationality,
		reputation = excluded.reputation, since = excluded.since, poor = excluded.poor`,
		m.SeasonID, m.Team, m.Name, m.Nationality, m.Reputation, m.Since, m.Poor)
	return err
}

// DeleteManager leaves a team without a manager (a vacancy).
func (db *DB) DeleteManager(seasonID int64, team string) error {
	_, err := db.Exec(`DELETE FROM season_managers WHERE season_id = ? AND team = ?`, seasonID, team)
	return err
}

// GetRacePlan returns the player's plan for an event (nil: none made).
func (db *DB) GetRacePlan(seasonID, eventID int64) (*model.RacePlan, error) {
	p := model.RacePlan{SeasonID: seasonID, EventID: eventID}
	var hard string
	err := db.QueryRow(`SELECT year, aim, brk, hard_on, attack_on FROM season_plans WHERE season_id = ? AND event_id = ?`, seasonID, eventID).
		Scan(&p.Year, &p.Aim, &p.Break, &hard, &p.AttackOn)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if hard != "" {
		p.HardOn = strings.Split(hard, ",")
	}
	return &p, nil
}

// ListRacePlans returns the events of a year the player has planned.
func (db *DB) ListRacePlans(seasonID int64, year int) (map[int64]bool, error) {
	rows, err := db.Query(`SELECT event_id FROM season_plans WHERE season_id = ? AND year = ?`, seasonID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var e int64
		if err := rows.Scan(&e); err != nil {
			return nil, err
		}
		out[e] = true
	}
	return out, rows.Err()
}

// SetRacePlan saves the player's plan for an event (nil-like plans are
// still saved: "leave it to the team" is a plan, so he isn't asked again).
func (db *DB) SetRacePlan(p model.RacePlan) error {
	_, err := db.Exec(`INSERT INTO season_plans (season_id, event_id, year, aim, brk, hard_on, attack_on) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(season_id, event_id) DO UPDATE SET year = excluded.year, aim = excluded.aim, brk = excluded.brk,
		hard_on = excluded.hard_on, attack_on = excluded.attack_on`,
		p.SeasonID, p.EventID, p.Year, p.Aim, p.Break, strings.Join(p.HardOn, ","), p.AttackOn)
	return err
}
