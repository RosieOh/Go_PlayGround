# 02. 타입 시스템과 인터페이스 (조합의 철학)

> 📁 실행 예제: [`examples/02-types/`](../examples/02-types/main.go) — ▶ `go run ./02-types`
>
> 목표: Go에는 **클래스도 상속도 없습니다.** 대신 **struct(구조체) + method + interface(인터페이스) + 조합**으로 모든 걸 만듭니다. OOP를 하던 사람이 가장 크게 생각을 바꿔야 하는 지점입니다. 천천히 갑니다.

---

## 0. 큰 그림 먼저 (단어 4개)

| 단어 | 한 줄 뜻 | 다른 언어에 비유하면 |
|---|---|---|
| **struct** | 데이터(필드)들의 묶음 | "속성만 있는 클래스" |
| **method** | struct에 붙는 함수 | 클래스의 메서드 (단, 클래스 밖에 씀) |
| **interface** | "이런 메서드를 가진 놈이면 OK"라는 행동 계약 | 인터페이스 (단, implements가 없음) |
| **embedding** | struct 안에 struct를 박아 기능을 빌려옴 | 상속 비슷하지만 상속 아님 (조합) |

이 4개로 Go의 모든 데이터 모델링이 이뤄집니다. 하나씩 봅니다.

---

## 1. struct — 데이터의 묶음

`struct`(스트럭트, "구조체")는 **관련된 값들을 하나로 묶는** 틀입니다.

```go
type User struct {   // "User 라는 새 타입을 만든다"
    ID   int         // 필드1: 정수
    Name string      // 필드2: 문자열
}
```

- `type User struct { ... }` = "User 라는 이름의 새 타입을 정의한다"
- 안의 `ID`, `Name` 을 **필드(field)**라고 부릅니다.

**만들고 쓰기:**
```go
u := User{ID: 1, Name: "로지"}   // 필드에 값을 채워 User 하나를 만듦
fmt.Println(u.Name)              // 점(.)으로 필드 접근 → "로지"
```

> 💡 필드 이름을 명시(`ID: 1, Name: "로지"`)하는 습관을 들이세요. 순서만으로도 만들 수 있지만, 이름을 쓰면 나중에 읽기 훨씬 좋습니다.

---

## 2. method — struct에 붙는 함수

Go에서는 함수를 **struct 바깥에** 정의하고, "이 함수는 어느 타입 소속인지"를 앞에 붙여서 연결합니다.
이 앞부분을 **리시버(receiver)**라고 합니다.

```go
//   ↓ 이 (u User) 부분이 "리시버" = 이 함수는 User 소속이다
func (u User) Greeting() string {
    return "안녕하세요, " + u.Name + "님"
}
```

- `(u User)` = "이 메서드는 User 타입에 붙는다. 함수 안에서 그 User를 `u` 라고 부르겠다"
- 호출: `u.Greeting()` → `"안녕하세요, 로지님"`

`u` 는 그냥 이름일 뿐입니다(관례상 타입 첫 글자를 소문자로). `self`, `this` 같은 거라고 보면 됩니다.

---

## 3. 값 리시버 vs 포인터 리시버 (⭐ 초보자 최대 함정)

이 개념 하나가 초보자를 가장 많이 헷갈리게 합니다. 예제로 확실히 잡습니다.

```go
func (u User) SetNameBad(name string) { u.Name = name } // ❌ 원본 안 바뀜
func (u *User) SetName(name string)   { u.Name = name } // ✅ 원본 바뀜
```

**왜 다를까?**
- `(u User)` **값 리시버**: 메서드를 부를 때 User의 **복사본**이 `u` 로 전달됩니다.
  복사본을 고쳐봐야 원본은 그대로입니다. (종이를 복사해서 낙서한 격)
- `(u *User)` **포인터 리시버**: `*User` 는 "User를 가리키는 **주소(포인터)**"입니다.
  주소를 통해 접근하니 **진짜 원본**이 바뀝니다. (원본 종이에 직접 낙서)

**예제 실행 결과로 확인:**
```
SetNameBad 후: 로지      ← 복사본만 바뀌어서 원본은 그대로
SetName 후:   새이름     ← 포인터라서 원본이 바뀜
```

> 🧭 **실전 규칙 (이것만 외우세요):**
> - 필드를 **수정하는 메서드**는 → **포인터 리시버 `*User`**
> - struct가 **크면**(복사 비용) → 포인터 리시버
> - 한 타입의 메서드들은 **값/포인터 중 하나로 통일**하세요 (섞으면 헷갈림). 보통 포인터로 통일합니다.

**포인터가 처음이라면:** "포인터 = 값이 저장된 위치(주소)"라고만 이해하면 지금은 충분합니다.
`*User`(그 타입을 가리키는 주소), `&u`(u의 주소를 얻기) 정도만 눈에 익혀두세요.

---

## 4. interface — 행동 계약 (Go의 진짜 힘)

인터페이스는 **"이런 메서드들을 가진 놈이면 뭐든 받겠다"**는 약속입니다.

```go
type Greeter interface {
    Greeting() string   // "Greeting() string 메서드를 가진 타입"이면 Greeter다
}
```

