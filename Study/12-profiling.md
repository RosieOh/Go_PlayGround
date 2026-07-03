# 12. 성능 프로파일링과 튜닝 (pprof)

> 📁 실행 예제: [`examples/12-pprof/`](../examples/12-pprof/main.go) — ▶ `go run ./12-pprof` (표준 라이브러리만으로 동작)
>
> 목표: "느리다 / 메모리가 샌다"를 **추측이 아니라 측정으로** 잡습니다. Go는 프로파일러 `pprof` 를 표준으로 내장합니다 — Go 서버 엔지니어의 최종 무기입니다.

---

## 0. 대원칙: 측정하고 나서 최적화하라

> **"추측하지 마라. 측정하라."** — 성능 튜닝의 제1원칙.

병목(느린 지점)은 거의 항상 여러분의 예상과 **다른 곳**에 있습니다.
프로파일(측정) 없이 "여기가 느릴 것 같아" 하고 고치면 시간 낭비이기 쉽습니다. **먼저 재고, 그다음 고칩니다.**

---

## 1. pprof 붙이기 — import 한 줄

서버에 import 한 줄이면 프로파일 수집 엔드포인트가 열립니다. (예제에 이미 들어있음)

```go
import _ "net/http/pprof"   // ★ 이 한 줄이 /debug/pprof/* 를 자동 등록

// pprof 는 외부에 노출하면 안 되므로 별도 포트(localhost:6060)로 띄웁니다.
go func() { http.ListenAndServe("localhost:6060", nil) }()
```

`_` import는 [07강](07-database.md)에서 본 것처럼 "직접 호출은 안 하지만, 로드되며 생기는 부수효과(엔드포인트 등록)가 필요할 때" 씁니다.

---

## 2. 프로파일 수집 & 분석

서버를 띄우고 부하를 주는 동안, 다른 터미널에서 수집합니다:

```powershell
# CPU 프로파일 10초 수집 → 대화형 분석 모드
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=10

# 웹 UI (플레임 그래프 — 가장 직관적)
go tool pprof -http=:8000 http://localhost:6060/debug/pprof/profile?seconds=10

# 힙(메모리) 프로파일
go tool pprof http://localhost:6060/debug/pprof/heap
```

대화형 모드(`pprof>` 프롬프트) 안에서 쓰는 명령:
- `top` — 시간/메모리를 가장 많이 쓴 함수 **순위**
- `list 함수명` — 그 함수의 **줄별** 비용 (범인을 정확히 짚음)
- `web` — 콜 그래프를 그림으로 (그래프뷰 도구 필요)

### 프로파일 종류

| 종류 | 잡는 것 |
|---|---|
| **profile** (CPU) | CPU 시간을 어디서 쓰나 |
| **heap** | 메모리 할당 (누수/과다 할당) |
| **goroutine** | goroutine 수/상태 (goroutine 누수 탐지) |
| **mutex / block** | 락 경합, 블로킹 지점 |

---

## 3. 예제로 직접 해보기

[`examples/12-pprof/`](../examples/12-pprof/main.go)에는 **일부러 비효율적인** `/heavy` 핸들러가 있습니다:

```go
// ❌ 나쁜 예: 반복문에서 문자열을 계속 이어붙임 → 매번 새 메모리 할당
s := ""
for i := 0; i < 50000; i++ { s += "x" }
```

이걸 부하 주며(`curl` 반복) 프로파일하면 이 부분이 범인으로 잡힙니다. 예제의 `/light` 핸들러는 고친 버전입니다:

```go
// ✅ 좋은 예: strings.Builder + 용량 미리 확보 → 할당 최소화
var b strings.Builder
b.Grow(50000)
for i := 0; i < 50000; i++ { b.WriteByte('x') }
```

---

## 4. 벤치마크 + 메모리 프로파일 ([05강](05-testing-and-tooling.md) 연결)

```powershell
go test -bench=. -benchmem -cpuprofile cpu.out -memprofile mem.out ./...
go tool pprof cpu.out
```

