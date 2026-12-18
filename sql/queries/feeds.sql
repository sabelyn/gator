-- name: CreateFeed :one
insert into feeds (id, created_at, updated_at, name, url, user_id)
values ($1, $2, $3, $4, $5, $6)
returning *;

-- name: ListFeeds :many
select feeds.name, feeds.url, users.name as username from feeds
join users on feeds.user_id = users.id;

-- name: CreateFeedFollow :one
with inserted_feed_follow as (
insert into feed_follows (id, created_at, updated_at, user_id, feed_id)
values ($1, $2, $3, $4, $5)
returning *
)
select inserted_feed_follow.*, users.name as username, feeds.name as feedname
from inserted_feed_follow
inner join users on users.id = inserted_feed_follow.user_id
inner join feeds on feeds.id = inserted_feed_follow.feed_id;

-- name: GetFeedByUrl :one
select * from feeds where feeds.url = $1;

-- name: GetFeedFollowsForUser :many
select *, feeds.name as feedname, users.name as username
from feed_follows
join users on users.id = feed_follows.user_id
join feeds on feeds.id = feed_follows.feed_id
where users.id = $1;

-- name: DeleteFeedFollow :exec
delete from feed_follows
where user_id = $1 and feed_id = $2;

-- name: GetNextFeedToFetch :one
select id, url from feeds
order by last_fetched_at nulls first
limit 1;

-- name: SetFeedAsFetched :exec
update feeds
set last_fetched_at = current_timestamp
where id = $1;