### ⭐ Go의 핵심 차이: 암묵적 구현

다른 언어라면 `class User implements Greeter` 처럼 **"나 이거 구현해요"라고 선언**해야 합니다.
Go는 그런 선언이 **없습니다.** **메서드 시그니처만 맞으면 자동으로** 그 인터페이스를 만족합니다.

```go
// User 는 Greeting() string 을 가졌다 → 자동으로 Greeter 다. 아무것도 선언 안 함!
func (u User) Greeting() string { ... }

// Robot 도 Greeting() string 을 가졌다 → 얘도 자동으로 Greeter
func (r Robot) Greeting() string { ... }
```

그래서 이 함수는 User든 Robot이든 **"Greeter이기만 하면"** 받습니다:
```go
func printGreeting(g Greeter) { fmt.Println(g.Greeting()) }

printGreeting(User{Name: "로지"})       // OK
printGreeting(Robot{Model: "GO-9000"})  // OK — 같은 함수에 다른 타입
```

### 왜 이게 강력한가

- **쓰는 쪽이 필요한 계약만 작게 정의**할 수 있습니다.
- 그래서 Go에는 **"작은 인터페이스가 좋은 인터페이스"**라는 격언이 있습니다.
  실제로 표준 라이브러리의 핵심 인터페이스 `io.Reader`, `io.Writer` 는 **메서드가 딱 1개**입니다.

---

## 5. 조합(embedding) — 상속 없이 기능 빌려오기

Go는 상속이 없습니다. 대신 struct 안에 다른 struct를 **이름 없이 박아** 기능을 가져옵니다.

```go
type Logger struct{ prefix string }
func (l Logger) Log(msg string) { fmt.Println(l.prefix, msg) }

type Server struct {
    Logger        // ← 이름 없이 박음 = "임베딩"
    Addr   string
}

s := Server{Logger: Logger{prefix: "[서버]"}, Addr: ":8080"}
s.Log("시작됨")   // Server 가 Logger 의 Log 를 그대로 사용 → [서버] 시작됨
```

상속처럼 보이지만 정확히는 **"Server가 Logger를 가진다(has-a)"**이지 **"Server는 Logger다(is-a)"가 아닙니다.**
이 미묘한 차이가 코드를 훨씬 단순하고 예측 가능하게 만듭니다.

---

## 6. 백엔드 실무에서 이게 왜 중요한가 (미리보기)

인터페이스는 **테스트와 유연한 설계의 핵심**입니다. 예를 들어 DB 접근을 인터페이스로 뽑아두면:

```go
type UserStore interface {
    GetUser(id int) (User, error)
    SaveUser(u User) error
}
```

- **실서비스**에서는 `PostgresStore`(진짜 DB) 를 꽂고,
- **테스트**에서는 `MemoryStore`(메모리 위 가짜) 를 꽂습니다.

둘 다 `UserStore` 를 만족하니, **핸들러 코드는 하나도 안 바꾸고** 구현만 갈아끼웁니다.
이 설계가 [06강](06-http-server.md), [07강](07-database.md), [08강](08-production-server.md)에서 계속 재활용됩니다. 지금 잘 익혀두세요.

---

## 7. 체크포인트

1. Go에서 어떤 타입이 인터페이스를 "구현한다"고 선언하려면 뭐라고 써야 하나요? (함정 질문)
2. struct의 필드를 **수정**하는 메서드는 값 리시버여야 하나요, 포인터 리시버여야 하나요? 왜죠?
3. "작은 인터페이스가 좋다"는 말의 이유는?
4. 임베딩은 상속인가요?

<details>
<summary>정답 보기</summary>

1. **아무것도 안 씁니다.** 메서드 시그니처가 맞으면 자동(암묵적)으로 구현됩니다. `implements` 같은 게 없습니다.
2. 포인터 리시버 `*T`. 값 리시버는 복사본을 받아 고치므로 원본이 안 바뀝니다.
3. 쓰는 쪽이 필요한 최소한의 행동만 요구하므로, 구현을 갈아끼우기 쉽고 테스트가 쉽습니다.
4. 아니요. "가지고 있다(has-a)"이지 "이다(is-a)"가 아닙니다. 조합입니다.
</details>

---

## 8. 실습 과제

1. **예제 실행:** `go run ./02-types` 를 돌려 출력을 확인하고, `SetNameBad` 와 `SetName` 의 결과가 왜 다른지 코드를 보며 설명해보세요.
2. **직접 만들기:** `Product struct { Name string; Price int }` 를 만들고, `Discount(percent int)` **포인터 리시버** 메서드로 가격을 깎아보세요. 값 리시버로 바꾸면 왜 안 되는지 실험하세요.
3. **인터페이스 확장:** `Greeter` 를 만족하는 세 번째 타입 `Cat`(야옹 인사)을 추가하고 `printGreeting` 에 넣어보세요.
4. **(도전) `UserStore` 인터페이스**와, 그걸 만족하는 `MemoryStore`(내부에 `map[int]User` 사용)를 만들어 `SaveUser`, `GetUser` 를 구현해보세요. 이건 6·7강에서 그대로 씁니다.

> 다음: [03. 동시성](03-concurrency.md)
