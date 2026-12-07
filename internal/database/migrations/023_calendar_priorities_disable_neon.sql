ALTER TABLE calendar_events ADD COLUMN priority TEXT NOT NULL DEFAULT 'medium'
    CHECK (priority IN ('low', 'medium', 'high'));
ALTER TABLE calendar_schedules ADD COLUMN priority TEXT NOT NULL DEFAULT 'medium'
    CHECK (priority IN ('low', 'medium', 'high'));

UPDATE user_settings SET design_theme='classic' WHERE design_theme='neon';
ALTER TABLE user_settings DROP CONSTRAINT IF EXISTS user_settings_design_theme_check;
ALTER TABLE user_settings ADD CONSTRAINT user_settings_design_theme_check
    CHECK (design_theme IN ('classic', 'liquid'));
