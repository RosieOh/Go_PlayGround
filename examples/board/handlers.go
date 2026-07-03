// ============================================================
// 게시판 백엔드 예제 — HTTP 핸들러
// 각 핸들러는 "요청을 읽고 → 저장소를 호출하고 → JSON으로 응답"합니다.
// Handler 는 Store 인터페이스에만 의존합니다(구체적 DB를 몰라도 됨 → 08강 의존성 주입).
// ============================================================
package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	store  Store
	logger *slog.Logger
}

func NewHandler(store Store, logger *slog.Logger) *Handler {
	return &Handler{store: store, logger: logger}
}

// 라우팅 등록 (Go 1.22+ 메서드+경로 패턴)
func (h *Handler) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /posts", h.listPosts)
	mux.HandleFunc("POST /posts", h.createPost)
	mux.HandleFunc("GET /posts/{id}", h.getPost)
	mux.HandleFunc("PUT /posts/{id}", h.updatePost)
	mux.HandleFunc("DELETE /posts/{id}", h.deletePost)
	mux.HandleFunc("GET /posts/{id}/comments", h.listComments)
	mux.HandleFunc("POST /posts/{id}/comments", h.addComment)
}

// ---------- 요청 본문 타입 + 검증 ----------

type postReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Author  string `json:"author"`
}

func (r postReq) validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title 은 비어있을 수 없음")
	}
	if strings.TrimSpace(r.Author) == "" {
		return errors.New("author 는 비어있을 수 없음")
	}
	return nil
}

type commentReq struct {
	Author  string `json:"author"`
	Content string `json:"content"`
}

func (r commentReq) validate() error {
	if strings.TrimSpace(r.Author) == "" {
		return errors.New("author 는 비어있을 수 없음")
	}
	if strings.TrimSpace(r.Content) == "" {
		return errors.New("content 는 비어있을 수 없음")
	}
	return nil
}

// ---------- 게시글 핸들러 ----------

// GET /posts?page=1&size=10
func (h *Handler) listPosts(w http.ResponseWriter, r *http.Request) {
	page := atoiDefault(r.URL.Query().Get("page"), 1)
	size := atoiDefault(r.URL.Query().Get("size"), 10)
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 { // 과도한 요청 방지
		size = 10
	}
	offset := (page - 1) * size

	posts, total := h.store.ListPosts(offset, size)
	writeJSON(w, http.StatusOK, map[string]any{
		"page":  page,
		"size":  size,
		"total": total,
		"posts": posts,
	})
}

// POST /posts
func (h *Handler) createPost(w http.ResponseWriter, r *http.Request) {
	var req postReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "잘못된 JSON")
		return
	}
	if err := req.validate(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	p := h.store.CreatePost(req.Title, req.Content, req.Author)
	h.logger.Info("게시글 생성", "id", p.ID, "author", p.Author)
	writeJSON(w, http.StatusCreated, p)
}

// GET /posts/{id}
func (h *Handler) getPost(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	p, err := h.store.GetPost(id)
	if errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "게시글 없음")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// PUT /posts/{id}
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
	if err := req.validate(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := h.store.UpdatePost(id, req.Title, req.Content)
	if errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "게시글 없음")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// DELETE /posts/{id}
func (h *Handler) deletePost(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.store.DeletePost(id); errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "게시글 없음")
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: 본문 없이 성공
}

// ---------- 댓글 핸들러 ----------

// GET /posts/{id}/comments
func (h *Handler) listComments(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	comments, err := h.store.ListComments(id)
	if errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "게시글 없음")
		return
	}
	writeJSON(w, http.StatusOK, comments)
}

// POST /posts/{id}/comments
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
	if err := req.validate(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := h.store.AddComment(id, req.Author, req.Content)
	if errors.Is(err, ErrNotFound) {
		writeErr(w, http.StatusNotFound, "게시글 없음")
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// ---------- 공용 헬퍼 ----------

// 경로의 {id} 를 숫자로 변환. 실패하면 400 응답 후 false 반환.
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
