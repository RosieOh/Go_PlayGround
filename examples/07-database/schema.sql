-- 07강 예제용 테이블. Postgres 에 먼저 실행하세요.
-- 적용 예:  docker exec -i pg psql -U postgres < schema.sql
CREATE TABLE IF NOT EXISTS users (
    id   BIGSERIAL PRIMARY KEY,   -- 자동 증가 정수 PK
    name TEXT NOT NULL
);
