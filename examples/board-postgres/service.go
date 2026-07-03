// ============================================================
// board-postgres — 비즈니스 로직 계층 (Service)
// board-layered 의 service.go 와 "규칙 자체"는 동일합니다.
// 유일한 차이: 각 메서드가 ctx 를 받아 store 로 그대로 흘려보냅니다(취소/타임아웃 전파).
// 이 파일은 MemoryStore 인지 PostgresStore 인지 전혀 모릅니다.
// ============================================================
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

var ErrValidation = errors.New("검증 실패")

var forbiddenWords = []string{"금칙어", "spam"}

type BoardService struct {
	store  Store
	logger *slog.Logger
}

func NewBoardService(store Store, logger *slog.Logger) *BoardService {
	return &BoardService{store: store, logger: logger}
}

func (svc *BoardService) CreatePost(ctx context.Context, title, content, author string) (Post, error) {
	if err := validatePost(title, author); err != nil {
		return Post{}, err
	}
	if w := findForbidden(title + " " + content); w != "" {
		return Post{}, fmt.Errorf("%w: 금칙어 '%s' 포함", ErrValidation, w)
	}
	p, err := svc.store.CreatePost(ctx, title, content, author)
	if err != nil {
		return Post{}, err
	}
	svc.logger.Info("게시글 생성", "id", p.ID, "author", author)
	return p, nil
}

func (svc *BoardService) UpdatePost(ctx context.Context, id int64, title, content string) (Post, error) {
	if err := validatePostTitle(title); err != nil {
		return Post{}, err
	}
	if w := findForbidden(title + " " + content); w != "" {
		return Post{}, fmt.Errorf("%w: 금칙어 '%s' 포함", ErrValidation, w)
	}
	return svc.store.UpdatePost(ctx, id, title, content)
}

func (svc *BoardService) DeletePost(ctx context.Context, id int64) error {
	if err := svc.store.DeletePost(ctx, id); err != nil {
		return err
	}
	svc.logger.Info("게시글 삭제", "id", id)
	return nil
}

func (svc *BoardService) AddComment(ctx context.Context, postID int64, author, content string) (Comment, error) {
	if strings.TrimSpace(author) == "" {
		return Comment{}, fmt.Errorf("%w: author 필수", ErrValidation)
	}
	if strings.TrimSpace(content) == "" {
		return Comment{}, fmt.Errorf("%w: content 필수", ErrValidation)
	}
	if w := findForbidden(content); w != "" {
		return Comment{}, fmt.Errorf("%w: 금칙어 '%s' 포함", ErrValidation, w)
	}
	return svc.store.AddComment(ctx, postID, author, content)
}

func (svc *BoardService) GetPost(ctx context.Context, id int64) (Post, error) {
	return svc.store.GetPost(ctx, id)
}

func (svc *BoardService) ListPosts(ctx context.Context, offset, limit int) ([]Post, int, error) {
	return svc.store.ListPosts(ctx, offset, limit)
}

func (svc *BoardService) ListComments(ctx context.Context, postID int64) ([]Comment, error) {
	return svc.store.ListComments(ctx, postID)
}

// ---------- 내부 헬퍼 ----------

func validatePost(title, author string) error {
	if err := validatePostTitle(title); err != nil {
		return err
	}
	if strings.TrimSpace(author) == "" {
		return fmt.Errorf("%w: author 필수", ErrValidation)
	}
	return nil
}

func validatePostTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: title 필수", ErrValidation)
	}
	return nil
}

func findForbidden(text string) string {
	lower := strings.ToLower(text)
	for _, w := range forbiddenWords {
		if strings.Contains(lower, strings.ToLower(w)) {
			return w
		}
	}
	return ""
}
