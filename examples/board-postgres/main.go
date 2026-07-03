// ============================================================
// board-postgres — 진입점(조립/wiring)
//
// ★ 이 파일이 메모리 ↔ Postgres 를 고르는 "유일한" 지점입니다.
//   Service/Handler 코드는 어느 저장소인지 전혀 모릅니다.
//
// 실행:
//   메모리로:   go run .
//   Postgres로: $env:DATABASE_URL="postgres://postgres:secret@localhost:5432/postgres"; go run .
// (준비 순서는 go.mod 상단 주석 참고)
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

	ctx := context.Background()

	// ---- 저장소 선택: 여기가 전부입니다 ----
	var store Store
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		pg, err := NewPostgresStore(ctx, dsn)
		if err != nil {
			logger.Error("Postgres 초기화 실패", "err", err)
			os.Exit(1)
		}
		defer pg.Close()
		store = pg
		logger.Info("저장소 = Postgres")
	} else {
		store = NewMemoryStore()
		logger.Info("저장소 = 인메모리 (DATABASE_URL 이 없어서)")
	}
	// -----------------------------------------

	svc := NewBoardService(store, logger) // Service 는 store 가 무엇이든 동일
	h := NewHandler(svc)                    // Handler 도 동일

	// 인메모리일 때만 샘플 데이터 주입 (Postgres 는 영속이라 중복 방지)
	if _, isMemory := store.(*MemoryStore); isMemory {
		seedService(ctx, svc)
	}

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
		logger.Info("게시판(postgres) 서버 시작", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("서버 실행 실패", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("종료 신호 수신 — graceful shutdown")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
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

func seedService(ctx context.Context, svc *BoardService) {
	p, _ := svc.CreatePost(ctx, "첫 글입니다", "메모리/Postgres 어디서든 같은 코드로 돕니다.", "관리자")
	svc.AddComment(ctx, p.ID, "방문자", "반갑습니다!")
	svc.CreatePost(ctx, "두 번째 글", "Store 인터페이스 덕분에 교체가 자유롭습니다.", "로지")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
