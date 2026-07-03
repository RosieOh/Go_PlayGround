# 04. 에러 처리와 context

> 📁 실행 예제: [`examples/04-errors/`](../examples/04-errors/main.go) — ▶ `go run ./04-errors`
>
> 목표: Go의 정체성인 **"에러를 값으로 다루는 법"**을 제대로 익히고, 서버 코드의 필수품인 **`context`**(취소/타임아웃 전파)를 이해합니다.

---

# Part 1. 에러 처리

## 1. 개념: 에러는 특별한 게 아니라 그냥 "값"이다

[01강](01-go-mindset.md)에서 봤듯 Go엔 예외(`try/catch`)가 없습니다. 함수가 **결과와 에러를 함께 반환**합니다.

놀라운 사실: `error` 는 특별한 키워드가 아니라 **인터페이스 하나**입니다.

```go
type error interface {
    Error() string     // 이 메서드만 있으면 무엇이든 "에러"가 될 수 있다
}
```

즉 [02강](02-types-and-interfaces.md)에서 배운 인터페이스 그대로입니다. `Error() string` 을 가진 타입이면 에러입니다.

## 2. 기본 패턴 — (결과, 에러) 반환

```go
func divide(a, b int) (int, error) {   // 반환값이 2개: 결과 + 에러
    if b == 0 {
        return 0, errors.New("0으로 나눌 수 없음")  // 실패: 에러를 채워 반환
    }
    return a / b, nil                   // 성공: 에러 자리에 nil
}

// 부르는 쪽
result, err := divide(10, 0)
if err != nil {          // 항상 에러부터 확인!
    fmt.Println("에러:", err)
    return
}
fmt.Println(result)      // 여기 오면 err 는 nil, 안전하게 result 사용
```

- `errors.New("...")` : 간단한 에러 값을 만드는 가장 기본적인 방법.
- **`_` (밑줄):** 반환값을 안 쓸 때 씁니다. `_, err := divide(...)` = "결과는 버리고 에러만 본다".

## 3. 에러에 문맥을 덧붙이기 — 래핑(`%w`)

에러가 여러 함수를 거쳐 위로 올라갈 때, **"어디서, 왜"** 났는지 문맥을 붙여야 디버깅이 됩니다.
`fmt.Errorf` 와 **`%w`** 를 쓰면 원래 에러를 **감싸면서(wrap)** 문맥을 덧붙입니다.

```go
var ErrNotFound = errors.New("찾을 수 없음")   // 미리 정의한 에러(센티넬 에러)

func findUser(id int) error {
    if id != 1 {
        // %w 자리에 원본 에러를 감싸 넣고, id 문맥도 추가
        return fmt.Errorf("유저 조회 실패(id=%d): %w", id, ErrNotFound)
    }
    return nil
}
// 결과 메시지: "유저 조회 실패(id=99): 찾을 수 없음"
```

- `%w` 는 "wrap"의 w. **원본 에러를 안에 보존**하면서 겉에 설명을 씌웁니다.
- (`%v` 를 쓰면 메시지 문자열만 합쳐지고 원본이 보존되지 않습니다. **원본 보존이 필요하면 `%w`**.)

## 4. 특정 에러인지 확인 — `errors.Is` / `errors.As`

래핑을 했으면, 겉껍질을 뚫고 **안에 무슨 에러가 있는지** 확인할 수 있어야겠죠.

**`errors.Is`** — "이 에러가 (감싸진 것 포함) 특정 에러인가?"
```go
if errors.Is(err, ErrNotFound) {
    // 껍질이 여러 겹이어도 안까지 뒤져서 ErrNotFound 를 찾아냄
    // 여기서 HTTP 404 로 매핑하는 식
}
```

**`errors.As`** — "이 에러를 특정 타입으로 꺼낼 수 있나?" (커스텀 에러의 필드를 쓰고 싶을 때)
```go
var ve *ValidationError
if errors.As(err, &ve) {
    fmt.Println(ve.Field)   // 꺼낸 뒤 그 안의 정보 사용
}
```

> ⚠️ **왜 `==` 를 안 쓰나?** 에러가 래핑돼 있으면 `err == ErrNotFound` 는 false가 됩니다(껍질이 달라서).
> 래핑을 뚫고 비교하려면 반드시 `errors.Is` / `errors.As` 를 씁니다.

## 5. 커스텀 에러 타입 — 에러에 정보 담기

에러에 추가 데이터(어떤 필드가 틀렸는지 등)를 담고 싶으면 struct로 만듭니다.
`Error() string` 메서드만 붙이면 됩니다 (인터페이스 만족).

```go
type ValidationError struct {
    Field string
    Msg   string
}
func (e *ValidationError) Error() string {
    return fmt.Sprintf("검증 실패: 필드 '%s' - %s", e.Field, e.Msg)
}
```

## 6. panic / recover — 이건 예외가 아닙니다

- `panic` 은 **정말 복구 불가능한 상황**(프로그래머 실수, nil 접근 등)에서만 씁니다.
- **일상적인 에러 흐름에 panic을 쓰지 마세요.** 그건 `error` 값의 몫입니다.
- `recover` 는 "서버가 요청 하나의 panic 때문에 통째로 죽지 않게" 핸들러 맨 위에서 방어용으로만 씁니다. (08강에서 다룸)

