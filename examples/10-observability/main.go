// ============================================================
// 10강 예제 — 관측성 기초 (표준 라이브러리만으로!)
//   - /metrics : 요청 수/지연을 노출 (실무에선 Prometheus 라이브러리를 쓰지만
//                개념 체감을 위해 표준 expvar 로 흉내냅니다)
//   - /healthz : liveness (살아있나?)
//   - /readyz  : readiness (트래픽 받을 준비 됐나?)
// 실행:  examples 폴더에서  ->  go run ./10-observability
// 확인:  curl http://localhost:8080/hello   (몇 번 호출)
//        curl http://localhost:8080/metrics
//        curl http://localhost:8080/healthz
// ============================================================
package main

import (
	"expvar" // 표준 라이브러리의 간단한 메트릭 노출 도구
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

// expvar.NewInt 로 만든 값은 자동으로 /debug/vars 에 노출됩니다.
// 여기서는 직접 /metrics 로도 보여줍니다.
var (
	requestsTotal   = expvar.NewInt("http_requests_total")    // Counter: 누적 요청 수
	requestsInFlight int64                                     // Gauge: 현재 처리 중 요청 수
)

// 미들웨어: 모든 요청의 수와 처리 중 개수를 기록 (관측성의 RED 중 Rate/Duration 감각)
func instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestsTotal.Add(1)               // 누적 +1
		atomic.AddInt64(&requestsInFlight, 1) // 원자적 증가(동시 안전)
		defer atomic.AddInt64(&requestsInFlight, -1)

		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})

	// /metrics : 사람이 읽을 수 있는 형태로 지표를 노출 (Prometheus 텍스트 포맷 흉내)
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "# 누적 요청 수\nhttp_requests_total %d\n", requestsTotal.Value())
		fmt.Fprintf(w, "# 현재 처리 중 요청\nhttp_requests_in_flight %d\n", atomic.LoadInt64(&requestsInFlight))
	})

	// liveness: 프로세스가 살아있으면 200. 실패하면 쿠버네티스가 파드를 "재시작".
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// readiness: 트래픽 받을 준비가 됐으면 200. 실패하면 "재시작은 안 하되 트래픽만 차단".
	// 실무에선 여기서 DB.Ping() 등을 확인합니다.
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ready := true // 예제라 항상 준비됨. 실제로는 db.PingContext(r.Context()) 결과 등.
		if !ready {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
	})

	log.Println("서버 시작: http://localhost:8080  (종료 Ctrl+C)")
	log.Fatal(http.ListenAndServe(":8080", instrument(mux)))
}
