package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/db"
)

// Performance acceptance (方案 M5): 100 000 seal points and 5 years of records, main pages
// P95 ≤ 1 s. seed-perf fills a database whose name contains "perf" with fictional data
// straight in SQL; perf-probe signs in to a running server and times the main page requests.
//
//	smartldar seed-perf -points 100000 -years 5        (SMARTLDAR_DB_URL must name a *perf* database)
//	smartldar perf-probe -url http://127.0.0.1:18660 -user perf-admin -n 20   (password: SMARTLDAR_ADMIN_PASSWORD)

func seedPerf(args []string) error {
	fs := flag.NewFlagSet("seed-perf", flag.ExitOnError)
	points := fs.Int("points", 100000, "seal points")
	years := fs.Int("years", 5, "years of detection records, ending with the current one")
	_ = fs.Parse(args)
	pw := os.Getenv("SMARTLDAR_ADMIN_PASSWORD")
	if pw == "" {
		return errors.New("SMARTLDAR_ADMIN_PASSWORD is required (password of perf-admin)")
	}
	return withApp(func(a *app.App) error {
		ctx := context.Background()
		var dbName string
		if err := a.DB.QueryRow(ctx, `SELECT current_database()`).Scan(&dbName); err != nil {
			return err
		}
		if !strings.Contains(dbName, "perf") {
			return fmt.Errorf("refusing to seed database %q: its name must contain \"perf\"", dbName)
		}
		if err := db.Upgrade(ctx, a.DB, nil); err != nil {
			return err
		}
		var n int
		if err := a.DB.QueryRow(ctx, `SELECT count(*) FROM point`).Scan(&n); err != nil || n > 0 {
			return fmt.Errorf("database already has %d points", n)
		}
		orgID, err := createOrgAdmin(ctx, a, "性能测试检测公司（虚构）", "agency", "perf-admin", "性能测试管理员", pw, false)
		if err != nil {
			return err
		}
		var userID string
		if err := a.DB.QueryRow(ctx, `SELECT id::text FROM app_user WHERE username = 'perf-admin'`).Scan(&userID); err != nil {
			return err
		}
		const units, areas, perGroup = 20, 10, 8
		groupsPerArea := (*points + units*areas*perGroup - 1) / (units * areas * perGroup)
		y1 := time.Now().In(a.Loc).Year()
		y0 := y1 - *years + 1
		steps := []struct {
			name, sql string
			args      []any
		}{
			{"enterprise", `INSERT INTO enterprise(id, org_id, name, industry, province, key_region, tax_rate)
				VALUES (gen_random_uuid(), $1, '性能测试炼化（虚构）', 'refining', '测试省', true, 10)`, []any{orgID}},
			{"units", `INSERT INTO unit(id, enterprise_id, code, name, unit_type, accounting_industry, standard)
				SELECT gen_random_uuid(), e.id, '2010' || lpad(i::text, 2, '0'), '虚构装置 ' || i, 'petrochemical', 'refining', 'GB31570'
				FROM enterprise e, generate_series(1, ` + fmt.Sprint(units) + `) i WHERE e.org_id = $1`, []any{orgID}},
			{"areas", `INSERT INTO area(id, enterprise_id, unit_id, code, name)
				SELECT gen_random_uuid(), u.enterprise_id, u.id, lpad(j::text, 2, '0'), '区域 ' || j
				FROM unit u JOIN enterprise e ON e.id = u.enterprise_id, generate_series(1, ` + fmt.Sprint(areas) + `) j WHERE e.org_id = $1`, []any{orgID}},
			{"materials", `INSERT INTO material(id, enterprise_id, name, state, wf_toc, wf_ch4, composition)
				SELECT gen_random_uuid(), e.id, m.name, m.state, 1, m.ch4, m.comp::jsonb FROM enterprise e,
				(VALUES ('虚构干气', 'gas', 0.08, '{}'), ('虚构汽油', 'light_liquid', 0, '{"benzene": 0.01, "toluene": 0.05}'), ('虚构柴油', 'heavy_liquid', 0, '{}')) m(name, state, ch4, comp)
				WHERE e.org_id = $1`, []any{orgID}},
			{"groups", `INSERT INTO point_group(id, enterprise_id, unit_id, area_id, code, tag_no, material_id)
				SELECT gen_random_uuid(), ar.enterprise_id, ar.unit_id, ar.id, u.code || '-' || ar.code || '-' || lpad(k::text, 3, '0'), 'T' || u.code || ar.code || k,
					(SELECT m.id FROM material m WHERE m.enterprise_id = ar.enterprise_id ORDER BY m.name OFFSET (k % 3) LIMIT 1)
				FROM area ar JOIN unit u ON u.id = ar.unit_id JOIN enterprise e ON e.id = ar.enterprise_id, generate_series(1, ` + fmt.Sprint(groupsPerArea) + `) k
				WHERE e.org_id = $1`, []any{orgID}},
			{"points", `INSERT INTO point(id, enterprise_id, unit_id, group_id, ext_no, code, component, medium, material_id, accessible, in_service_from, created_at)
				SELECT gen_random_uuid(), g.enterprise_id, g.unit_id, g.id, lpad(n::text, 3, '0'), g.code || '-' || lpad(n::text, 3, '0'),
					(ARRAY['valve','flange','flange','connector','valve','flange','open_ended','pump'])[n],
					m.state, g.material_id, (n <> 6 OR random() > 0.3), make_date($2, 1, 1), make_date($2, 1, 1)
				FROM point_group g JOIN enterprise e ON e.id = g.enterprise_id JOIN material m ON m.id = g.material_id, generate_series(1, ` + fmt.Sprint(perGroup) + `) n
				WHERE e.org_id = $1`, []any{orgID, y0}},
			{"instruments", `INSERT INTO instrument(id, org_id, model, serial, detector_type, driver, calibrated_on, calibration_due)
				SELECT gen_random_uuid(), $1, 'EXPEC 3100', 'PERF-' || i, 'FID', 'expec3100', current_date - 100, current_date + 265 FROM generate_series(1, 5) i`, []any{orgID}},
			{"plans", `INSERT INTO detect_plan(id, enterprise_id, name, year, period, starts_on, due_on, unit_ids, status, created_by)
				SELECT gen_random_uuid(), e.id, y || ' 年第 ' || q || ' 季度', y, y || 'Q' || q, make_date(y, q*3-2, 1), (make_date(y, q*3-2, 1) + interval '3 months - 1 day')::date,
					(SELECT array_agg(u.id) FROM unit u WHERE u.enterprise_id = e.id), 'released', $3::uuid
				FROM enterprise e, generate_series($2::int, $4::int) y, generate_series(1, 4) q
				WHERE e.org_id = $1 AND make_date(y, q*3-2, 1) < current_date`, []any{orgID, y0, userID, y1}},
			{"tasks", `INSERT INTO detect_task(id, enterprise_id, plan_id, name, kind, unit_id, assignees, due_on, status)
				SELECT gen_random_uuid(), p.enterprise_id, p.id, p.period || ' ' || u.code, 'periodic', u.id, ARRAY[$2::uuid], p.due_on,
					CASE WHEN p.due_on < current_date THEN 'done' ELSE 'in_progress' END
				FROM detect_plan p JOIN unit u ON u.id = ANY(p.unit_ids) JOIN enterprise e ON e.id = p.enterprise_id WHERE e.org_id = $1`, []any{orgID, userID}},
			{"task points", `INSERT INTO task_point(task_id, point_id, seq, code, component, medium, accessible, done)
				SELECT t.id, pt.id, row_number() OVER (PARTITION BY t.id ORDER BY pt.code), pt.code, pt.component, pt.medium, pt.accessible, true
				FROM detect_task t JOIN detect_plan p ON p.id = t.plan_id JOIN point pt ON pt.unit_id = t.unit_id JOIN enterprise e ON e.id = t.enterprise_id
				WHERE e.org_id = $1 AND pt.accessible
					AND (pt.component IN ('pump','compressor','valve','open_ended','sampling','relief','agitator') OR right(p.period, 1) IN ('2', '4'))`, []any{orgID}},
			{"detections", `INSERT INTO detection(id, enterprise_id, point_id, task_id, kind, started_at, ended_at, detector_id, detector_name, instrument_id,
					instrument_model, instrument_serial, reading, background, sv, leak_threshold, is_leak, params_version, rule_ref, source_level, content_hash, created_by, counts_for_emission)
				SELECT x.id, x.enterprise_id, x.point_id, x.task_id, 'periodic', x.at, x.at + interval '20 seconds', md5('perf-det-' || x.team)::uuid, '检测员 ' || x.team || '（虚构）', i.id, i.model, i.serial,
					x.reading, 2, greatest(x.reading - 2, 0), x.ldc, greatest(x.reading - 2, 0) >= x.ldc, 'perf', 'GB 31570—2015 5.3.4', 'manual', md5(x.id::text), $2::uuid, true
				FROM (SELECT gen_random_uuid() AS id, t.enterprise_id, tp.point_id, t.id AS task_id, right(u.code, 2)::int % 5 + 1 AS team,
						least(p.starts_on + (random() * 80) * interval '1 day' + interval '8 hours' + (random() * 9) * interval '1 hour', now() - interval '1 hour') AS at,
						CASE WHEN random() < 0.015 THEN 2000 + random() * 20000 ELSE random() * 60 END AS reading,
						CASE WHEN tp.medium = 'heavy_liquid' THEN 500 ELSE 2000 END AS ldc
					FROM task_point tp JOIN detect_task t ON t.id = tp.task_id JOIN detect_plan p ON p.id = t.plan_id JOIN unit u ON u.id = t.unit_id
						JOIN enterprise e ON e.id = t.enterprise_id
					WHERE e.org_id = $1) x
					JOIN instrument i ON i.org_id = $1 AND i.serial = 'PERF-' || x.team`, []any{orgID, userID}},
			{"repairs", `INSERT INTO repair(id, enterprise_id, point_id, detection_id, found_at, first_attempt_due, repair_due, rule_ref, status, repaired_at)
				SELECT gen_random_uuid(), d.enterprise_id, d.point_id, d.id, d.started_at,
					date_trunc('day', d.started_at) + interval '6 days', date_trunc('day', d.started_at) + interval '16 days', 'GB 31570—2015 5.3.5 a)、b)',
					CASE WHEN d.started_at > now() - interval '20 days' THEN 'open' ELSE 'repaired' END,
					CASE WHEN d.started_at > now() - interval '20 days' THEN NULL ELSE d.started_at + (1 + floor(random() * 12)) * interval '1 day' END
				FROM detection d JOIN enterprise e ON e.id = d.enterprise_id WHERE e.org_id = $1 AND d.is_leak`, []any{orgID}},
			{"repair actions", `INSERT INTO repair_action(id, repair_id, method, substantive, at, created_by)
				SELECT gen_random_uuid(), r.id, (ARRAY['更换填料','紧固螺栓','更换垫片','研磨密封面'])[1 + floor(random() * 4)], true, r.repaired_at, $2::uuid
				FROM repair r JOIN enterprise e ON e.id = r.enterprise_id WHERE e.org_id = $1 AND r.status = 'repaired'`, []any{orgID, userID}},
			{"retests", `INSERT INTO detection(id, enterprise_id, point_id, repair_id, kind, started_at, ended_at, detector_id, detector_name, instrument_id,
					instrument_model, instrument_serial, reading, background, sv, leak_threshold, is_leak, params_version, rule_ref, source_level, content_hash, created_by, counts_for_emission)
				SELECT gen_random_uuid(), r.enterprise_id, r.point_id, r.id, 'retest', r.repaired_at + interval '2 hours', r.repaired_at + interval '2 hours 20 seconds',
					md5('perf-det-' || (right(u.code, 2)::int % 5 + 1))::uuid, '检测员 ' || (right(u.code, 2)::int % 5 + 1) || '（虚构）', i.id, i.model, i.serial,
					20, 2, 18, 2000, false, 'perf', 'GB 31570—2015 5.3.4', 'manual', md5(r.id::text), $2::uuid, true
				FROM repair r JOIN enterprise e ON e.id = r.enterprise_id JOIN point pt ON pt.id = r.point_id JOIN unit u ON u.id = pt.unit_id
					JOIN instrument i ON i.org_id = $1 AND i.serial = 'PERF-' || (right(u.code, 2)::int % 5 + 1)
				WHERE e.org_id = $1 AND r.status = 'repaired'`, []any{orgID, userID}},
			{"close repairs", `UPDATE repair r SET status = 'closed', retest_id = d.id, closed_at = d.ended_at
				FROM detection d WHERE d.repair_id = r.id AND d.kind = 'retest' AND r.enterprise_id IN (SELECT id FROM enterprise WHERE org_id = $1)`, []any{orgID}},
			{"instrument checks", `INSERT INTO instrument_check(id, org_id, instrument_id, kind, checked_at, values, passed, checked_by)
				SELECT gen_random_uuid(), $1, x.instrument_id, 'prep', greatest(x.day0, x.first - interval '10 minutes'), '{}', true, $2::uuid
				FROM (SELECT d.instrument_id, (date_trunc('day', d.started_at AT TIME ZONE $3) AT TIME ZONE $3) AS day0, min(d.started_at) AS first
					FROM detection d JOIN enterprise e ON e.id = d.enterprise_id WHERE e.org_id = $1 GROUP BY 1, 2) x`, []any{orgID, userID, a.Loc.String()}},
			{"analyze", `ANALYZE`, nil},
		}
		for _, st := range steps {
			t0 := time.Now()
			if _, err := a.DB.Exec(ctx, st.sql, st.args...); err != nil {
				return fmt.Errorf("%s: %w", st.name, err)
			}
			fmt.Printf("%-14s %6.1f s\n", st.name, time.Since(t0).Seconds())
		}
		for _, t := range []string{"point", "detection", "repair", "task_point"} {
			var c int64
			_ = a.DB.QueryRow(ctx, "SELECT count(*) FROM "+t).Scan(&c)
			fmt.Printf("%-14s %d rows\n", t, c)
		}
		return nil
	})
}

