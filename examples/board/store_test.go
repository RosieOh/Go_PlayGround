// ============================================================
// 게시판 백엔드 예제 — 저장소 테스트 (05강)
// 실행:  examples 폴더에서  ->  go test -v ./board
// ============================================================
package main

import (
	"errors"
	"testing"
)

func TestCreateAndGetPost(t *testing.T) {
	s := NewMemoryStore()

	p := s.CreatePost("제목", "내용", "글쓴이")
	if p.ID == 0 {
		t.Fatal("새 글에 ID가 부여되지 않음")
	}
	if p.CreatedAt.IsZero() {
		t.Error("CreatedAt 이 설정되지 않음")
	}

	got, err := s.GetPost(p.ID)
	if err != nil {
		t.Fatalf("조회 실패: %v", err)
	}
	if got.Title != "제목" {
		t.Errorf("Title = %q; want %q", got.Title, "제목")
	}
}

func TestGetPost_NotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetPost(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("없는 글 조회 시 ErrNotFound 여야 함, got %v", err)
	}
}

func TestListPosts_Pagination(t *testing.T) {
	s := NewMemoryStore()
	for i := 0; i < 25; i++ {
		s.CreatePost("t", "c", "a")
	}

	tests := []struct {
		name          string
		offset, limit int
		wantLen       int
	}{
		{"첫 페이지", 0, 10, 10},
		{"두 번째 페이지", 10, 10, 10},
		{"마지막(부분) 페이지", 20, 10, 5},
		{"범위 초과", 100, 10, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			posts, total := s.ListPosts(tt.offset, tt.limit)
			if total != 25 {
				t.Errorf("total = %d; want 25", total)
			}
			if len(posts) != tt.wantLen {
				t.Errorf("len = %d; want %d", len(posts), tt.wantLen)
			}
		})
	}
}

func TestListPosts_NewestFirst(t *testing.T) {
	s := NewMemoryStore()
	s.CreatePost("오래된 글", "", "a")
	newest := s.CreatePost("최신 글", "", "a")

	posts, _ := s.ListPosts(0, 10)
	if posts[0].ID != newest.ID {
		t.Errorf("첫 항목이 최신 글이어야 함: got id=%d, want id=%d", posts[0].ID, newest.ID)
	}
}

func TestDeletePost(t *testing.T) {
	s := NewMemoryStore()
	p := s.CreatePost("지울 글", "", "a")

	if err := s.DeletePost(p.ID); err != nil {
		t.Fatalf("삭제 실패: %v", err)
	}
	if _, err := s.GetPost(p.ID); !errors.Is(err, ErrNotFound) {
		t.Error("삭제 후 조회하면 ErrNotFound 여야 함")
	}
	// 이미 지운 걸 또 지우면 ErrNotFound
	if err := s.DeletePost(p.ID); !errors.Is(err, ErrNotFound) {
		t.Error("없는 글 삭제 시 ErrNotFound 여야 함")
	}
}

func TestComments(t *testing.T) {
	s := NewMemoryStore()
	p := s.CreatePost("글", "", "a")

	if _, err := s.AddComment(p.ID, "댓글러", "좋아요"); err != nil {
		t.Fatalf("댓글 추가 실패: %v", err)
	}
	comments, err := s.ListComments(p.ID)
	if err != nil {
		t.Fatalf("댓글 조회 실패: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("댓글 개수 = %d; want 1", len(comments))
	}
	if comments[0].Content != "좋아요" {
		t.Errorf("Content = %q; want %q", comments[0].Content, "좋아요")
	}

	// 없는 글에 댓글 달면 ErrNotFound
	if _, err := s.AddComment(999, "x", "x"); !errors.Is(err, ErrNotFound) {
		t.Error("없는 글에 댓글 추가 시 ErrNotFound 여야 함")
	}
}
