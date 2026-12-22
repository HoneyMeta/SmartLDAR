-- 地方标准用到的密封点属性（M4）：
-- material.low_hap：有证明表明 OHAPs/HRVOCs 质量分数低于 5%（上海 DB31/1640—2025 表 2、长三角 310007—2021 表 2）。
--   默认 false，即按“涉 OHAPs、HRVOCs”的较严认定浓度执行。
-- point.special 增加 exhaust_duct：废气收集系统中处于正压状态的输送管道组件密封点（GB 37822—2019 10.2.3）。

ALTER TABLE material ADD COLUMN low_hap boolean NOT NULL DEFAULT false;

ALTER TABLE point DROP CONSTRAINT point_special_check;
ALTER TABLE point ADD CONSTRAINT point_special_check CHECK (special IN ('', 'vent_line', 'breather_valve', 'emergency_relief', 'exhaust_duct'));
