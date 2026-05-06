-- Event Sourcing Tables
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id UUID NOT NULL,
    aggregate_type VARCHAR(255) NOT NULL,
    sequence BIGINT NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    event_version VARCHAR(50) DEFAULT '1.0.0',
    event_data JSONB NOT NULL,
    metadata JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(aggregate_id, sequence)
);

CREATE INDEX idx_events_aggregate_id ON events(aggregate_id);
CREATE INDEX idx_events_aggregate_type ON events(aggregate_type);
CREATE INDEX idx_events_event_type ON events(event_type);
CREATE INDEX idx_events_created_at ON events(created_at);

CREATE TABLE IF NOT EXISTS snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id UUID NOT NULL,
    aggregate_type VARCHAR(255) NOT NULL,
    version BIGINT NOT NULL,
    data JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(aggregate_id, version)
);

CREATE INDEX idx_snapshots_aggregate_id ON snapshots(aggregate_id);
CREATE INDEX idx_snapshots_version ON snapshots(version DESC);

-- Outbox pattern for reliable event publishing
CREATE TABLE IF NOT EXISTS outbox (
    id UUID PRIMARY KEY,
    aggregate_id UUID NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    retry_count INT DEFAULT 0,
    error_message TEXT
);

CREATE INDEX idx_outbox_unprocessed ON outbox(processed_at) WHERE processed_at IS NULL;
CREATE INDEX idx_outbox_created_at ON outbox(created_at);

-- Inbox pattern for idempotent message processing
CREATE TABLE IF NOT EXISTS inbox (
    id UUID PRIMARY KEY,
    message_id VARCHAR(255) UNIQUE NOT NULL,
    handler VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_inbox_message_id ON inbox(message_id);
CREATE INDEX idx_inbox_processed_at ON inbox(processed_at);

-- Read Model Tables
CREATE TABLE IF NOT EXISTS streams (
    id UUID PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    synopsis TEXT,
    stream_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL,
    stream_url TEXT,
    thumbnail_url TEXT,
    preview_url TEXT,
    duration_seconds BIGINT,
    file_size_bytes BIGINT,
    content_rating VARCHAR(20) NOT NULL DEFAULT 'Unrated',
    
    -- JSON fields for complex data
    qualities JSONB DEFAULT '[]'::jsonb,
    subtitles JSONB DEFAULT '[]'::jsonb,
    audio_tracks JSONB DEFAULT '[]'::jsonb,
    pricing JSONB DEFAULT '{}'::jsonb,
    metadata_info JSONB DEFAULT '{}'::jsonb,
    series_info JSONB,
    analytics JSONB DEFAULT '{}'::jsonb,
    cdn_config JSONB,
    drm_config JSONB,
    
    -- Flags
    is_live BOOLEAN DEFAULT FALSE,
    is_premium BOOLEAN DEFAULT FALSE,
    is_exclusive BOOLEAN DEFAULT FALSE,
    is_featured BOOLEAN DEFAULT FALSE,
    
    -- Timestamps
    published_at TIMESTAMPTZ,
    scheduled_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Full-text search
    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(description, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(synopsis, '')), 'C')
    ) STORED
);

