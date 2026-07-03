// ============================================================
// 08강 예제 — 실전 서버 골격 (설정 + 구조화 로깅(slog) + 타임아웃 + graceful shutdown)
// 표준 라이브러리만 사용합니다.
// 실행:  examples 폴더에서  ->  go run ./08-production-server
// 종료:  Ctrl+C  (진행 중 요청을 마무리하고 "정상 종료" 로그가 뜨는지 보세요)
//
// 확인용:
//   curl http://localhost:8080/healthz
//   curl http://localhost:8080/slow      (3초 걸리는 요청; 처리 중 Ctrl+C 로 graceful 확인)
// ============================================================
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// ------------------------------------------------------------
// 설정은 환경변수로 (12-factor). 코드에 하드코딩하지 않습니다.
// ------------------------------------------------------------
type Config struct {
	Addr string
}

func loadConfig() Config {
	return Config{Addr: getenv("ADDR", ":8080")}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	cfg := loadConfig()

	// 구조화 로깅: JSON 핸들러. 운영 로그 수집기가 필드로 검색/집계할 수 있습니다.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	mux := http.NewServeMux()

	// 헬스체크 (쿠버네티스가 이 엔드포인트로 상태를 판단 — 10·11강)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// 일부러 느린 핸들러: graceful shutdown 확인용
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		slog.Info("느린 작업 시작")
		select {
		case <-time.After(3 * time.Second):
			w.Write([]byte("done"))
			slog.Info("느린 작업 완료")
		case <-r.Context().Done(): // 클라이언트가 끊거나 서버가 종료되면
			slog.Warn("느린 작업 취소됨")
		}
	})

	// http.Server 를 직접 만들어 타임아웃을 설정합니다.
	// (기본값은 무제한이라, 느린 클라이언트가 커넥션을 잡아먹지 않게 반드시 설정)
	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 15 * time.Second, // /slow 가 3초라 넉넉히
		IdleTimeout:  60 * time.Second,
	}

	// 서버를 별도 goroutine 에서 실행 (main 은 종료 신호를 기다려야 하므로)
	go func() {
		slog.Info("서버 시작", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("서버 실행 실패", "err", err)
			os.Exit(1)
		}
	}()

	// --- Graceful Shutdown ---
	// SIGINT(Ctrl+C) / SIGTERM(쿠버네티스 종료 신호) 를 기다립니다.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop // 신호가 올 때까지 여기서 대기

	slog.Info("종료 신호 수신 — graceful shutdown 시작")

	// 최대 30초 동안 "새 요청은 거부하되, 진행 중 요청은 마무리"합니다.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("강제 종료", "err", err)
	}
	slog.Info("서버 정상 종료")
}
