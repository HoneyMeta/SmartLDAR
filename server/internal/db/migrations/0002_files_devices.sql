-- Files are stored once by content. An organisation may read a file it uploaded; the link
-- is recorded here so that knowing a hash alone never grants access.
CREATE TABLE file_org (
    sha256     text NOT NULL REFERENCES stored_file(sha256),
    org_id     uuid NOT NULL REFERENCES org(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (sha256, org_id)
);

-- Mobile devices registered for offline work. Each device holds an Ed25519 key pair; the
-- server keeps the public key and verifies the signature of every record the device uploads.
CREATE TABLE device (
    id            text PRIMARY KEY,
    org_id        uuid NOT NULL REFERENCES org(id),
    user_id       uuid NOT NULL REFERENCES app_user(id),
    name          text NOT NULL DEFAULT '',
    public_key    text NOT NULL,
    registered_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz,
    revoked       boolean NOT NULL DEFAULT false
);

-- Settings of one organisation (the instance-wide table `setting` holds deployment settings).
CREATE TABLE org_setting (
    org_id     uuid NOT NULL REFERENCES org(id),
    key        text NOT NULL,
    value      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, key)
);
