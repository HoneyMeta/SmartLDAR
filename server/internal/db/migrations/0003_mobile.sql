-- 移动端：设备签名校验结果；维修记录、仪器检查、本底记录支持终端生成的 ID（幂等上传）。

ALTER TABLE detection ADD COLUMN device_verified boolean NOT NULL DEFAULT false;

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
        NEW.source_level, NEW.content_hash, NEW.created_at, NEW.device_id, NEW.device_sig, NEW.device_verified)
       IS DISTINCT FROM
       (OLD.id, OLD.enterprise_id, OLD.point_id, OLD.kind, OLD.method, OLD.started_at, OLD.ended_at, OLD.detector_id,
        OLD.instrument_id, OLD.reading, OLD.response_factor, OLD.background, OLD.sv, OLD.leak_threshold, OLD.is_leak,
        OLD.source_level, OLD.content_hash, OLD.created_at, OLD.device_id, OLD.device_sig, OLD.device_verified) THEN
        RAISE EXCEPTION 'detection values are append-only; void the record and add a new one';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE INDEX detection_device ON detection(device_id) WHERE device_id <> '';
