package report

// The built-in generic templates of the three report kinds (docs/design-templates.md 6): made by
// code at start, so they can be read and diffed; the same input always gives the same bytes.

import (
	"fmt"
	"sync"

	"github.com/HoneyMeta/SmartLDAR/server/internal/docxtpl"
)

// Aligned adds a paragraph aligned left, center or right (jc: left, center, right).
func (d *Doc) Aligned(text, jc string) {
	fmt.Fprintf(&d.body, `<w:p><w:pPr><w:jc w:val="%s"/></w:pPr>%s</w:p>`, jc, run(text, false, 0, ""))
}

// loopRow is the one table row of a list: {{#list}} in the first cell, {{/list}} in the last.
func loopRow(list string, keys ...string) [][]string {
	row := make([]string, len(keys))
	for i, k := range keys {
		row[i] = "{{" + k + "}}"
	}
	row[0] = "{{#" + list + "}}" + row[0]
	row[len(row)-1] += "{{/" + list + "}}"
	return [][]string{row}
}

func signOff(d *Doc, rows ...string) {
	kv := make([][2]string, len(rows))
	for i, r := range rows {
		kv[i] = [2]string{r, ""}
	}
	d.KeyValues(kv)
	d.Aligned("{{%seal}}", "right")
}

func builtinDetection() *Doc {
	d := &Doc{Title: "LDAR 检测报告", Footer: "{{org.name}}　LDAR 检测报告"}
	d.TitleBlock("泄漏检测与修复（LDAR）检测报告", "{{enterprise.name}}")
	d.KeyValues([][2]string{
		{"委托单位", "{{enterprise.name}}"}, {"单位地址", "{{enterprise.address}}"}, {"排污许可证编号", "{{enterprise.permit_no}}"},
		{"检测机构", "{{org.name}}"}, {"资质证书编号", "{{org.qualification}}"}, {"检测期间", "{{period.from}} 至 {{period.to}}"},
		{"检测任务", "{{task.name}}"}, {"执行标准", "{{standards}}"}, {"检测人员", "{{detectors}}"},
	})
	d.Heading(1, "一、检测结果汇总")
	d.KeyValues([][2]string{
		{"受控密封点数", "{{total.controlled}}"}, {"其中不可达点数", "{{total.inaccessible}}"}, {"检测点次", "{{total.detected}}"},
		{"泄漏点次", "{{total.leaks}}"}, {"严重泄漏点次（≥10 000 μmol/mol）", "{{total.severe}}"}, {"泄漏率", "{{total.leak_rate}}"},
	})
	d.Heading(1, "二、按装置统计")
	d.Table([]string{"序号", "装置编号", "装置名称", "执行标准", "受控点数", "不可达", "检测点次", "泄漏点次", "严重泄漏", "泄漏率"},
		loopRow("units", "n", "code", "name", "standard", "controlled", "inaccessible", "detected", "leaks", "severe", "leak_rate"),
		[]int{500, 900, 1400, 1500, 800, 700, 800, 800, 800, 800})
	d.Heading(1, "三、按组件类型统计")
	d.Table([]string{"序号", "组件类型", "受控点数", "不可达", "检测点次", "泄漏点次", "严重泄漏", "泄漏率"},
		loopRow("components", "n", "component", "controlled", "inaccessible", "detected", "leaks", "severe", "leak_rate"),
		[]int{600, 2000, 1100, 1000, 1100, 1100, 1100, 1000})
	d.Heading(1, "四、泄漏点清单")
	d.Table([]string{"序号", "密封点编号", "装置", "组件类型", "检测时间", "泄漏检测值", "认定浓度", "修复时限", "维修状态"},
		loopRow("leaks", "n", "code", "unit", "component", "detected_at", "sv", "threshold", "repair_due", "repair_status"),
		[]int{500, 1900, 1300, 900, 1300, 900, 800, 1100, 800})
	d.Heading(1, "五、所用仪器")
	d.Table([]string{"序号", "型号", "编号", "检测器", "检定有效期至", "当期检查", "检查结果"},
		loopRow("instruments", "n", "model", "serial", "detector_type", "calibration_due", "checks", "result"),
		[]int{500, 1300, 1100, 700, 1200, 3200, 1000})
	d.Heading(1, "六、检测人员")
	d.Table([]string{"序号", "姓名", "上岗证号", "检测点次"}, loopRow("people", "n", "name", "cert_no", "detections"), []int{600, 2500, 3500, 2400})
	d.Note("说明：泄漏检测值为仪器示值扣除环境本底并按响应因子修正后的值（μmol/mol）；按期间出报告时，检测点次只计检测仪器法的定期、首次和非常规检测。")
	d.Heading(1, "七、签发")
	signOff(d, "编制", "审核", "批准", "签发日期")
	return d
}

