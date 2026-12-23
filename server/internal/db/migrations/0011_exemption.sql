-- 免予泄漏检测的密封点（GB 37822—2019 8.3.2、HJ 1230—2021 5.3、GB 31570/31571/31572 5.3.3 f)）。
-- 免检点仍是受控密封点：在台账里，也计入受控点数；只是不排周期检测，不按缺检判定。
-- exempt_reason 的取值与参数库 params.ExemptReasons 一致；是否成立按装置执行的标准判断，
-- 标准或地方标准改选后结论会变，所以这里只存理由和依据，不存结论。

ALTER TABLE point ADD COLUMN exempt_reason text NOT NULL DEFAULT ''
    CONSTRAINT point_exempt_reason_check CHECK (exempt_reason IN ('', 'negative_pressure', 'sealless', 'seal_monitoring', 'unmeasurable',
        'vapor_collection', 'other_measure', 'low_voc_liquid', 'short_contact'));
ALTER TABLE point ADD COLUMN exempt_evidence text NOT NULL DEFAULT '';
ALTER TABLE point ADD CONSTRAINT point_exempt_evidence_check CHECK (exempt_reason = '' OR btrim(exempt_evidence) <> '');
