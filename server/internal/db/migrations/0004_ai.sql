-- M3：法规知识库（用户上传的资料；内置条款由参数库生成，不入库）、助手对话留痕、草稿处理意见。

CREATE TABLE kb_doc (
    id          uuid PRIMARY KEY,
    org_id      uuid NOT NULL REFERENCES org(id),
    title       text NOT NULL,
    source      text NOT NULL DEFAULT '',   -- 标准号、文件号或来源说明
    url         text NOT NULL DEFAULT '',
    file_sha256 text NOT NULL DEFAULT '',
    chunks      int NOT NULL DEFAULT 0,
    created_by  uuid,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE kb_chunk (
    id      uuid PRIMARY KEY,
    doc_id  uuid NOT NULL REFERENCES kb_doc(id) ON DELETE CASCADE,
    org_id  uuid NOT NULL,
    seq     int NOT NULL,
    clause  text NOT NULL DEFAULT '',
    body    text NOT NULL
);
CREATE INDEX kb_chunk_org ON kb_chunk(org_id);

-- 助手问答留痕：问题、调用的工具、回答；不存模型原始输出以外的数据。
CREATE TABLE ai_turn (
    id          uuid PRIMARY KEY,
    user_id     uuid NOT NULL,
    org_id      uuid NOT NULL,
    enterprise_id uuid,
    question    text NOT NULL,
    answer      text NOT NULL DEFAULT '',
    tools       jsonb NOT NULL DEFAULT '[]',
    model       text NOT NULL DEFAULT '',
    ok          boolean NOT NULL DEFAULT true,
    feedback    smallint,                   -- 1 有用，-1 没用
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ai_turn_user ON ai_turn(user_id, created_at);

-- 经人工批准的报告段落（例如 AI 起草的年度分析），生成年报时插入并注明来源。
CREATE TABLE report_note (
    enterprise_id uuid NOT NULL REFERENCES enterprise(id),
    year          int NOT NULL,
    kind          text NOT NULL DEFAULT 'analysis',
    body          text NOT NULL,
    draft_id      uuid,
    approved_by   uuid,
    approved_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (enterprise_id, year, kind)
);
CREATE INDEX ai_draft_target ON ai_draft(feature, target) WHERE status = 'pending';
