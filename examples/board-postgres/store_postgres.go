// ============================================================
// board-postgres — Postgres 구현 (★ 새로 추가된 부분)
// MemoryStore 와 "똑같은 Store 인터페이스"를 구현합니다.
// 그래서 main 에서 둘 중 무엇을 쓸지만 고르면 됩니다. Service/Handler 는 이 파일의 존재조차 모릅니다.
// (database/sql + pgx 는 07강 참고)
// ============================================================
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // 드라이버 등록(부수효과 import)
)

type PostgresStore struct {
	db *sql.DB
}

// dsn 예: postgres://postgres:secret@localhost:5432/postgres
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", dsn) // 커넥션 "풀" 준비 (07강)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	if err := db.PingContext(ctx); err != nil { // 실제 연결 확인
		return nil, fmt.Errorf("DB 연결 실패: %w", err)
	}
	return &PostgresStore{db: db}, nil
}

// 컴파일 타임 확인: PostgresStore 도 Store 를 만족하는가?
var _ Store = (*PostgresStore)(nil)

const postCols = "id, title, content, author, created_at, updated_at"

func (s *PostgresStore) CreatePost(ctx context.Context, title, content, author string) (Post, error) {
	var p Post
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO posts(title, content, author) VALUES($1, $2, $3)
		 RETURNING `+postCols,
		title, content, author,
	).Scan(&p.ID, &p.Title, &p.Content, &p.Author, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return Post{}, fmt.Errorf("CreatePost: %w", err)
	}
	return p, nil
}

func (s *PostgresStore) GetPost(ctx context.Context, id int64) (Post, error) {
	var p Post
	err := s.db.QueryRowContext(ctx,
		`SELECT `+postCols+` FROM posts WHERE id = $1`, id,
	).Scan(&p.ID, &p.Title, &p.Content, &p.Author, &p.CreatedAt, &p.UpdatedAt)

	// ★ 핵심: DB의 "행 없음"을 우리 도메인 에러 ErrNotFound 로 번역.
	//    이렇게 하면 Service/Handler 의 errors.Is(err, ErrNotFound) 코드가 그대로 동작합니다.
	if errors.Is(err, sql.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, err
	}
	return p, nil
}

func (s *PostgresStore) ListPosts(ctx context.Context, offset, limit int) ([]Post, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM posts`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT `+postCols+` FROM posts ORDER BY id DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	posts := make([]Post, 0)
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.Author, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		posts = append(posts, p)
	}
	return posts, total, rows.Err()
}

func (s *PostgresStore) UpdatePost(ctx context.Context, id int64, title, content string) (Post, error) {
	var p Post
	err := s.db.QueryRowContext(ctx,
		`UPDATE posts SET title = $1, content = $2, updated_at = now() WHERE id = $3
		 RETURNING `+postCols,
		title, content, id,
	).Scan(&p.ID, &p.Title, &p.Content, &p.Author, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, err
	}
	return p, nil
}

func (s *PostgresStore) DeletePost(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM posts WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 { // 지워진 행이 0개면 애초에 없던 글
		return ErrNotFound
	}
	return nil // 댓글은 스키마의 ON DELETE CASCADE 로 함께 삭제됨
}

func (s *PostgresStore) AddComment(ctx context.Context, postID int64, author, content string) (Comment, error) {
	// 게시글 존재 확인 (없으면 ErrNotFound). MemoryStore 와 동작을 일치시킴.
	if _, err := s.GetPost(ctx, postID); err != nil {
		return Comment{}, err
	}
	var c Comment
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO comments(post_id, author, content) VALUES($1, $2, $3)
		 RETURNING id, post_id, author, content, created_at`,
		postID, author, content,
	).Scan(&c.ID, &c.PostID, &c.Author, &c.Content, &c.CreatedAt)
	if err != nil {
		return Comment{}, fmt.Errorf("AddComment: %w", err)
	}
	return c, nil
}

func (s *PostgresStore) ListComments(ctx context.Context, postID int64) ([]Comment, error) {
	if _, err := s.GetPost(ctx, postID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, post_id, author, content, created_at FROM comments WHERE post_id = $1 ORDER BY id`,
		postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Comment, 0)
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.Author, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Close 는 앱 종료 시 커넥션 풀을 정리합니다.
func (s *PostgresStore) Close() error { return s.db.Close() }
