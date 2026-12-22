-- Detection statistics read from this index alone: the dashboard (detections and leaks by
-- month) and the annual report (by unit and component, by data source).
CREATE INDEX detection_stats ON detection(enterprise_id, started_at)
    INCLUDE (point_id, kind, method, is_leak, sv, source_level, device_verified) WHERE NOT voided;
