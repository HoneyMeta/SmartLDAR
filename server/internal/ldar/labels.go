package ldar

import "strings"

// Components in the order of HJ 1230 表 D.2, with their Chinese names.
var Components = []string{"pump", "compressor", "agitator", "valve", "relief", "sampling", "open_ended", "flange", "connector", "other"}

var componentName = map[string]string{
	"pump": "泵", "compressor": "压缩机", "agitator": "搅拌器", "valve": "阀门", "relief": "泄压设备",
	"sampling": "取样连接系统", "open_ended": "开口阀或开口管线", "flange": "法兰", "connector": "连接件", "other": "其他",
}

var mediumName = map[string]string{"gas": "气体", "light_liquid": "挥发性有机液体（轻液）", "heavy_liquid": "重液体"}

// ComponentName is the Chinese name of a component type.
func ComponentName(c string) string {
	if n, ok := componentName[c]; ok {
		return n
	}
	return c
}

// MediumName is the Chinese name of a material state.
func MediumName(m string) string {
	if n, ok := mediumName[m]; ok {
		return n
	}
	return m
}

// ParseComponent accepts a code, a Chinese name or a type letter.
func ParseComponent(s string) string {
	s = strings.TrimSpace(s)
	if _, ok := componentName[s]; ok {
		return s
	}
	for k, v := range componentName {
		if v == s {
			return k
		}
	}
	switch s {
	case "开口阀", "开口管线", "开口阀/开口管线":
		return "open_ended"
	case "取样连接", "取样口":
		return "sampling"
	case "安全阀", "泄压阀":
		return "relief"
	case "法兰、连接件":
		return "flange"
	}
	if len(s) == 1 {
		return ComponentFromLetter(strings.ToUpper(s))
	}
	return ""
}

// ParseMedium accepts a code, a Chinese name or the letter G/L/H.
func ParseMedium(s string) string {
	s = strings.TrimSpace(s)
	switch {
	case s == "gas" || s == "light_liquid" || s == "heavy_liquid":
		return s
	case s == "G" || s == "g" || strings.Contains(s, "气"):
		return "gas"
	case s == "H" || s == "h" || strings.Contains(s, "重"):
		return "heavy_liquid"
	case s == "L" || s == "l" || strings.Contains(s, "轻") || strings.Contains(s, "挥发性有机液体"):
		return "light_liquid"
	}
	return ""
}

// ParseBool accepts 是/否, Y/N, true/false, 1/0.
func ParseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "是", "y", "yes", "true", "1", "√":
		return true, true
	case "否", "n", "no", "false", "0", "", "×":
		return false, true
	}
	return false, false
}
