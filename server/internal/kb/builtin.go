package kb

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/HoneyMeta/SmartLDAR/server/params"
)

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// fromParams turns the parameter library into entries: one per rule, with standard and clause.
func fromParams(lib *params.Library) []Entry {
	var out []Entry
	for _, st := range lib.Standards() {
		doc := st.Code + " " + st.Title
		add := func(id, clause, text string) {
			out = append(out, Entry{ID: "p:" + st.Key + ":" + id, Doc: doc, Source: st.Code, Clause: clause, Text: text, URL: st.URL, Builtin: true})
		}
		var scope []string
		if v := st.Effective["new"]; v != "" {
			scope = append(scope, "新建企业 "+v+" 起执行")
		}
		if v := st.Effective["existing"]; v != "" {
			scope = append(scope, "现有企业 "+v+" 起执行")
		}
		if v := st.Effective["amendment_2024"]; v != "" {
			scope = append(scope, "2024 年修改单 "+v+" 起实施")
		}
		if v := st.Effective["all"]; v != "" {
			scope = append(scope, v+" 起实施")
		}
		var text string
		if len(scope) > 0 {
			text = strings.Join(scope, "；") + "。"
		}
		if st.Layer != "national" {
			text += fmt.Sprintf("%s地方标准。企业在“企业”信息中选用后，与装置执行的国家标准同时适用，每条规则就严取值。", st.Region)
			if len(st.AppliesTo) > 0 {
				text += "只叠加于执行 " + lib.Codes(st.AppliesTo) + " 的装置。"
			}
			if st.Status == "reference" && st.Inherit == "" {
				text += "本系统没有收录这项标准的判定数值（标准本身没有自设数值，或尚未核对原文），选用后不改变判定结果。"
			}
		}
		if st.Inherit != "" {
			text += fmt.Sprintf("泄漏检测与修复的具体要求按 %s（%s）。", lib.Codes([]string{st.Inherit}), st.InheritClause)
		}
		if st.Note != "" {
			text += st.Note + "。"
		}
		add("scope", "", "执行时间与适用："+text)
		if t := st.PointThreshold; t != nil {
			if t.Value > 0 {
				add("threshold", t.Clause, fmt.Sprintf("开展泄漏检测与修复的密封点数量门槛：%s 个。%s", num(t.Value), t.Note))
			} else if t.Note != "" {
				add("threshold", t.Clause, "密封点数量门槛："+t.Note)
			}
		}
		if l := st.Leak; l != nil {
			cmp := "大于等于"
			if l.Comparator == "gt" {
				cmp = "超过"
			}
			var rows []string
			for _, v := range l.Values {
				var parts []string
				if v.General != nil {
					parts = append(parts, "一般地区 "+num(*v.General))
				}
				if v.KeyRegion != nil {
					parts = append(parts, "重点地区 "+num(*v.KeyRegion))
				}
				cls := params.Label(v.MediumClass)
				if len(v.Components) > 0 {
					cls += "（" + params.Labels(v.Components) + "）"
				}
				if v.When != "" {
					cls += "（" + params.Label(v.When) + "）"
				}
				if v.Clause != "" {
					cls += "〔" + v.Clause + "〕"
				}
				rows = append(rows, cls+"："+strings.Join(parts, "，"))
			}
			t := fmt.Sprintf("泄漏认定浓度：泄漏检测值%s下列浓度即认定为泄漏（μmol/mol）。%s。", cmp, strings.Join(rows, "；"))
			if l.Text != "" {
				t += l.Text
			}
			for _, k := range st.Skip {
				t += "不适用于" + params.Label(k.Flag)
				if len(k.Bases) > 0 {
					t += "（执行 " + lib.Codes(k.Bases) + " 的装置）"
				}
				t += "。"
				if k.Note != "" {
					t += k.Note + "。"
				}
			}
			add("leak", l.Clause, t)
		}
		for i, f := range st.Frequency {
			t := fmt.Sprintf("检测频次：%s", params.Labels(f.Components))
			if len(f.Media) > 0 {
				t += "（" + params.Labels(f.Media) + "）"
			}
			t += fmt.Sprintf("每 %d 个月至少检测一次。%s", f.Months, f.Text)
			if f.Assumption {
				t += "（本系统的取值假设，可在企业参数中调整）"
			}
			add("freq"+strconv.Itoa(i), f.Clause, t)
		}
		if v := st.Visual; v != nil {
			add("visual", v.Clause, fmt.Sprintf("目视检查：每 %d 天对%s进行一次目视检查。", v.Days, v.Scope))
		}
		if v := st.Initial; v != nil {
			add("initial", v.Clause, fmt.Sprintf("首次检测：%s（%d 天）。", v.Text, v.Days))
		}
		if t := lib.ExemptText(st); t != "" {
			add("exempt", "", "免予泄漏检测的情形（满足其一）："+t+"免检点仍是受控密封点，应留存认定依据。没有检测值的免检点，本系统按平均排放系数法核算排放量（HJ 1230 修改单征求意见稿 10.3）。")
		}
		if v := st.Extension; v != nil {
			add("extension", v.Clause, "检测周期延长："+v.Text+"。")
		}
		if r := st.Repair; r != nil {
			t := fmt.Sprintf("修复时限：发现泄漏后 %d 日内首次尝试维修，%d 日内完成修复。", r.FirstDays, r.CompleteDays)
			if u := r.Urgent; u != nil {
				t += fmt.Sprintf("泄漏检测值 ≥%s μmol/mol 的严重泄漏点，%d 小时内首次维修（%s）", num(u.SV), u.Hours, u.Clause)
				if u.Visual {
					t += "；可见渗液、滴液的按严重泄漏处理"
				}
				t += "。"
			}
			add("repair", r.Clause, t)
			if r.DelayText != "" {
				d := "延迟修复：" + r.DelayText + "。"
				if len(r.DelayConditions) > 0 {
					d += "适用情形：" + strings.Join(r.DelayConditions, "；") + "。"
				}
				add("delay", r.DelayClause, d)
			}
		}
		if r := st.RecordYears; r != nil {
			add("records", r.Clause, fmt.Sprintf("记录保存：至少 %s 年。", num(r.Value)))
		}
	}
	out = append(out, fromHJ1230(lib.HJ1230)...)
	if steps, ok := lib.SVChain["steps"].([]any); ok {
		for i, s := range steps {
			m, _ := s.(map[string]any)
			out = append(out, Entry{ID: "p:sv:" + strconv.Itoa(i), Doc: "泄漏检测值计算链（推论）", Source: fmt.Sprint(m["clause"]),
				Clause: fmt.Sprint(m["clause"]), Text: fmt.Sprint(m["text"]) + "（由多项条款推出，标注为推论）", Builtin: true})
		}
	}
	return out
}

