CREATE TABLE
    IF NOT EXISTS chats (
        chat_id BIGINT PRIMARY KEY,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
    );

CREATE TABLE
    IF NOT EXISTS links (
        id SERIAL PRIMARY KEY,
        url TEXT NOT NULL UNIQUE,
        last_checked_at TIMESTAMPTZ,
        last_updated_at TIMESTAMPTZ,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
    );

CREATE TABLE
    IF NOT EXISTS subscriptions (
        id SERIAL PRIMARY KEY,
        chat_id BIGINT NOT NULL REFERENCES chats (chat_id) ON DELETE CASCADE,
        link_id INTEGER NOT NULL REFERENCES links (id) ON DELETE CASCADE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        UNIQUE (chat_id, link_id)
    );

CREATE TABLE
    IF NOT EXISTS tags (
        id SERIAL PRIMARY KEY,
        subscription_id INTEGER NOT NULL REFERENCES subscriptions (id) ON DELETE CASCADE,
        tag TEXT NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        UNIQUE (subscription_id, tag)
    );

CREATE TABLE
    IF NOT EXISTS filters (
        id SERIAL PRIMARY KEY,
        subscription_id INTEGER NOT NULL REFERENCES subscriptions (id) ON DELETE CASCADE,
        filter TEXT NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        UNIQUE (subscription_id, filter)
    );

CREATE INDEX idx_links_url ON links (url);

CREATE INDEX idx_subscriptions_chat_id ON subscriptions (chat_id);

CREATE INDEX idx_tags_subscription_id ON tags (subscription_id);

CREATE INDEX idx_tags_tag ON tags (tag);

CREATE INDEX idx_filters_subscription_id ON filters (subscription_id);

CREATE INDEX idx_filters_filter ON filters (filter);