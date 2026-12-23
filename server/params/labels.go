package params

import "strings"

// labels are the Chinese names of components, medium classes, media and point flags, for the
// texts the library and the knowledge base show to people.
var labels = map[string]string{
	"pump": "泵", "compressor": "压缩机", "agitator": "搅拌器", "valve": "阀门", "relief": "泄压设备", "sampling": "取样连接系统",
	"open_ended": "开口阀或开口管线", "flange": "法兰", "connector": "连接件", "other": "其他",
	"gas": "气体/蒸气", "volatile_liquid": "挥发性有机液体", "other_liquid": "其他液体（重液）",
	"light_liquid": "挥发性有机液体（轻液）", "heavy_liquid": "其他液体（重液）",
	"low_hap": "OHAPs/HRVOCs 质量分数 <5% 的物料", "special:exhaust_duct": "正压废气输送管道",
	"special:vent_line": "备用排空管线", "special:breather_valve": "呼吸阀", "special:emergency_relief": "紧急泄压阀",
}

// exemptLabels name the reasons a point is exempt from detection.
var exemptLabels = map[string]string{
	"negative_pressure": "负压状态", "sealless": "无（低）泄漏设备", "seal_monitoring": "密封失效检测和报警", "unmeasurable": "浸入、埋地或保温无法测量",
	"vapor_collection": "废气收集处理", "other_measure": "其他等效措施", "low_voc_liquid": "VOCs 低于 10% 的液体", "short_contact": "一年接触不超过 15 日",
}

// ExemptLabel returns the Chinese name of an exemption reason.
func ExemptLabel(reason string) string {
	if v, ok := exemptLabels[reason]; ok {
		return v
	}
	return reason
}

// ParseExemptReason maps the Chinese name (or the code) of an exemption reason to its code.
func ParseExemptReason(s string) (string, bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if s == "" {
		return "", true
	}
	for _, code := range ExemptReasons {
		if s == code || s == strings.ReplaceAll(exemptLabels[code], " ", "") {
			return code, true
		}
	}
	return "", false
}

// Label returns the Chinese name of a component, medium class, medium or flag; unknown keys
// are returned unchanged.
func Label(key string) string {
	if v, ok := labels[key]; ok {
		return v
	}
	return key
}

// Labels joins the names of several keys with “、”.
func Labels(keys []string) string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = Label(k)
	}
	return strings.Join(out, "、")
}

// Codes joins the codes of standards (their keys when unknown) with “、”.
func (l *Library) Codes(keys []string) string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = k
		if s, ok := l.get(k); ok {
			out[i] = s.Code
		}
	}
	return strings.Join(out, "、")
}
