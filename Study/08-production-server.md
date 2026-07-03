# 08. 실전 서버 구조 (설정 / 로깅 / graceful shutdown)

> 📁 실행 예제: [`examples/08-production-server/`](../examples/08-production-server/main.go) — ▶ `go run ./08-production-server`
>
> 목표: 장난감 서버와 **실제로 배포되는 서버**의 차이를 만듭니다. 설정 관리, 구조화 로깅, 우아한 종료, 프로젝트 레이아웃 — 이게 "돌아가는 코드"와 "운영 가능한 코드"를 가릅니다.

---

## 1. 프로젝트 레이아웃 (관례)

지금까지는 `main.go` 하나였지만, 실제 서버는 폴더로 나눕니다. Go 커뮤니티의 관례:

```
myserver/
├── cmd/
│   └── server/
│       └── main.go        # 진입점 (아주 얇게 — 조립만)
├── internal/              # 이 모듈 밖에서는 import 불가 (Go가 강제로 막음)
│   ├── http/              # 핸들러, 라우팅, 미들웨어
│   ├── store/             # DB 접근 (07강)
│   └── config/            # 설정
├── go.mod
└── go.sum
```

- **`cmd/`** — 실행 바이너리별 진입점. `main` 함수는 얇게 두고, 실제 로직은 `internal` 로 뺍니다.
- **`internal/`** — **Go가 언어 차원에서 외부 모듈의 import를 막아주는** 특별한 디렉토리 이름입니다.
  내부 구현을 숨기고 싶을 때 여기에 둡니다. (아무나 못 가져다 쓰게)
- ⚠️ **과하게 나누지 마세요.** 처음엔 작게 시작하고 필요할 때 쪼갭니다. (Go 철학: 단순 우선)

---

## 2. 설정 — 환경변수 + 기본값

**12-factor** 원칙: 설정은 코드가 아니라 **환경변수**로 주입합니다.
비밀번호·접속 정보를 코드나 파일에 하드코딩하지 마세요(유출 위험).

```go
type Config struct {
    Addr string
}

func loadConfig() Config {
    return Config{ Addr: getenv("ADDR", ":8080") }  // 환경변수 ADDR, 없으면 :8080
}

func getenv(key, fallback string) string {
    if v := os.Getenv(key); v != "" { return v }
    return fallback
}
```

이렇게 하면 배포 환경마다 `ADDR`, `DATABASE_URL` 등을 다르게 주입할 수 있습니다.
쿠버네티스에서는 이걸 ConfigMap/Secret으로 넣습니다([11강](11-deploy-k8s.md)).

---

## 3. 구조화 로깅 — `slog` (Go 1.21+ 표준)

`fmt.Println` 로그는 운영에서 못 씁니다. **JSON 구조화 로그**를 표준 `slog` 로 남깁니다.

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
slog.SetDefault(logger)   // 이후 slog.Info(...) 로 어디서든 사용

slog.Info("서버 시작", "addr", cfg.Addr, "version", "1.0.0")
// 출력: {"time":"...","level":"INFO","msg":"서버 시작","addr":":8080","version":"1.0.0"}
```

**왜 JSON인가?** 로그가 키-값 구조라서, 로그 수집기(Loki, ELK, CloudWatch)가
`addr` 같은 **필드로 검색·집계·알림**을 걸 수 있습니다. 텍스트 로그로는 못 하는 일이죠.

- `slog.Info(메시지, 키1, 값1, 키2, 값2, ...)` — 뒤에 키-값 쌍을 나열합니다.
- 레벨: `slog.Debug / Info / Warn / Error`.
- 요청 ID를 `ctx` 에 담아 로그마다 붙이면 "요청 하나 추적"이 됩니다([10강](10-observability.md) 관측성으로 연결).

---

## 4. Graceful Shutdown (우아한 종료) — 반드시!

배포·스케일링 때 서버는 수시로 재시작됩니다. 이때 **처리 중이던 요청을 끊지 않고** 깔끔히 종료해야 합니다.
쿠버네티스가 종료 신호(`SIGTERM`)를 보내면 → **새 요청은 그만 받고** → **진행 중 요청은 마무리** → 종료.

```go
srv := &http.Server{Addr: ":8080", Handler: mux}

// (1) 서버를 별도 goroutine 에서 실행 (main 은 종료 신호를 기다려야 하므로)
go func() {
    if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
        slog.Error("서버 실행 실패", "err", err)
        os.Exit(1)
    }
}()

// (2) 종료 신호(Ctrl+C=SIGINT, 쿠버네티스=SIGTERM) 를 기다림
stop := make(chan os.Signal, 1)
signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
<-stop   // 신호 올 때까지 여기서 대기

