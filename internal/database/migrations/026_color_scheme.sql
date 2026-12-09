ALTER TABLE user_settings ADD COLUMN color_scheme TEXT NOT NULL DEFAULT 'system'
    CHECK (color_scheme IN ('system', 'light', 'dark'));
