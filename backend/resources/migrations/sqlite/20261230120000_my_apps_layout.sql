-- +goose Up
ALTER TABLE user_preferences ADD COLUMN my_apps_layout TEXT NOT NULL DEFAULT 'folders';

-- +goose Down
ALTER TABLE user_preferences DROP COLUMN my_apps_layout;
