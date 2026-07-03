// ============================================================
// board-layered — 비즈니스 로직 계층 (Service)  ★ 이 파일이 board 예제와의 핵심 차이 ★
//
// board 예제에서는 검증 같은 로직이 handlers.go 에 섞여 있었습니다.
// 여기서는 "비즈니스 규칙"을 Service 로 끌어냅니다:
//   - 입력 검증 (제목/작성자 필수)
//   - 금칙어 필터 (도메인 규칙)
//   - 감사 로그 (누가 뭘 했는지 기록 — 비즈니스 관심사)
//
// Service 는 Store 인터페이스에만 의존하고, HTTP(요청/응답)는 전혀 모릅니다.
// → 그래서 나중에 gRPC/CLI/배치에서도 같은 Service 를 그대로 재사용할 수 있습니다.
// ============================================================
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// 비즈니스 규칙 위반을 나타내는 에러. Handler 는 이걸 보고 HTTP 400 으로 매핑합니다(04강).
var ErrValidation = errors.New("검증 실패")

// 데모용 금칙어 목록 (실무라면 설정/DB에서 로드)
var forbiddenWords = []string{"금칙어", "spam"}

type BoardService struct {
	store  Store
	logger *slog.Logger
}

func NewBoardService(store Store, logger *slog.Logger) *BoardService {
	return &BoardService{store: store, logger: logger}
}

// ---------- 쓰기: 비즈니스 규칙 적용 ----------

func (svc *BoardService) CreatePost(title, content, author string) (Post, error) {
	if err := validatePost(title, author); err != nil {
		return Post{}, err
	}
	if w := findForbidden(title + " " + content); w != "" {
		return Post{}, fmt.Errorf("%w: 금칙어 '%s' 포함", ErrValidation, w)
	}

	p := svc.store.CreatePost(title, content, author)
	svc.logger.Info("게시글 생성", "id", p.ID, "author", author) // 감사 로그
	return p, nil
}

func (svc *BoardService) UpdatePost(id int64, title, content string) (Post, error) {
	if err := validatePostTitle(title); err != nil {
		return Post{}, err
	}
	if w := findForbidden(title + " " + content); w != "" {
		return Post{}, fmt.Errorf("%w: 금칙어 '%s' 포함", ErrValidation, w)
	}
	return svc.store.UpdatePost(id, title, content) // ErrNotFound 는 그대로 위로
}

func (svc *BoardService) DeletePost(id int64) error {
	if err := svc.store.DeletePost(id); err != nil {
		return err
	}
	svc.logger.Info("게시글 삭제", "id", id) // 감사 로그
	return nil
}

func (svc *BoardService) AddComment(postID int64, author, content string) (Comment, error) {
	if strings.TrimSpace(author) == "" {
		return Comment{}, fmt.Errorf("%w: author 필수", ErrValidation)
	}
	if strings.TrimSpace(content) == "" {
		return Comment{}, fmt.Errorf("%w: content 필수", ErrValidation)
	}
	if w := findForbidden(content); w != "" {
		return Comment{}, fmt.Errorf("%w: 금칙어 '%s' 포함", ErrValidation, w)
	}
	return svc.store.AddComment(postID, author, content)
}

// ---------- 읽기: 규칙이 없으면 그대로 위임 ----------
// (규칙이 없다고 계층을 건너뛰지 않습니다. Handler 는 항상 Service 만 봅니다 — 일관성)

func (svc *BoardService) GetPost(id int64) (Post, error) {
	return svc.store.GetPost(id)
}

func (svc *BoardService) ListPosts(offset, limit int) ([]Post, int) {
	return svc.store.ListPosts(offset, limit)
}

func (svc *BoardService) ListComments(postID int64) ([]Comment, error) {
	return svc.store.ListComments(postID)
}

// ---------- 내부 헬퍼 (순수 함수라 테스트하기 쉬움) ----------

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

// 금칙어가 있으면 그 단어를, 없으면 빈 문자열을 반환.
func findForbidden(text string) string {
	lower := strings.ToLower(text)
	for _, w := range forbiddenWords {
		if strings.Contains(lower, strings.ToLower(w)) {
			return w
		}
	}
	return ""
}
