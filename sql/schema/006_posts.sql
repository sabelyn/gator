-- +goose Up

create table posts (
  id uuid primary key,
  created_at timestamp not null default current_timestamp,
  updated_at timestamp not null default current_timestamp,
  title text not null,
  published_at timestamp,
  url text unique not null,
  description text not null,
  feed_id uuid not null,
  foreign key(feed_id) references feeds(id) on delete cascade
);

-- +goose Down

drop table posts;
