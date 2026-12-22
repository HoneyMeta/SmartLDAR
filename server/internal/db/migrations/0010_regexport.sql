-- 监管报送导出用到的台账字段（docs/design-regulator-export.md 3.3）。都是手工录入，不是检测值。

-- 装置的主要原料、主要产品、生产能力（广东 2016 数据上报规范表 1、长三角 310007 表 C.1）。
ALTER TABLE unit ADD COLUMN main_materials text NOT NULL DEFAULT '';
ALTER TABLE unit ADD COLUMN main_products text NOT NULL DEFAULT '';
ALTER TABLE unit ADD COLUMN capacity text NOT NULL DEFAULT ''; -- 年产能，含单位

-- 物料中质量分数最大的 OHAPs、HRVOCs 物种（310007 附录 B 表 B.1、B.2；≥5% 时才填）。
ALTER TABLE material ADD COLUMN ohap_species text NOT NULL DEFAULT '';
ALTER TABLE material ADD COLUMN hrvoc_species text NOT NULL DEFAULT '';

-- 标准气的钢瓶编号和相对扩展不确定度（广东表 6）。
ALTER TABLE calibration_gas ADD COLUMN cylinder_no text NOT NULL DEFAULT '';
ALTER TABLE calibration_gas ADD COLUMN uncertainty_pct numeric(6,3);

-- 延迟修复的审批时间；已有记录取审计日志里最后一条与现状一致的 delay_review（批准或驳回）。
ALTER TABLE repair ADD COLUMN delay_reviewed_at timestamptz;
UPDATE repair r SET delay_reviewed_at = a.at
FROM (SELECT entity_id, (detail->>'approve')::boolean AS approve, max(at) AS at FROM audit_log
      WHERE action = 'delay_review' AND entity = 'repair' AND detail ? 'approve' GROUP BY entity_id, (detail->>'approve')::boolean) a
WHERE a.entity_id = r.id::text AND a.approve = (r.delay_status = 'approved') AND r.delay_status IN ('approved', 'rejected');
