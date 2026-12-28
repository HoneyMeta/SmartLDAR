package ldar

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/emission"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// The longer detection interval: GB 31570, 31571 and 31572 5.3.3 e) (2024 amendments) and some
// local standards let a point without a leak in three consecutive detection cycles go up to
// twice as long between detections, until a detection finds a leak. The standards leave open
// what a cycle is; the count here is the careful one:
//
//   - a cycle is a calendar period of the regular interval (quarter, half-year) with a periodic
//     detection in it, so three detections in one month are one cycle, not three;
//   - a leak found in any way, a missed cycle, and a record that cannot stand as evidence
//     (incomplete, flameout, no passed instrument check that day, taken while an earlier leak
//     was not yet repaired, or refused in a review) start the count again; an organization that reads the frequency as the time between two
//     detections only has also missed a cycle when that time was too long;
//   - with the longer interval both readings of the frequency hold at once: the time between two
//     detections never gets longer than twice the regular interval, whatever the frequency
//     basis, and of two calendar periods in a row one has a detection;
//   - after a leak seen between two detections the next one is due a regular interval later, but
//     not later than it was before.

// FrequencyExtensions are the values of the setting qc.frequency_extension: whether the longer
// interval is used at all. An enterprise whose permit fixes the frequency turns it off.
var FrequencyExtensions = []string{"allow", "off"}

// cycleEvent is one detection as the count of cycles sees it.
type cycleEvent struct {
	at      time.Time
	reading bool // a periodic detection with an instrument; false: a leak found in another way
	clean   bool // no leak, and the record can stand as evidence
}

// cycleRule is what followCycles needs to know about a point's interval.
type cycleRule struct {
	months int  // regular interval
	longer int  // interval after enough clean cycles; 0: no longer interval
	after  int  // clean cycles it takes
	strict bool // an interval that was too long breaks the row of cycles (frequency basis "interval")
}

// cycleView is the state of a point's detection cycles at a moment.
type cycleView struct {
	late        bool // some interval was longer than allowed
	lateMonths  int  // the interval that was exceeded
	missed      bool // a calendar period without the detection it needed
	calendar    bool // the interval divides a year, so there are calendar periods
	eased       bool // more than the regular interval passed, and the longer one allowed it
	extended    bool // the longer interval applies now
	cleanCycles int  // consecutive clean cycles up to now
	last        time.Time
	due         time.Time // the next detection is due before this moment, however the frequency is read; zero without a detection
}

// periodOf numbers the calendar periods of months; periodStart is its inverse.
func periodOf(t time.Time, months int, loc *time.Location) int {
	t = t.In(loc)
	return (t.Year()*12 + int(t.Month()) - 1) / months
}

func periodStart(k, months int, loc *time.Location) time.Time {
	return time.Date(0, time.Month(k*months+1), 1, 0, 0, 0, 0, loc)
}

// addMonths adds months without running over the end of a shorter month: six months from
// August 31 end on February 28, not on March 3.
func addMonths(t time.Time, months int) time.Time {
	r := t.AddDate(0, months, 0)
	if r.Day() != t.Day() {
		r = r.AddDate(0, 0, -r.Day())
	}
	return r
}

