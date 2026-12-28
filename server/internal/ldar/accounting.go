package ldar

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/emission"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// CheckRulesVersion identifies the compliance self-check rule set stored with every run.
const CheckRulesVersion = "selfcheck-2026.4"

// Finding is one self-check result for a point.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity string   `json:"severity"` // fail: data does not meet 10.1 → average method; warn: reported only
	Message  string   `json:"message"`
	Key      string   `json:"key,omitempty"`  // message template ({p0}, {p1}…) the web client translates
	Args     []string `json:"args,omitempty"` // values for the template
	Ref      string   `json:"ref"`
	Override string   `json:"override,omitempty"`
}

// tk marks a fixed Chinese text or message template that the web client translates with t();
// tests/i18n-check.mjs checks that each one has an English translation.
func tk(s string) string { return s }

// say fills a tk template with its arguments. The Chinese text is what reports and the assistant see;
// the template and arguments let the web client show the message in the user's language.
func say(tmpl string, args ...any) (text string, vals []string) {
	text = tmpl
	for i, a := range args {
		v := fmt.Sprint(a)
		vals = append(vals, v)
		text = strings.ReplaceAll(text, fmt.Sprintf("{p%d}", i), v)
	}
	return text, vals
}

// processRule is one process-level self-check count (C6–C8).
func processRule(rule string, count int, tmpl string, args ...any) map[string]any {
	msg, vals := say(tmpl, args...)
	return map[string]any{"rule": rule, "severity": "warn", "count": count, "message": msg, "key": tmpl, "args": vals}
}

// PointCheck is the self-check result of a point.
type PointCheck struct {
	PointID    string    `json:"point_id"`
	Code       string    `json:"code"`
	UnitID     string    `json:"unit_id"`
	UnitName   string    `json:"unit_name"`
	Component  string    `json:"component"`
	Accessible bool      `json:"accessible"`
	Exempt     bool      `json:"exempt,omitempty"` // exempt from detection under the unit's standards
	Method     string    `json:"method"`           // correlation or average
	Detections int       `json:"detections"`
	Findings   []Finding `json:"findings"`

	needsHistory bool // C2 has to be judged with the longer interval, see checkAll
}

type pointRow struct {
	key                                                     uid
	id, code, unitID, unitName, comp, medium, std, industry string
	material, group, exempt                                 string
	accessible                                              bool
	wfTOC, wfCH4                                            float64
	inService, removedOn                                    *time.Time
	createdAt                                               time.Time
	composition                                             map[string]float64
}

// uid is a UUID as scanned from the database: no allocation, and usable as a map key.
type uid = [16]byte

var noUID uid

func uidString(u uid) string { return uuid.UUID(u).String() }

// detRow is a detection as the self-check and the accounting need it. It holds no pointers, so
// the garbage collector does not scan the hundreds of thousands of them a year can have.
type detRow struct {
	id, point, instrument, detector uid   // instrument: noUID when none
	start, end                      int64 // unix nanoseconds
	sv                              float64
	hasSV, periodic, isLeak, counts bool
	incomplete                      int8 // C3: missing model, serial or reading (1) and background (1)
	imported                        int8 // from a sheet: 1 when the importer vouched for the daily instrument checks, else 2
	mismatch                        bool // from a sheet whose value is not what its reading gives
}

func (x detRow) at(loc *time.Location) time.Time { return time.Unix(0, x.start).In(loc) }

type dataset struct {
	ent       string
	year      int
	asOf      time.Time
	y0, y1    time.Time
	points    []pointRow
	rows      [][]detRow       // the year's periodic detections and counted re-tests: time slices, each in time order
	periodic  map[uid][]detRow // periodic detections in the year, by point
	prevLast  map[uid]detRow   // last periodic detection before the year
	retests   map[uid][]detRow // counted passing re-tests in the year
	noMedium  map[string][]emission.Window
	unitNoMed map[string][]emission.Window
	grpNoMed  map[string][]emission.Window
	openAtY0  map[string]bool              // repair still open at the start of the year (carried leak)
	checks    map[uid]map[int64][]checkRow // instrument → day (unix seconds of local midnight) → checks
	freq      map[string]freqMemo
	overrides map[string]map[string]string
	minDwell  float64
	minGap    float64
	freqBasis string               // how C2 reads the detection frequency, see FrequencyBases
	freqLong  bool                 // the longer interval after clean cycles is used, see FrequencyExtensions
	history   map[uid][]cycleEvent // all detections of the points that C2 looks at again with it
	idle      idleTimes            // for the same points, from the first detection on
}

type freqMemo struct {
	rule   params.FrequencyRule
	longer params.LongerInterval // zero: none
	err    error
}

// frequency memoises the frequency rule per standard, component and medium for one run.
func (s *Service) frequency(d *dataset, std, comp, medium string) freqMemo {
	k := std + "|" + comp + "|" + medium
	m, ok := d.freq[k]
	if !ok {
		m.rule, m.err = s.A.Params.Frequency(std, comp, medium)
		if l, ok := s.A.Params.Longer(std, comp, medium); ok && d.freqLong {
			m.longer = l
		}
		d.freq[k] = m
	}
	return m
}

type checkRow struct {
	kind   string
	at     time.Time
	passed bool
}