---

# Part 2. context — 취소와 타임아웃 전파

## 7. 개념: 왜 필요한가

서버에서 요청 하나가 → 여러 goroutine → DB 조회 → 외부 API 호출로 **퍼져나갑니다.**
사용자가 연결을 끊거나 시간이 초과되면, **그 아래 모든 작업을 한 번에 취소**해야 자원 낭비가 없습니다.

이 "취소 신호"를 함수 호출 사슬을 따라 전달하는 표준 장치가 **`context.Context`** 입니다.

> 📌 **관례:** `ctx` 는 함수의 **첫 번째 인자**로 넘깁니다. `func DoWork(ctx context.Context, ...)`.
> Go 표준 라이브러리와 모든 실무 코드가 이 규칙을 따릅니다.

## 8. 타임아웃 걸기

```go
ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
defer cancel()   // ⚠️ 반드시 호출 (자원 정리). defer 로 함수 끝에 예약하는 게 정석

err := slowWork(ctx)   // 1초 넘으면 ctx 가 취소됨
if errors.Is(err, context.DeadlineExceeded) {
    fmt.Println("타임아웃")
}
```

- `context.Background()` = "빈 최상위 context". 여기서 출발해 파생시킵니다.
- `context.WithTimeout(부모, 시간)` = "이 시간이 지나면 자동 취소되는" 자식 context + 취소 함수(`cancel`)를 반환.
- `defer cancel()` 을 **빼먹으면 자원 누수**가 납니다. 습관적으로 바로 붙이세요.

## 9. 취소 신호를 goroutine이 감지하기

작업 쪽에서는 `ctx.Done()` 채널을 지켜보다 신호가 오면 중단합니다. ([03강](03-concurrency.md)의 `select`!)

```go
func slowWork(ctx context.Context) error {
    select {
    case <-time.After(2 * time.Second):  // 진짜 작업(2초)
        return nil
    case <-ctx.Done():                    // 그 전에 취소/타임아웃되면
        return ctx.Err()                  // 취소 사유 반환
    }
}
```

`ctx.Done()` 은 "취소되면 닫히는 채널"입니다. 03강에서 배운 select 타임아웃 패턴 그대로죠.

## 10. 값 전달 (`WithValue`) — 남용 금지

`context.WithValue` 로 요청 범위 데이터(요청 ID 등)를 넘길 수 있지만 **꼭 필요할 때만.**
비즈니스 파라미터(유저 이름, 주문 금액 등)를 여기 넣지 마세요. **요청 ID, 인증 정보 같은 "요청 스코프 메타데이터"에만** 씁니다.

---

## 11. 실무 규칙 정리 (외워두면 좋은 5개)

1. 에러는 **항상 확인**하고(`if err != nil`), 위로 올릴 땐 `%w` 로 문맥을 덧붙여 래핑한다.
2. 로그는 **가장 위(핸들러)에서 한 번만** 찍고, 아래에선 래핑만 한다. (중복 로그 방지)
3. 특정 에러 판별은 `==` 가 아니라 `errors.Is` / `errors.As`.
4. 모든 blocking 작업(DB, HTTP, 외부 호출)에 `ctx` 를 넘긴다.
5. `defer cancel()` 을 빼먹지 마라.

---

## 12. 체크포인트

1. `error` 는 특별한 키워드인가요?
2. 래핑된 에러가 특정 에러인지 확인할 때 `==` 대신 뭘 쓰나요?
3. `%w` 와 `%v` 의 차이는?
4. `context` 의 주된 목적은?

<details>
<summary>정답 보기</summary>

1. 아니요. `Error() string` 메서드를 가진 **인터페이스**일 뿐입니다.
2. `errors.Is(err, target)` (타입으로 꺼낼 땐 `errors.As`). 래핑을 뚫고 비교합니다.
3. `%w` 는 원본 에러를 안에 보존하며 감쌉니다(Is/As로 추적 가능). `%v` 는 메시지만 합쳐 원본이 사라집니다.
4. 취소/타임아웃 신호를 호출 사슬 전체에 전파해, 필요 없어진 작업을 한꺼번에 중단시키는 것.
</details>

---

## 13. 실습 과제

1. **예제 실행:** `go run ./04-errors` 로 4가지 데모의 출력을 확인하세요.
2. **문맥 체인:** `findUser` 를 부르는 상위 함수 `handleRequest` 를 만들어, `%w` 로 한 겹 더 감싸고(2단 래핑), 그래도 맨 위에서 `errors.Is(err, ErrNotFound)` 가 true인지 확인하세요.
3. **커스텀 에러 활용:** `validateAge` 에 "150 초과면 에러" 조건도 추가하고, `errors.As` 로 꺼낸 `ve.Field`, `ve.Msg` 를 출력하세요.
4. **타임아웃 뒤집기:** `slowWork` 의 `2*time.Second` 를 `500ms` 로 줄여, 이번엔 "작업 성공"이 나오게 하세요.

> 다음: [05. 테스트와 도구](05-testing-and-tooling.md)