// (3) 최대 30초 동안 "새 요청 거부 + 진행 중 요청 마무리"
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
srv.Shutdown(ctx)   // 이게 graceful shutdown 의 핵심
slog.Info("서버 정상 종료")
```

**핵심 3단계:**
1. 서버를 goroutine으로 띄우고 ([03강](03-concurrency.md)),
2. `signal.Notify` 로 OS 종료 신호를 채널로 받아 기다리고,
3. `srv.Shutdown(ctx)` 로 진행 중 요청을 마무리하며 닫습니다. (`ErrServerClosed` 는 정상 종료 신호라 에러 취급 안 함)

---

## 5. 타임아웃 설정 (기본값이 위험하다)

`http.Server` 의 기본 타임아웃은 **무제한**입니다. 느린(혹은 악의적) 클라이언트가 커넥션을 붙잡고 안 놓으면
자원이 고갈됩니다. 항상 명시하세요:

```go
srv := &http.Server{
    Addr:         ":8080",
    Handler:      mux,
    ReadTimeout:  5 * time.Second,    // 요청을 읽는 최대 시간
    WriteTimeout: 15 * time.Second,   // 응답을 쓰는 최대 시간
    IdleTimeout:  60 * time.Second,   // keep-alive 유휴 커넥션 유지 시간
}
```

---

## 6. 의존성 주입 — 프레임워크 없이 "생성자"로

Go는 DI 프레임워크 없이 **생성자 함수로 명시적으로** 의존성을 주입합니다.

```go
type Server struct {
    store  UserStore       // 인터페이스 (02강)
    logger *slog.Logger
}
func NewServer(store UserStore, logger *slog.Logger) *Server {
    return &Server{store: store, logger: logger}
}
// main 에서 조립:  srv := NewServer(pgStore, logger)
```

전역 변수 대신 이렇게 주입하면, **테스트에서 가짜 store를 끼우기** 쉽습니다([02강](02-types-and-interfaces.md)+[05강](05-testing-and-tooling.md) 연결).

---

## 7. 예제로 직접 확인 (graceful shutdown 체감)

[`examples/08-production-server/`](../examples/08-production-server/main.go) 를 실행하고:

```powershell
go run ./08-production-server
# 다른 터미널에서 3초 걸리는 요청을 보냄
curl http://localhost:8080/slow
```

`/slow` 요청이 **처리되는 중에** 서버 터미널에서 **Ctrl+C** 를 눌러보세요.
서버가 즉시 죽지 않고 "느린 작업 완료" → "서버 정상 종료" 순으로 로그를 남기며 **요청을 마무리한 뒤** 종료합니다.
이게 무중단 배포의 기반입니다.

---

## 8. 체크포인트

1. `internal/` 디렉토리의 특별한 점은?
2. graceful shutdown이 왜 필요한가요?
3. 프로덕션 로그를 JSON으로 구조화하면 뭐가 좋나요?
4. `http.Server` 의 타임아웃을 설정 안 하면 뭐가 위험한가요?

<details>
<summary>정답 보기</summary>

1. Go가 언어 차원에서 모듈 외부의 import를 막아줍니다 — 내부 구현 은닉.
2. 배포·스케일링으로 재시작될 때 처리 중인 요청을 끊지 않고 마무리하기 위해서. 무중단 배포의 기반.
3. 로그 수집기가 필드 단위로 검색·집계·알림할 수 있고, 요청 추적이 가능합니다.
4. 기본값이 무제한이라, 느린/악의적 클라이언트가 커넥션을 붙잡아 자원을 고갈시킬 수 있습니다.
</details>

---

## 9. 실습 과제

1. **graceful 확인:** 7번 시나리오대로 `/slow` 처리 중 Ctrl+C를 눌러 로그 순서를 확인하세요.
2. **환경변수:** `$env:ADDR=":9090"` 를 설정하고 실행해 다른 포트로 뜨는지 확인하세요. (PowerShell: `$env:ADDR=":9090"; go run ./08-production-server`)
3. **로그 필드 추가:** `/healthz` 핸들러에 `slog.Info("health check", "remote", r.RemoteAddr)` 를 추가하고 JSON 로그를 확인하세요.
4. **(도전)** 06·07강의 서버를 `cmd/` + `internal/` 레이아웃으로 재구성하고, `slog` 로깅과 graceful shutdown을 붙이세요. 이게 3층으로 가기 전 "완성형 백엔드"입니다.

> 다음: [09. gRPC 와 protobuf](09-grpc.md) — 이제 3층(시스템/인프라)으로!
