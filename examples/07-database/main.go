// ============================================================
// 07강 예제 — database/sql + pgx 로 Postgres CRUD + 트랜잭션
// ⚠️ 실행 전 준비: go.mod 상단 주석의 1~4단계를 먼저 하세요 (pgx 설치 + Postgres + 스키마).
// 실행:  cd examples/07-database  ->  go run .
// 접속 정보는 환경변수 DATABASE_URL 로 바꿀 수 있습니다.
// ============================================================
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // 드라이버 "등록"용 import (_ = 부수효과만)
)

type User struct {
	ID   int64
	Name string
}

func main() {
	// 접속 문자열: 환경변수 우선, 없으면 기본값(로컬 도커 Postgres)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:secret@localhost:5432/postgres"
	}

	// sql.Open 은 "커넥션 풀"을 만듭니다(커넥션 하나가 아님). 앱에서 하나만 만들어 공유.
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("풀 생성 실패:", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10) // 풀 튜닝 (동시 커넥션 최대 개수)

	// 실제 연결이 되는지 5초 안에 확인
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("DB 연결 실패(Postgres 가 떠 있고 schema.sql 을 적용했나요?):", err)
	}
	fmt.Println("DB 연결 성공")

	// --- CREATE ---
	id, err := createUser(ctx, db, "로지")
	must(err)
	fmt.Println("생성된 id:", id)

	// --- READ (단일) ---
	u, err := getUser(ctx, db, id)
	must(err)
	fmt.Printf("조회: id=%d name=%s\n", u.ID, u.Name)

	// --- READ (없는 id → sql.ErrNoRows) ---
	if _, err := getUser(ctx, db, 999999); errors.Is(err, sql.ErrNoRows) {
		fmt.Println("id=999999 조회: 없음(sql.ErrNoRows) → 실무에선 404 매핑")
	}

	// --- 트랜잭션: 이름을 두 번 바꾸되 하나라도 실패하면 전체 롤백 ---
	must(renameTwice(ctx, db, id, "로지2", "로지3"))
	u2, _ := getUser(ctx, db, id)
	fmt.Println("트랜잭션 후 이름:", u2.Name)
}

// INSERT ... RETURNING id 로 새 행의 id 를 돌려받습니다.
// ❗ 항상 $1 같은 파라미터 바인딩을 씁니다. 문자열 이어붙이기는 SQL 인젝션 위험 → 절대 금지.
func createUser(ctx context.Context, db *sql.DB, name string) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx,
		"INSERT INTO users(name) VALUES($1) RETURNING id", name,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("createUser: %w", err)
	}
	return id, nil
}

func getUser(ctx context.Context, db *sql.DB, id int64) (User, error) {
	var u User
	err := db.QueryRowContext(ctx,
		"SELECT id, name FROM users WHERE id = $1", id,
	).Scan(&u.ID, &u.Name) // 컬럼 값을 구조체 필드에 담음
	if err != nil {
		return User{}, err // sql.ErrNoRows 포함해서 그대로 올림
	}
	return u, nil
}

// 트랜잭션 예제. defer tx.Rollback() 을 먼저 걸고, 성공 끝에서 Commit.
// (커밋된 뒤의 Rollback 은 아무 일도 안 하므로 안전합니다.)
func renameTwice(ctx context.Context, db *sql.DB, id int64, name1, name2 string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "UPDATE users SET name=$1 WHERE id=$2", name1, id); err != nil {
		return err // 중간에 에러 → defer 가 롤백
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET name=$1 WHERE id=$2", name2, id); err != nil {
		return err
	}
	return tx.Commit() // 둘 다 성공해야 실제 반영
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