// followCycles walks through a point's detections in time order and looks at both readings of
// the frequency: the time between two detections, and a detection in every calendar period (in
// one of two while the longer interval applies). Breaches count from y0 on; what was before
// only decides which interval applies. Without a detection before the first one, the first
// interval starts at start, and calendar periods count from life on.
func followCycles(ev []cycleEvent, rule cycleRule, y0, start, life, end time.Time, noMedium []emission.Window, loc *time.Location) cycleView {
	v := cycleView{calendar: rule.months > 0 && 12%rule.months == 0}
	begin := func(k int) time.Time { return periodStart(k, rule.months, loc) }

	cursor := start                          // since when the time runs
	last := periodOf(life, rule.months, loc) // the last period that needs no detection any more
	if !begin(last).Before(life) {
		last--
	}
	if i := slices.IndexFunc(ev, func(e cycleEvent) bool { return e.reading }); i >= 0 {
		if ev[i].at.Before(start) {
			cursor = ev[i].at
		}
		last = min(last, periodOf(ev[i].at, rule.months, loc)-1)
	}
	streak, longer := 0, false
	eased := false // the longer interval applied after the last detection, v.last
	limit := func() int {
		if longer {
			return rule.longer
		}
		return rule.months
	}
	// limitOf is when a detection at b comes too late after one at a: months and a day later,
	// not counting the time without medium.
	limitOf := func(a, b time.Time, months int) time.Time {
		until := a.AddDate(0, months, 1)
		if months > rule.months {
			until = addMonths(a, months).AddDate(0, 0, 1)
		}
		return until.Add(idle(noMedium, a, b))
	}
	stopped := func(k int) bool { return idle(noMedium, begin(k), begin(k+1)) >= begin(k+1).Sub(begin(k)) }
	// pass moves on to time t in period k, with nothing detected since; it returns how many
	// periods in between had no detection.
	pass := func(t time.Time, k int) (empty int) {
		counts, broken, skipped := !t.Before(y0), false, false
		tooLate := func(months int) {
			if counts && !v.late {
				v.late, v.lateMonths = true, months
			}
		}
		if t.After(limitOf(cursor, t, limit())) {
			tooLate(limit())
			broken = rule.strict || !v.calendar
		}
		// After more than the longer interval nothing is eased any more: no calendar period
		// since the last detection may be skipped either.
		tooLong := eased && t.After(limitOf(v.last, t, rule.longer))
		if tooLong {
			tooLate(rule.longer)
			last, broken = min(last, periodOf(v.last, rule.months, loc)), true
		}
		for j := last + 1; v.calendar && j < k; j++ {
			if stopped(j) {
				continue
			}
			if empty++; empty == 1 && longer && !tooLong {
				skipped = true
				continue
			}
			broken = true
			if a := begin(j); !a.Before(y0) && !a.Before(life) {
				v.missed = true
				if longer {
					tooLate(rule.longer)
				}
			}
		}
		if counts && eased && !broken && (skipped || t.After(limitOf(v.last, t, rule.months))) {
			v.eased = true
		}
		if broken {
			streak, longer, eased = 0, false, false
		}
		return empty
	}
	counted, spoiled := -1, -1 // the periods of the last clean cycle and of the last leak or unusable record
	for _, e := range ev {
		if !e.at.Before(end) {
			break
		}
		k := periodOf(e.at, rule.months, loc)
		empty := pass(e.at, k)
		if !e.reading { // the regular interval is back, from now on
			if longer {
				cursor = e.at
				if last = k; empty > 0 {
					last-- // this period needs a detection in any case
				}
			}
			streak, longer, spoiled = 0, false, k
			continue
		}
		switch {
		case !e.clean:
			streak, longer, spoiled = 0, false, k
		case k == spoiled || (streak > 0 && k == counted):
		default:
			streak, counted = streak+1, k
			longer = rule.longer > rule.months && streak >= rule.after
		}
		cursor, last, v.last, eased = e.at, k, e.at, longer
	}
	if !v.last.IsZero() {
		v.due = addMonths(cursor, limit()).Add(idle(noMedium, cursor, end))
		if eased {
			v.due = earlier(v.due, addMonths(v.last, rule.longer).Add(idle(noMedium, v.last, end)))
		}
		if v.calendar { // by the end of the next period with medium, or of the second one
			need, k := 1, last
			if longer {
				need = 2
			}
			for need > 0 {
				if k++; !stopped(k) {
					need--
				}
			}
			v.due = earlier(v.due, begin(k+1))
		}
	}
	pass(end, periodOf(end, rule.months, loc))
	v.cleanCycles, v.extended = streak, longer
	return v
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// evidence is what decides whether a record can stand for a clean cycle, apart from the record.
type evidence struct {
	loc     *time.Location
	refused map[pointYear]bool           // a reviewer did not accept the point's data of the year
	leaking map[uid][]emission.Window    // from the discovery of a leak to the closing of its repair
	checks  map[uid]map[int64][]checkRow // instrument → day (unix seconds of local midnight) → checks
}

type pointYear struct {
	point uid
	year  int
}

func eachRow(ctx context.Context, q querier, sql string, args []any, fn func(pgx.Rows) error) error {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func readEvidence(ctx context.Context, q querier, loc *time.Location, ent string, until time.Time) (evidence, error) {
	v := evidence{loc: loc, refused: map[pointYear]bool{}, leaking: map[uid][]emission.Window{}, checks: map[uid]map[int64][]checkRow{}}
	if err := eachRow(ctx, q, `SELECT DISTINCT point_id, year FROM check_override WHERE enterprise_id = $1 AND decision = 'reject'`, []any{ent}, func(rows pgx.Rows) error {
		var x pointYear
		if err := rows.Scan(&x.point, &x.year); err != nil {
			return err
		}
		v.refused[x] = true
		return nil
	}); err != nil {
		return v, err
	}
	if err := eachRow(ctx, q, `SELECT point_id, found_at, coalesce(closed_at, $2) FROM repair WHERE enterprise_id = $1 AND status <> 'cancelled' AND found_at < $2`, []any{ent, until}, func(rows pgx.Rows) error {
		var pt uid
		var w emission.Window
		if err := rows.Scan(&pt, &w.From, &w.To); err != nil {
			return err
		}
		v.leaking[pt] = append(v.leaking[pt], w)
		return nil
	}); err != nil {
		return v, err
	}
	err := eachRow(ctx, q, `SELECT instrument_id, kind, checked_at, passed FROM instrument_check
		WHERE org_id = (SELECT org_id FROM enterprise WHERE id = $1) AND NOT voided AND checked_at < $2`, []any{ent, until}, func(rows pgx.Rows) error {
		var inst uid
		var c checkRow
		if err := rows.Scan(&inst, &c.kind, &c.at, &c.passed); err != nil {
			return err
		}
		if v.checks[inst] == nil {
			v.checks[inst] = map[int64][]checkRow{}
		}
		k := dayOf(c.at, loc).Unix()
		v.checks[inst][k] = append(v.checks[inst][k], c)
		return nil
	})
	return v, err
}

// unchecked is rule C4: the instrument has no passed check that day before the detection. An
// imported record rests on the importer's word, unless a check in the system speaks against it.
func unchecked(checks map[uid]map[int64][]checkRow, loc *time.Location, instrument uid, imported int8, at time.Time) bool {
	if instrument == noUID && imported != 2 {
		return false
	}
	day := checks[instrument][dayOf(at, loc).Unix()]
	return !passedCheckBefore(day, at) && (imported != 1 || slices.ContainsFunc(day, func(c checkRow) bool { return !c.passed }))
}

// cycleHistory reads the detections of points that count for their cycles, from the first one
// up to until, in time order. It gives the state of the records as they are now: voided ones
// are gone.
func cycleHistory(ctx context.Context, q querier, v evidence, ent string, points []string, until time.Time) (map[uid][]cycleEvent, error) {
	out := make(map[uid][]cycleEvent, len(points))
	if len(points) == 0 {
		return out, nil
	}
	err := eachRow(ctx, q, `SELECT point_id, started_at, kind = 'periodic' AND method = 'instrument',
			NOT is_leak AND NOT flameout AND sv IS NOT NULL AND reading IS NOT NULL AND background IS NOT NULL AND instrument_model <> '' AND instrument_serial <> ''
				AND (import_id IS NULL OR NOT raw ? 'mismatch'),
			coalesce(instrument_id, '00000000-0000-0000-0000-000000000000'::uuid),
			CASE WHEN import_id IS NULL THEN 0 WHEN import_id IN (SELECT id FROM detection_import WHERE enterprise_id = $1 AND checks_confirmed) THEN 1 ELSE 2 END
		FROM detection WHERE enterprise_id = $1 AND point_id = ANY($2::uuid[]) AND NOT voided AND started_at < $3
			AND ((kind = 'periodic' AND method = 'instrument') OR is_leak)`, []any{ent, points, until}, func(rows pgx.Rows) error {
		var pt, instrument uid
		var e cycleEvent
		var imported int32
		if err := rows.Scan(&pt, &e.at, &e.reading, &e.clean, &instrument, &imported); err != nil {
			return err
		}
		e.at = e.at.In(v.loc)
		e.clean = e.clean && !v.refused[pointYear{pt, e.at.Year()}] && !unchecked(v.checks, v.loc, instrument, int8(imported), e.at) &&
			!slices.ContainsFunc(v.leaking[pt], func(w emission.Window) bool { return !e.at.Before(w.From) && e.at.Before(w.To) })
		out[pt] = append(out[pt], e)
		return nil
	})
	for _, ev := range out {
		slices.SortFunc(ev, func(a, b cycleEvent) int { return a.at.Compare(b.at) })
	}
	return out, err
}

// idleTimes are the times without process medium up to until, by point, group and unit.
type idleTimes struct{ point, group, unit map[string][]emission.Window }

func (t idleTimes) of(point, group, unit string) []emission.Window {
	return append(append(append([]emission.Window{}, t.point[point]...), t.group[group]...), t.unit[unit]...)
}

func readIdleTimes(ctx context.Context, q querier, ent string, until time.Time) (idleTimes, error) {
	t := idleTimes{map[string][]emission.Window{}, map[string][]emission.Window{}, map[string][]emission.Window{}}
	rows, err := q.Query(ctx, `SELECT unit_id::text, coalesce(group_id::text, ''), coalesce(point_id::text, ''), started_at, coalesce(ended_at, $2)
		FROM no_medium_period WHERE enterprise_id = $1 AND started_at < $2`, ent, until)
	if err != nil {
		return t, err
	}
	defer rows.Close()
	for rows.Next() {
		var u, g, pt string
		var w emission.Window
		if err := rows.Scan(&u, &g, &pt, &w.From, &w.To); err != nil {
			return t, err
		}
		switch {
		case pt != "":
			t.point[pt] = append(t.point[pt], w)
		case g != "":
			t.group[g] = append(t.group[g], w)
		default:
			t.unit[u] = append(t.unit[u], w)
		}
	}
	return t, rows.Err()
}

// ruleOf joins the regular interval with the longer one the standards in force provide for.
func (s *Service) ruleOf(std, comp, medium, basis string, allow bool) (cycleRule, params.LongerInterval, error) {
	f, err := s.A.Params.Frequency(std, comp, medium)
	if err != nil {
		return cycleRule{}, params.LongerInterval{}, err
	}
	r := cycleRule{months: f.Months, strict: basis == "interval"}
	if !allow {
		return r, params.LongerInterval{}, nil
	}
	l, ok := s.A.Params.Longer(std, comp, medium)
	if ok {
		r.longer, r.after = l.Months, l.After
	}
	return r, l, nil
}

// frequencyExtension reads the setting qc.frequency_extension.
func (s *Service) frequencyExtension(ctx context.Context, q querier, ent string) (bool, error) {
	var v string
	err := one(ctx, q, `SELECT value #>> '{}' FROM org_setting
		WHERE org_id = (SELECT org_id FROM enterprise WHERE id = $1) AND key = 'qc.frequency_extension'`, []any{ent}, &v)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	return v != "off", err
}

func extensionSetting(on bool) string {
	if on {
		return FrequencyExtensions[0]
	}
	return FrequencyExtensions[1]
}