-- Indexes for streams table
CREATE INDEX idx_streams_status ON streams(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_type ON streams(stream_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_published_at ON streams(published_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_is_featured ON streams(is_featured) WHERE is_featured = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_streams_is_premium ON streams(is_premium) WHERE deleted_at IS NULL;
CREATE INDEX idx_streams_search ON streams USING GIN(search_vector);
CREATE INDEX idx_streams_genres ON streams USING GIN((metadata_info->'genres'));
CREATE INDEX idx_streams_tags ON streams USING GIN((metadata_info->'tags'));
CREATE INDEX idx_streams_analytics_views ON streams((analytics->>'total_views'));
CREATE INDEX idx_streams_analytics_rating ON streams((analytics->>'rating'));

-- Series management
CREATE TABLE IF NOT EXISTS series (
    id UUID PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    total_seasons INT,
    total_episodes INT,
    genres JSONB DEFAULT '[]'::jsonb,
    cast JSONB DEFAULT '[]'::jsonb,
    thumbnail_url TEXT,
    is_complete BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_series_title ON series(title);

-- User access management
CREATE TABLE IF NOT EXISTS stream_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stream_id UUID NOT NULL REFERENCES streams(id) ON DELETE CASCADE,
    user_id VARCHAR(255) NOT NULL,
    access_type VARCHAR(50) NOT NULL,
    granted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    is_active BOOLEAN DEFAULT TRUE,
    revoked_at TIMESTAMPTZ,
    UNIQUE(stream_id, user_id, access_type)
);

CREATE INDEX idx_stream_access_user ON stream_access(user_id) WHERE is_active = TRUE;
CREATE INDEX idx_stream_access_stream ON stream_access(stream_id) WHERE is_active = TRUE;
CREATE INDEX idx_stream_access_expires ON stream_access(expires_at) WHERE is_active = TRUE AND expires_at IS NOT NULL;

-- Watch progress tracking
CREATE TABLE IF NOT EXISTS watch_progress (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stream_id UUID NOT NULL REFERENCES streams(id) ON DELETE CASCADE,
    user_id VARCHAR(255) NOT NULL,
    watched_seconds BIGINT NOT NULL DEFAULT 0,
    total_seconds BIGINT NOT NULL,
    percentage DECIMAL(5,2) NOT NULL DEFAULT 0,
    last_position BIGINT NOT NULL DEFAULT 0,
    completed BOOLEAN DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(stream_id, user_id)
);

CREATE INDEX idx_watch_progress_user ON watch_progress(user_id);
CREATE INDEX idx_watch_progress_updated ON watch_progress(updated_at DESC);
CREATE INDEX idx_watch_progress_continue ON watch_progress(user_id, completed) WHERE completed = FALSE;

-- User ratings
CREATE TABLE IF NOT EXISTS stream_ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stream_id UUID NOT NULL REFERENCES streams(id) ON DELETE CASCADE,
    user_id VARCHAR(255) NOT NULL,
    rating DECIMAL(2,1) CHECK (rating >= 0 AND rating <= 5),
    liked BOOLEAN,
    review TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(stream_id, user_id)
);

CREATE INDEX idx_ratings_stream ON stream_ratings(stream_id);
CREATE INDEX idx_ratings_user ON stream_ratings(user_id);

-- Watchlists
CREATE TABLE IF NOT EXISTS watchlists (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL,
    stream_id UUID NOT NULL REFERENCES streams(id) ON DELETE CASCADE,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, stream_id)
);

CREATE INDEX idx_watchlist_user ON watchlists(user_id);
CREATE INDEX idx_watchlist_added ON watchlists(added_at DESC);

-- Live streaming tables
CREATE TABLE IF NOT EXISTS live_streams (
    id UUID PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    event_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL,
    
    -- Scheduling
    scheduled_start TIMESTAMPTZ NOT NULL,
    scheduled_end TIMESTAMPTZ,
    actual_start TIMESTAMPTZ,
    actual_end TIMESTAMPTZ,
    
    -- Sports specific (optional)
    sport_info JSONB,
    
    -- Streaming configuration
    stream_key VARCHAR(255) UNIQUE,
    ingest_url TEXT,
    playback_urls JSONB DEFAULT '{}'::jsonb,
    streaming_config JSONB,
    cdn_config JSONB,
    drm_config JSONB,
    geo_restrictions JSONB DEFAULT '[]'::jsonb,
    
    -- Viewer statistics
    current_viewers INT DEFAULT 0,
    peak_viewers INT DEFAULT 0,
    total_viewers BIGINT DEFAULT 0,
    average_watch_time BIGINT DEFAULT 0,
    
    -- Interaction
    chat_enabled BOOLEAN DEFAULT TRUE,
    chat_moderation JSONB,
    reactions_enabled BOOLEAN DEFAULT TRUE,
    
    -- Recording
    recording_enabled BOOLEAN DEFAULT FALSE,
    recording_path TEXT,
    
    -- Pricing
    pricing JSONB DEFAULT '{}'::jsonb,
    
    -- Metadata
    thumbnail_url TEXT,
    preview_enabled BOOLEAN DEFAULT FALSE,
    preview_duration_seconds INT DEFAULT 30,
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_live_streams_status ON live_streams(status);
CREATE INDEX idx_live_streams_scheduled ON live_streams(scheduled_start);
CREATE INDEX idx_live_streams_event_type ON live_streams(event_type);
CREATE INDEX idx_live_streams_current ON live_streams(status) WHERE status IN ('Live', 'Preparing');

-- Viewer sessions for live streams
CREATE TABLE IF NOT EXISTS viewer_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stream_id UUID NOT NULL REFERENCES live_streams(id) ON DELETE CASCADE,
    session_id UUID NOT NULL,
    user_id VARCHAR(255),
    ip_address INET NOT NULL,
    user_agent TEXT,
    country VARCHAR(2),
    
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at TIMESTAMPTZ,
    watch_duration BIGINT DEFAULT 0,
    
    quality_switches INT DEFAULT 0,
    buffer_events INT DEFAULT 0,
    average_bitrate INT,
    
    UNIQUE(stream_id, session_id)
);

CREATE INDEX idx_viewer_sessions_stream ON viewer_sessions(stream_id);
CREATE INDEX idx_viewer_sessions_active ON viewer_sessions(stream_id) WHERE left_at IS NULL;
CREATE INDEX idx_viewer_sessions_user ON viewer_sessions(user_id) WHERE user_id IS NOT NULL;

-- Quality metrics for live streams
CREATE TABLE IF NOT EXISTS stream_quality_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stream_id UUID NOT NULL REFERENCES live_streams(id) ON DELETE CASCADE,
    
    bitrate INT NOT NULL,
    fps DECIMAL(5,2) NOT NULL,
    dropped_frames INT DEFAULT 0,
    buffer_health DECIMAL(5,2),
    latency_ms INT,
    packet_loss DECIMAL(5,2),
    
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_quality_metrics_stream ON stream_quality_metrics(stream_id);
CREATE INDEX idx_quality_metrics_time ON stream_quality_metrics(recorded_at DESC);

-- Webhook events
CREATE TABLE IF NOT EXISTS webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stream_id UUID,
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    
    webhook_url TEXT NOT NULL,
    response_status INT,
    response_body TEXT,
    
    attempt_count INT DEFAULT 0,
    max_attempts INT DEFAULT 3,
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,
    error_message TEXT
);

