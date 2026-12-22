// Package emission implements the seal-point emission accounting of HJ 1230—2021 as amended
// (修改单, 环办标征函〔2026〕33号 draft of 2026-10-30): chapter 10, appendix E (rates and factors)
// and the emission-time rules of 10.4 illustrated in appendix F.
//
// The engine is deterministic and has no database or AI dependency. Every result records the
// method version it was computed with, so a later version of the standard never changes a
// stored result.
package emission

import "fmt"

// Industry selects the table block of appendix E.
type Industry string

const (
	// Refining is 石油炼制（炼油、营销终端和油气生产）.
	Refining Industry = "refining"
	// OtherIndustry is 其他行业.
	OtherIndustry Industry = "other"
)

// Component is a seal-point type of HJ 1230 (密封点类型).
type Component string

const (
	Pump               Component = "pump"       // 泵 P
	Compressor         Component = "compressor" // 压缩机 Y
	Agitator           Component = "agitator"   // 搅拌器 A
	Valve              Component = "valve"      // 阀门 V
	ReliefDevice       Component = "relief"     // 泄压设备 R
	SamplingConnection Component = "sampling"   // 取样连接系统 S
	OpenEnded          Component = "open_ended" // 开口阀或开口管线 O
	Flange             Component = "flange"     // 法兰 F
	Connector          Component = "connector"  // 连接件 C
	OtherComponent     Component = "other"      // 其他 Q
)

// Components lists every seal-point type in a stable order.
var Components = []Component{Pump, Compressor, Agitator, Valve, ReliefDevice, SamplingConnection, OpenEnded, Flange, Connector, OtherComponent}

// Medium is the material state (物料状态).
type Medium string

const (
	Gas         Medium = "gas"          // 气体 G
	LightLiquid Medium = "light_liquid" // 轻液体 L
	HeavyLiquid Medium = "heavy_liquid" // 重液体 H
)

// CorrelationRow is one row of table E.1.
type CorrelationRow struct {
	Key      string  // row name as printed in the standard
	Zero     float64 // 默认零值排放速率 e0, kg/h
	Pegged   float64 // 限定排放速率 ep, kg/h
	Coef     float64 // 相关方程 ef = Coef × SV^Exp, kg/h
	Exponent float64
}

// AverageRow is one row of table E.2.
type AverageRow struct {
	Key      string
	Refining float64 // 石油炼制排放系数, kg/h
	Other    float64 // 其他行业排放系数, kg/h
}

// MethodSet is one version of the accounting method: thresholds, tables and fixed parameters.
type MethodSet struct {
	ID     string // stable identifier stored with every result
	Title  string
	Source string

	ZeroBelow   float64 // SV below this uses e0 (μmol/mol)
	PeggedFrom  float64 // SV at or above this uses ep (μmol/mol)
	FixedWFTOC  float64 // >0: WF_TOC is taken as this value regardless of input (发布前按 1 计)
	MethaneCap  float64 // cap of WF_methane where the standard sets one (10%)
	Correlation map[Industry]map[string]CorrelationRow
	Average     map[string]AverageRow
}

