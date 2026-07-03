# 07. 데이터베이스 (database/sql · pgx · 트랜잭션)

> 📁 실행 예제: [`examples/07-database/`](../examples/07-database/main.go)
> ⚠️ 이 예제는 **외부 드라이버(pgx) + 실제 Postgres**가 필요해 별도 모듈로 분리돼 있습니다. 실행 준비는 아래 0번 참고.
>
> 목표: Go에서 DB를 다루는 표준 방식과, 실무에서 실제 쓰는 도구를 잡습니다.
> Go 진영은 **무거운 ORM보다 "SQL을 직접 쓰되 안전하게"** 하는 쪽을 선호합니다.

---

## 0. 예제 실행 준비 (안 돌려도 문서만으로 이해 가능)

Go가 처음이면 이 예제는 **읽기만** 해도 됩니다. 직접 돌리려면:

```powershell
# 1) Postgres 를 도커로 띄우기 (도커가 설치돼 있어야 함)
docker run --name pg -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres

# 2) 테이블 생성
cd c:\Users\vrsoft\Desktop\DevRosieOh\study\GoPlayGround\examples\07-database
docker exec -i pg psql -U postgres < schema.sql

# 3) 드라이버 내려받기 (인터넷 필요)
go mod tidy

# 4) 실행
go run .
```

---

## 1. 개념: 표준 인터페이스 `database/sql` + 드라이버

Go 표준 라이브러리는 `database/sql` 이라는 **공통 인터페이스**를 제공하고,
실제 DB별 **드라이버**를 따로 꽂는 구조입니다. ([02강](02-types-and-interfaces.md) "인터페이스/구현 분리" 철학 그대로.)

```go
import (
    "database/sql"
    _ "github.com/jackc/pgx/v5/stdlib"   // 드라이버 "등록"용 import
)
```

- **`pgx`** — PostgreSQL용으로 가장 널리 쓰는 드라이버(성능 좋음).
- **`_` (밑줄 import):** 그 패키지를 직접 호출하진 않지만, **불러오는 것만으로 드라이버가 등록되는** 부수효과가 필요할 때 씁니다. ("이 패키지를 로드는 하되 이름으로 안 쓴다")

### ⭐ 중요: `sql.DB` 는 커넥션 하나가 아니라 "커넥션 풀"

```go
db, err := sql.Open("pgx", "postgres://user:pass@host:5432/mydb")
defer db.Close()
db.SetMaxOpenConns(10)   // 풀에 열어둘 최대 커넥션 수
```

`sql.DB` 는 여러 커넥션을 담은 **풀(pool)**입니다. **앱 전체에서 하나만 만들어 공유**하세요.
요청마다 새로 `sql.Open` 하면 안 됩니다.

> `sql.Open` 은 실제로 연결하지 않고 풀만 준비합니다. 진짜 연결 확인은 `db.PingContext(ctx)` 로 합니다.

---

## 2. 쿼리 — 항상 파라미터 바인딩 (SQL 인젝션 방지)

### 단일 행 조회 (`QueryRow`)

```go
var u User
err := db.QueryRowContext(ctx,
    "SELECT id, name FROM users WHERE id = $1", id,   // $1 = 첫 번째 파라미터 자리
).Scan(&u.ID, &u.Name)                                // 결과 컬럼을 변수에 담음

if errors.Is(err, sql.ErrNoRows) {   // 행이 없으면 이 에러 → 실무에선 404 매핑
    // 없음 처리
}
```

- `$1`, `$2` … = **파라미터 자리표시자**. 실제 값은 뒤에 인자로 넘깁니다.
- `.Scan(&u.ID, &u.Name)` = 조회된 컬럼 값을 **변수 주소(`&`)에 담아라**. 순서가 SELECT 컬럼 순서와 맞아야 합니다.

> 🚨 **절대 금지:** `"... WHERE id=" + id` 처럼 **문자열을 이어붙이지 마세요.** SQL 인젝션 공격의 통로입니다.
> **반드시 `$1` 바인딩**을 쓰세요. 값이 위험한 문자를 포함해도 드라이버가 안전하게 처리합니다.

### 여러 행 조회 (`Query`)

```go
rows, err := db.QueryContext(ctx, "SELECT id, name FROM users")
if err != nil { return err }
defer rows.Close()          // ⚠️ 반드시 닫기 (안 닫으면 커넥션 누수)

var users []User
for rows.Next() {           // 다음 행이 있으면 반복
    var u User
    if err := rows.Scan(&u.ID, &u.Name); err != nil { return err }
    users = append(users, u)
}
return rows.Err()           // ⚠️ 루프 끝에 에러 확인 잊지 말 것
```

### 삽입/수정 (`Exec`)

```go
// INSERT 하고 새 id 를 돌려받기 (Postgres 의 RETURNING)
var id int64
err := db.QueryRowContext(ctx,
    "INSERT INTO users(name) VALUES($1) RETURNING id", name,
).Scan(&id)

// 결과 행이 필요 없으면 Exec
_, err = db.ExecContext(ctx, "UPDATE users SET name=$1 WHERE id=$2", name, id)
```

> 💡 **항상 `...Context` 버전**(`QueryRowContext`, `ExecContext` …)을 쓰세요. `ctx` 를 넘겨야
> [04강](04-errors-and-context.md)의 요청 취소/타임아웃이 DB 쿼리까지 전파됩니다.

