CREATE TABLE IF NOT EXISTS users (
    id            INTEGER  PRIMARY KEY AUTOINCREMENT,
    username      TEXT     NOT NULL UNIQUE,
    password_hash TEXT     NOT NULL,
    created_at    DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS channels (
    id          INTEGER  PRIMARY KEY AUTOINCREMENT,
    name        TEXT     NOT NULL UNIQUE,
    description TEXT     NOT NULL DEFAULT '',
    owner_id    INTEGER  NOT NULL REFERENCES users(id),
    created_at  DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS channel_members (
    channel_id INTEGER  NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    user_id    INTEGER  NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    joined_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (channel_id, user_id)
);

CREATE TABLE IF NOT EXISTS messages (
    id         INTEGER  PRIMARY KEY AUTOINCREMENT,
    channel_id INTEGER  NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    author_id  INTEGER  NOT NULL REFERENCES users(id),
    content    TEXT     NOT NULL,
    created_at DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS direct_messages (
    id           INTEGER  PRIMARY KEY AUTOINCREMENT,
    sender_id    INTEGER  NOT NULL REFERENCES users(id),
    recipient_id INTEGER  NOT NULL REFERENCES users(id),
    content      TEXT     NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS schema_migrations (
    filename   TEXT     PRIMARY KEY,
    applied_at DATETIME NOT NULL DEFAULT (datetime('now'))
);
