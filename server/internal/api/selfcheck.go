package api

import (
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
)

// A self-check run is computed once and paged from memory: with 100 000 points a run takes
// about a second, and a data set that fails everywhere has one item per point.
type selfCheckRun struct {
	org, ent string
	at       time.Time
	head     map[string]any
	items    []ldar.PointCheck
}

const (
	selfCheckTTL      = 10 * time.Minute
	selfCheckMaxItems = 300000 // across the cached runs
)

var selfRuns = struct {
	sync.Mutex
	m map[string]*selfCheckRun
}{m: map[string]*selfCheckRun{}}

func keepSelfCheck(id string, run *selfCheckRun) {
	selfRuns.Lock()
	defer selfRuns.Unlock()
	ids := make([]string, 0, len(selfRuns.m))
	for k, v := range selfRuns.m {
		if time.Since(v.at) > selfCheckTTL {
			delete(selfRuns.m, k)
			continue
		}
		ids = append(ids, k)
	}
	sort.Slice(ids, func(i, j int) bool { return selfRuns.m[ids[i]].at.Before(selfRuns.m[ids[j]].at) })
	total := len(run.items)
	for _, k := range ids {
		total += len(selfRuns.m[k].items)
	}
	for _, k := range ids {
		if total <= selfCheckMaxItems && len(selfRuns.m) < 16 {
			break
		}
		total -= len(selfRuns.m[k].items)
		delete(selfRuns.m, k)
	}
	selfRuns.m[id] = run
}

// selfCheck runs the self-check (enterprise_id, year) or pages an earlier run (run), with the
// optional rule filter; offset and limit page the points with findings.
func (s *Server) selfCheck(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := principal(r)
	id := q.Get("run")
	var run *selfCheckRun
	if id != "" {
		selfRuns.Lock()
		run = selfRuns.m[id]
		selfRuns.Unlock()
		if run != nil && (run.org != p.OrgID || time.Since(run.at) > selfCheckTTL) {
			run = nil
		}
		if run != nil {
			if !p.Can(auth.PermDetectRead) {
				reply(s, w, nil, app.ErrForbidden)
				return
			}
			if err := s.A.CheckEnterprise(r.Context(), p, run.ent); err != nil {
				reply(s, w, nil, err)
				return
			}
		}
	}
	if run == nil {
		if id != "" && q.Get("enterprise_id") == "" {
			writeErr(w, http.StatusGone, "expired", "自查结果已过期，请重新自查")
			return
		}
		ent := q.Get("enterprise_id")
		out, err := s.L.SelfCheck(r.Context(), p, ent, yearParam(r, s.A.Loc))
		if err != nil {
			reply(s, w, nil, err)
			return
		}
		items, _ := out["items"].([]ldar.PointCheck)
		delete(out, "items")
		run = &selfCheckRun{org: p.OrgID, ent: ent, at: time.Now(), head: out, items: items}
		id = app.NewID()
		keepSelfCheck(id, run)
	}
	rule := q.Get("rule")
	shown := run.items
	if rule != "" {
		shown = make([]ldar.PointCheck, 0)
		for _, it := range run.items {
			for _, f := range it.Findings {
				if f.Rule == rule {
					shown = append(shown, it)
					break
				}
			}
		}
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 || offset > len(shown) {
		offset = 0
	}
	end := min(offset+limit, len(shown))
	out := make(map[string]any, len(run.head)+6)
	for k, v := range run.head {
		out[k] = v
	}
	out["run"] = id
	out["items"] = shown[offset:end]
	out["items_total"] = len(shown)
	out["items_all"] = len(run.items)
	out["offset"] = offset
	out["limit"] = limit
	writeJSON(w, http.StatusOK, out)
}
