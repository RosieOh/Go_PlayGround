# 06. net/http 로 서버 만들기

> 📁 실행 예제: [`examples/06-http-server/`](../examples/06-http-server/main.go) — ▶ `go run ./06-http-server`
>
> 목표: Go는 **표준 라이브러리만으로** 진짜 HTTP 서버를 만듭니다. Express/Spring 같은 프레임워크 없이 시작하는 게 Go의 방식입니다. 이미 아는 백엔드 개념(라우팅, 핸들러, 미들웨어)을 Go 관용구로 매핑합니다.

---

## 0. 먼저 예제를 띄워보기 (직접 요청 보내보기)

말로 설명하기 전에 서버를 한 번 돌려봅시다. 터미널 1에서:

```powershell
cd c:\Users\vrsoft\Desktop\DevRosieOh\study\GoPlayGround\examples
go run ./06-http-server
```
→ `서버 시작: http://localhost:8080` 이 뜨면 성공. **이 터미널은 서버가 켜진 채 계속 대기**합니다.

터미널 2(새 창)에서 요청을 보내봅니다. (`curl` 은 명령줄로 HTTP 요청을 보내는 도구, 윈도우에 기본 내장)
```powershell
curl http://localhost:8080/users/1
curl http://localhost:8080/users
curl -X POST http://localhost:8080/users -d "{\"name\":\"로지\"}"
```
서버를 끄려면 터미널 1에서 **Ctrl+C**.

이제 이게 어떻게 돌아가는지 뜯어봅니다.

---

## 1. 개념: 서버는 `Handler` 인터페이스 하나로 돌아간다

Go HTTP 서버의 전부는 **인터페이스 하나**입니다. ([02강](02-types-and-interfaces.md)의 인터페이스가 여기서 빛납니다.)

```go
type Handler interface {
    ServeHTTP(w http.ResponseWriter, r *http.Request)
}
```

- `w http.ResponseWriter` — **응답을 쓰는 곳** (다른 언어의 `res`)
- `r *http.Request` — **들어온 요청** (다른 언어의 `req`) — 경로, 헤더, 본문 등이 들어있음

이 시그니처를 만족하면 뭐든 핸들러가 됩니다. 매번 struct를 만들긴 번거로우니, **함수를 핸들러로** 쓰게 해주는 `http.HandlerFunc` 어댑터가 있습니다. 그래서 보통 아래처럼 함수로 씁니다.

---

## 2. 최소 서버 + 라우팅

```go
mux := http.NewServeMux()   // 라우터(요청 경로 → 핸들러 연결) 생성

// "GET 메서드로 /hello 에 오면 이 함수를 실행"
mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "안녕하세요")   // w 에 쓰면 그게 응답 본문이 됨
})

// 경로 변수 {id} — Go 1.22+ 기능
mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")   // 경로에서 id 부분을 문자열로 꺼냄
    fmt.Fprintf(w, "user %s", id)
})

http.ListenAndServe(":8080", mux)   // 8080 포트에서 서버 시작(계속 대기)
```

- `http.NewServeMux()` : 라우터. "어떤 경로 요청을 어느 핸들러로 보낼지"를 관리.
- `"GET /users/{id}"` : **메서드 + 경로 패턴**. `{id}` 는 경로 변수. → `r.PathValue("id")` 로 꺼냄.
- `http.ListenAndServe(":8080", mux)` : 8080 포트를 열고 요청을 받기 시작. **이 줄에서 프로그램이 멈춰 대기**합니다(서버니까 당연).

> 💡 예전엔 경로 변수·메서드 매칭이 표준에 없어서 `chi`, `gorilla/mux` 같은 외부 라우터를 썼습니다.
> **Go 1.22부터 표준 `ServeMux` 가 이걸 지원**하므로, 이제 기본 기능만으로 상당 부분 커버됩니다.

---

## 3. JSON 다루기 (요청 읽기 / 응답 쓰기)

```go
type User struct {
    ID   int    `json:"id"`     // 백틱 안의 태그가 JSON 필드 이름을 지정
    Name string `json:"name"`
}
```

**구조체 → JSON (응답 쓰기):**
```go
func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(status)               // 상태 코드 (200, 201, 404 ...)
    json.NewEncoder(w).Encode(v)        // 구조체를 JSON으로 변환해 w에 씀
}
```

**JSON → 구조체 (요청 읽기):**
```go
var in User
if err := json.NewDecoder(r.Body).Decode(&in); err != nil {  // 요청 본문을 구조체로
    http.Error(w, "잘못된 JSON", http.StatusBadRequest)       // 400 응답
    return
}
```