var hjLabels = map[string]string{
	"instrument.response_time_max_s":    "检测仪器响应时间上限（秒）",
	"instrument.warmup_min":             "检测仪器预热时间（分钟）",
	"instrument.zero_abs_max":           "零点示值绝对值上限（μmol/mol）",
	"instrument.span_error_abs_max_pct": "示值误差绝对值上限（%）",
	"instrument.drift_abs_max_pct":      "漂移核查偏差上限（%）",
	"instrument.cal_gas_low":            "低浓度校准气（相对泄漏认定浓度 LDC 的倍数）",
	"instrument.cal_gas_high":           "高浓度校准气（μmol/mol）",
	"response_factor.no_correction_max": "响应因子不修正的上限",
	"response_factor.correction_max":    "响应因子修正的上限",
	"response_factor.mixture_formula":   "混合物响应因子",
	"background.per_unit_per_day_min":   "环境本底值：每个装置每天至少测定次数",
	"background.points_min":             "环境本底值：每次至少测定点数",
	"background.distance_cm_min":        "环境本底值：测定点距密封点距离下限（cm）",
	"background.deviation_pct":          "环境本底值偏差（%）",
	"weather.wind_max_ms":               "室外检测风速上限（m/s）",
	"retest.days":                       "复测时限（日）",
	"retest.delayed_after_restart_days": "延迟修复点开工后复测时限（日）",
	"retest.probe_speed_cms_max":        "复测时探头移动速度上限（cm/s）",
	"repair.first_days":                 "首次尝试维修时限（日）",
	"repair.complete_days":              "完成修复时限（日）",
	"inaccessible.reach_over_m":         "不可达密封点认定：高度相关数值（m）",
	"inaccessible.hazard_radius_m":      "不可达密封点认定：危险区域相关数值（m）",
	"inaccessible.oxygen_pct":           "不可达密封点认定：氧含量（%）",
	"inaccessible.new_unit_ratio_max":   "新、改、扩建装置不可达密封点比例",
	"group.points_max":                  "每个群组的密封点数上限",
	"group.small_unit_points_max":       "小装置的密封点数",
	"exemption_short_contact_days":      "短时间接触工艺介质的豁免（天）",
	"record_years":                      "记录保存年限（年）",
	"record_years_draft_2026":           "台账留存年限（2026 修改单编制说明）",
	"repair.delay_text":                 "延迟修复",
}

