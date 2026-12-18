-- +goose Up

create index idx_users_name on users(name);

-- +goose Down

delete index idx_users_name;
