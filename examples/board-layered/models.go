// ============================================================
// board-layered — 계층형(layered) 아키텍처 버전 게시판
// (models.go, store.go 는 board 예제와 동일합니다 — 저장 계층은 그대로 재사용)
//
// 계층 구조:
//   Handler(HTTP만)  →  Service(비즈니스 규칙)  →  Store(저장만)
// board 예제와 비교하며 "언제 계층을 나누는지" 감을 잡는 게 목적입니다.
// ============================================================
package main

import "time"

type Post struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Comment struct {
	ID        int64     `json:"id"`
	PostID    int64     `json:"post_id"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
