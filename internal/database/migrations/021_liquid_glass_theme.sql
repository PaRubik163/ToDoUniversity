ALTER TABLE user_settings DROP CONSTRAINT IF EXISTS user_settings_design_theme_check;
ALTER TABLE user_settings ADD CONSTRAINT user_settings_design_theme_check
    CHECK (design_theme IN ('classic', 'neon', 'liquid'));
