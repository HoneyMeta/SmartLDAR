package auth

import "sort"

// Permission points. A role is a set of permission points; data scope (which enterprises a
// user sees) is separate and stored on the user.
const (
	PermLedgerRead    = "ledger.read"      // 台账、建档、图档查看
	PermLedgerWrite   = "ledger.write"     // 建档、标点、导入
	PermLedgerApprove = "ledger.approve"   // 审批密封点变更、不可达认定
	PermDetectRead    = "detect.read"      // 检测记录查看
	PermDetectWrite   = "detect.write"     // 提交检测记录
	PermDetectVoid    = "detect.void"      // 作废检测记录（须说明原因）
	PermPlanWrite     = "plan.write"       // 检测计划、任务、派工
	PermRepairWrite   = "repair.write"     // 维修记录
	PermRepairApprove = "repair.approve"   // 延迟修复审批
	PermQCWrite       = "qc.write"         // 仪器、标气、仪器检查、本底
	PermQCReview      = "qc.review"        // 质控审核、合规自查覆盖
	PermEmissionRun   = "emission.run"     // 排放核算、税额估算
	PermReportMake    = "report.make"      // 生成报告
	PermReportSeal    = "report.seal"      // 报告加盖资质章
	PermAIUse         = "ai.use"           // 使用 AI 功能
	PermAIApprove     = "ai.approve"       // 批准 AI 草稿
	PermAdminUsers    = "admin.users"      // 账号与角色
	PermAdminSettings = "admin.settings"   // 系统设置、AI 配置、行业包
	PermAdminAudit    = "admin.audit"      // 审计链查看与校验
	PermEnterprise    = "enterprise.write" // 企业（委托企业）档案
)

// Roles maps role names to permission points.
var Roles = map[string][]string{
	"admin": {PermLedgerRead, PermLedgerWrite, PermLedgerApprove, PermDetectRead, PermDetectWrite, PermDetectVoid,
		PermPlanWrite, PermRepairWrite, PermRepairApprove, PermQCWrite, PermQCReview, PermEmissionRun, PermReportMake, PermReportSeal,
		PermAIUse, PermAIApprove, PermAdminUsers, PermAdminSettings, PermAdminAudit, PermEnterprise},
	// 项目经理 / 企业 LDAR 管理员
	"manager": {PermLedgerRead, PermLedgerWrite, PermLedgerApprove, PermDetectRead, PermPlanWrite, PermRepairApprove,
		PermQCReview, PermEmissionRun, PermReportMake, PermReportSeal, PermAIUse, PermAIApprove, PermEnterprise, PermAdminAudit},
	// 建档员
	"archivist": {PermLedgerRead, PermLedgerWrite, PermDetectRead, PermAIUse},
	// 检测员
	"detector": {PermLedgerRead, PermDetectRead, PermDetectWrite, PermQCWrite, PermAIUse},
	// 质控审核员
	"qc": {PermLedgerRead, PermDetectRead, PermDetectVoid, PermQCWrite, PermQCReview, PermAIUse},
	// 维修人员
	"repairer": {PermLedgerRead, PermDetectRead, PermRepairWrite},
	// 报告编制人
	"reporter": {PermLedgerRead, PermDetectRead, PermEmissionRun, PermReportMake, PermAIUse},
	// 只读（管理层）
	"viewer": {PermLedgerRead, PermDetectRead},
	// 委托企业门户（只读，限本企业）
	"client": {PermLedgerRead, PermDetectRead},
}

// RoleNames lists the roles in a stable order.
func RoleNames() []string {
	out := make([]string, 0, len(Roles))
	for r := range Roles {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// PermsOf returns the union of the permission points of roles.
func PermsOf(roles []string) map[string]bool {
	m := map[string]bool{}
	for _, r := range roles {
		for _, p := range Roles[r] {
			m[p] = true
		}
	}
	return m
}

// Principal is the authenticated caller.
type Principal struct {
	UserID      string          `json:"id"`
	OrgID       string          `json:"org_id"`
	OrgKind     string          `json:"org_kind"`
	Username    string          `json:"username"`
	Name        string          `json:"name"`
	Roles       []string        `json:"roles"`
	Enterprises []string        `json:"enterprises"` // empty: all enterprises of the org
	Perms       map[string]bool `json:"perms"`
	Locale      string          `json:"locale"`
	MustChange  bool            `json:"must_change_password"`
	ExtOn       bool            `json:"ext_enabled"` // the organization has turned on extensions
	ExtGen      int64           `json:"-"`           // generation of the organization's published extensions
	Session     string          `json:"-"`
}

// Can reports whether the principal has a permission point.
func (p *Principal) Can(perm string) bool { return p != nil && p.Perms[perm] }

// AllEnterprises reports whether the data scope is unrestricted.
func (p *Principal) AllEnterprises() bool { return len(p.Enterprises) == 0 }

// SeesEnterprise reports whether the enterprise is in the data scope.
func (p *Principal) SeesEnterprise(id string) bool {
	if p.AllEnterprises() {
		return true
	}
	for _, e := range p.Enterprises {
		if e == id {
			return true
		}
	}
	return false
}
