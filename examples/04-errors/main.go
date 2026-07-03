// ============================================================
// 04강 예제 — 에러 처리(값/래핑/Is/As/커스텀) 와 context(타임아웃/취소)
// 실행:  examples 폴더에서  ->  go run ./04-errors
// ============================================================
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== 1. 에러는 값이다 ===")
	demoBasicError()

	fmt.Println("\n=== 2. 에러 래핑(%w) 과 errors.Is ===")
	demoWrapAndIs()

	fmt.Println("\n=== 3. 커스텀 에러 타입과 errors.As ===")
	demoCustomError()

	fmt.Println("\n=== 4. context 로 타임아웃 걸기 ===")
	demoContextTimeout()
}

// ------------------------------------------------------------
// 1. 함수는 (결과, 에러) 를 함께 반환합니다. 부른 쪽이 매번 확인합니다.
// ------------------------------------------------------------
func divide(a, b int) (int, error) {
	if b == 0 {
		// errors.New 로 간단한 에러 값을 만듭니다.
		return 0, errors.New("0으로 나눌 수 없음")
	}
	return a / b, nil // 문제 없으면 에러 자리에 nil
}

func demoBasicError() {
	if result, err := divide(10, 2); err != nil {
		fmt.Println("  에러:", err)
	} else {
		fmt.Println("  10 / 2 =", result)
	}

	if _, err := divide(10, 0); err != nil { // _ = "결과값은 안 쓰겠다"
		fmt.Println("  에러:", err)
	}
}

// ------------------------------------------------------------
// 2. 에러를 위로 올릴 때 %w 로 "감싸면(wrap)" 원래 에러가 안에 보존됩니다.
//    나중에 errors.Is 로 껍질을 뚫고 원본과 비교할 수 있습니다.
// ------------------------------------------------------------
var ErrNotFound = errors.New("찾을 수 없음") // 미리 정의해둔 "센티넬" 에러

func findUser(id int) error {
	if id != 1 {
		// %w 자리에 ErrNotFound 를 감싸 넣음. 문맥(어떤 id인지)도 덧붙임.
		return fmt.Errorf("유저 조회 실패(id=%d): %w", id, ErrNotFound)
	}
	return nil
}

func demoWrapAndIs() {
	err := findUser(99)
	fmt.Println("  받은 에러 메시지:", err) // 유저 조회 실패(id=99): 찾을 수 없음

	// errors.Is: 래핑을 뚫고 "안에 ErrNotFound 가 있나?" 확인
	if errors.Is(err, ErrNotFound) {
		fmt.Println("  => ErrNotFound 로 판별됨 (여기서 HTTP 404 로 매핑하면 됨)")
	}
}

// ------------------------------------------------------------
// 3. 커스텀 에러 타입 — 에러에 추가 정보(여기선 ID)를 담고 싶을 때.
//    Error() string 메서드만 있으면 "에러"가 됩니다. (02강 인터페이스와 같은 원리)
// ------------------------------------------------------------
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("검증 실패: 필드 '%s' - %s", e.Field, e.Msg)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Msg: "0 이상이어야 함"}
	}
	return nil
}

func demoCustomError() {
	err := validateAge(-5)

	// errors.As: 에러를 특정 타입으로 "꺼내기". 성공하면 그 안의 필드를 쓸 수 있음.
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Printf("  문제의 필드=%q, 이유=%q\n", ve.Field, ve.Msg)
	}
}

// ------------------------------------------------------------
// 4. context = 취소/타임아웃 신호를 함수 사슬로 전파하는 표준 도구.
//    서버에서 "이 요청 3초 넘으면 포기" 같은 걸 이걸로 합니다.
// ------------------------------------------------------------
func slowWork(ctx context.Context) error {
	select {
	case <-time.After(2 * time.Second): // 실제 작업이 2초 걸린다고 가정
		return nil
	case <-ctx.Done(): // 그 전에 ctx 가 취소/타임아웃되면 이쪽
		return ctx.Err() // context.DeadlineExceeded 등
	}
}

func demoContextTimeout() {
	// 1초짜리 타임아웃 context 생성. cancel 은 반드시 나중에 호출해야 함(자원 정리).
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel() // defer 로 함수 끝에 호출 예약 → 빼먹지 않음

	err := slowWork(ctx) // 작업은 2초, 타임아웃은 1초 → 타임아웃 발생
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("  타임아웃으로 작업 취소됨:", err)
	} else if err == nil {
		fmt.Println("  작업 성공")
	}
}