`-benchmem` 출력의 **`allocs/op`(연산당 할당 횟수)**를 줄이는 게 Go 최적화의 핵심 지표입니다.

---

## 5. Go 성능의 큰 그림

### GC(가비지 컬렉터)와 할당

Go는 메모리를 자동 정리(GC)하는 언어입니다. 그래서 **할당(새 메모리를 만드는 것)을 줄이면**
GC가 할 일이 줄어 빨라집니다. 흔한 기법:

- `strings.Builder` 로 문자열 조립 (위 예제)
- slice/map 용량을 미리 지정: `make([]T, 0, n)` → 재할당 방지
- `sync.Pool` 로 임시 객체 재사용
- 값이 큰 struct는 포인터로 전달 ([02강](02-types-and-interfaces.md) 복사 비용)

### 흔한 병목 4가지

1. **N+1 쿼리** — 루프 안에서 DB 호출 ([07강](07-database.md)). 배치로 묶으세요.
2. **goroutine 누수** — 끝나지 않는 goroutine이 쌓임 ([03강](03-concurrency.md)). `goroutine` 프로파일로 확인.
3. **락 경합** — 뮤텍스 하나에 몰림. `mutex`/`block` 프로파일로 확인.
4. **과도한 할당** — 핫 패스에서 매번 새 객체. `-benchmem` 으로 확인.

---

## 6. 실무 워크플로

1. 부하 테스트로 병목 재현 (`k6`, `vegeta`, `wrk`)
2. 그동안 CPU/heap 프로파일 수집
3. `top` → `list` 로 범인 함수 특정
4. 고치고 → **다시 측정**해서 실제로 나아졌는지 확인 (측정 없는 최적화 금지!)
5. 벤치마크를 테스트로 남겨 성능 회귀 방지

---

## 7. 체크포인트

1. 최적화 전에 반드시 해야 할 일은?
2. GC 언어인 Go에서 성능을 높이는 핵심 방향은?
3. goroutine 누수는 어떤 프로파일로 확인하나요?
4. pprof를 왜 별도 포트(6060)로 띄우나요?

<details>
<summary>정답 보기</summary>

1. 측정(프로파일링). 추측으로 고치지 않습니다.
2. 할당(allocation)을 줄여 GC 압력을 낮춥니다 (Builder, 용량 사전 지정, 풀 재사용 등).
3. `goroutine` 프로파일 (`/debug/pprof/goroutine`).
4. pprof 엔드포인트는 내부 정보를 노출하므로 외부에 공개하면 안 되기 때문입니다.
</details>

---

## 8. 실습 과제

1. **예제 실행 + 부하:** `go run ./12-pprof` 후 다른 터미널에서 `curl http://localhost:8080/heavy` 를 여러 번(가능하면 반복 스크립트로) 보내세요.
2. **프로파일:** 그 사이 `go tool pprof -http=:8000 http://localhost:6060/debug/pprof/profile?seconds=10` 으로 웹 플레임 그래프를 띄워 어떤 함수가 CPU/메모리를 먹는지 눈으로 확인하세요.
3. **개선 비교:** `/heavy` 대신 `/light`(strings.Builder 버전)에 부하를 주고 프로파일을 비교하세요.
4. **(도전)** 벤치마크로 `heavy` vs `light` 의 `allocs/op` 차이를 수치로 증명하세요.

---

## 🎉 축하합니다 — 한 바퀴 완주!

여기까지 왔으면 **Go 언어 → 백엔드 서버 → 시스템/인프라**를 전부 돈 것입니다.
이제 할 일은 하나: **직접 서비스를 처음부터 끝까지 하나 만들어보기.**

추천 캡스톤(졸업 프로젝트): **"URL 단축기"** 또는 **"간단한 작업 큐"**
→ REST API([06강](06-http-server.md)) + DB([07강](07-database.md)) + 실전 구조([08강](08-production-server.md)) + 메트릭([10강](10-observability.md)) + Docker/K8s 배포([11강](11-deploy-k8s.md)) + 프로파일링(이 강의)까지 풀 스택으로.

> 처음으로 돌아가기: [README 로드맵](README.md)
