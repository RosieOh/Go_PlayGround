// ============================================================
// 02강 예제 — struct, method, interface, 조합(embedding)
// 실행:  examples 폴더에서  ->  go run ./02-types
// ============================================================
package main

import "fmt"

// ------------------------------------------------------------
// (1) struct = 데이터의 묶음. 다른 언어의 "속성만 있는 클래스"라고 생각하세요.
//     User 는 ID(정수)와 Name(문자열) 두 필드를 가집니다.
// ------------------------------------------------------------
type User struct {
	ID   int
	Name string
}

// ------------------------------------------------------------
// (2) method = struct 에 "붙는" 함수.
//     func 와 함수 이름 사이의 (u User) 를 "리시버(receiver)"라고 합니다.
//     "이 함수는 User 에 소속된다"는 뜻이며, 함수 안에서 u.Name 처럼 필드에 접근합니다.
// ------------------------------------------------------------
func (u User) Greeting() string {
	return "안녕하세요, " + u.Name + "님"
}

// ------------------------------------------------------------
// (3) 값 리시버 vs 포인터 리시버 — 매우 중요!
//     아래 SetNameBad 는 값 리시버(u User) 라서 "복사본"을 받습니다.
//     복사본의 Name 을 바꿔도 원본은 안 바뀝니다.  ❌
// ------------------------------------------------------------
func (u User) SetNameBad(name string) {
	u.Name = name // 복사본만 바뀜 → 호출한 쪽의 원본은 그대로
}

//     아래 SetName 은 포인터 리시버(u *User) 라서 "원본을 가리키는 주소"를 받습니다.
//     그래서 진짜 원본이 바뀝니다.  ✅   (수정하는 메서드는 포인터 리시버로!)
func (u *User) SetName(name string) {
	u.Name = name // 원본이 바뀜
}

// ------------------------------------------------------------
// (4) interface = "이런 메서드를 가진 놈이면 뭐든 OK"라는 행동 계약.
//     Greeter 는 "Greeting() string 메서드를 가진 모든 타입"을 의미합니다.
//     ❗ User 는 위에서 Greeting() 을 정의했으므로, 아무 선언 없이도 자동으로 Greeter 를 만족합니다.
//        (이것이 Go의 "암묵적 인터페이스 구현" — implements 같은 키워드가 필요 없음)
// ------------------------------------------------------------
type Greeter interface {
	Greeting() string
}

// 이 함수는 "Greeter 이기만 하면" 무엇이든 받습니다. User 인지 뭔지는 몰라도 됩니다.
func printGreeting(g Greeter) {
	fmt.Println(g.Greeting())
}

// 같은 Greeter 를 만족하는 또 다른 타입 — Robot.
type Robot struct{ Model string }

func (r Robot) Greeting() string {
	return "삐빕. 나는 " + r.Model + " 로봇이다."
}

// ------------------------------------------------------------
// (5) 조합(embedding) = struct 안에 다른 struct 를 "이름 없이" 박기.
//     상속이 아니라 "가지고 있다(has-a)"입니다. Logger 의 메서드를 Server 가 그대로 씁니다.
// ------------------------------------------------------------
type Logger struct{ prefix string }

func (l Logger) Log(msg string) {
	fmt.Println(l.prefix, msg)
}

type Server struct {
	Logger // ← 필드 이름 없이 박음 = 임베딩
	Addr   string
}

func main() {
	// --- struct 만들기 ---
	// User{...} 로 값을 채워 만듭니다. 필드 이름을 명시하는 게 읽기 좋습니다.
	u := User{ID: 1, Name: "로지"}
	fmt.Println(u.Greeting()) // 안녕하세요, 로지님

	// --- 값 vs 포인터 리시버 차이 눈으로 보기 ---
	u.SetNameBad("바뀔까?")
	fmt.Println("SetNameBad 후:", u.Name) // 여전히 "로지" (복사본만 바뀌었음)

	u.SetName("새이름")
	fmt.Println("SetName 후:", u.Name) // "새이름" (원본이 바뀜)

	// --- interface: 서로 다른 타입을 같은 함수에 넣기 ---
	printGreeting(u)                       // User 도 Greeter
	printGreeting(Robot{Model: "GO-9000"}) // Robot 도 Greeter

	// --- 조합(embedding) ---
	s := Server{
		Logger: Logger{prefix: "[서버]"},
		Addr:   ":8080",
	}
	s.Log("시작됨 " + s.Addr) // Server 가 Logger 의 Log 를 그대로 사용 → [서버] 시작됨 :8080
}
