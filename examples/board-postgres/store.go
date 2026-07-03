// ============================================================
// board-postgres — 저장소 인터페이스 + 인메모리 구현
//
// ★ board-layered 와의 유일한 차이: 인터페이스를 "DB에 맞게" 설계했습니다.
//   - 모든 메서드가 context.Context 를 첫 인자로 받음 (취소/타임아웃 전파, 04·07강)
//   - 모든 메서드가 error 를 반환 (DB 호출은 실패할 수 있으므로)
//
// 이렇게 DB를 감당할 수 있게 인터페이스를 만들어두면,
// 인메모리 구현도 같은 모양으로 맞추기만 하면 됩니다(에러는 거의 nil).
// → 그 결과 메모리 ↔ Postgres 전환이 main 의 한 줄로 끝나고 Service/Handler 는 안 바뀝니다.
// ============================================================
package main

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrNotFound = errors.New("찾을 수 없음")

// DB-ready 저장소 계약. MemoryStore 와 PostgresStore 둘 다 이걸 구현합니다.
type Store interface {
	CreatePost(ctx context.Context, title, content, author string) (Post, error)
	GetPost(ctx context.Context, id int64) (Post, error)
	ListPosts(ctx context.Context, offset, limit int) (posts []Post, total int, err error)
	UpdatePost(ctx context.Context, id int64, title, content string) (Post, error)
	DeletePost(ctx context.Context, id int64) error

	AddComment(ctx context.Context, postID int64, author, content string) (Comment, error)
	ListComments(ctx context.Context, postID int64) ([]Comment, error)
}

// ---------- 인메모리 구현 (ctx 는 무시, 에러는 NotFound 외엔 nil) ----------

type MemoryStore struct {
	mu            sync.Mutex
	posts         map[int64]Post
	comments      map[int64][]Comment
	nextPostID    int64
	nextCommentID int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		posts:         make(map[int64]Post),
		comments:      make(map[int64][]Comment),
		nextPostID:    1,
		nextCommentID: 1,
	}
}

var _ Store = (*MemoryStore)(nil)

func (s *MemoryStore) CreatePost(_ context.Context, title, content, author string) (Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	p := Post{ID: s.nextPostID, Title: title, Content: content, Author: author, CreatedAt: now, UpdatedAt: now}
	s.posts[p.ID] = p
	s.nextPostID++
	return p, nil
}

func (s *MemoryStore) GetPost(_ context.Context, id int64) (Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.posts[id]
	if !ok {
		return Post{}, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPosts(_ context.Context, offset, limit int) ([]Post, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]Post, 0, len(s.posts))
	for _, p := range s.posts {
		all = append(all, p)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := len(all)
	if offset >= total {
		return []Post{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (s *MemoryStore) UpdatePost(_ context.Context, id int64, title, content string) (Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.posts[id]
	if !ok {
		return Post{}, ErrNotFound
	}
	p.Title = title
	p.Content = content
	p.UpdatedAt = time.Now()
	s.posts[id] = p
	return p, nil
}

func (s *MemoryStore) DeletePost(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.posts[id]; !ok {
		return ErrNotFound
	}
	delete(s.posts, id)
	delete(s.comments, id)
	return nil
}

func (s *MemoryStore) AddComment(_ context.Context, postID int64, author, content string) (Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.posts[postID]; !ok {
		return Comment{}, ErrNotFound
	}
	c := Comment{ID: s.nextCommentID, PostID: postID, Author: author, Content: content, CreatedAt: time.Now()}
	s.comments[postID] = append(s.comments[postID], c)
	s.nextCommentID++
	return c, nil
}

func (s *MemoryStore) ListComments(_ context.Context, postID int64) ([]Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.posts[postID]; !ok {
		return nil, ErrNotFound
	}
	out := make([]Comment, len(s.comments[postID]))
	copy(out, s.comments[postID])
	return out, nil
}
