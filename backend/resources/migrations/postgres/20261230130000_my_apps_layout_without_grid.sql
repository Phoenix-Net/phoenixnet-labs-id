-- +goose Up
UPDATE user_preferences SET my_apps_layout = 'rows' WHERE my_apps_layout = 'grid';

-- +goose Down
SELECT 1;