CREATE INDEX idx_webhook_events_unprocessed ON webhook_events(processed_at) WHERE processed_at IS NULL;
CREATE INDEX idx_webhook_events_failed ON webhook_events(failed_at) WHERE failed_at IS NOT NULL;

-- Functions for automatic timestamp updates
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply update trigger to tables with updated_at
CREATE TRIGGER update_streams_updated_at BEFORE UPDATE ON streams
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_series_updated_at BEFORE UPDATE ON series
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_stream_ratings_updated_at BEFORE UPDATE ON stream_ratings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_live_streams_updated_at BEFORE UPDATE ON live_streams
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Function to automatically expire access
CREATE OR REPLACE FUNCTION expire_stream_access()
RETURNS void AS $$
BEGIN
    UPDATE stream_access
    SET is_active = FALSE,
        revoked_at = NOW()
    WHERE is_active = TRUE
      AND expires_at IS NOT NULL
      AND expires_at < NOW();
END;
$$ LANGUAGE plpgsql;

-- Function to update stream analytics (would be called periodically)
CREATE OR REPLACE FUNCTION update_stream_analytics(p_stream_id UUID)
RETURNS void AS $$
DECLARE
    v_total_views BIGINT;
    v_unique_viewers BIGINT;
    v_total_watch_time BIGINT;
    v_avg_watch_percentage DECIMAL;
    v_rating DECIMAL;
    v_total_ratings BIGINT;
    v_total_likes BIGINT;
BEGIN
    -- Calculate metrics
    SELECT COUNT(*), COUNT(DISTINCT user_id), SUM(watched_seconds)
    INTO v_total_views, v_unique_viewers, v_total_watch_time
    FROM watch_progress
    WHERE stream_id = p_stream_id;
    
    SELECT AVG(percentage)
    INTO v_avg_watch_percentage
    FROM watch_progress
    WHERE stream_id = p_stream_id;
    
    SELECT AVG(rating), COUNT(*), COUNT(*) FILTER (WHERE liked = true)
    INTO v_rating, v_total_ratings, v_total_likes
    FROM stream_ratings
    WHERE stream_id = p_stream_id;
    
    -- Update stream analytics
    UPDATE streams
    SET analytics = jsonb_build_object(
        'total_views', COALESCE(v_total_views, 0),
        'unique_viewers', COALESCE(v_unique_viewers, 0),
        'total_watch_time', COALESCE(v_total_watch_time, 0),
        'average_watch_percentage', COALESCE(v_avg_watch_percentage, 0),
        'rating', v_rating,
        'total_ratings', COALESCE(v_total_ratings, 0),
        'total_likes', COALESCE(v_total_likes, 0)
    )
    WHERE id = p_stream_id;
END;
$$ LANGUAGE plpgsql;