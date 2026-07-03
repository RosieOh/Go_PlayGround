# board-postgres — 저장소를 Postgres로 교체한 버전

[`board-layered`](../board-layered/)를 **실제 Postgres에 연결**한 버전입니다.
이 예제의 목적은 단 하나를 증명하는 것:

> **Store 인터페이스를 DB에 맞게(ctx + error) 설계해두면,
> 메모리 ↔ Postgres 전환이 `main`의 저장소 선택 한 곳으로 끝나고
> Service / Handler 코드는 한 줄도 바뀌지 않는다.**

## board-layered 와 무엇이 다른가

| 파일 | 변화 |
|---|---|
| `store.go` (인터페이스) | 모든 메서드에 **`ctx context.Context` + `error`** 추가 (DB-ready) |
| `store_postgres.go` | **새로 추가** — 같은 인터페이스를 SQL로 구현 (`sql.ErrNoRows`→`ErrNotFound` 매핑) |
| `service.go` | 로직 동일, **ctx만 흘려보냄** |
| `handlers.go` | 동일, **`r.Context()`를 넘김** |
| `main.go` | `DATABASE_URL` 유무로 **저장소 선택** (유일한 분기) |

> 핵심: `service.go`의 **비즈니스 규칙**(검증·금칙어·감사로그)과 `handlers.go`의 **HTTP 매핑**은
> 저장소가 메모리든 Postgres든 **완전히 동일**합니다. 그게 인터페이스로 계층을 나눈 보상입니다.

## 실행

### A) 그냥 메모리로 (준비물 없음)
```powershell
cd c:\Users\vrsoft\Desktop\DevRosieOh\study\GoPlayGround\examples\board-postgres
go mod tidy      # 처음 한 번 (pgx 내려받기)
go run .         # 로그에 "저장소 = 인메모리" 표시
```

### B) Postgres로
```powershell
# 1) DB 띄우기
docker run --name pg -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres
# 2) 스키마 적용
docker exec -i pg psql -U postgres < schema.sql
# 3) 환경변수 주고 실행 (같은 바이너리, 코드 변경 0)
$env:DATABASE_URL="postgres://postgres:secret@localhost:5432/postgres"
go run .         # 로그에 "저장소 = Postgres" 표시
```

두 경우 모두 **API 동작은 동일**합니다. 차이는 서버를 껐다 켜면
- 메모리: 데이터 사라짐
- Postgres: 데이터 유지됨

## 테스트

```powershell
go test -v .     # Service 테스트는 "메모리"로 돌아 빠릅니다 (DB 불필요)
```

테스트가 인메모리로 도는 것도 인터페이스 분리의 이점입니다:
**규칙 테스트에 실제 DB가 필요 없습니다.**

## 요청 예시

```powershell
curl http://localhost:8080/posts
curl -X POST http://localhost:8080/posts -d "{\"title\":\"안녕\",\"content\":\"내용\",\"author\":\"로지\"}"
curl http://localhost:8080/posts/1
curl -X POST http://localhost:8080/posts/1/comments -d "{\"author\":\"방문자\",\"content\":\"댓글!\"}"
curl -X DELETE http://localhost:8080/posts/1
```

## 관련 강의
- 인터페이스로 계층 분리: [Study/02](../../Study/02-types-and-interfaces.md), [Study/13](../../Study/13-architecture.md)
- database/sql + pgx + ctx: [Study/07](../../Study/07-database.md)
- 에러 매핑(`errors.Is`): [Study/04](../../Study/04-errors-and-context.md)
