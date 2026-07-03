# 05. 테스트와 도구

> 📁 실행 예제: [`examples/05-testing/`](../examples/05-testing/calc.go) — ▶ 데모 `go run ./05-testing` / 테스트 `go test -v ./05-testing`
>
> 목표: Go는 **테스트와 도구가 언어에 내장**돼 있습니다. JUnit·pytest·jest 같은 별도 프레임워크 설치가 필요 없습니다. 이게 Go 생태계의 큰 강점입니다.

---

## 1. 테스트 — 규칙 3가지만 지키면 됨

Go 테스트는 특별한 설정이 없습니다. 아래 3가지 규칙만 지키면 `go test` 가 알아서 찾아 실행합니다.

1. **파일 이름**은 `_test.go` 로 끝나야 함 (예: `calc.go` → `calc_test.go`)
2. **함수 이름**은 `Test` 로 시작 (예: `TestAdd`)
3. **함수 인자**는 `t *testing.T` 하나

```go
// calc.go
func Add(a, b int) int { return a + b }

// calc_test.go
package main
import "testing"

func TestAdd(t *testing.T) {
    got := Add(2, 3)      // 실제 결과
    want := 5             // 기대값
    if got != want {
        t.Errorf("Add(2, 3) = %d; 기대값 %d", got, want)  // 다르면 실패 기록
    }
}
```

**실패를 알리는 두 가지 방법:**
- `t.Errorf(...)` — 실패로 기록하되 **테스트를 계속** 진행 (여러 문제를 한 번에 보고 싶을 때)
- `t.Fatalf(...)` — 실패로 기록하고 **그 테스트를 즉시 중단** (뒤 코드가 의미 없을 때, 예: 에러 나면 결과가 쓰레기)

> Go 테스트에는 `assertEqual` 같은 함수가 **기본 제공되지 않습니다.** 그냥 `if got != want` 로 직접 비교합니다.
> "단순함" 철학입니다. (원하면 `testify` 같은 외부 라이브러리로 assert 스타일을 쓸 수 있지만, 표준은 if 비교)

---

## 2. 테이블 드리븐 테스트 — Go의 표준 스타일 ⭐

케이스를 하나하나 함수로 쓰지 않고, **데이터(구조체 목록)로 나열**한 뒤 루프로 돕니다.
Go 코드베이스 어디서나 이 패턴을 봅니다. 반드시 익히세요.

```go
func TestAdd(t *testing.T) {
    tests := []struct {          // 케이스들의 목록
        name string              // 케이스 이름
        a, b int
        want int
    }{
        {"양수", 2, 3, 5},
        {"음수 포함", -1, 1, 0},
        {"둘 다 0", 0, 0, 0},
    }
    for _, tt := range tests {   // 모든 케이스 반복
        t.Run(tt.name, func(t *testing.T) {   // 서브테스트: 케이스별 개별 실행/리포트
            if got := Add(tt.a, tt.b); got != tt.want {
                t.Errorf("Add(%d, %d) = %d; 기대값 %d", tt.a, tt.b, got, tt.want)
            }
        })
    }
}
```

**왜 표준인가?** 케이스를 추가하려면 목록에 **한 줄만** 넣으면 됩니다. `t.Run(tt.name, ...)` 덕분에
실패해도 "어느 케이스"가 깨졌는지 이름으로 바로 압니다.

**용어:** `[]struct{...}{...}` 는 "이름 없는 구조체들의 슬라이스(목록)"입니다.
`range` 는 목록을 하나씩 도는 반복문이고, `tt` 는 현재 케이스입니다.

---

## 3. 자주 쓰는 test 명령

```powershell
go test ./...                 # 프로젝트 전체 테스트
go test -v ./05-testing       # -v = 자세히 (각 테스트 이름과 통과/실패 표시)
go test -run TestAdd ./...    # 이름이 TestAdd 인 것만
go test -race ./...           # 데이터 레이스 탐지 (동시성 코드 필수, 03강)
go test -cover ./...          # 커버리지(코드가 얼마나 테스트됐는지) %
go test -bench=. ./...        # 벤치마크 실행
```

`./...` 는 "현재 폴더와 그 아래 모든 하위 폴더"를 뜻합니다.

---

## 4. 벤치마크 — 성능 측정

