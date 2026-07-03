-- board-postgres 예제용 스키마. Postgres 에 먼저 실행하세요.
-- 적용:  docker exec -i pg psql -U postgres < schema.sql

CREATE TABLE IF NOT EXISTS posts (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT        NOT NULL,
    content    TEXT        NOT NULL DEFAULT '',
    author     TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS comments (
    id         BIGSERIAL PRIMARY KEY,
    -- 게시글이 지워지면 딸린 댓글도 자동 삭제 (ON DELETE CASCADE)
    post_id    BIGINT      NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    author     TEXT        NOT NULL,
    content    TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
