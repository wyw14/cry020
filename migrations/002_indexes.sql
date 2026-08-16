CREATE INDEX IF NOT EXISTS idx_applicationRecords_enterprise_status ON applicationRecords(enterprise_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_applicationRecords_creator ON applicationRecords(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_applicationRecords_tags ON applicationRecords USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_applicationRecord_time ON comments(applicationRecord_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_enterprise_time ON audit_events(enterprise_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
