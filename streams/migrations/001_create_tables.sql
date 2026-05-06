-- +goose Up
-- +goose StatementBegin

-----------------------------------------------------------------------
-- Event Sourcing Tables (Core Infrastructure)
-----------------------------------------------------------------------
CREATE TABLE events
(
    stream_id      TEXT        NOT NULL,
    stream_name    TEXT        NOT NULL,
    stream_version INT         NOT NULL,
    event_id       TEXT        NOT NULL,
    event_name     TEXT        NOT NULL,
    event_data     BYTEA       NOT NULL,
    occurred_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (stream_id, stream_name, stream_version)
);

CREATE TABLE snapshots
(
    stream_id      TEXT        NOT NULL,
    stream_name    TEXT        NOT NULL,
    stream_version INT         NOT NULL,
    snapshot_name  TEXT        NOT NULL,
    snapshot_data  BYTEA       NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (stream_id, stream_name)
);

CREATE TABLE inbox
(
    id          TEXT        NOT NULL,
    name        TEXT        NOT NULL,
    subject     TEXT        NOT NULL,
    data        BYTEA       NOT NULL,
    metadata    BYTEA       NOT NULL,
    sent_at     TIMESTAMPTZ NOT NULL,
    received_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE outbox
(
    id           TEXT        NOT NULL,
    name         TEXT        NOT NULL,
    subject      TEXT        NOT NULL,
    data         BYTEA       NOT NULL,
    metadata     BYTEA       NOT NULL,
    sent_at      TIMESTAMPTZ NOT NULL,
    published_at TIMESTAMPTZ,
    PRIMARY KEY (id)
);

CREATE TABLE sagas
(
    id           TEXT        NOT NULL,
    name         TEXT        NOT NULL,
    data         BYTEA       NOT NULL,
    step         INT         NOT NULL,
    done         BOOL        NOT NULL,
    compensating BOOL        NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id, name)
);

-----------------------------------------------------------------------
-- Streams Catalog Table (Read Model for CatalogStream)
-----------------------------------------------------------------------
CREATE TABLE streams
(
    id             TEXT        NOT NULL,
    name           TEXT        NOT NULL,
    description    TEXT        NOT NULL DEFAULT '',
    user_id        TEXT        NOT NULL,
    category_id    TEXT        NOT NULL DEFAULT '',
    stream_type    TEXT        NOT NULL,
    tags           TEXT        NOT NULL DEFAULT '', -- Store as comma-separated string
    status         TEXT        NOT NULL DEFAULT 'draft',
    stream_url     TEXT        NOT NULL DEFAULT '',
    thumbnail_url  TEXT        NOT NULL DEFAULT '',
    duration       BIGINT      NOT NULL DEFAULT 0,  -- seconds
    view_count     BIGINT               DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at   TIMESTAMPTZ,
    deleted_at     TIMESTAMPTZ,

    PRIMARY KEY (id)
);

-----------------------------------------------------------------------
-- Live Streams Catalog Table (Read Model for LiveStreamCatalogItem)
-----------------------------------------------------------------------
CREATE TABLE live_streams
(
    id                   TEXT        NOT NULL,
    title                TEXT        NOT NULL,
    home_team            TEXT        NOT NULL DEFAULT '',
    away_team            TEXT        NOT NULL DEFAULT '',
    competition          TEXT        NOT NULL DEFAULT '',
    stadium              TEXT        NOT NULL DEFAULT '',
    status               TEXT        NOT NULL DEFAULT 'scheduled',
    user_id              TEXT        NOT NULL,
    scheduled_start_time TIMESTAMPTZ NOT NULL,
    actual_start_time    TIMESTAMPTZ,
    viewer_count         INT                  DEFAULT 0,
    peak_viewer_count    INT                  DEFAULT 0,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ,
    
    PRIMARY KEY (id)
);

-----------------------------------------------------------------------
-- Stream Sessions Table (For Live Streaming)
-----------------------------------------------------------------------
CREATE TABLE stream_sessions
(
    id                TEXT        NOT NULL,
    stream_id         TEXT        NOT NULL,
    session_id        TEXT        NOT NULL,
    user_id           TEXT        NOT NULL,
    stream_key        TEXT        NOT NULL UNIQUE,
    status            TEXT        NOT NULL DEFAULT 'pending', -- pending, active, ended, error
    started_at        TIMESTAMPTZ,
    ended_at          TIMESTAMPTZ,
    duration          BIGINT               DEFAULT 0,         -- seconds
    viewer_count      INT                  DEFAULT 0,
    peak_viewers      INT                  DEFAULT 0,
    rtmp_url          TEXT        NOT NULL DEFAULT '',
    srt_url           TEXT        NOT NULL DEFAULT '',
    hls_url           TEXT        NOT NULL DEFAULT '',
    last_validated_at TIMESTAMPTZ,
    expires_at        TIMESTAMPTZ NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id),
    UNIQUE (stream_id, session_id)
);

-----------------------------------------------------------------------
-- User Stream Access Table (For Tracking Access Rights)
-----------------------------------------------------------------------
CREATE TABLE user_stream_access
(
    id           TEXT        NOT NULL,
    user_id      TEXT        NOT NULL,
    stream_id    TEXT        NOT NULL,
    access_type  TEXT        NOT NULL, -- purchase, rental, subscription
    granted_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at   TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ,
    price_paid   BIGINT               DEFAULT 0, -- cents
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id),
    UNIQUE (user_id, stream_id, access_type)
);

