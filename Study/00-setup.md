# 00. 환경 설정 — Go 설치부터 첫 실행까지 (쌉기초)

> 이 문서는 **컴퓨터에 Go가 하나도 깔려 있지 않은 상태**에서 시작합니다.
> 한 줄도 건너뛰지 말고 그대로 따라 하세요. 이 문서를 끝내면 `go run` 으로 프로그램을 돌릴 수 있게 됩니다.

---

## 0. 용어 3개만 먼저

프로그래밍이 처음이 아니어도, Go 세계의 단어를 먼저 맞춰둡니다.

- **컴파일(compile)**: 사람이 쓴 코드(`.go` 파일)를 컴퓨터가 실행할 수 있는 파일로 바꾸는 과정.
- **터미널(terminal)**: 명령어를 글자로 입력하는 검은 창. 윈도우에서는 **PowerShell**이 대표적입니다.
- **`go` 명령어**: Go를 설치하면 생기는 도구. `go run`, `go build` 처럼 씁니다.

---

## 1. Go 설치하기 (Windows 기준)

### 방법 A: 공식 설치 파일 (가장 쉬움, 추천)

1. 브라우저로 https://go.dev/dl/ 접속
2. **Windows** 용 `.msi` 파일 다운로드 (예: `go1.23.x.windows-amd64.msi`)
   - 요즘 대부분의 PC는 `amd64`(64비트) 입니다. 그냥 amd64 받으세요.
3. 다운로드한 `.msi` 파일을 더블클릭 → "Next" 만 계속 눌러 설치 완료
4. 설치가 끝나면 Go가 자동으로 `C:\Program Files\Go` 에 깔리고, **PATH**(어디서든 `go` 명령을 쓸 수 있게 하는 설정)도 자동 등록됩니다.

### 방법 B: winget (명령어로 설치)

PowerShell에서:
```powershell
winget install --id GoLang.Go
```

---

## 2. 설치 확인 (매우 중요)

설치 후 **PowerShell 창을 완전히 새로 열고**(기존 창은 PATH 갱신이 안 됨) 입력하세요:

```powershell
go version
```

이렇게 나오면 성공입니다:
```
go version go1.23.4 windows/amd64
```

> ❗ `go : 용어가 cmdlet ... 인식되지 않습니다` 라고 나오면 → 설치가 안 됐거나 PATH가 안 잡힌 것.
> PowerShell 창을 껐다 다시 켜보고, 그래도 안 되면 컴퓨터를 재부팅한 뒤 다시 `go version`.

한 개 더 확인 (Go의 환경 정보):
```powershell
go env GOPATH GOROOT
```
- **GOROOT**: Go 자체가 설치된 위치 (`C:\Program Files\Go`)
- **GOPATH**: 다운로드한 외부 패키지 등이 저장되는 개인 작업 폴더 (`C:\Users\<이름>\go`)

지금은 "아 이런 게 있구나" 정도만 알면 됩니다.

---

## 3. 편집기 설정 (VS Code 추천)

이미 VS Code를 쓰고 있다면:

1. VS Code 왼쪽 확장(Extensions) 아이콘 클릭 (네모 4개 모양, 단축키 `Ctrl+Shift+X`)
2. **"Go"** 검색 → **Go (Go Team at Google)** 확장 설치
3. `.go` 파일을 처음 열면 오른쪽 아래에 "Install" 알림이 뜹니다 → 눌러서 도구들(gopls 등) 자동 설치

이 확장이 해주는 것:
- **저장하면 자동 정렬**(gofmt) — 들여쓰기/줄바꿈을 신경 안 써도 됨
- 오타/에러를 **빨간 줄**로 즉시 표시
- 자동 완성, 정의로 이동(F12)

---

## 4. 첫 프로그램 실행해보기

### 4-1. 폴더 이동
PowerShell에서 우리 예제 폴더로 이동합니다. (`cd` = change directory, 폴더 이동)
```powershell
cd c:\Users\vrsoft\Desktop\DevRosieOh\study\GoPlayGround\examples
```

### 4-2. 실행
```powershell
go run ./01-hello
```

이렇게 출력되면 **당신의 첫 Go 프로그램이 돈 것**입니다:
```
안녕하세요, 백엔드!
2 + 3 = 5
```

> `go run ./01-hello` = "01-hello 폴더의 프로그램을 컴파일해서 즉시 실행". 실행 파일은 안 남습니다.

### 4-3. 실행 파일로 만들어보기 (선택)
```powershell
go build ./01-hello
```
→ `examples` 폴더에 `01-hello.exe` 가 생깁니다. 더블클릭하거나 `.\01-hello.exe` 로 실행할 수 있어요.
이게 01강에서 말한 **"단일 실행 파일"**입니다. 이 exe 하나만 서버에 복사하면 돌아갑니다.

---

## 5. `run` vs `build` — 언제 뭘 쓰나

| 명령 | 하는 일 | 언제 |
|---|---|---|
| `go run ./폴더` | 컴파일 + 즉시 실행 (파일 안 남김) | **개발 중** 빠르게 확인할 때 |
| `go build ./폴더` | 실행 파일(.exe) 생성 | **배포**하거나 실행 파일이 필요할 때 |

---

## 6. 막혔을 때 자가진단 체크리스트

- [ ] `go version` 이 버전을 출력하나요? (안 되면 → 2번으로)
- [ ] PowerShell을 **새 창**으로 열었나요? (설치 후 기존 창은 PATH를 모름)
- [ ] `examples` 폴더 **안에서** `go run ./01-hello` 를 실행했나요? (다른 폴더면 못 찾음)
- [ ] 에러 메시지를 그대로 읽어보세요. Go 에러 메시지는 꽤 친절합니다. (예: `cannot find package` = 폴더 위치가 틀림)

---

## 체크포인트
1. 설치 후 `go version` 이 안 먹힐 때 가장 먼저 해볼 것은?
2. `go run` 과 `go build` 의 차이는?

<details>
<summary>정답 보기</summary>

1. PowerShell 창을 껐다 새로 연다 (필요하면 재부팅). 새 창이라야 PATH 갱신이 반영됨.
2. `go run` 은 컴파일 후 바로 실행하고 파일을 안 남긴다. `go build` 는 실행 파일(.exe)을 만든다.
</details>

---

## 실습 과제
1. `go version` 으로 설치를 확인하라.
2. `go run ./01-hello` 를 실행해 출력이 나오는지 확인하라.
3. `go build ./01-hello` 로 exe를 만들고 직접 실행해보라.

> 다음: [01. Go의 사고방식](01-go-mindset.md)