// each runs a query and calls fn for every row.
func (s *Service) each(ctx context.Context, sql string, args []any, fn func(pgx.Rows) error) error {
	rows, err := s.A.DB.Query(ctx, sql, args...)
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

// splitRange splits [from, to) into n consecutive ranges (one empty range when to ≤ from).
// interner hands out one shared string per distinct value.
type interner map[string]string

func (in interner) get(b []byte) string {
	if v, ok := in[string(b)]; ok {
		return v
	}
	v := string(b)
	in[v] = v
	return v
}

// mergeByCode merges point slices that are each sorted by code.
func mergeByCode(runs [][]pointRow) []pointRow {
	for len(runs) > 1 {
		var next [][]pointRow
		for i := 0; i < len(runs); i += 2 {
			if i+1 == len(runs) {
				next = append(next, runs[i])
				continue
			}
			a, b := runs[i], runs[i+1]
			out := make([]pointRow, 0, len(a)+len(b))
			for len(a) > 0 && len(b) > 0 {
				if b[0].code < a[0].code {
					out, b = append(out, b[0]), b[1:]
				} else {
					out, a = append(out, a[0]), a[1:]
				}
			}
			next = append(next, append(append(out, a...), b...))
		}
		runs = next
	}
	if len(runs) == 0 {
		return nil
	}
	return runs[0]
}

func splitRange(from, to time.Time, n int) [][2]time.Time {
	if !from.Before(to) || n < 2 {
		return [][2]time.Time{{from, to}}
	}
	step := to.Sub(from) / time.Duration(n)
	out := make([][2]time.Time, n)
	for i := range out {
		out[i] = [2]time.Time{from.Add(time.Duration(i) * step), from.Add(time.Duration(i+1) * step)}
	}
	out[n-1][1] = to
	return out
}

// checkAll runs the per-point rules on every point, in chunks side by side; the result is in
// point order. The few points that break the regular detection interval where a standard allows
// a longer one are checked again with all their earlier detections.
func (s *Service) checkAll(ctx context.Context, d *dataset) ([]PointCheck, error) {
	for _, pt := range d.points { // fill the frequency memo first: the workers only read it
		s.frequency(d, pt.std, pt.comp, pt.medium)
	}
	out := make([]PointCheck, len(d.points))
	todo := make([]int, len(d.points))
	for i := range todo {
		todo[i] = i
	}
	run := func(list []int) {
		const chunks = 4
		size := (len(list) + chunks - 1) / chunks
		var wg sync.WaitGroup
		for lo := 0; lo < len(list); lo += size {
			part := list[lo:min(lo+size, len(list))]
			wg.Add(1)
			go func() {
				defer wg.Done()
				for _, i := range part {
					out[i] = s.checkPoint(d, d.points[i])
				}
			}()
		}
		wg.Wait()
	}
	run(todo)
	var again []int
	for i := range out {
		if out[i].needsHistory {
			again = append(again, i)
		}
	}
	if len(again) == 0 {
		return out, nil
	}
	if err := s.loadHistory(ctx, d, again); err != nil {
		return nil, err
	}
	run(again)
	return out, nil
}

// loadHistory reads the detections before and in the year for the points at the given places,
// in four parts side by side.
func (s *Service) loadHistory(ctx context.Context, d *dataset, at []int) error {
	end := d.y1
	if d.asOf.Before(end) {
		end = d.asOf
	}
	evid, err := readEvidence(ctx, s.A.DB, s.A.Loc, d.ent, end)
	if err != nil {
		return err
	}
	const parts = 4
	got := make([]map[uid][]cycleEvent, parts)
	fns := []func() error{func() (err error) {
		d.idle, err = readIdleTimes(ctx, s.A.DB, d.ent, end)
		return err
	}}
	for n := range parts {
		var ids []string
		for i := n; i < len(at); i += parts {
			ids = append(ids, d.points[at[i]].id)
		}
		fns = append(fns, func() (err error) {
			got[n], err = cycleHistory(ctx, s.A.DB, evid, d.ent, ids, end)
			return err
		})
	}
	if err := app.Parallel(parts+1, fns...); err != nil {
		return err
	}
	d.history = make(map[uid][]cycleEvent, len(at))
	for _, i := range at { // a point without a row is looked at, too: it is not asked for again
		d.history[d.points[i].key] = nil
	}
	for _, m := range got {
		for k, ev := range m {
			d.history[k] = ev
		}
	}
	return nil
}

type unitInfo struct{ name, std, industry string }

// load reads what the self-check and the emission accounting need for an enterprise and year.
// The reads are independent and run side by side; unit and material details are read once and
// shared by their points.
func (s *Service) load(ctx context.Context, ent string, year int, asOf time.Time) (*dataset, error) {
	y0, y1 := emission.YearBounds(year, s.A.Loc)
	d := &dataset{ent: ent, year: year, asOf: asOf, y0: y0, y1: y1,
		periodic: map[uid][]detRow{}, retests: map[uid][]detRow{},
		noMedium: map[string][]emission.Window{}, unitNoMed: map[string][]emission.Window{}, grpNoMed: map[string][]emission.Window{},
		openAtY0: map[string]bool{}, checks: map[uid]map[int64][]checkRow{}, overrides: map[string]map[string]string{},
		freq:     map[string]freqMemo{},
		minDwell: 10, minGap: 5}
	end := y1
	if asOf.Before(end) {
		end = asOf
	}
	// Each point's last periodic detection before the year: the window that any detection
	// frequency can reach is read in bulk; points with nothing in it are probed one by one below.
	prevFrom := y0.AddDate(0, -(s.A.Params.MaxFrequencyMonths() + 1), 0)
	units := map[string]unitInfo{}
	comps := map[string]map[string]float64{}
	// The year's detections and the window before it are read in time slices decoded side by
	// side, then merged.
	yearParts := splitRange(y0, end, 4)
	yp := make([][]detRow, len(yearParts))
	prevParts := splitRange(prevFrom, y0, 2)
	pp := make([]map[uid]detRow, len(prevParts))
	byStart := func(a, b detRow) int { return cmp.Compare(a.start, b.start) }
	vouched := []string{} // imports whose importer checked the original instrument check records
	if err := s.each(ctx, `SELECT id::text FROM detection_import WHERE enterprise_id = $1 AND checks_confirmed AND NOT voided`, []any{ent}, func(rows pgx.Rows) error {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		vouched = append(vouched, id)
		return nil
	}); err != nil {
		return nil, err
	}
	var fns []func() error
	for i, r := range yearParts {
		fns = append(fns, func() error {
			err := s.each(ctx, `SELECT id, point_id, coalesce(instrument_id, '00000000-0000-0000-0000-000000000000'::uuid), detector_id, kind = 'periodic',
					started_at, ended_at, sv::float8, is_leak, counts_for_emission,
					(CASE WHEN instrument_model = '' OR instrument_serial = '' OR reading IS NULL THEN 1 ELSE 0 END) + (CASE WHEN background IS NULL THEN 1 ELSE 0 END),
					CASE WHEN import_id IS NULL THEN 0 WHEN import_id = ANY($4::uuid[]) THEN 1 ELSE 2 END, import_id IS NOT NULL AND raw ? 'mismatch'
				FROM detection WHERE enterprise_id = $1 AND NOT voided AND method = 'instrument' AND kind IN ('periodic', 'retest') AND started_at >= $2 AND started_at < $3`,
				[]any{ent, r[0], r[1], vouched}, func(rows pgx.Rows) error {
					var x detRow
					var t0, t1 time.Time
					var sv pgtype.Float8
					var inc, imp int32
					if err := rows.Scan(&x.id, &x.point, &x.instrument, &x.detector, &x.periodic, &t0, &t1, &sv, &x.isLeak, &x.counts, &inc, &imp, &x.mismatch); err != nil {
						return err
					}
					x.start, x.end, x.sv, x.hasSV, x.incomplete = t0.UnixNano(), t1.UnixNano(), sv.Float64, sv.Valid, int8(inc)
					x.imported = int8(imp)
					if x.periodic || (x.counts && !x.isLeak) {
						yp[i] = append(yp[i], x)
					}
					return nil
				})
			// Sorting here, side by side, leaves the slices in time order as a whole.
			slices.SortFunc(yp[i], byStart)
			return err
		})
	}
	for i, r := range prevParts {
		pp[i] = map[uid]detRow{}
		fns = append(fns, func() error {
			return s.each(ctx, `SELECT id, point_id, started_at, sv::float8, is_leak
				FROM detection WHERE enterprise_id = $1 AND NOT voided AND method = 'instrument' AND kind = 'periodic' AND started_at >= $2 AND started_at < $3`,
				[]any{ent, r[0], r[1]}, func(rows pgx.Rows) error {
					x := detRow{periodic: true}
					var t0 time.Time
					var sv pgtype.Float8
					if err := rows.Scan(&x.id, &x.point, &t0, &sv, &x.isLeak); err != nil {
						return err
					}
					x.start, x.sv, x.hasSV = t0.UnixNano(), sv.Float64, sv.Valid
					if prev, ok := pp[i][x.point]; !ok || x.start > prev.start {
						pp[i][x.point] = x
					}
					return nil
				})
		})
	}
	// The points, in four parts by the random last byte of their id, each sorted by code and
	// merged below. Most text columns repeat a few values and are interned, not copied per row.
	ptParts := make([][]pointRow, 4)
	for i := range ptParts {
		fns = append(fns, func() error {
			in := interner{}
			err := s.each(ctx, `SELECT p.id, p.code, p.unit_id::text, p.component, p.medium, p.accessible, coalesce(m.wf_toc, 1)::float8, coalesce(m.wf_ch4, 0)::float8,
					p.in_service_from, p.removed_on, p.created_at, coalesce(p.material_id::text, ''), p.group_id::text, p.exempt_reason
				FROM point p LEFT JOIN material m ON m.id = p.material_id
				WHERE p.enterprise_id = $1 AND p.controlled AND (NOT p.removed OR p.removed_on >= $2::date) AND get_byte(uuid_send(p.id), 15) % 4 = $3`,
				[]any{ent, y0, i}, func(rows pgx.Rows) error {
					var r pointRow
					if err := rows.Scan(&r.key, &r.code, nil, nil, nil, &r.accessible, &r.wfTOC, &r.wfCH4,
						&r.inService, &r.removedOn, &r.createdAt, nil, nil, nil); err != nil {
						return err
					}
					raw := rows.RawValues()
					r.id = uidString(r.key)
					r.unitID, r.comp, r.medium, r.material, r.group = in.get(raw[2]), in.get(raw[3]), in.get(raw[4]), in.get(raw[11]), in.get(raw[12])
					r.exempt = in.get(raw[13])
					ptParts[i] = append(ptParts[i], r)
					return nil
				})
			slices.SortFunc(ptParts[i], func(a, b pointRow) int { return strings.Compare(a.code, b.code) })
			return err
		})
	}
	err := app.Parallel(8, append(fns,
		func() error {
			return s.each(ctx, `SELECT u.id::text, u.code || ' ' || u.name, ldar_std(u.standard, e.local_standards), u.accounting_industry
				FROM unit u JOIN enterprise e ON e.id = u.enterprise_id WHERE u.enterprise_id = $1`, []any{ent}, func(rows pgx.Rows) error {
				var id string
				var u unitInfo
				if err := rows.Scan(&id, &u.name, &u.std, &u.industry); err != nil {
					return err
				}
				units[id] = u
				return nil
			})
		},
		func() error {
			return s.each(ctx, `SELECT id::text, composition FROM material WHERE enterprise_id = $1`, []any{ent}, func(rows pgx.Rows) error {
				var id string
				var raw json.RawMessage
				if err := rows.Scan(&id, &raw); err != nil {
					return err
				}
				var c map[string]float64
				_ = json.Unmarshal(raw, &c)
				comps[id] = c
				return nil
			})
		},
		func() error {
			return s.each(ctx, `SELECT unit_id::text, coalesce(group_id::text, ''), coalesce(point_id::text, ''), started_at, coalesce(ended_at, $3)
				FROM no_medium_period WHERE enterprise_id = $1 AND started_at < $3 AND (ended_at IS NULL OR ended_at > $2)`, []any{ent, prevFrom, y1}, func(rows pgx.Rows) error {
				var u, g, pt string
				var w emission.Window
				if err := rows.Scan(&u, &g, &pt, &w.From, &w.To); err != nil {
					return err
				}
				switch {
				case pt != "":
					d.noMedium[pt] = append(d.noMedium[pt], w)
				case g != "":
					d.grpNoMed[g] = append(d.grpNoMed[g], w)
				default:
					d.unitNoMed[u] = append(d.unitNoMed[u], w)
				}
				return nil
			})
		},
		func() error {
			return s.each(ctx, `SELECT point_id::text FROM repair WHERE enterprise_id = $1 AND found_at < $2 AND (closed_at IS NULL OR closed_at >= $2) AND status <> 'cancelled'`,
				[]any{ent, y0}, func(rows pgx.Rows) error {
					var pt string
					if err := rows.Scan(&pt); err != nil {
						return err
					}
					d.openAtY0[pt] = true
					return nil
				})
		},
		func() error {
			return s.each(ctx, `SELECT instrument_id, kind, checked_at, passed FROM instrument_check
				WHERE org_id = (SELECT org_id FROM enterprise WHERE id = $1) AND NOT voided AND checked_at >= $2 AND checked_at < $3`, []any{ent, y0, y1}, func(rows pgx.Rows) error {
				var inst uid
				var c checkRow
				if err := rows.Scan(&inst, &c.kind, &c.at, &c.passed); err != nil {
					return err
				}
				if d.checks[inst] == nil {
					d.checks[inst] = map[int64][]checkRow{}
				}
				k := dayOf(c.at, s.A.Loc).Unix()
				d.checks[inst][k] = append(d.checks[inst][k], c)
				return nil
			})
		},
		func() error {
			return s.each(ctx, `SELECT point_id::text, rule, decision FROM check_override WHERE enterprise_id = $1 AND year = $2`, []any{ent, year}, func(rows pgx.Rows) error {
				var pt, rule, dec string
				if err := rows.Scan(&pt, &rule, &dec); err != nil {
					return err
				}
				if d.overrides[pt] == nil {
					d.overrides[pt] = map[string]string{}
				}
				d.overrides[pt][rule] = dec
				return nil
			})
		},
		func() error {
			d.minDwell = s.settingFloat(ctx, ent, "qc.min_dwell_seconds", 10)
			d.minGap = s.settingFloat(ctx, ent, "qc.min_gap_seconds", 5)
			d.freqBasis = s.frequencyBasis(ctx, s.A.DB, ent)
			var err error
			d.freqLong, err = s.frequencyExtension(ctx, s.A.DB, ent)
			return err
		},
	)...)
	if err != nil {
		return nil, err
	}
	// Appended in time order, so each point's slices need no sorting.
	d.rows = yp
	for _, part := range yp {
		for _, x := range part {
			if x.periodic {
				d.periodic[x.point] = append(d.periodic[x.point], x)
			} else {
				d.retests[x.point] = append(d.retests[x.point], x)
			}
		}
	}
	// The later window holds most points; the earlier one fills the gaps.
	d.prevLast = pp[len(pp)-1]
	for _, m := range pp[:len(pp)-1] {
		for k, x := range m {
			if prev, ok := d.prevLast[k]; !ok || x.start > prev.start {
				d.prevLast[k] = x
			}
		}
	}
	d.points = mergeByCode(ptParts)
	for i := range d.points {
		p := &d.points[i]
		p.composition = comps[p.material]
		u := units[p.unitID]
		p.unitName, p.std, p.industry = u.name, u.std, u.industry
	}
	if err := s.prevLastBefore(ctx, d, prevFrom); err != nil {
		return nil, err
	}
	return d, nil
}

// prevLastBefore completes d.prevLast for the points that had no periodic detection in the
// bulk window: their last one before from, if any (one index probe each).
func (s *Service) prevLastBefore(ctx context.Context, d *dataset, from time.Time) error {
	var missing []string
	for _, pt := range d.points {
		if _, ok := d.prevLast[pt.key]; !ok {
			missing = append(missing, pt.id)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return s.each(ctx, `SELECT x.id, p.id, x.started_at, x.sv::float8, x.is_leak
		FROM unnest($1::uuid[]) AS p(id) CROSS JOIN LATERAL (
			SELECT id, started_at, sv, is_leak FROM detection
			WHERE point_id = p.id AND NOT voided AND method = 'instrument' AND kind = 'periodic' AND started_at < $2
			ORDER BY started_at DESC LIMIT 1) x`, []any{missing, from}, func(rows pgx.Rows) error {
		x := detRow{periodic: true}
		var t0 time.Time
		var sv pgtype.Float8
		if err := rows.Scan(&x.id, &x.point, &t0, &sv, &x.isLeak); err != nil {
			return err
		}
		x.start, x.sv, x.hasSV = t0.UnixNano(), sv.Float64, sv.Valid
		d.prevLast[x.point] = x
		return nil
	})
}

// settingFloat reads a numeric setting of the organisation that owns an enterprise.
func (s *Service) settingFloat(ctx context.Context, ent, key string, def float64) float64 {
	var v float64
	if err := s.A.DB.QueryRow(ctx, `SELECT (value #>> '{}')::float8 FROM org_setting
		WHERE org_id = (SELECT org_id FROM enterprise WHERE id = $1) AND key = $2`, ent, key).Scan(&v); err != nil {
		return def
	}
	return v
}

// FrequencyBases are the values of the setting qc.frequency_basis: how C2 reads "at least once
// every N months". The standards do not say, and HJ 1230 6.4.1 speaks of both the interval
// between rounds and the number of rounds a year.
//
//	either    fail when neither reading is met, a notice when only one is (default)
//	interval  no more than N months between two adjacent detections
//	calendar  at least one detection in every calendar period of N months
var FrequencyBases = []string{"either", "interval", "calendar"}

func (s *Service) frequencyBasis(ctx context.Context, q querier, ent string) string {
	var v string
	if err := one(ctx, q, `SELECT value #>> '{}' FROM org_setting
		WHERE org_id = (SELECT org_id FROM enterprise WHERE id = $1) AND key = 'qc.frequency_basis'`, []any{ent}, &v); err != nil || !slices.Contains(FrequencyBases, v) {
		return FrequencyBases[0]
	}
	return v
}

// idle is the time in [from, to) that the windows cover; they may overlap each other.
func idle(ws []emission.Window, from, to time.Time) time.Duration {
	var in []emission.Window
	for _, w := range ws {
		a, b := w.From, w.To
		if a.Before(from) {
			a = from
		}
		if b.After(to) {
			b = to
		}
		if a.Before(b) {
			in = append(in, emission.Window{From: a, To: b})
		}
	}
	slices.SortFunc(in, func(a, b emission.Window) int { return a.From.Compare(b.From) })
	var sum time.Duration
	at := from
	for _, w := range in {
		if w.From.After(at) {
			at = w.From
		}
		if w.To.After(at) {
			sum += w.To.Sub(at)
			at = w.To
		}
	}
	return sum
}

// lateInterval reports whether two adjacent detections, or the last one and end, are more than
// months apart (plus one day). Time without process medium does not count (HJ 1230 6.4.2).
func lateInterval(from, end time.Time, dets []time.Time, months int, noMedium []emission.Window) bool {
	over := func(a, b time.Time) bool {
		return b.After(a.AddDate(0, months, 1).Add(idle(noMedium, a, b)))
	}
	cursor := from
	for _, x := range dets {
		if over(cursor, x) {
			return true
		}
		cursor = x
	}
	return over(cursor, end)
}

// missedPeriod reports whether a calendar period of months (quarter, half-year, year …) of the
// year starting at y0 has no detection. Only periods the point was in service for from start to
// end, that are over by end and that were not entirely without process medium count. ok is
// false when the interval does not divide a year, so there are no such periods.
func missedPeriod(y0, from, end time.Time, dets []time.Time, months int, noMedium []emission.Window) (missed, ok bool) {
	if months <= 0 || 12%months != 0 {
		return false, false
	}
	for m := 0; m < 12; m += months {
		a, b := y0.AddDate(0, m, 0), y0.AddDate(0, m+months, 0)
		if a.Before(from) || b.After(end) || idle(noMedium, a, b) >= b.Sub(a) {
			continue
		}
		if !slices.ContainsFunc(dets, func(t time.Time) bool { return !t.Before(a) && t.Before(b) }) {
			return true, true
		}
	}
	return false, true
}

// windows are the times a point was without process medium: its own, its group's and its unit's.
func (d *dataset) windows(pt pointRow) []emission.Window {
	return append(append(append([]emission.Window{}, d.noMedium[pt.id]...), d.grpNoMed[pt.group]...), d.unitNoMed[pt.unitID]...)
}

func dayOf(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

// checkPoint runs the self-check rules on one point.
func (s *Service) checkPoint(d *dataset, pt pointRow) PointCheck {
	pc := PointCheck{PointID: pt.id, Code: pt.code, UnitID: pt.unitID, UnitName: pt.unitName, Component: pt.comp, Accessible: pt.accessible, Method: "correlation", Findings: []Finding{}}
	dets := d.periodic[pt.key]
	pc.Detections = len(dets)
	add := func(rule, sev, ref, tmpl string, args ...any) {
		msg, vals := say(tmpl, args...)
		f := Finding{Rule: rule, Severity: sev, Message: msg, Key: tmpl, Args: vals, Ref: ref}
		if dec, ok := d.overrides[pt.id][rule]; ok {
			f.Override = dec
		}
		pc.Findings = append(pc.Findings, f)
	}
	if !pt.accessible {
		pc.Method = "average"
		add("inaccessible", "info", tk("修改单 10.2.3、10.3"), tk("不可达点，按平均排放系数法核算"))
		return pc
	}
	// Exempt points: whether the reason holds is judged by the standards the unit follows now.
	if pt.exempt != "" {
		ref, err := s.A.Params.Exemption(pt.std, pt.exempt, pt.comp, pt.medium)
		var no *params.NotExempt
		switch {
		case err == nil && len(dets) == 0:
			pc.Exempt, pc.Method = true, "average"
			add("exempt", "info", ref.String(), tk("免予检测，本年没有检测值，按平均排放系数法核算（修改单 10.3）"))
			return pc
		case err == nil:
			pc.Exempt = true
			add("exempt", "info", ref.String(), tk("免予检测；本年有检测值，按检测值核算"))
		case errors.As(err, &no):
			add("exempt", "warn", no.Code, tk("登记的豁免理由不属于所执行标准的免检情形，按应检密封点处理"))
		}
	}
	// C1 periodic values exist
	if len(dets) == 0 {
		add("C1", "fail", tk("修改单 10.1、10.3"), tk("本年没有周期性检测值"))
	}
	// C2 frequency, in the two readings of "at least once every N months" (see FrequencyBases)
	if m := s.frequency(d, pt.std, pt.comp, pt.medium); m.err == nil && len(dets) > 0 && !pc.Exempt {
		f := m.rule
		life := d.y0 // since when the point could be detected this year
		if pt.inService != nil && pt.inService.After(life) {
			life = *pt.inService
		}
		start := life
		if prev, ok := d.prevLast[pt.key]; ok {
			start = prev.at(s.A.Loc)
		} else if pt.createdAt.After(start) && !dets[0].at(s.A.Loc).Before(pt.createdAt) {
			// Registered during the year. With detections from before that (imported records), the
			// point was there all along and the whole year counts.
			start, life = pt.createdAt, pt.createdAt
		}
		end := d.y1
		if d.asOf.Before(end) {
			end = d.asOf
		}
		if pt.removedOn != nil && pt.removedOn.Before(end) {
			end = *pt.removedOn
		}
		at := make([]time.Time, len(dets))
		for i, x := range dets {
			at[i] = x.at(s.A.Loc)
		}
		idleTimes := d.windows(pt)
		late := lateInterval(start, end, at, f.Months, idleTimes)
		missed, calendar := missedPeriod(d.y0, life, end, at, f.Months, idleTimes)
		// Only the readings asked for count.
		byInterval, byPeriod := d.freqBasis != "calendar" || !calendar, d.freqBasis != "interval" && calendar
		late, missed = late && byInterval, missed && byPeriod
		months, ref, longer := f.Months, f.Ref.String(), false
		// Only a breach that would cost the point its data is worth reading all its detections for.
		if breach := (late || !byInterval) && (missed || !byPeriod); breach && m.longer.Months > 0 {
			if ev, ok := d.history[pt.key]; ok {
				v := followCycles(ev, cycleRule{f.Months, m.longer.Months, m.longer.After, d.freqBasis == "interval"}, d.y0, start, life, end, d.idle.of(pt.id, pt.group, pt.unitID), s.A.Loc)
				v.late, v.missed = v.late && byInterval, v.missed && byPeriod
				if longer = v.eased || (v.late && v.lateMonths > f.Months); longer {
					late, missed, ref = v.late, v.missed, ref+"；"+m.longer.Ref
					if late {
						months = v.lateMonths
					}
				}
			} else {
				pc.needsHistory = true
			}
		}
		switch {
		case longer && !late && !missed:
			add("C2", "warn", m.longer.Ref, longerNotice, f.Months, m.longer.After, m.longer.Months)
		case d.freqBasis == "interval" || !calendar:
			if late {
				add("C2", "fail", ref, tk("检测间隔超过 {p0} 个月"), months)
			}
		case d.freqBasis == "calendar":
			if missed {
				add("C2", "fail", ref, tk("有自然周期（每 {p0} 个月）没有检测"), f.Months)
			}
		case late && missed:
			add("C2", "fail", ref, tk("检测间隔超过 {p0} 个月，且有自然周期没有检测"), months)
		case late && longer:
			add("C2", "warn", ref, tk("用了延长后的检测周期，但仍有相邻两次检测间隔超过 {p0} 个月；主管部门按间隔认定时不合格"), months)
		case missed && longer:
			add("C2", "warn", ref, tk("用了延长后的检测周期，但仍有该检测的自然周期（每 {p0} 个月）没有检测；主管部门按自然周期认定时不合格"), f.Months)
		case late:
			add("C2", "warn", ref, tk("相邻两次检测间隔超过 {p0} 个月，但每个自然周期都检测过；主管部门按间隔认定时不合格"), months)
		case missed:
			add("C2", "warn", ref, tk("有自然周期（每 {p0} 个月）没有检测，但相邻间隔没有超期；主管部门按自然周期认定时不合格"), f.Months)
		}
	}
	// C3 record completeness, C4 daily instrument check, C5 dwell
	var incomplete, noCheck, shortDwell int
	for _, x := range dets {
		incomplete += int(x.incomplete)
		if unchecked(d.checks, s.A.Loc, x.instrument, x.imported, x.at(s.A.Loc)) {
			noCheck++
		}
		if float64(x.end-x.start)/1e9 < d.minDwell {
			shortDwell++
		}
	}
	if incomplete > 0 {
		add("C3", "fail", tk("修改单附录 B.2"), tk("{p0} 条检测记录缺仪器型号、编号、示值或本底值"), incomplete)
	}
	if noCheck > 0 {
		add("C4", "fail", tk("HJ 1230 8.3.1、6.1.4"), tk("{p0} 条检测记录当日检测前没有合格的仪器检查"), noCheck)
	}
	if shortDwell > 0 {
		add("C5", "warn", tk("HJ 733 4.2.1（在最大读数处停留约 2 倍响应时间）"), tk("{p0} 条检测记录单点耗时少于 {p1} 秒"), shortDwell, fmt.Sprintf("%.0f", d.minDwell))
	}
	failed := false
	for _, f := range pc.Findings {
		if f.Severity == "fail" && f.Override != "accept" {
			failed = true
		}
		if f.Severity != "fail" && f.Override == "reject" {
			failed = true
		}
	}
	if failed {
		pc.Method = "average"
	}
	return pc
}

// longerNotice is the C2 notice of a point that is on time only with the longer interval.
var longerNotice = tk("没有按每 {p0} 个月检测，但此前连续 {p1} 个检测周期没有泄漏，按延长后的 {p2} 个月没有超期；排污许可证或主管部门另有要求的，按要求执行")

// passedCheckBefore reports whether one of the day's instrument checks passed before at.
func passedCheckBefore(dayChecks []checkRow, at time.Time) bool {
	for _, c := range dayChecks {
		if (c.kind == "prep" || c.kind == "zero_span") && c.passed && !c.at.After(at) {
			return true
		}
	}
	return false
}

// SelfCheck runs the compliance self-check for an enterprise and year. Adjacent-record checks
// (C6) that need all detections are computed here.
func (s *Service) SelfCheck(ctx context.Context, p *auth.Principal, ent string, year int) (map[string]any, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
		return nil, err
	}
	d, err := s.load(ctx, ent, year, s.A.Now())
	if err != nil {
		return nil, err
	}
	// C7 photo reuse across different points, counted by the database meanwhile.
	end := d.y1
	if d.asOf.Before(end) {
		end = d.asOf
	}
	var reused int
	c7 := make(chan error, 1)
	go func() {
		c7 <- s.A.DB.QueryRow(ctx, `SELECT count(*) FROM (SELECT photo_sha256 FROM detection
			WHERE enterprise_id = $1 AND NOT voided AND method = 'instrument' AND kind = 'periodic' AND started_at >= $2 AND started_at < $3 AND photo_sha256 <> ''
			GROUP BY photo_sha256 HAVING count(DISTINCT point_id) > 1) x`, ent, d.y0, end).Scan(&reused)
	}()
	var out []PointCheck
	summary := map[string]int{}
	checks, err := s.checkAll(ctx, d)
	if err != nil {
		return nil, err
	}
	for _, pc := range checks {
		summary[pc.Method]++
		for _, f := range pc.Findings {
			summary[f.Rule]++
			switch {
			case f.Rule == "C2" && f.Key == longerNotice:
				summary["longer_C2"]++ // on time with the longer interval
			case f.Rule == "C2" && f.Severity == "warn":
				summary["notice_C2"]++ // met in one reading of the frequency only
			}
		}
		if len(pc.Findings) > 0 {
			out = append(out, pc)
		}
	}
	// C6 adjacent records of the same detector too close together: one pass in time order.
	type ev struct {
		t     int64
		point uid
	}
	lastBy := map[uid]ev{}
	tooClose, imported, vouched, mismatch := 0, 0, 0, 0
	for _, part := range d.rows {
		for _, x := range part {
			if !x.periodic {
				continue
			}
			if l, ok := lastBy[x.detector]; ok && l.point != x.point && float64(x.start-l.t)/1e9 < d.minGap {
				tooClose++
			}
			lastBy[x.detector] = ev{x.start, x.point}
			if x.imported > 0 {
				imported++
			}
			if x.imported == 1 {
				vouched++
			}
			if x.mismatch {
				mismatch++
			}
		}
	}
	if err := <-c7; err != nil {
		return nil, err
	}
	var overdue int
	_ = s.A.DB.QueryRow(ctx, `SELECT count(*) FROM repair WHERE enterprise_id = $1 AND status IN ('open', 'attempted') AND repair_due < now() AND NOT delayed`, ent).Scan(&overdue)
	slices.SortStableFunc(out, func(a, b PointCheck) int { return strings.Compare(a.Code, b.Code) })
	process := []map[string]any{
		processRule("C6", tooClose, tk("同一检测人员相邻两点间隔少于 {p0} 秒的次数"), fmt.Sprintf("%.0f", d.minGap)),
		processRule("C7", reused, tk("同一张照片用于多个密封点的次数")),
		processRule("C8", overdue, tk("超过修复时限仍未修复的泄漏点")),
	}
	if imported > 0 {
		process = append(process, processRule("C9", imported, tk("由表格导入、没有终端签名的检测记录，请对照原始记录核实（其中 {p0} 条的当日仪器检查由导入人声明，{p1} 条的检测值与表中示值对不上）"), vouched, mismatch))
	}
	return map[string]any{
		"rules_version": CheckRulesVersion, "frequency_basis": d.freqBasis, "frequency_extension": extensionSetting(d.freqLong), "year": year, "points": len(d.points), "summary": summary,
		"process": process,
		"items":   out,
		"note":    tk("合规自查只反映系统按明示规则的判断；检测数据是否采信由主管部门认定。"),
	}, nil
}

// RunInput starts an emission accounting run.
type RunInput struct {
	EnterpriseID string `json:"enterprise_id"`
	Year         int    `json:"year"`
	Kind         string `json:"kind"` // provisional or annual
	Note         string `json:"note"`
}

// RunEmission computes and stores the emission of every controlled point for a year.
func (s *Service) RunEmission(ctx context.Context, p *auth.Principal, in RunInput) (map[string]any, error) {
	if !p.Can(auth.PermEmissionRun) {
		return nil, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, in.EnterpriseID); err != nil {
		return nil, err
	}
	if in.Kind != "annual" {
		in.Kind = "provisional"
	}
	ms := emission.HJ1230Draft2026
	asOf := s.A.Now()
	_, y1 := emission.YearBounds(in.Year, s.A.Loc)
	if in.Kind == "annual" && asOf.Before(y1) {
		return nil, app.Fail("year", "年度未结束，只能做暂估核算")
	}
	d, err := s.load(ctx, in.EnterpriseID, in.Year, asOf)
	if err != nil {
		return nil, err
	}
	var results []emission.PointResult
	byUnit := map[string]*emission.Totals{}
	unitNames := map[string]string{}
	methodCount := map[string]int{}
	var substances float64
	h := sha256.New()
	checks, err := s.checkAll(ctx, d)
	if err != nil {
		return nil, err
	}
	for i, pt := range d.points {
		pc := checks[i]
		ind := emission.OtherIndustry
		if pt.industry == "refining" {
			ind = emission.Refining
		}
		pin := emission.PointInput{PointID: pt.id, Industry: ind, Component: emission.Component(pt.comp), Medium: emission.Medium(pt.medium),
			Accessible: pt.accessible, WFTOC: pt.wfTOC, WFCH4: pt.wfCH4, ForceAverage: pc.Method == "average" && pt.accessible}
		if pc.Exempt && pc.Detections == 0 {
			pin.ForceAverage = false // nothing wrong with its data, there is none: the engine uses the average method
		}
		if pin.ForceAverage {
			var reasons []string
			for _, f := range pc.Findings {
				if (f.Severity == "fail" && f.Override != "accept") || (f.Severity != "fail" && f.Override == "reject") {
					reasons = append(reasons, f.Rule+" "+f.Message)
				}
			}
			pin.AverageReason = fmt.Sprint(reasons)
		}
		for _, x := range d.periodic[pt.key] {
			pin.Periodic = append(pin.Periodic, emission.Measurement{At: x.at(s.A.Loc), SV: x.sv, Leak: x.isLeak, RecordID: uidString(x.id)})
		}
		for _, x := range d.retests[pt.key] {
			pin.Retests = append(pin.Retests, emission.Retest{At: x.at(s.A.Loc), SV: x.sv, RecordID: uidString(x.id)})
		}
		// Provisional run early in the year: a point not yet detected this year keeps last
		// year's last periodic value as an estimate instead of falling to the average method.
		if in.Kind == "provisional" && len(pin.Periodic) == 0 && pt.accessible && !pc.Exempt {
			if prev, ok := d.prevLast[pt.key]; ok && prev.hasSV && onlyMissing(pc) {
				pin.Periodic = []emission.Measurement{{At: d.y0, SV: prev.sv, Leak: prev.isLeak, RecordID: uidString(prev.id)}}
				pin.ForceAverage = false
			}
		}
		if prev, ok := d.prevLast[pt.key]; ok && prev.isLeak && d.openAtY0[pt.id] {
			pin.CarryLeak = &emission.Measurement{At: prev.at(s.A.Loc), SV: prev.sv, Leak: true, RecordID: uidString(prev.id)}
		}
		from := d.y0
		if pt.inService != nil && pt.inService.After(from) {
			from = *pt.inService
		}
		to := d.y1
		if pt.removedOn != nil && pt.removedOn.Before(to) {
			to = *pt.removedOn
		}
		if !from.Equal(d.y0) || !to.Equal(d.y1) {
			pin.Active = []emission.Window{{From: from, To: to}}
		}
		pin.NoMedium = d.windows(pt)
		r := ms.ComputePoint(d.year, s.A.Loc, pin)
		results = append(results, r)
		methodCount[string(r.Category)]++
		if byUnit[pt.unitID] == nil {
			byUnit[pt.unitID] = &emission.Totals{}
			unitNames[pt.unitID] = pt.unitName
		}
		t := emission.Sum([]emission.PointResult{r})
		u := byUnit[pt.unitID]
		u.NoLeakKG += t.NoLeakKG
		u.LeakKG += t.LeakKG
		u.AverageKG += t.AverageKG
		u.TotalKG += t.TotalKG
		u.Points++
		for k, frac := range pt.composition {
			if Deductible[k] {
				substances += r.EmissionKG * frac
			}
		}
		fmt.Fprintf(h, "%s|%v|%d|%d\n", pt.id, pin.Accessible, len(pin.Periodic), len(pin.Retests))
		if pc.Exempt {
			fmt.Fprintf(h, "exempt|%s\n", pt.exempt)
		}
		for _, m := range pin.Periodic {
			fmt.Fprintf(h, "%s|%s|%v\n", m.RecordID, m.At.UTC().Format(time.RFC3339), m.SV)
		}
	}
	totals := emission.Sum(results)
	unitOut := map[string]any{}
	for id, t := range byUnit {
		unitOut[id] = map[string]any{"name": unitNames[id], "totals": t}
	}
	paramsSnap := map[string]any{"method": ms.ID, "method_title": ms.Title, "method_source": ms.Source, "params_version": s.A.Params.Version,
		"check_rules": CheckRulesVersion, "frequency_basis": d.freqBasis, "frequency_extension": extensionSetting(d.freqLong), "zero_below": ms.ZeroBelow, "pegged_from": ms.PeggedFrom, "fixed_wf_toc": ms.FixedWFTOC, "methane_cap": ms.MethaneCap,
		"assumptions": Assumptions, "categories": methodCount}
	totalsOut := map[string]any{"no_leak_kg": totals.NoLeakKG, "leak_kg": totals.LeakKG, "average_kg": totals.AverageKG, "total_kg": totals.TotalKG,
		"points": totals.Points, "deductible_substances_kg": substances}
	runID := app.NewID()
	inputHash := hex.EncodeToString(h.Sum(nil))
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		pj, _ := json.Marshal(paramsSnap)
		tj, _ := json.Marshal(totalsOut)
		uj, _ := json.Marshal(unitOut)
		if _, err := tx.Exec(ctx, `INSERT INTO emission_run(id, enterprise_id, year, kind, as_of, method_id, params, totals, by_unit, input_hash, note, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, runID, in.EnterpriseID, in.Year, in.Kind, asOf, ms.ID, string(pj), string(tj), string(uj), inputHash, in.Note, p.UserID); err != nil {
			return err
		}
		unitOf := map[string]string{}
		for _, pt := range d.points {
			unitOf[pt.id] = pt.unitID
		}
		rows := make([][]any, 0, len(results))
		for _, r := range results {
			segs, _ := json.Marshal(r.Segments)
			notes, _ := json.Marshal(r.Notes)
			rows = append(rows, []any{runID, r.PointID, unitOf[r.PointID], string(r.Category), r.Row, r.EmissionKG, r.Hours, string(segs), string(notes)})
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"emission_point"}, []string{"run_id", "point_id", "unit_id", "category", "row_key", "kg", "hours", "segments", "notes"},
			pgx.CopyFromRows(rows)); err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "run", "emission_run", runID, in.EnterpriseID, map[string]any{"year": in.Year, "kind": in.Kind, "totals": totalsOut, "input_hash": inputHash})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": runID, "totals": totalsOut, "by_unit": unitOut, "params": paramsSnap}, nil
}

func onlyMissing(pc PointCheck) bool {
	for _, f := range pc.Findings {
		if f.Severity == "fail" && f.Rule != "C1" && f.Override != "accept" {
			return false
		}
	}
	return true
}

// Assumptions are written into every run and the accounting notes of reports.
var Assumptions = []string{
	"A1 表 E.1 未列取样连接系统，按“其他”取值",
	"A2 表 E.2 未列的组件与介质组合（气体泵、液体压缩机、液体泄压设备）按“其他”取值",
	"A3 修复复测在两次周期检测中点之后的，泄漏时段延续到复测合格时间",
	"A4 年中投用、永久移除的密封点按日期裁剪排放时间",
	"A5 上年泄漏在本年首次周期检测前修复的，1 月 1 日至修复时间按上年泄漏检测值计（附录 F 注 3）",
	"A6 季度结果为暂估，年度结束后按中点法整体重算；暂估时本年尚未检测的点沿用上年末次检测值",
	"A7 免予检测的密封点本年没有检测值的，按修改单 10.3 对无检测值密封点的规定用平均排放系数法",
	"A8 所执行标准允许延长检测周期的，同一密封点连续三个检测周期没有泄漏后，按延长后的周期判断检测频次；一个自然季度（半年）有检测记录算一个周期（系统设置里可以关闭）",
}

// Deductible are the 18 substances of 财税〔2026〕50号 第九条, keyed as in material composition.
var Deductible = map[string]bool{
	"benzene": true, "toluene": true, "xylene": true, "formaldehyde": true, "acetaldehyde": true, "acrolein": true,
	"methanol": true, "phenols": true, "anilines": true, "chlorobenzenes": true, "nitrobenzene": true, "acrylonitrile": true,
	"vinyl_chloride": true, "trimethylamine": true, "methyl_mercaptan": true, "dimethyl_sulfide": true, "dimethyl_disulfide": true, "styrene": true,
}

// TaxEstimate estimates the seal-point source tax from a run (not a filing basis).
func (s *Service) TaxEstimate(ctx context.Context, p *auth.Principal, runID string) (map[string]any, error) {
	if !p.Can(auth.PermEmissionRun) {
		return nil, app.ErrForbidden
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "emission_run", runID)
	if err != nil {
		return nil, err
	}
	var totalsRaw json.RawMessage
	var year int
	var rate *float64
	var grade string
	var points int
	err = s.A.DB.QueryRow(ctx, `SELECT r.totals, r.year, e.tax_rate::float8, e.performance_grade,
			(SELECT count(*) FROM point WHERE enterprise_id = e.id AND NOT removed AND controlled)
		FROM emission_run r JOIN enterprise e ON e.id = r.enterprise_id WHERE r.id = $1`, runID).Scan(&totalsRaw, &year, &rate, &grade, &points)
	if err != nil {
		return nil, err
	}
	var t map[string]float64
	_ = json.Unmarshal(totalsRaw, &t)
	return EstimateTax(t["total_kg"], t["deductible_substances_kg"], rate, grade, points, ent), nil
}

// EstimateTax applies 财税〔2026〕50号: 0.95 kg per pollution equivalent (第八条), deduction of
// the 18 substances (第九条), the provincial rate (第六条) and performance-grade reductions
// (第十一条). The specific accounting method for seal points (第十条) is not yet published.
func EstimateTax(totalKG, deductKG float64, rate *float64, grade string, points int, ent string) map[string]any {
	taxable := totalKG - deductKG
	if taxable < 0 {
		taxable = 0
	}
	eq := taxable / 0.95
	factor := 1.0
	switch grade {
	case "A":
		factor = 0.5
	case "B":
		factor = 0.75
	}
	out := map[string]any{
		"enterprise_id": ent, "total_kg": round(totalKG, 3), "deductible_kg": round(deductKG, 3), "taxable_kg": round(taxable, 3),
		"equivalents": round(eq, 3), "performance_grade": grade, "factor": factor, "points": points,
		"applies": points >= 2000, "threshold": 2000,
		"basis": []string{"财税〔2026〕50号 第八条：污染当量值 0.95 千克", "第九条：扣除 18 种单项物质同期排放量", "第六条：税额 8～12 元/当量，由各省确定",
			"第十一条：绩效 A 级减按 50%、B 级减按 75%", "附件第六项：密封点 ≥2000 个的排污单位"},
		"disclaimer": "本估算不是申报依据。设备动静密封点源项的具体计算方法由生态环境部会同财政部、税务总局另行规定（第十条），发布后按其口径更新。",
	}
	if rate != nil {
		out["rate"] = *rate
		out["tax_yuan"] = round(eq**rate*factor, 2)
	} else {
		out["rate"] = nil
		out["tax_range_yuan"] = []float64{round(eq*8*factor, 2), round(eq*12*factor, 2)}
	}
	if math.IsNaN(eq) {
		out["equivalents"] = 0
	}
	return out
}
