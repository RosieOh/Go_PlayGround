// ============================================================
// board-layered — Service 계층 테스트
// 계층을 나누면 좋은 점: 비즈니스 규칙을 HTTP 없이(서버를 안 띄우고) 바로 테스트할 수 있습니다.
// 실행:  examples 폴더에서  ->  go test -v ./board-layered
// ============================================================
package main

import (
	"errors"
	"io"
	"log/slog"
	"testing"
)

// 테스트용 Service 만들기 (로그는 버림)
func newTestService() *BoardService {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil)) // 로그 출력 안 함
	return NewBoardService(NewMemoryStore(), logger)
}

func TestCreatePost_Validation(t *testing.T) {
	svc := newTestService()

	tests := []struct {
		name             string
		title, author    string
		content          string
		wantErr          bool
		wantValidationEr bool
	}{
		{"정상", "제목", "작성자", "내용", false, false},
		{"제목 없음", "", "작성자", "내용", true, true},
		{"작성자 없음", "제목", "", "내용", true, true},
		{"공백만 제목", "   ", "작성자", "내용", true, true},
		{"금칙어 포함", "제목", "작성자", "이건 spam 이야", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreatePost(tt.title, tt.content, tt.author)
			if tt.wantErr && err == nil {
				t.Fatal("에러가 나야 하는데 nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("에러가 없어야 하는데: %v", err)
			}
			// 검증 실패는 반드시 ErrValidation 으로 판별돼야 함 (Handler 가 400 으로 매핑하려고)
			if tt.wantValidationEr && !errors.Is(err, ErrValidation) {
				t.Errorf("ErrValidation 이어야 함, got %v", err)
			}
		})
	}
}

func TestCreatePost_AuditAndPersist(t *testing.T) {
	svc := newTestService()

	p, err := svc.CreatePost("제목", "내용", "로지")
	if err != nil {
		t.Fatalf("생성 실패: %v", err)
	}
	// 실제로 저장됐는지 조회로 확인
	got, err := svc.GetPost(p.ID)
	if err != nil {
		t.Fatalf("조회 실패: %v", err)
	}
	if got.Author != "로지" {
		t.Errorf("Author = %q; want 로지", got.Author)
	}
}
