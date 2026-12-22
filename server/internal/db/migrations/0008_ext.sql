-- Runtime extensions and AI customization (docs/design-ai-customization.md).

-- Per organization: whether extensions are on, and the generation of its published extensions.
-- Publishing, rolling back and switching extensions on or off each add one.
ALTER TABLE org
    ADD COLUMN ext_enabled boolean NOT NULL DEFAULT false,
    ADD COLUMN ext_generation bigint NOT NULL DEFAULT 0;

-- Extension field values of the extensible built-in entities (enterprise and unit already have it).
ALTER TABLE area ADD COLUMN custom jsonb NOT NULL DEFAULT '{}';
ALTER TABLE material ADD COLUMN custom jsonb NOT NULL DEFAULT '{}';
ALTER TABLE equipment ADD COLUMN custom jsonb NOT NULL DEFAULT '{}';
ALTER TABLE pipeline ADD COLUMN custom jsonb NOT NULL DEFAULT '{}';
ALTER TABLE instrument ADD COLUMN custom jsonb NOT NULL DEFAULT '{}';

-- A change set: the operations, its trial result and its life cycle.
CREATE TABLE ext_changeset (
    id               uuid PRIMARY KEY,
    org_id           uuid NOT NULL REFERENCES org(id),
    title            text NOT NULL,
    request          text NOT NULL DEFAULT '',
    source           text NOT NULL DEFAULT 'human' CHECK (source IN ('human', 'ai')),
    ops              jsonb NOT NULL,
    tests            jsonb NOT NULL DEFAULT '[]',
    content_hash     text NOT NULL,
    base_generation  bigint NOT NULL,
    status           text NOT NULL DEFAULT 'draft'
                     CHECK (status IN ('draft', 'trial_passed', 'approved', 'published', 'rolled_back', 'discarded')),
    -- Trial result: pass or fail, row counts and durations only (no data rows), and what it was run on.
    trial            jsonb,
    trial_hash       text,
    trial_generation bigint,
    trial_version    text,
    trial_at         timestamptz,
    ticks            jsonb NOT NULL DEFAULT '[]', -- indexes of the operations the approver ticked one by one
    prev             jsonb,                       -- active items replaced on publish (for rollback)
    created_by       uuid REFERENCES app_user(id),
    created_at       timestamptz NOT NULL DEFAULT now(),
    approved_by      uuid REFERENCES app_user(id),
    approved_at      timestamptz,
    published_by     uuid REFERENCES app_user(id),
    published_at     timestamptz,
    rolled_back_by   uuid REFERENCES app_user(id),
    rolled_back_at   timestamptz
);
CREATE INDEX ext_changeset_org ON ext_changeset(org_id, created_at DESC);

-- Extension items: immutable versions. kind field and rule: entity is the extended entity;
-- kind entity: entity is the entity's own name; report and skill: entity is ''.
CREATE TABLE ext_item (
    id            uuid PRIMARY KEY,
    org_id        uuid NOT NULL REFERENCES org(id),
    kind          text NOT NULL CHECK (kind IN ('field', 'entity', 'report', 'rule', 'skill')),
    entity        text NOT NULL DEFAULT '',
    name          text NOT NULL,
    version       int NOT NULL,
    def           jsonb NOT NULL,
    changeset_id  uuid NOT NULL REFERENCES ext_changeset(id),
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, kind, entity, name, version)
);

-- The version of each item that is in effect.
CREATE TABLE ext_active (
    org_id   uuid NOT NULL REFERENCES org(id),
    kind     text NOT NULL,
    entity   text NOT NULL DEFAULT '',
    name     text NOT NULL,
    item_id  uuid NOT NULL REFERENCES ext_item(id),
    PRIMARY KEY (org_id, kind, entity, name)
);

-- Rows of runtime entities. M4 has enterprise-level entities only.
CREATE TABLE ext_record (
    id             uuid PRIMARY KEY,
    org_id         uuid NOT NULL REFERENCES org(id),
    enterprise_id  uuid NOT NULL REFERENCES enterprise(id),
    entity         text NOT NULL,
    data           jsonb NOT NULL DEFAULT '{}',
    created_by     uuid REFERENCES app_user(id),
    created_at     timestamptz NOT NULL DEFAULT now(),
    archived       boolean NOT NULL DEFAULT false
);
CREATE INDEX ext_record_entity ON ext_record(org_id, entity, enterprise_id);