함수 이름을 `Benchmark` 로 시작하면 성능 측정 함수가 됩니다.

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {   // b.N 은 Go 가 자동으로 늘려가며 조절
        Add(2, 3)
    }
}
```

```powershell
go test -bench=. -benchmem ./05-testing
```

- `-bench=.` : 모든 벤치마크 실행 (`.` 은 "전부"라는 정규식)
- `-benchmem` : 실행 시간뿐 아니라 **메모리 할당량**도 표시 → `allocs/op`(연산당 할당 횟수)가 Go 최적화의 핵심 지표 (자세한 건 [12강](12-profiling.md))

---

## 5. 핵심 개발 도구 (표준 툴체인)

Go를 설치하면 `go` 명령 하나에 아래가 전부 들어 있습니다. 외부 설치가 필요 없습니다.

| 명령 | 하는 일 | 언제 |
|---|---|---|
| `go run ./폴더` | 컴파일 없이 바로 실행 | 개발 중 빠른 확인 |
| `go build ./폴더` | 실행 파일 생성 | 배포 |
| `go test ./...` | 테스트 | 항상 |
| `go fmt ./...` | 코드 자동 정렬 | 저장할 때마다(에디터 자동) |
| `go vet ./...` | 흔한 실수 정적 분석 | 커밋 전 |
| `go mod tidy` | 의존성 정리 | 패키지 추가/삭제 후 |
| `go doc fmt.Println` | 문서 보기 | 사용법 궁금할 때 |

> 💡 **습관화 권장:** 저장 시 `gofmt` 자동 적용(VS Code Go 확장이 해줌) + 커밋 전 `go vet ./...`.
> 더 엄격하게 하려면 `golangci-lint`(여러 린터 묶음)를 얹으면 실무 수준입니다.

---

## 6. 모듈 시스템 (`go.mod`) — 의존성 관리

프로젝트 루트에서 한 번 실행하면 `go.mod` 파일이 생깁니다. (다른 언어의 package.json 역할)

```powershell
go mod init github.com/yourname/myproject
```

- `go.mod` = 모듈 이름 + 의존성 목록
- `go.sum` = 의존성 무결성 체크섬 (자동 관리)
- 외부 패키지는 그냥 `import` 하고 `go mod tidy` 하면 자동으로 받아옵니다:

```go
import "github.com/google/uuid"   // import 후 -> go mod tidy 실행
```

> 우리 `examples/` 폴더에도 이미 [`go.mod`](../examples/go.mod)가 있습니다. 열어서 주석을 읽어보세요.

---

## 7. 체크포인트

1. Go 테스트 파일의 이름 규칙과 함수 시그니처는?
2. "테이블 드리븐 테스트"가 뭐고 왜 표준인가요?
3. `t.Errorf` 와 `t.Fatalf` 의 차이는?
4. 동시성 코드를 테스트할 때 꼭 붙여야 할 플래그는?

<details>
<summary>정답 보기</summary>

1. 파일은 `_test.go` 로 끝나고, 함수는 `func TestXxx(t *testing.T)`.
2. 케이스를 구조체 슬라이스로 나열하고 `for range` + `t.Run` 으로 도는 방식. 케이스 추가가 한 줄이라 유지보수가 쉽습니다.
3. 둘 다 실패로 기록. `Errorf` 는 계속 진행, `Fatalf` 는 그 테스트를 즉시 중단.
4. `-race` (`go test -race ./...`).
</details>

---

## 8. 실습 과제

1. **테스트 실행:** `go test -v ./05-testing` 을 돌려 각 테스트가 통과하는 걸 확인하세요.
2. **일부러 깨보기:** `calc.go` 의 `Add` 를 `return a + b + 1` 로 바꾸고 다시 테스트 → **어떤 케이스가 어떻게 실패하는지** 메시지를 읽어보세요. 확인 후 원복.
3. **케이스 추가:** `TestAddTable` 에 음수 두 개 케이스(`{"둘 다 음수", -2, -3, -5}`)를 한 줄 추가하세요.
4. **커버리지 & 벤치마크:** `go test -cover ./05-testing` 로 커버리지를, `go test -bench=. -benchmem ./05-testing` 로 벤치마크를 확인하세요.
5. **(도전)** 2강에서 만든 `MemoryStore` 에 `_test.go` 를 붙여 저장→조회, 없는 id 조회를 테이블 드리븐으로 테스트하세요.

> 다음: [06. net/http 로 서버 만들기](06-http-server.md) — 이제 2층(백엔드)으로!
