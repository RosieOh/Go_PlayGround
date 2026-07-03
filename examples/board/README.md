# board — 게시판 백엔드 예제 (캡스톤)

지금까지 배운 조각들을 하나로 합친 **완성형 게시판 REST API**입니다.
표준 라이브러리만 사용하므로 **Go만 설치하면 바로 실행**됩니다(DB 불필요).

## 무엇이 들어있나 (어느 강의와 연결되나)

| 파일 | 역할 | 연결 강의 |
|---|---|---|
| `models.go` | Post·Comment 데이터 구조 | 02, 06 |
| `store.go` | `Store` 인터페이스 + 인메모리 구현(mutex) | 02, 03, 04 |
| `handlers.go` | HTTP 핸들러 + 입력 검증 + 에러→상태코드 | 06, 04 |
| `main.go` | 설정·slog·타임아웃·graceful shutdown·미들웨어 | 08, 06 |
| `store_test.go` | 저장소 테이블 드리븐 테스트 | 05 |

> 핵심 설계: 핸들러는 **`Store` 인터페이스에만 의존**합니다. 그래서 나중에 07강처럼
> `PostgresStore` 를 만들어 `main.go` 에서 갈아끼우면 **핸들러 코드는 하나도 안 바뀝니다.**

## 실행

```powershell
cd c:\Users\vrsoft\Desktop\DevRosieOh\study\GoPlayGround\examples
go run ./board          # 서버 시작 (http://localhost:8080)
go test -v ./board      # 테스트 실행
```

## API 목록

| 메서드 | 경로 | 설명 |
|---|---|---|
| GET | `/posts?page=1&size=10` | 게시글 목록(최신순, 페이지네이션) |
| POST | `/posts` | 게시글 작성 |
| GET | `/posts/{id}` | 게시글 조회 |
| PUT | `/posts/{id}` | 게시글 수정 |
| DELETE | `/posts/{id}` | 게시글 삭제 |
| GET | `/posts/{id}/comments` | 댓글 목록 |
| POST | `/posts/{id}/comments` | 댓글 작성 |

## 요청 예시 (curl)

다른 터미널에서:

```powershell
# 목록 (시작 시 샘플 글 2개가 들어있음)
curl http://localhost:8080/posts

# 글 작성
curl -X POST http://localhost:8080/posts -d "{\"title\":\"안녕\",\"content\":\"첫 글\",\"author\":\"로지\"}"

# 단건 조회
curl http://localhost:8080/posts/1

# 수정
curl -X PUT http://localhost:8080/posts/1 -d "{\"title\":\"수정됨\",\"content\":\"바뀐 내용\",\"author\":\"로지\"}"

# 댓글 작성
curl -X POST http://localhost:8080/posts/1/comments -d "{\"author\":\"방문자\",\"content\":\"댓글!\"}"

# 댓글 목록
curl http://localhost:8080/posts/1/comments

# 삭제 (204 No Content)
curl -X DELETE http://localhost:8080/posts/1

# 검증 실패 예시 (title 없음 → 400)
curl -X POST http://localhost:8080/posts -d "{\"author\":\"로지\"}"

# 없는 글 (404)
curl http://localhost:8080/posts/9999
```

## 다음 단계 (직접 확장해보기)

1. **DB 연결(07강):** `PostgresStore` 를 만들어 `Store` 를 구현하고 `main.go` 에서 교체.
   (핸들러는 안 바뀌는 걸 체감)
2. **페이지네이션 개선:** 응답에 `total_pages`, `has_next` 추가.
3. **검색:** `GET /posts?q=키워드` 로 제목 검색.
4. **인증(심화):** 미들웨어로 API 키/JWT 검사 추가.
5. **관측성(10강):** `/healthz`, `/metrics` 추가.
