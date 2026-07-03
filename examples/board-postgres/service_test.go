// ============================================================
// board-postgres — Service 테스트
// 테스트는 "빠르고 DB 없이" 돌아야 하므로 인메모리 저장소로 합니다.
// (Postgres 는 통합 테스트에서 따로 검증) → 이것도 인터페이스 분리의 이점입니다.
// 실행:  cd examples/board-postgres  ->  go test -v .
// ============================================================
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
)

func newTestService() *BoardService {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewBoardService(NewMemoryStore(), logger) // ← 테스트는 메모리로!
}

func TestCreatePost_Validation(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	tests := []struct {
		name          string
		title, author string
		content       string
		wantErr       bool
	}{
		{"정상", "제목", "작성자", "내용", false},
		{"제목 없음", "", "작성자", "내용", true},
		{"작성자 없음", "제목", "", "내용", true},
		{"금칙어", "제목", "작성자", "이건 spam", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreatePost(ctx, tt.title, tt.content, tt.author)
			if tt.wantErr {
				if !errors.Is(err, ErrValidation) {
					t.Errorf("ErrValidation 이어야 함, got %v", err)
				}
			} else if err != nil {
				t.Errorf("에러가 없어야 하는데: %v", err)
			}
		})
	}
}

func TestGetPost_NotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetPost(context.Background(), 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("ErrNotFound 여야 함, got %v", err)
	}
}
