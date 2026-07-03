// ============================================================
// board-layered — 진입점(조립/wiring)
// 실행:  examples 폴더에서  ->  go run ./board-layered
//
// 여기서 계층을 "조립"합니다. 의존성 방향에 주목하세요:
//   Store(저장)  ⟵  Service(규칙)  ⟵  Handler(HTTP)
//   안쪽(저장/규칙)은 바깥(HTTP)을 모르고, 바깥이 안쪽을 가져다 씁니다.
// 이 조립을 오직 main 에서만 하는 게 Go 의 관용적인 의존성 주입입니다(08강).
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

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// --- 계층 조립 (안쪽 → 바깥쪽 순서로) ---
	store := NewMemoryStore()               // 1) 저장 계층
	svc := NewBoardService(store, logger)   // 2) 비즈니스 계층 (store 를 주입받음)
	h := NewHandler(svc)                     // 3) HTTP 계층 (svc 를 주입받음)

	seed(svc)

	mux := http.NewServeMux()
	h.routes(mux)

	srv := &http.Server{
		Addr:         getenv("ADDR", ":8080"),
		Handler:      logging(logger, mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("게시판(layered) 서버 시작", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("서버 실행 실패", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("종료 신호 수신 — graceful shutdown")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("강제 종료", "err", err)
	}
	logger.Info("서버 정상 종료")
}

func logging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("request", "method", r.Method, "path", r.URL.Path, "dur", time.Since(start).String())
	})
}

// seed 는 Service 를 통해 샘플 데이터를 넣습니다(비즈니스 규칙을 거치게).
func seed(svc *BoardService) {
	p, _ := svc.CreatePost("첫 글입니다", "layered 아키텍처 예제에 오신 걸 환영합니다.", "관리자")
	svc.AddComment(p.ID, "방문자", "반갑습니다!")
	svc.CreatePost("두 번째 글", "Handler / Service / Store 3계층으로 나눴어요.", "로지")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
