// ============================================================
// 12강 예제 — pprof 프로파일링 (표준 라이브러리 net/http/pprof)
// 실행:  examples 폴더에서  ->  go run ./12-pprof
//
// 부하 주기(다른 터미널):  여러 번 호출
//   curl http://localhost:8080/heavy
//
// 프로파일 분석(Go 설치돼 있으면):
//   go tool pprof http://localhost:6060/debug/pprof/profile?seconds=10
//   go tool pprof -http=:8000 http://localhost:6060/debug/pprof/profile?seconds=10  (웹 UI)
//   go tool pprof http://localhost:6060/debug/pprof/heap                            (메모리)
// ============================================================
package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // ★ 이 한 줄이 /debug/pprof/* 엔드포인트를 자동 등록합니다.
	"strings"
)

// 일부러 비효율적으로 만든 핸들러 — CPU와 메모리를 낭비합니다.
// pprof 로 "어디가 느린지" 잡는 연습 대상입니다.
func heavyHandler(w http.ResponseWriter, r *http.Request) {
	// ❌ 나쁜 예: 반복문에서 문자열을 계속 이어붙임 → 매번 새 메모리 할당(할당 폭증)
	s := ""
	for i := 0; i < 50000; i++ {
		s += "x"
	}
	fmt.Fprintf(w, "길이=%d\n", len(s))
}

// ✅ 좋은 예: strings.Builder 로 할당을 최소화 (실습에서 이걸로 바꿔 비교)
func lightHandler(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.Grow(50000) // 필요한 용량을 미리 확보 → 재할당 없음
	for i := 0; i < 50000; i++ {
		b.WriteByte('x')
	}
	fmt.Fprintf(w, "길이=%d\n", b.Len())
}

func main() {
	// 애플리케이션 서버(8080)
	appMux := http.NewServeMux()
	appMux.HandleFunc("GET /heavy", heavyHandler)
	appMux.HandleFunc("GET /light", lightHandler)

	// pprof 는 별도 포트(6060)로 노출하는 게 안전합니다(외부 공개 금지).
	// _ "net/http/pprof" import 가 기본 http.DefaultServeMux 에 핸들러를 등록해두었으므로
	// nil(=DefaultServeMux) 로 서버를 하나 더 띄웁니다.
	go func() {
		log.Println("pprof: http://localhost:6060/debug/pprof/")
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	log.Println("app: http://localhost:8080/heavy  (종료 Ctrl+C)")
	log.Fatal(http.ListenAndServe(":8080", appMux))
}
