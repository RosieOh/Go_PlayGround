// ============================================================
// 게시판 백엔드 예제 — 진입점(조립)
// 실행:  examples 폴더에서  ->  go run ./board
// 종료:  Ctrl+C (graceful shutdown)
//
// 지금까지 배운 것을 전부 합친 캡스톤입니다:
//   02강 인터페이스 · 03강 mutex · 04강 에러/errors.Is · 06강 net/http
//   08강 설정/slog/타임아웃/graceful shutdown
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
	// 구조화 로깅(JSON) 설정 (08강)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 저장소 준비 + 샘플 데이터
	store := NewMemoryStore()
	seed(store)

	// 핸들러 + 라우터 조립 (의존성 주입)
	h := NewHandler(store, logger)
	mux := http.NewServeMux()
	h.routes(mux)

	// 타임아웃을 명시한 서버 (08강)
	srv := &http.Server{
		Addr:         getenv("ADDR", ":8080"),
		Handler:      logging(logger, mux), // 로깅 미들웨어로 감싸기
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 서버를 goroutine 으로 실행
	go func() {
		logger.Info("게시판 서버 시작", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("서버 실행 실패", "err", err)
			os.Exit(1)
		}
	}()

	// graceful shutdown: 종료 신호를 기다렸다가, 진행 중 요청을 마무리하고 종료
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

// 모든 요청의 메서드/경로/처리시간을 로그로 남기는 미들웨어 (06강)
func logging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"dur", time.Since(start).String(),
		)
	})
}

// 시작할 때 샘플 게시글/댓글을 넣어둡니다. (seed 는 Store 인터페이스만 받음 → 02강)
func seed(s Store) {
	p := s.CreatePost("첫 글입니다", "게시판 백엔드 예제에 오신 걸 환영합니다.", "관리자")
	s.AddComment(p.ID, "방문자", "반갑습니다!")
	s.CreatePost("두 번째 글", "Go 표준 라이브러리만으로 만든 게시판이에요.", "로지")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