func builtinRepairOrder() *Doc {
	d := &Doc{Title: "泄漏维修工单", Footer: "{{org.name}}　泄漏维修工单 {{repair.no}}"}
	d.TitleBlock("泄漏维修工单", "{{enterprise.name}}　工单号 {{repair.no}}")
	d.Heading(1, "一、密封点")
	d.KeyValues([][2]string{
		{"密封点编号", "{{point.code}}"}, {"装置", "{{point.unit}}"}, {"区域", "{{point.area}}"}, {"群组编号", "{{point.group}}"},
		{"组件类型", "{{point.component}}"}, {"介质", "{{point.medium}}"}, {"物料", "{{point.material}}"}, {"定位", "{{point.location}}"},
	})
	d.Heading(1, "二、泄漏情况")
	d.KeyValues([][2]string{
		{"发现时间", "{{leak.detected_at}}"}, {"仪器示值", "{{leak.reading}}"}, {"环境本底", "{{leak.background}}"},
		{"泄漏检测值（μmol/mol）", "{{leak.sv}}"}, {"泄漏认定浓度", "{{leak.threshold}}"}, {"认定依据", "{{leak.rule_ref}}"},
		{"检测人员", "{{leak.detector}}"}, {"检测仪器", "{{leak.instrument}}"},
	})
	d.Heading(1, "三、维修时限与状态")
	d.KeyValues([][2]string{
		{"首次维修时限", "{{repair.first_attempt_due}}"}, {"实质性修复时限", "{{repair.repair_due}}"}, {"时限依据", "{{repair.rule_ref}}"},
		{"当前状态", "{{repair.status}}"}, {"修复完成时间", "{{repair.repaired_at}}"}, {"复测合格时间", "{{repair.closed_at}}"},
	})
	d.Heading(1, "四、延迟修复")
	d.KeyValues([][2]string{
		{"是否申请", "{{delay.requested}}"}, {"原因", "{{delay.reason}}"}, {"延迟至", "{{delay.until}}"},
		{"审批", "{{delay.status}}"}, {"审批人", "{{delay.reviewed_by}}"},
	})
	d.Heading(1, "五、维修记录")
	d.Table([]string{"序号", "时间", "维修方法", "实质性修复", "维修人", "备注"}, loopRow("actions", "n", "at", "method", "substantive", "done_by", "note"),
		[]int{600, 1700, 2200, 1100, 1300, 2600})
	d.Heading(1, "六、复测记录")
	d.Table([]string{"序号", "复测时间", "复测值（μmol/mol）", "结论", "检测人员", "检测仪器"}, loopRow("retests", "n", "time", "sv", "result", "detector", "instrument"),
		[]int{600, 1900, 1500, 1000, 1400, 2600})
	d.Heading(1, "七、确认")
	signOff(d, "维修人", "验收人", "日期")
	return d
}

func builtinQCRecords() *Doc {
	d := &Doc{Landscape: true, Title: "LDAR 仪器检查与环境本底记录", Footer: "{{org.name}}　仪器检查与环境本底记录"}
	d.TitleBlock("LDAR 仪器检查与环境本底记录", "{{enterprise.name}}　{{period.from}} 至 {{period.to}}")
	d.KeyValues([][2]string{
		{"企业", "{{enterprise.name}}"}, {"检测机构", "{{org.name}}"}, {"资质证书编号", "{{org.qualification}}"},
		{"仪器检查次数", "{{checks.count}}（其中不合格 {{checks.failed}}）"}, {"本底记录", "{{backgrounds.count}}"}, {"气象记录", "{{weather.count}}"},
	})
	d.Heading(1, "一、仪器检查")
	d.Table([]string{"序号", "检查时间", "仪器", "检查类型", "标准气体", "示值", "计算结果", "判定依据", "判定", "检查人", "说明"},
		loopRow("checks", "n", "time", "instrument", "kind", "gas", "readings", "result", "limit", "passed", "checked_by", "scope"),
		[]int{500, 1500, 1500, 1300, 1500, 1900, 1500, 2300, 700, 900, 1000})
	d.Note("说明：“出发前检查”指未指定企业、且该仪器当天在本企业有检测记录的检查；作废的检查不列入。")
	d.Heading(1, "二、环境本底")
	d.Table([]string{"序号", "测定时间", "装置", "仪器", "各点示值（μmol/mol）", "本底值（μmol/mol）", "测定人"},
		loopRow("backgrounds", "n", "time", "unit", "instrument", "readings", "value", "measured_by"),
		[]int{600, 2000, 2600, 2000, 3600, 1800, 1400})
	d.Heading(1, "三、气象条件")
	d.Table([]string{"序号", "记录时间", "气温（℃）", "相对湿度（%）", "气压（kPa）", "风速（m/s）", "风向"},
		loopRow("weather", "n", "time", "temperature", "humidity", "pressure", "wind_speed", "wind_dir"),
		[]int{600, 2400, 2000, 2000, 2000, 2000, 2000})
	d.Heading(1, "四、确认")
	signOff(d, "记录人", "审核人", "日期")
	return d
}

var builtinDocs = map[string]func() *Doc{"detection": builtinDetection, "repair_order": builtinRepairOrder, "qc_records": builtinQCRecords}

type builtinTpl struct {
	tpl  *docxtpl.Template
	data []byte
	sha  string
}

var (
	builtinOnce sync.Once
	builtins    map[string]*builtinTpl
	builtinErr  error
)

// builtinTemplate returns the built-in generic template of a kind.
func builtinTemplate(kind string) (*builtinTpl, error) {
	builtinOnce.Do(func() {
		builtins = map[string]*builtinTpl{}
		for k, mk := range builtinDocs {
			raw, err := mk().Bytes()
			if err != nil {
				builtinErr = err
				return
			}
			t, err := docxtpl.Parse(raw, KindOf(k).Schema())
			if err != nil {
				builtinErr = fmt.Errorf("built-in %s template: %w", k, err)
				return
			}
			b, err := t.Bytes()
			if err != nil {
				builtinErr = err
				return
			}
			builtins[k] = &builtinTpl{tpl: t, data: b, sha: sha256hex(b)}
		}
	})
	if builtinErr != nil {
		return nil, builtinErr
	}
	b := builtins[kind]
	if b == nil {
		return nil, fmt.Errorf("no built-in template for %s", kind)
	}
	return b, nil
}
