// 07강 예제는 외부 드라이버(pgx)와 실제 Postgres가 필요하므로
// 메인 examples 모듈과 분리된 "독립 모듈"로 둡니다.
//
// 준비 순서:
//   1) 이 폴더로 이동:  cd examples/07-database
//   2) 의존성 받기:     go mod tidy      (인터넷 필요, pgx 를 내려받음)
//   3) Postgres 띄우기: docker run --name pg -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres
//   4) 스키마 적용:     schema.sql 을 DB에 실행 (아래 README 참고)
//   5) 실행:            go run .
module goplayground/examples/07-database

go 1.23

require github.com/jackc/pgx/v5 v5.6.0
