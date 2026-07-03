// ============================================================
// 게시판 백엔드 예제 — 데이터 모델
// 파일을 역할별로 나눴습니다: models(데이터) / store(저장) / handlers(HTTP) / main(조립)
// 모두 같은 package main 입니다.
// ============================================================
package main

import "time"

// Post = 게시글 하나.
// `json:"..."` 태그는 JSON으로 나갈 때의 필드 이름입니다(06강).
// 대문자로 시작하는 필드만 JSON으로 나갑니다.
type Post struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Comment = 댓글 하나. 어느 게시글(PostID)에 달렸는지 가집니다.
type Comment struct {
	ID        int64     `json:"id"`
	PostID    int64     `json:"post_id"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