func perfProbe(args []string) error {
	fs := flag.NewFlagSet("perf-probe", flag.ExitOnError)
	base := fs.String("url", "http://127.0.0.1:18660", "server")
	user := fs.String("user", "perf-admin", "user name")
	n := fs.Int("n", 20, "requests per page")
	limit := fs.Duration("max", time.Second, "P95 limit")
	only := fs.String("only", "", "probe only the pages whose name or path contains this")
	_ = fs.Parse(args)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, Timeout: 120 * time.Second}
	call := func(method, path string, body any) (map[string]any, time.Duration, error) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, *base+path, rd)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SmartLDAR", "1")
		t0 := time.Now()
		resp, err := c.Do(req)
		if err != nil {
			return nil, 0, err
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		d := time.Since(t0)
		if resp.StatusCode >= 300 {
			return nil, d, fmt.Errorf("%s %s: %s %s", method, path, resp.Status, string(b[:min(len(b), 200)]))
		}
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return m, d, nil
	}
	if _, _, err := call("POST", "/api/auth/login", map[string]string{"username": *user, "password": os.Getenv("SMARTLDAR_ADMIN_PASSWORD")}); err != nil {
		return err
	}
	first := func(path string) (string, error) {
		m, _, err := call("GET", path, nil)
		if err != nil {
			return "", err
		}
		items, _ := m["items"].([]any)
		if len(items) == 0 {
			return "", fmt.Errorf("%s: no rows", path)
		}
		id, _ := items[0].(map[string]any)["id"].(string)
		return id, nil
	}
	ent, err := first("/api/e/enterprise?size=1")
	if err != nil {
		return err
	}
	unit, _ := first("/api/e/unit?size=1&f.enterprise_id=" + ent)
	group, _ := first("/api/e/point_group?size=1&f.enterprise_id=" + ent)
	repair, _ := first("/api/e/repair?size=1&f.enterprise_id=" + ent)
	task, _ := first("/api/e/detect_task?size=1&f.enterprise_id=" + ent)
	year := time.Now().Year()
	q := url.QueryEscape
	pages := []struct{ name, path string }{
		{"工作台", "/api/dashboard?enterprise_id=" + ent},
		{"密封点列表", "/api/e/point?page=1&size=20&f.enterprise_id=" + ent},
		{"密封点列表 第 2000 页", "/api/e/point?page=2000&size=20&f.enterprise_id=" + ent},
		{"密封点搜索", "/api/e/point?page=1&size=20&q=" + q("201007-05") + "&f.enterprise_id=" + ent},
		{"群组列表", "/api/e/point_group?page=1&size=20&f.enterprise_id=" + ent},
		{"群组详情", "/api/groups/" + group},
		{"装置统计", "/api/units/" + unit + "/stats"},
		{"检测记录列表", "/api/e/detection?page=1&size=20&f.enterprise_id=" + ent},
		{"检测记录 按密封点", "/api/e/detection?page=1&size=20&f.point_id=" + firstPoint(call, ent)},
		{"检测任务列表", "/api/e/detect_task?page=1&size=20&f.enterprise_id=" + ent},
		{"任务密封点", "/api/tasks/" + task + "/points"},
		{"维修任务列表", "/api/e/repair?page=1&size=20&f.enterprise_id=" + ent},
		{"维修详情", "/api/repairs/" + repair},
		{"泄漏分析 近 1 年", "/api/analysis/leaks?years=1&enterprise_id=" + ent},
		{"泄漏分析 近 5 年", "/api/analysis/leaks?years=5&enterprise_id=" + ent},
		{"合规自查", fmt.Sprintf("/api/selfcheck?enterprise_id=%s&year=%d", ent, year-1)},
		{"年度报告预览", fmt.Sprintf("/api/reports/annual?enterprise_id=%s&year=%d", ent, year-1)},
		{"命令栏搜索", "/api/search?q=" + q("201003-02-01")},
		{"审计日志", "/api/admin/audit"},
	}
	fmt.Printf("%-22s %8s %8s %8s\n", "页面", "P50", "P95", "最大")
	failed := 0
	for _, pg := range pages {
		if !strings.Contains(pg.name+" "+pg.path, *only) {
			continue
		}
		var ds []time.Duration
		for i := 0; i < *n; i++ {
			_, d, err := call("GET", pg.path, nil)
			if err != nil {
				return fmt.Errorf("%s: %w", pg.name, err)
			}
			ds = append(ds, d)
		}
		sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
		p := func(f float64) time.Duration { return ds[min(len(ds)-1, int(f*float64(len(ds))))] }
		mark := ""
		if p(0.95) > *limit {
			mark = "  ✗"
			failed++
		}
		fmt.Printf("%-22s %8s %8s %8s%s\n", pg.name, p(0.5).Round(time.Millisecond), p(0.95).Round(time.Millisecond), ds[len(ds)-1].Round(time.Millisecond), mark)
	}
	if failed > 0 {
		return fmt.Errorf("%d pages over P95 %s", failed, *limit)
	}
	return nil
}

func firstPoint(call func(string, string, any) (map[string]any, time.Duration, error), ent string) string {
	m, _, err := call("GET", "/api/e/point?size=1&page=777&f.enterprise_id="+ent, nil)
	if err != nil {
		return ""
	}
	items, _ := m["items"].([]any)
	if len(items) == 0 {
		return ""
	}
	id, _ := items[0].(map[string]any)["id"].(string)
	return id
}
