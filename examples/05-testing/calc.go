// ============================================================
// 05강 예제 — 테스트 대상 코드
// 실행(데모):   examples 폴더에서  ->  go run ./05-testing
// 테스트 실행:  examples 폴더에서  ->  go test ./05-testing
// 자세히:       go test -v ./05-testing
// ============================================================
package main

import (
	"errors"
	"fmt"
)

// Add 는 두 정수를 더합니다. (테스트하기 쉬운 순수 함수)
func Add(a, b int) int {
	return a + b
}

// Divide 는 나눗셈. 0으로 나누면 에러를 반환합니다. (에러 경로도 테스트할 것)
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("0으로 나눌 수 없음")
	}
	return a / b, nil
}

func main() {
	// main 은 그냥 데모용. 진짜 검증은 calc_test.go 의 테스트가 합니다.
	fmt.Println("2 + 3 =", Add(2, 3))

	if q, err := Divide(10, 2); err == nil {
		fmt.Println("10 / 2 =", q)
	}
	if _, err := Divide(10, 0); err != nil {
		fmt.Println("10 / 0 ->", err)
	}

	fmt.Println("\n검증은 테스트로:  go test -v ./05-testing")
}
