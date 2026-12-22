-- 地方标准与行业包（M4）。企业勾选适用的地方标准；每条规则在装置执行的国家标准与这些
-- 地方标准之间就严取值（params.Library 按组合键 “国家标准+地方标准…” 解析）。

ALTER TABLE enterprise ADD COLUMN local_standards text[] NOT NULL DEFAULT '{}';

-- ldar_std returns the composite standard key of a unit: its national standard followed by the
-- enterprise's local standards.
CREATE FUNCTION ldar_std(std text, locals text[]) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT CASE WHEN coalesce(cardinality(locals), 0) = 0 THEN std
                ELSE std || '+' || array_to_string(locals, '+') END
$$;
