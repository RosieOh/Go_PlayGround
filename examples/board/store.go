// ============================================================
// 게시판 백엔드 예제 — 저장소
//   Store       : "저장소가 할 수 있는 일"을 정의한 인터페이스 (02강)
//   MemoryStore : 그 인터페이스를 메모리(map)로 구현한 것
// 나중에 07강처럼 PostgresStore 를 만들어 끼우면, 핸들러는 하나도 안 바꿔도 됩니다.
// ============================================================
package main

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// 저장소 어디서나 쓰는 "없음" 에러 (04강: errors.Is 로 판별 → HTTP 404 매핑)
var ErrNotFound = errors.New("찾을 수 없음")

// Store = 게시판 저장소의 행동 계약. 핸들러는 이 인터페이스에만 의존합니다.
type Store interface {
	CreatePost(title, content, author string) Post
	GetPost(id int64) (Post, error)
	ListPosts(offset, limit int) (posts []Post, total int) // 페이지 목록 + 전체 개수
	UpdatePost(id int64, title, content string) (Post, error)
	DeletePost(id int64) error

	AddComment(postID int64, author, content string) (Comment, error)
	ListComments(postID int64) ([]Comment, error)
}

// MemoryStore = 인메모리 구현. 여러 요청(goroutine)이 동시에 접근하므로 mutex 로 보호(03강).
type MemoryStore struct {
	mu            sync.Mutex
	posts         map[int64]Post
	comments      map[int64][]Comment // key: postID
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

// 컴파일 타임 확인: *MemoryStore 가 정말 Store 를 만족하는지 검사.
// (만족 안 하면 여기서 컴파일 에러 → 실수를 빨리 잡음. Go의 흔한 관용구)
var _ Store = (*MemoryStore)(nil)

func (s *MemoryStore) CreatePost(title, content, author string) Post {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	p := Post{
		ID:        s.nextPostID,
		Title:     title,
		Content:   content,
		Author:    author,
		CreatedAt: now,
		UpdatedAt: now,
	}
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

// ListPosts: 최신 글(ID 큰 순)부터 offset~limit 만큼 잘라서 반환 + 전체 개수도 반환.
func (s *MemoryStore) ListPosts(offset, limit int) ([]Post, int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	all := make([]Post, 0, len(s.posts))
	for _, p := range s.posts {
		all = append(all, p)
	}
	// map 은 순서가 없으므로 정렬해줍니다. 최신순(ID 내림차순).
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })

	total := len(all)
	if offset >= total {
		return []Post{}, total // 범위를 벗어나면 빈 목록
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
	delete(s.comments, id) // 글을 지우면 딸린 댓글도 정리
	return nil
}

func (s *MemoryStore) AddComment(postID int64, author, content string) (Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.posts[postID]; !ok {
		return Comment{}, ErrNotFound // 없는 글엔 댓글 못 담
	}
	c := Comment{
		ID:        s.nextCommentID,
		PostID:    postID,
		Author:    author,
		Content:   content,
		CreatedAt: time.Now(),
	}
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
	// 내부 슬라이스를 그대로 주면 바깥에서 변경될 수 있으니 복사본을 반환.
	out := make([]Comment, len(s.comments[postID]))
	copy(out, s.comments[postID])
	return out, nil
}
