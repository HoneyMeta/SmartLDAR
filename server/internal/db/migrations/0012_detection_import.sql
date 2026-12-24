-- 历史检测记录导入（表 B.2 格式的 Excel）。每次导入是一个批次：原表存档，记录标明来源，只能整批撤销。
-- 导入的记录没有终端签名；当日仪器检查、修复是否属于实质性维修，由导入人声明，声明记在批次上。

CREATE TABLE detection_import (
    id              uuid PRIMARY KEY,
    enterprise_id   uuid NOT NULL REFERENCES enterprise(id),
    file_sha256     text NOT NULL,                  -- 原始 Excel（stored_file）
    file_name       text NOT NULL DEFAULT '',
    sheet           text NOT NULL DEFAULT '',
    provider        text NOT NULL,                  -- 原检测单位
    note            text NOT NULL DEFAULT '',
    checks_confirmed      boolean NOT NULL DEFAULT false, -- 导入人已核对原始的当日仪器检查记录
    substantive_confirmed boolean NOT NULL DEFAULT false, -- 表中的修复完成时间都是实质性维修的完成时间
    records         integer NOT NULL,               -- 检测记录条数（含复测）
    leaks           integer NOT NULL DEFAULT 0,
    first_at        timestamptz NOT NULL,
    last_at         timestamptz NOT NULL,
    content_hash    text NOT NULL,                  -- 全部记录内容哈希的汇总
    created_by      uuid NOT NULL REFERENCES app_user(id),
    created_at      timestamptz NOT NULL DEFAULT now(),
    voided          boolean NOT NULL DEFAULT false,
    void_reason     text NOT NULL DEFAULT '',
    voided_by       uuid REFERENCES app_user(id),
    voided_at       timestamptz
);
CREATE INDEX detection_import_enterprise ON detection_import(enterprise_id, created_at);

ALTER TABLE detection ADD COLUMN import_id uuid REFERENCES detection_import(id);
CREATE INDEX detection_import_id ON detection(import_id) WHERE import_id IS NOT NULL;
CREATE INDEX detection_repair ON detection(repair_id) WHERE repair_id IS NOT NULL;
ALTER TABLE detection DROP CONSTRAINT detection_source_level_check;
ALTER TABLE detection ADD CONSTRAINT detection_source_level_check
    CHECK (source_level IN ('direct', 'file', 'manual', 'import') AND (source_level = 'import') = (import_id IS NOT NULL));

CREATE OR REPLACE FUNCTION detection_guard() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'detection records cannot be deleted; void them instead';
    END IF;
    IF OLD.voided THEN
        RAISE EXCEPTION 'voided detection records cannot be changed';
    END IF;
    IF (NEW.id, NEW.enterprise_id, NEW.point_id, NEW.kind, NEW.method, NEW.started_at, NEW.ended_at, NEW.detector_id,
        NEW.instrument_id, NEW.reading, NEW.response_factor, NEW.background, NEW.sv, NEW.leak_threshold, NEW.is_leak,
        NEW.source_level, NEW.content_hash, NEW.created_at, NEW.device_id, NEW.device_sig, NEW.device_verified, NEW.import_id)
       IS DISTINCT FROM
       (OLD.id, OLD.enterprise_id, OLD.point_id, OLD.kind, OLD.method, OLD.started_at, OLD.ended_at, OLD.detector_id,
        OLD.instrument_id, OLD.reading, OLD.response_factor, OLD.background, OLD.sv, OLD.leak_threshold, OLD.is_leak,
        OLD.source_level, OLD.content_hash, OLD.created_at, OLD.device_id, OLD.device_sig, OLD.device_verified, OLD.import_id) THEN
        RAISE EXCEPTION 'detection values are append-only; void the record and add a new one';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