// HJ1230Draft2026 is the method of the 2026 amendment draft (征求意见稿).
var HJ1230Draft2026 = &MethodSet{
	ID:         "HJ1230-2021+XG2026-draft",
	Title:      "HJ 1230—2021 修改单（征求意见稿）第 10 章、附录 E",
	Source:     "环办标征函〔2026〕33号 附件2，2026-10-30",
	ZeroBelow:  1,
	PeggedFrom: 50000,
	FixedWFTOC: 1,
	MethaneCap: 0.10,
	Correlation: map[Industry]map[string]CorrelationRow{
		Refining: {
			"泵":            {"泵", 2.4e-05, 0.16, 5.03e-05, 0.610},
			"压缩机、搅拌器、泄压设备": {"压缩机、搅拌器、泄压设备", 4.0e-06, 0.11, 1.36e-05, 0.589},
			"阀门":           {"阀门", 7.8e-06, 0.14, 2.29e-06, 0.746},
			"法兰":           {"法兰", 3.1e-07, 0.084, 4.61e-06, 0.703},
			"连接件":          {"连接件", 7.5e-06, 0.030, 1.53e-06, 0.735},
			"开口阀、开口管线":     {"开口阀、开口管线", 2.0e-06, 0.079, 2.20e-06, 0.704},
			"其他":           {"其他", 4.0e-06, 0.11, 1.36e-05, 0.589},
		},
		OtherIndustry: {
			"泵、压缩机、搅拌器、泄压设备": {"泵、压缩机、搅拌器、泄压设备", 7.5e-06, 0.62, 1.90e-05, 0.824},
			"气体阀门":     {"气体阀门", 6.6e-07, 0.11, 1.87e-06, 0.873},
			"液体阀门":     {"液体阀门", 4.9e-07, 0.15, 6.41e-06, 0.797},
			"法兰、连接件":   {"法兰、连接件", 6.1e-07, 0.22, 3.05e-06, 0.885},
			"开口阀、开口管线": {"开口阀、开口管线", 2.0e-06, 0.079, 2.20e-06, 0.704},
			"其他":       {"其他", 4.0e-06, 0.11, 1.36e-05, 0.589},
		},
	},
	Average: map[string]AverageRow{
		"阀门/气体":       {"阀门/气体", 0.0268, 0.00597},
		"阀门/轻液体":      {"阀门/轻液体", 0.0109, 0.00403},
		"阀门/重液体":      {"阀门/重液体", 0.00023, 0.00023},
		"泵/轻液体":       {"泵/轻液体", 0.114, 0.0199},
		"泵/重液体":       {"泵/重液体", 0.021, 0.00862},
		"压缩机/气体":      {"压缩机/气体", 0.636, 0.228},
		"搅拌器/所有":      {"搅拌器/所有", 0.114, 0.0199},
		"泄压设备/气体":     {"泄压设备/气体", 0.16, 0.104},
		"法兰、连接件/所有":   {"法兰、连接件/所有", 0.00025, 0.00183},
		"开口阀、开口管线/所有": {"开口阀、开口管线/所有", 0.0023, 0.0017},
		"取样连接系统/所有":   {"取样连接系统/所有", 0.0150, 0.0150},
		"其他/所有":       {"其他/所有", 0.0268, 0.00597},
	},
}

// Methods lists the method sets known to this build, newest first.
var Methods = []*MethodSet{HJ1230Draft2026}

// MethodByID finds a method set by its ID.
func MethodByID(id string) (*MethodSet, error) {
	for _, m := range Methods {
		if m.ID == id {
			return m, nil
		}
	}
	return nil, fmt.Errorf("emission: unknown method %q", id)
}

// correlationKey maps a seal point to its table E.1 row. note is non-empty when the
// standard does not list the combination and an assumption was applied.
func correlationKey(ind Industry, c Component, m Medium) (key, note string) {
	if ind == Refining {
		switch c {
		case Pump:
			return "泵", ""
		case Compressor, Agitator, ReliefDevice:
			return "压缩机、搅拌器、泄压设备", ""
		case Valve:
			return "阀门", ""
		case Flange:
			return "法兰", ""
		case Connector:
			return "连接件", ""
		case OpenEnded:
			return "开口阀、开口管线", ""
		case SamplingConnection:
			return "其他", "A1: 表 E.1 未列取样连接系统，按“其他”取值"
		default:
			return "其他", ""
		}
	}
	switch c {
	case Pump, Compressor, Agitator, ReliefDevice:
		return "泵、压缩机、搅拌器、泄压设备", ""
	case Valve:
		if m == Gas {
			return "气体阀门", ""
		}
		return "液体阀门", ""
	case Flange, Connector:
		return "法兰、连接件", ""
	case OpenEnded:
		return "开口阀、开口管线", ""
	case SamplingConnection:
		return "其他", "A1: 表 E.1 未列取样连接系统，按“其他”取值"
	default:
		return "其他", ""
	}
}

// averageKey maps a seal point to its table E.2 row.
func averageKey(c Component, m Medium) (key, note string) {
	switch c {
	case Valve:
		switch m {
		case Gas:
			return "阀门/气体", ""
		case LightLiquid:
			return "阀门/轻液体", ""
		default:
			return "阀门/重液体", ""
		}
	case Pump:
		switch m {
		case LightLiquid:
			return "泵/轻液体", ""
		case HeavyLiquid:
			return "泵/重液体", ""
		}
		return "其他/所有", "A2: 表 E.2 未列气体介质的泵，按“其他”取值"
	case Compressor:
		if m == Gas {
			return "压缩机/气体", ""
		}
		return "其他/所有", "A2: 表 E.2 只列气体介质的压缩机，按“其他”取值"
	case Agitator:
		return "搅拌器/所有", ""
	case ReliefDevice:
		if m == Gas {
			return "泄压设备/气体", ""
		}
		return "其他/所有", "A2: 表 E.2 只列气体介质的泄压设备，按“其他”取值"
	case Flange, Connector:
		return "法兰、连接件/所有", ""
	case OpenEnded:
		return "开口阀、开口管线/所有", ""
	case SamplingConnection:
		return "取样连接系统/所有", ""
	default:
		return "其他/所有", ""
	}
}
