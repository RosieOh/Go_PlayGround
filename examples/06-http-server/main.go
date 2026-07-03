// ============================================================
// 06강 예제 — net/http 로 만든 최소 REST API (표준 라이브러리만 사용!)
// 실행:  examples 폴더에서  ->  go run ./06-http-server
// 그다음 브라우저나 다른 터미널에서:
//   curl http://localhost:8080/users/1
//   curl -X POST http://localhost:8080/users -d "{\"name\":\"로지\"}"
//   curl http://localhost:8080/users
// 종료: 터미널에서 Ctrl+C
// ============================================================
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// ------------------------------------------------------------
// 데이터 모델. `json:"..."` 태그는 JSON으로 나갈 때의 필드 이름을 지정합니다.
// ❗ 대문자로 시작하는 필드만 JSON으로 나갑니다 (Go의 가시성 규칙: 대문자=공개).
// ------------------------------------------------------------
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ------------------------------------------------------------
// 아주 단순한 인메모리 저장소. 실무에선 여기가 DB가 됩니다(07강).
// map 을 여러 요청(goroutine)이 동시에 건드리므로 mutex 로 보호합니다(03강).
// ------------------------------------------------------------
type store struct {
	mu     sync.Mutex
	users  map[int]User
	nextID int
}

func newStore() *store {
	return &store{users: make(map[int]User), nextID: 1}
}

func (s *store) save(name string) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := User{ID: s.nextID, Name: name}
	s.users[u.ID] = u
	s.nextID++
	return u
}

func (s *store) get(id int) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	return u, ok
}

func (s *store) list() []User {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, u)
	}
	return out
}

// ------------------------------------------------------------
// 미들웨어 = "핸들러를 받아 핸들러를 반환하는 함수".
// 여기선 모든 요청의 메서드/경로/처리시간을 로그로 남깁니다.
// ------------------------------------------------------------
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r) // 실제 핸들러 실행
		log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	db := newStore()
	db.save("초기유저") // 시작할 때 하나 넣어둠 (id=1)

	mux := http.NewServeMux() // 라우터

	// GET /users/{id} — 경로에서 id 를 뽑아 조회 (Go 1.22+ 경로 변수)
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		var id int
		// r.PathValue("id") 는 문자열 → 숫자로 변환
		if _, err := fmt.Sscanf(r.PathValue("id"), "%d", &id); err != nil {
			http.Error(w, "id 는 숫자여야 함", http.StatusBadRequest) // 400
			return
		}
		u, ok := db.get(id)
		if !ok {
			http.Error(w, "유저 없음", http.StatusNotFound) // 404
			return
		}
		writeJSON(w, http.StatusOK, u)
	})

	// GET /users — 전체 목록
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, db.list())
	})

	// POST /users — 새 유저 생성. 요청 본문(JSON)을 읽어 저장.
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var in User
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil { // JSON → 구조체
			http.Error(w, "잘못된 JSON", http.StatusBadRequest)
			return
		}
		created := db.save(in.Name)
		writeJSON(w, http.StatusCreated, created) // 201
	})

	// 미들웨어로 라우터 전체를 감쌉니다.
	handler := logging(mux)

	log.Println("서버 시작: http://localhost:8080  (종료: Ctrl+C)")
	// ListenAndServe 는 서버를 켜고 여기서 계속 대기합니다(블로킹).
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}

// 구조체를 JSON 으로 응답하는 헬퍼. 상태 코드도 함께 설정합니다.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // 구조체 → JSON 스트림
}
