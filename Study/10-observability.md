# 10. 관측성 (Prometheus / OpenTelemetry)

> 📁 실행 예제: [`examples/10-observability/`](../examples/10-observability/main.go) — ▶ `go run ./10-observability` (표준 라이브러리만으로 동작)
>
> 목표: 운영 중인 서버가 "지금 잘 돌고 있는가"를 아는 능력 = **관측성(observability)**.
> 3대 축인 **메트릭 / 로그 / 트레이스**를 Go에서 붙이는 법. (Prometheus·Grafana·Jaeger 같은 도구가 대부분 Go로 쓰인 것도 우연이 아닙니다.)

---

## 0. 왜 필요한가 (쉬운 비유)

서버를 배포하면 그때부터가 진짜 시작입니다. "느려요"라는 신고가 들어왔을 때,
**어디가** 느린지 알 방법이 없으면 깜깜이입니다. 관측성은 서버에 붙이는 **계기판(대시보드)과 블랙박스**입니다.

| 축 | 답하는 질문 | 도구 |
|---|---|---|
| **Metrics(지표)** | "지금 요청 수/에러율/지연은?" (숫자, 집계) | Prometheus + Grafana |
| **Logs(로그)** | "이 요청에서 정확히 뭐가 일어났나?" (이벤트) | slog + Loki/ELK ([08강](08-production-server.md)) |
| **Traces(추적)** | "요청이 서비스들을 거치며 어디서 느려졌나?" | OpenTelemetry + Jaeger |

---

## 1. 메트릭: Prometheus

Prometheus는 **당신의 서버가 노출한 `/metrics` 주소를 주기적으로 긁어(pull)** 갑니다.
서버는 그냥 "현재 숫자들"을 `/metrics` 로 보여주기만 하면 됩니다.

> 우리 예제([`10-observability`](../examples/10-observability/main.go))는 개념 체감을 위해 표준 라이브러리로
> `/metrics` 를 흉내냅니다. **실무에서는 아래 Prometheus 공식 라이브러리**를 씁니다:

```go
import (
    "github.com/prometheus/client_golang/prometheus/promauto"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var httpRequests = promauto.NewCounterVec(
    prometheus.CounterOpts{Name: "http_requests_total", Help: "총 요청 수"},
    []string{"method", "path", "status"},   // 레이블(분류 기준)
)

mux.Handle("/metrics", promhttp.Handler())   // Prometheus 가 여기를 긁음
// 미들웨어에서:  httpRequests.WithLabelValues("GET", "/users", "200").Inc()
```

### 메트릭 4가지 타입

- **Counter** — 계속 증가만 (요청 수, 에러 수). "누적"
- **Gauge** — 오르내림 (현재 연결 수, 메모리 사용량). "현재값"
- **Histogram** — 분포 (요청 지연의 p50/p95/p99). "얼마나 걸렸나의 분포"
- **Summary** — 히스토그램과 유사(클라이언트에서 분위수 계산)

> 💡 **실무 필수 — RED 메서드:** **R**ate(요청률) · **E**rrors(에러율) · **D**uration(지연).
> 이 3가지만 잘 봐도 서비스 건강 상태를 대부분 알 수 있습니다. 대시보드를 만들면 이 3개부터 그리세요.

---

## 2. 트레이스: OpenTelemetry

요청이 서비스 A → B → DB로 퍼질 때, 각 구간을 **span(구간)**으로 기록하고 이어 붙여 **trace(추적)**를 만듭니다.
"전체 800ms 중 DB에서 600ms 썼다"를 한눈에 볼 수 있죠.

```go
tracer := otel.Tracer("my-service")

func handleRequest(ctx context.Context) {
    ctx, span := tracer.Start(ctx, "handleRequest")
    defer span.End()

    doDBQuery(ctx)   // ctx 를 넘기면 하위 span 이 자동으로 이 span 에 연결됨
}
```

> ⭐ **여기서 [04강](04-errors-and-context.md)의 `context` 가 빛납니다.** trace 정보가 `ctx` 를 타고
> 함수·서비스 경계를 넘어 전파됩니다. "왜 ctx를 첫 인자로 넘기라 했는지"가 여기서 보상받습니다.
> OpenTelemetry는 벤더 중립 표준이라, 뒷단(Jaeger, Tempo, Datadog 등)을 갈아끼울 수 있습니다.

---

## 3. 헬스 체크 (쿠버네티스 필수)

쿠버네티스가 파드 상태를 판단하는 엔드포인트입니다. 예제에 이미 들어있습니다.

```go
// liveness: 살아있나? 실패하면 쿠버네티스가 파드를 "재시작"
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
})

// readiness: 트래픽 받을 준비 됐나? 실패하면 "트래픽만 차단"(재시작은 안 함)
mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
    if err := db.PingContext(r.Context()); err != nil {   // 예: DB 연결 확인
        http.Error(w, "not ready", http.StatusServiceUnavailable)
        return
    }
    w.WriteHeader(http.StatusOK)
})
```

- **liveness 실패** → 파드 재시작 (프로세스가 멈췄다고 판단)
- **readiness 실패** → 트래픽 차단만 (아직 준비 안 됨, 예: DB 연결 대기 중)

이 둘의 차이가 [11강](11-deploy-k8s.md)의 무중단 배포에서 중요해집니다.

---

## 4. 체크포인트

1. 관측성의 3대 축은?
2. Prometheus는 데이터를 push 받나요, pull 하나요?
3. 트레이스가 서비스 경계를 넘어 전파될 때 Go에서 무엇을 타고 가나요?
4. liveness와 readiness 프로브의 차이는?

<details>
<summary>정답 보기</summary>

1. 메트릭(Metrics), 로그(Logs), 트레이스(Traces).
2. Pull — 서버가 노출한 `/metrics` 를 Prometheus가 주기적으로 긁어갑니다.
3. `context.Context` — trace/span 정보가 ctx를 타고 전파됩니다.
4. liveness 실패는 파드를 재시작하고, readiness 실패는 트래픽만 차단(재시작 안 함)합니다.
</details>

---

## 5. 실습 과제

1. **예제 실행:** `go run ./10-observability` 후 `curl http://localhost:8080/hello` 를 여러 번, 그다음 `curl http://localhost:8080/metrics` 로 `http_requests_total` 이 늘어나는지 보세요.
2. **Gauge 관찰:** `/slow` 같은 느린 핸들러를 추가하고 동시에 여러 요청을 보내 `http_requests_in_flight` 가 올라갔다 내려오는지 관찰하세요.
3. **(도전) 진짜 Prometheus:** 08강 서버에 Prometheus 공식 라이브러리로 `/metrics` 를 붙이고, `docker-compose` 로 Prometheus+Grafana를 띄워 RED 지표를 그려보세요.

> 다음: [11. 컨테이너 / 쿠버네티스](11-deploy-k8s.md)
