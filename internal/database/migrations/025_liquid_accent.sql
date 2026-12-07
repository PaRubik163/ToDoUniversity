ALTER TABLE user_settings ADD COLUMN liquid_accent TEXT NOT NULL DEFAULT 'blue'
    CHECK (liquid_accent IN ('blue', 'purple', 'pink', 'red', 'orange', 'green', 'teal', 'graphite'));