-----------------------------------------------------------------------
-- Watch Progress Table (For Continue Watching Feature)
-----------------------------------------------------------------------
CREATE TABLE watch_progress
(
    id               TEXT        NOT NULL,
    user_id          TEXT        NOT NULL,
    stream_id        TEXT        NOT NULL,
    watched_duration BIGINT      NOT NULL DEFAULT 0, -- seconds
    total_duration   BIGINT      NOT NULL DEFAULT 0, -- seconds
    last_position    BIGINT      NOT NULL DEFAULT 0, -- seconds
    completed        BOOL        NOT NULL DEFAULT FALSE,
    last_watched_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id),
    UNIQUE (user_id, stream_id)
);

-----------------------------------------------------------------------
-- Stream Ratings Table (For User Ratings)
-----------------------------------------------------------------------
CREATE TABLE stream_ratings
(
    id         TEXT        NOT NULL,
    user_id    TEXT        NOT NULL,
    stream_id  TEXT        NOT NULL,
    rating     INT         NOT NULL CHECK (rating >= 1 AND rating <= 5),
    review     TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id),
    UNIQUE (user_id, stream_id)
);

-----------------------------------------------------------------------
-- Webhook Subscriptions Table (For External Integrations)
-----------------------------------------------------------------------
CREATE TABLE webhook_subscriptions
(
    id            TEXT        NOT NULL,
    url           TEXT        NOT NULL,
    events        TEXT        NOT NULL, -- comma-separated list
    secret        TEXT        NOT NULL,
    active        BOOL        NOT NULL DEFAULT TRUE,
    failures      INT         NOT NULL DEFAULT 0,
    last_delivery TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id)
);

-----------------------------------------------------------------------
-- Webhook Deliveries Table (For Tracking Webhook Calls)
-----------------------------------------------------------------------
CREATE TABLE webhook_deliveries
(
    id              TEXT        NOT NULL,
    subscription_id TEXT        NOT NULL,
    event_type      TEXT        NOT NULL,
    payload         TEXT        NOT NULL,
    response_status INT,
    response_body   TEXT,
    attempts        INT         NOT NULL DEFAULT 0,
    delivered       BOOL        NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delivered_at    TIMESTAMPTZ,

    PRIMARY KEY (id)
);

-----------------------------------------------------------------------
-- Indexes for Performance
-----------------------------------------------------------------------

-- Streams indexes
CREATE INDEX idx_streams_user_id ON streams (user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_category_id ON streams (category_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_status ON streams (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_stream_type ON streams (stream_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_deleted_at ON streams (deleted_at) WHERE deleted_at IS NOT NULL;

-- Live streams indexes
CREATE INDEX idx_live_streams_status ON live_streams (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_live_streams_user_id ON live_streams (user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_live_streams_scheduled_start ON live_streams (scheduled_start_time) WHERE deleted_at IS NULL;
CREATE INDEX idx_live_streams_active ON live_streams (scheduled_start_time, status) 
    WHERE status IN ('scheduled', 'starting', 'live') AND deleted_at IS NULL;

-- Stream sessions indexes
CREATE INDEX idx_stream_sessions_stream_id ON stream_sessions (stream_id);
CREATE INDEX idx_stream_sessions_user_id ON stream_sessions (user_id);
CREATE INDEX idx_stream_sessions_stream_key ON stream_sessions (stream_key);
CREATE INDEX idx_stream_sessions_status ON stream_sessions (status);

-- User stream access indexes
CREATE INDEX idx_user_stream_access_user_id ON user_stream_access (user_id);
CREATE INDEX idx_user_stream_access_stream_id ON user_stream_access (stream_id);
CREATE INDEX idx_user_stream_access_expires ON user_stream_access (expires_at) WHERE expires_at IS NOT NULL;

-- Watch progress indexes
CREATE INDEX idx_watch_progress_user_id ON watch_progress (user_id);
CREATE INDEX idx_watch_progress_last_watched ON watch_progress (last_watched_at);

-- Stream ratings indexes
CREATE INDEX idx_stream_ratings_stream_id ON stream_ratings (stream_id);
CREATE INDEX idx_stream_ratings_user_id ON stream_ratings (user_id);

-- Webhook indexes
CREATE INDEX idx_webhook_subscriptions_active ON webhook_subscriptions (active) WHERE active = TRUE;
CREATE INDEX idx_webhook_deliveries_subscription ON webhook_deliveries (subscription_id);
CREATE INDEX idx_webhook_deliveries_delivered ON webhook_deliveries (delivered) WHERE delivered = FALSE;

-- Event sourcing indexes
CREATE INDEX idx_outbox_unpublished ON outbox (published_at) WHERE published_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS webhook_deliveries CASCADE;
DROP TABLE IF EXISTS webhook_subscriptions CASCADE;
DROP TABLE IF EXISTS stream_ratings CASCADE;
DROP TABLE IF EXISTS watch_progress CASCADE;
DROP TABLE IF EXISTS user_stream_access CASCADE;
DROP TABLE IF EXISTS stream_sessions CASCADE;
DROP TABLE IF EXISTS live_streams CASCADE;
DROP TABLE IF EXISTS streams CASCADE;
DROP TABLE IF EXISTS sagas CASCADE;
DROP TABLE IF EXISTS outbox CASCADE;
DROP TABLE IF EXISTS inbox CASCADE;
DROP TABLE IF EXISTS snapshots CASCADE;
DROP TABLE IF EXISTS events CASCADE;
-- +goose StatementEnd