var cmpWords = map[string]string{"le": "不大于", "lt": "小于", "ge": "不小于", "gt": "超过"}

// fromHJ1230 renders the HJ 1230 block: each leaf rule with a clause becomes an entry.
func fromHJ1230(m map[string]any) []Entry {
	if m == nil {
		return nil
	}
	code, _ := m["code"].(string)
	url, _ := m["url"].(string)
	doc := code + " 泄漏检测与修复技术指南"
	var out []Entry
	var walk func(prefix string, v any)
	walk = func(prefix string, v any) {
		mm, ok := v.(map[string]any)
		if !ok {
			return
		}
		clause, hasClause := mm["clause"].(string)
		src, hasSource := mm["source"].(string)
		if hasClause || hasSource {
			label := hjLabels[prefix]
			if label == "" {
				label = prefix
			}
			var parts []string
			if v, ok := mm["value"]; ok {
				s := fmt.Sprint(v)
				if c, ok := mm["comparator"].(string); ok && cmpWords[c] != "" {
					s = cmpWords[c] + " " + s
				}
				parts = append(parts, s)
			}
			if b, ok := mm["below"]; ok {
				parts = append(parts, fmt.Sprintf("低于 %v", b))
			}
			if a, ok := mm["above"]; ok {
				parts = append(parts, fmt.Sprintf("高于 %v", a))
			}
			if f, ok := mm["from"]; ok {
				parts = append(parts, fmt.Sprintf("%v～%v", f, mm["to"]))
			}
			if f, ok := mm["from_ldc_factor"]; ok {
				parts = append(parts, fmt.Sprintf("LDC 的 %v～%v 倍", f, mm["to_ldc_factor"]))
			}
			text := label
			if len(parts) > 0 {
				text += "：" + strings.Join(parts, "，")
			}
			if t, ok := mm["text"].(string); ok && t != "" {
				text += "。" + t
			}
			source := code
			if hasSource {
				source = src
				clause = ""
			}
			out = append(out, Entry{ID: "p:hj1230:" + prefix, Doc: doc, Source: source, Clause: clause, Text: text + "。", URL: url, Builtin: true})
			return
		}
		keys := make([]string, 0, len(mm))
		for k := range mm {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			p := k
			if prefix != "" {
				p = prefix + "." + k
			}
			walk(p, mm[k])
		}
	}
	for _, k := range []string{"instrument", "response_factor", "background", "weather", "retest", "repair", "inaccessible", "group",
		"exemption_short_contact_days", "record_years", "record_years_draft_2026"} {
		walk(k, m[k])
	}
	// repair.delay_* are plain strings next to the numbered rules.
	if r, ok := m["repair"].(map[string]any); ok {
		if t, ok := r["delay_text"].(string); ok {
			c, _ := r["delay_clause"].(string)
			out = append(out, Entry{ID: "p:hj1230:repair.delay", Doc: doc, Source: code, Clause: c, Text: "延迟修复：" + t + "。", URL: url, Builtin: true})
		}
	}
	return out
}

// parseNotes reads builtin.md: each "## " heading starts an entry, "source:" names its source.
// fromPacks turns the notes and the pending (not yet verified) requirements of the standard
// packs into entries.
func fromPacks(lib *params.Library) []Entry {
	var out []Entry
	for _, p := range lib.Packs() {
		for i, e := range parseNotes(p.Notes) {
			e.ID = "k:" + p.Key + ":" + strconv.Itoa(i)
			out = append(out, e)
		}
		for i, x := range p.Pending {
			out = append(out, Entry{ID: "k:" + p.Key + ":pending:" + strconv.Itoa(i), Doc: x.Code + " " + x.Title, Source: x.Code, URL: x.URL,
				Text: "（" + p.Name + "：待核对原文，不参与判定）" + x.Text, Builtin: true})
		}
	}
	return out
}

func parseNotes(md string) []Entry {
	var out []Entry
	var cur *Entry
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r", ""), "\n") {
		switch {
		case strings.HasPrefix(line, "## "):
			if cur != nil {
				out = append(out, *cur)
			}
			cur = &Entry{ID: "n:" + strconv.Itoa(len(out)), Doc: strings.TrimSpace(line[3:]), Builtin: true}
		case cur == nil || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "source:"):
			cur.Source = strings.TrimSpace(line[len("source:"):])
		case strings.TrimSpace(line) != "":
			cur.Text += strings.TrimSpace(line)
		}
	}
	if cur != nil {
		out = append(out, *cur)
	}
	return out
}
