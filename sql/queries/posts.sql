-- name: CreatePost :exec
insert into posts (id, title, description, url, published_at, feed_id)
values ($1, $2, $3, $4, $5, $6)
on conflict(url) do update 
set title = excluded.title, description = excluded.description, updated_at = current_timestamp
where (posts.title, posts.description) is distinct from (excluded.title, excluded.description);

-- name: GetPostsForUser :many
select posts.* from posts
join feed_follows on feed_follows.feed_id = posts.feed_id
where feed_follows.user_id = $1
order by published_at desc nulls last
limit $2;
