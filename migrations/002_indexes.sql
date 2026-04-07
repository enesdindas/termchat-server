CREATE INDEX IF NOT EXISTS idx_messages_channel_created  ON messages(channel_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_messages_author           ON messages(author_id);
CREATE INDEX IF NOT EXISTS idx_dm_sender_recipient       ON direct_messages(sender_id, recipient_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_dm_recipient_sender       ON direct_messages(recipient_id, sender_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_channel_members_user      ON channel_members(user_id);
