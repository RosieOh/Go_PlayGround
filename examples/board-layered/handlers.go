// ============================================================
// board-layered — HTTP 계층 (Handler)
// board 예제와 비교해보세요: 검증 로직이 사라지고 아주 얇아졌습니다.
// Handler 가 하는 일은 딱 3가지뿐:
//   1) 요청을 읽어(JSON 디코드/경로 파싱)
//   2) Service 를 호출하고
//   3) 결과(또는 에러)를 HTTP 상태코드로 매핑해 응답
// 비즈니스 규칙은 전혀 모릅니다. → HTTP 방식이 바뀌어도 규칙은 그대로.
// ============================================================
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type Handler struct {
	svc *BoardService // 구체 Service 에 의존 (교체가 필요한 Store 만 인터페이스로 뽑음)
}

func NewHandler(svc *BoardService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /posts", h.listPosts)
	mux.HandleFunc("POST /posts", h.createPost)
	mux.HandleFunc("GET /posts/{id}", h.getPost)
	mux.HandleFunc("PUT /posts/{id}", h.updatePost)
	mux.HandleFunc("DELETE /posts/{id}", h.deletePost)
	mux.HandleFunc("GET /posts/{id}/comments", h.listComments)
	mux.HandleFunc("POST /posts/{id}/comments", h.addComment)
}

type postReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Author  string `json:"author"`
}

type commentReq struct {
	Author  string `json:"author"`
	Content string `json:"content"`
}

func (h *Handler) listPosts(w http.ResponseWriter, r *http.Request) {
	page := atoiDefault(r.URL.Query().Get("page"), 1)
	size := atoiDefault(r.URL.Query().Get("size"), 10)
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	posts, total := h.svc.ListPosts((page-1)*size, size)
	writeJSON(w, http.StatusOK, map[string]any{"page": page, "size": size, "total": total, "posts": posts})
}

func (h *Handler) createPost(w http.ResponseWriter, r *http.Request) {
	var req postReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "잘못된 JSON")
		return
	}
	p, err := h.svc.CreatePost(req.Title, req.Content, req.Author)
	if err != nil {
		handleServiceErr(w, err) // 에러 종류에 따라 400/404/500 매핑
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *Handler) getPost(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	p, err := h.svc.GetPost(id)
	if err != nil {
		handleServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) updatePost(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req postReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "잘못된 JSON")
		return
	}
	p, err := h.svc.UpdatePost(id, req.Title, req.Content)
	if err != nil {
		handleServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) deletePost(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeletePost(id); err != nil {
		handleServiceErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listComments(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	comments, err := h.svc.ListComments(id)
	if err != nil {
		handleServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, comments)
}

func (h *Handler) addComment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req commentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "잘못된 JSON")
		return
	}
	c, err := h.svc.AddComment(id, req.Author, req.Content)
	if err != nil {
		handleServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// ---------- 공용 헬퍼 ----------

// Service 가 준 에러의 "종류"를 보고 HTTP 상태코드로 번역합니다.
// 이렇게 한 곳에 모아두면 매 핸들러가 에러 매핑을 반복하지 않아도 됩니다.
func handleServiceErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		writeErr(w, http.StatusBadRequest, err.Error()) // 400
	case errors.Is(err, ErrNotFound):
		writeErr(w, http.StatusNotFound, "리소스 없음") // 404
	default:
		writeErr(w, http.StatusInternalServerError, "서버 오류") // 500
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeErr(w, http.StatusBadRequest, "id 는 1 이상의 숫자여야 함")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}
