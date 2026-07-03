// board-postgres — board-layered 를 실제 Postgres 에 연결한 버전.
// 외부 드라이버(pgx)가 필요하므로 메인 examples 모듈과 분리된 독립 모듈입니다.
//
// 준비 순서:
//   1) cd examples/board-postgres
//   2) go mod tidy                 (pgx 내려받기, 인터넷 필요)
//   3) docker run --name pg -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres
//   4) docker exec -i pg psql -U postgres < schema.sql
//   5) 실행:
//        메모리로 실행:   go run .
//        Postgres로 실행: $env:DATABASE_URL="postgres://postgres:secret@localhost:5432/postgres"; go run .
module goplayground/examples/board-postgres

go 1.23

require github.com/jackc/pgx/v5 v5.6.0