> ⚠️ **중요:** JSON으로 나가고 들어오는 필드는 **대문자로 시작**해야 합니다.
> `Name` 은 되고 `name`(소문자)은 안 됩니다. Go에서 **대문자 시작 = 외부 공개(export)**, 소문자 = 비공개이기 때문입니다.
> 이 "대문자=공개" 규칙은 함수·타입·필드 전부에 적용되는 Go의 기본 가시성 규칙입니다.

**자주 쓰는 상태 코드 헬퍼:**
- `http.Error(w, "메시지", http.StatusBadRequest)` → 400과 에러 메시지
- `http.StatusOK`(200), `http.StatusCreated`(201), `http.StatusNotFound`(404) 등 상수 제공

---

## 4. 미들웨어 — 그냥 "핸들러를 감싸는 함수"

미들웨어는 마법이 아니라 **`Handler` 를 받아 `Handler` 를 반환하는 함수**입니다.
"핸들러 실행 전후로 공통 작업(로깅/인증/복구)을 끼워 넣는" 용도입니다.

```go
func logging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)                              // 원래 핸들러 실행
        log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(start))  // 실행 후 로그
    })
}

handler := logging(mux)                 // 라우터 전체를 감싼다
http.ListenAndServe(":8080", handler)
```

여러 개면 계속 감쌉니다: `logging(auth(recover(mux)))` (바깥→안 순서로 실행).

---

## 5. 핸들러 테스트하기 (`httptest`) — 서버를 안 띄우고 검증

실제로 포트를 열지 않고도 핸들러를 테스트할 수 있습니다. ([05강](05-testing-and-tooling.md) 테스트와 연결)

```go
func TestGetUser(t *testing.T) {
    req := httptest.NewRequest("GET", "/users/1", nil)   // 가짜 요청
    w := httptest.NewRecorder()                          // 응답을 기록하는 가짜 w

    getUserHandler(w, req)                               // 핸들러 직접 호출

    if w.Code != http.StatusOK {
        t.Errorf("상태코드 = %d; 기대값 200", w.Code)
    }
}
```

---

## 6. 예제 코드의 구조 (한눈에)

[`examples/06-http-server/main.go`](../examples/06-http-server/main.go) 는 이렇게 구성돼 있습니다:

- `User` — 데이터 모델 (JSON 태그 포함)
- `store` — 인메모리 저장소. **여러 요청이 동시에 map을 건드리므로 [03강](03-concurrency.md)의 mutex로 보호** (실무에선 여기가 DB → [07강](07-database.md))
- `logging` — 미들웨어
- `main` — 라우팅 3개(`GET /users/{id}`, `GET /users`, `POST /users`) + 서버 시작

> 아직 인메모리라 서버를 끄면 데이터가 사라집니다. 다음 강의에서 진짜 DB로 바꿉니다. 그때 **핸들러는 안 바꾸고 store만 교체**하는 게 02강 인터페이스 설계의 위력입니다.

---

## 7. 체크포인트

1. Go HTTP 핸들러의 표준 시그니처(모양)는?
2. 미들웨어는 본질적으로 어떤 형태의 함수인가요?
3. struct 필드가 JSON으로 나가려면 이름을 어떻게 시작해야 하나요? 왜죠?
4. `http.ListenAndServe` 는 왜 그 줄에서 프로그램이 "멈춘" 것처럼 보이나요?

<details>
<summary>정답 보기</summary>

1. `func(w http.ResponseWriter, r *http.Request)` — 즉 `http.Handler` 인터페이스의 `ServeHTTP`.
2. `http.Handler` 를 받아 `http.Handler` 를 반환하는 함수(감싸기).
3. 대문자로 시작(export). Go에서 소문자 필드는 비공개라 JSON 인코더가 접근하지 못합니다.
4. 서버는 요청을 계속 받아야 하므로 그 줄에서 대기(블로킹)하는 게 정상입니다. Ctrl+C로 종료합니다.
</details>

---

## 8. 실습 과제

1. **띄워서 요청:** 예제를 실행하고 위 0번의 `curl` 명령 3개를 모두 보내 응답을 확인하세요. 서버 터미널의 로그도 보세요.
2. **404 만들기:** `curl http://localhost:8080/users/999` 로 없는 유저를 조회해 404가 나오는지 확인하세요.
3. **엔드포인트 추가:** `DELETE /users/{id}` 를 추가해 유저를 삭제하는 핸들러와 `store.delete(id)` 메서드를 만들어보세요.
4. **미들웨어 추가:** 모든 응답에 `X-App-Version: 1.0` 헤더를 붙이는 미들웨어를 만들어 `logging` 과 함께 체인하세요.
5. **(도전)** `httptest` 로 `GET /users/1`(200)과 `GET /users/999`(404) 테스트를 작성하세요.

> 다음: [07. 데이터베이스](07-database.md)