---

## 3. 트랜잭션 — "전부 성공 아니면 전부 취소"

계좌 이체처럼 **여러 쿼리가 하나로 묶여야** 할 때 씁니다. 하나라도 실패하면 전부 되돌립니다(롤백).

```go
tx, err := db.BeginTx(ctx, nil)
if err != nil { return err }
defer tx.Rollback()   // 성공 시엔 무해(no-op), 중간에 빠져나가면 자동 롤백

if _, err := tx.ExecContext(ctx, "UPDATE accounts SET bal=bal-$1 WHERE id=$2", amt, from); err != nil {
    return err        // → defer 가 롤백
}
if _, err := tx.ExecContext(ctx, "UPDATE accounts SET bal=bal+$1 WHERE id=$2", amt, to); err != nil {
    return err
}
return tx.Commit()    // 둘 다 성공해야 실제 반영
```

**관용 패턴:** `defer tx.Rollback()` 을 **먼저 걸어두고**, 성공 경로 끝에서 `tx.Commit()`.
커밋 후의 Rollback은 아무것도 안 하므로 안전합니다. 이 패턴이면 에러로 어디서 빠져나가도 자동 롤백됩니다.

---

## 4. 실무 도구: sqlc (강력 추천)

손으로 `Scan(&u.ID, &u.Name)` 을 맞추는 건 컬럼이 늘면 실수가 잦습니다.
**sqlc** 는 여러분이 쓴 SQL을 읽어 **타입 안전한 Go 코드를 자동 생성**합니다. (ORM이 아니라 "SQL → Go 코드 생성기")

```sql
-- query.sql
-- name: GetUser :one
SELECT id, name FROM users WHERE id = $1;
```

→ `sqlc generate` 실행하면:

```go
user, err := queries.GetUser(ctx, id)   // Scan 자동, 컬럼 오타는 컴파일 타임에 잡힘
```

**왜 선호되나:** SQL이 그대로 보여 투명하고, 코드 생성이라 런타임 오버헤드가 없고, 컬럼 실수를 컴파일 때 잡습니다.
Go 백엔드 실무에서 **`sqlc + pgx`** 조합이 사실상 표준에 가깝습니다.
(ORM을 원하면 `GORM` 도 있지만, Go 진영은 "명시적" 철학상 sqlc를 더 선호합니다.)

---

## 5. 마이그레이션 (스키마 버전 관리)

테이블 구조 변경을 버전으로 관리하려면 `golang-migrate` 또는 `goose` 를 씁니다.
`001_init.up.sql`(적용) / `001_init.down.sql`(되돌리기) 형태로 번호를 매깁니다.

---

## 6. 06강과 연결 — store만 교체

[06강](06-http-server.md)에서 만든 인메모리 `store` 를, 같은 메서드(`get`, `save`, `list`)를 가진
**DB 버전으로 교체**하면 핸들러는 하나도 안 바뀝니다. 이게 [02강](02-types-and-interfaces.md) 인터페이스 설계의 실전 위력입니다.

```go
type UserStore interface {
    Get(ctx context.Context, id int64) (User, error)
    Save(ctx context.Context, name string) (int64, error)
}
// 06강: MemoryStore 가 구현 → 07강: PostgresStore 가 구현. 핸들러 코드 그대로.
```

---

## 7. 체크포인트

1. `sql.DB` 는 커넥션 하나인가요?
2. SQL 인젝션을 막는 방법은?
3. `sqlc` 는 ORM인가요?
4. 트랜잭션에서 `defer tx.Rollback()` 을 먼저 걸어도 되는 이유는?

<details>
<summary>정답 보기</summary>

1. 아니요. 커넥션 **풀**입니다. 앱에서 하나 만들어 공유합니다.
2. 문자열 조합이 아니라 `$1` 같은 **파라미터 바인딩**을 씁니다.
3. 아니요. SQL을 읽어 타입 안전한 Go 코드를 **생성**하는 도구입니다.
4. 커밋 후의 Rollback은 아무 일도 하지 않으므로(no-op) 안전합니다. 덕분에 에러로 어디서 빠져나가도 자동 롤백됩니다.
</details>

---

## 8. 실습 과제

1. **읽기:** 예제 [`main.go`](../examples/07-database/main.go)를 위에서부터 읽으며 각 함수가 어떤 SQL을 쓰는지 짚어보세요.
2. **(도커 있으면) 실행:** 0번 준비를 따라 `go run .` 으로 CREATE/READ/트랜잭션 출력을 확인하세요.
3. **함수 추가:** `listUsers(ctx, db)` 를 `Query`/`rows.Next` 패턴으로 구현해 전체 유저를 출력하세요.
4. **트랜잭션 롤백 확인:** `renameTwice` 의 두 번째 UPDATE를 일부러 틀린 SQL로 바꿔, 첫 번째 변경도 **롤백되어** 이름이 안 바뀌는지 확인하세요.
5. **(도전)** 06강 서버의 인메모리 store를 이 DB 코드로 교체해, 서버를 꺼도 데이터가 남는 걸 확인하세요.

> 다음: [08. 실전 서버 구조](08-production-server.md)
