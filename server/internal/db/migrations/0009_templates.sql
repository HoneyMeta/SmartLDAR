-- Report templates and the qualification seal (docs/design-templates.md 4).

-- Uploaded templates, already cleaned by the whitelist (internal/docxtpl). The file lives here
-- rather than in stored_file: it is never served by /api/files, and backups include it.
CREATE TABLE report_template (
    id           uuid PRIMARY KEY,
    org_id       uuid NOT NULL REFERENCES org(id),
    kind         text NOT NULL CHECK (kind IN ('detection', 'repair_order', 'qc_records')),
    name         text NOT NULL,
    data         bytea NOT NULL,
    file_sha256  text NOT NULL,
    placeholders jsonb NOT NULL DEFAULT '[]',
    created_by   uuid NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    archived     boolean NOT NULL DEFAULT false
);
CREATE INDEX report_template_org ON report_template (org_id, kind);

-- The default template of each report kind: upload:<id>, pack:<pack>/<template> or
-- builtin:<kind>. Without a row the built-in generic template is used.
CREATE TABLE report_template_choice (
    org_id  uuid NOT NULL REFERENCES org(id),
    kind    text NOT NULL CHECK (kind IN ('detection', 'repair_order', 'qc_records')),
    ref     text NOT NULL,
    set_by  uuid NOT NULL,
    set_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, kind)
);

-- The qualification seal of an organization, re-encoded as PNG. Not a setting (settings are
-- returned with the annual report data) and not a stored file.
CREATE TABLE org_seal (
    org_id     uuid PRIMARY KEY REFERENCES org(id),
    png        bytea NOT NULL,
    width      int NOT NULL,
    height     int NOT NULL,
    sha256     text NOT NULL,
    updated_by uuid NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
