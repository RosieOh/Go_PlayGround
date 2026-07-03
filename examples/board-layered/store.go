// ============================================================
// board-layered — 저장 계층 (Repository)
// 이 계층은 "저장/조회"만 합니다. 비즈니스 규칙(검증 등)은 여기 두지 않습니다.
// board 예제의 store.go 와 동일합니다.
// ============================================================
package main

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrNotFound = errors.New("찾을 수 없음")

// Store = 저장소 인터페이스. Service 는 이 인터페이스에만 의존합니다.
// → 나중에 PostgresStore 로 교체해도 Service/Handler 는 안 바뀝니다.
type Store interface {
	CreatePost(title, content, author string) Post
	GetPost(id int64) (Post, error)
	ListPosts(offset, limit int) (posts []Post, total int)
	UpdatePost(id int64, title, content string) (Post, error)
	DeletePost(id int64) error

	AddComment(postID int64, author, content string) (Comment, error)
	ListComments(postID int64) ([]Comment, error)
}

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

func (s *MemoryStore) CreatePost(title, content, author string) Post {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	p := Post{ID: s.nextPostID, Title: title, Content: content, Author: author, CreatedAt: now, UpdatedAt: now}
	s.posts[p.ID] = p
	s.nextPostID++
	return p
}

func (s *MemoryStore) GetPost(id int64) (Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.posts[id]
	if !ok {
		return Post{}, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPosts(offset, limit int) ([]Post, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]Post, 0, len(s.posts))
	for _, p := range s.posts {
		all = append(all, p)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := len(all)
	if offset >= total {
		return []Post{}, total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total
}

func (s *MemoryStore) UpdatePost(id int64, title, content string) (Post, error) {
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

func (s *MemoryStore) DeletePost(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.posts[id]; !ok {
		return ErrNotFound
	}
	delete(s.posts, id)
	delete(s.comments, id)
	return nil
}

func (s *MemoryStore) AddComment(postID int64, author, content string) (Comment, error) {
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

func (s *MemoryStore) ListComments(postID int64) ([]Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.posts[postID]; !ok {
		return nil, ErrNotFound
	}
	out := make([]Comment, len(s.comments[postID]))
	copy(out, s.comments[postID])
	return out, nil
}
