# Go_PlayGround

백엔드 경험은 있지만 Go는 거의 처음인 사람을 위한 **Go 백엔드·인프라 학습 저장소**입니다.
개념과 철학을 먼저 읽고, 바로 돌려 볼 수 있는 예제 코드로 확인하는 순서로 구성했습니다.

## 구성

| 폴더 | 내용 |
|---|---|
| [`Study/`](Study/README.md) | 강의 문서 14편(00~13). 각 문서는 `개념 → 코드 → 체크포인트 → 실습 과제` 순서입니다. |
| [`examples/`](examples/README.md) | 강의마다 대응하는 실행 가능한 예제와, 게시판 백엔드 캡스톤 프로젝트 3종 |

## 커리큘럼

| 층 | 강의 |
|---|---|
| 준비 | [00. 환경 설정](Study/00-setup.md) |
| Go 언어 | [01. Go의 사고방식](Study/01-go-mindset.md), [02. 타입과 인터페이스](Study/02-types-and-interfaces.md), [03. 동시성](Study/03-concurrency.md), [04. 에러 처리와 context](Study/04-errors-and-context.md), [05. 테스트와 도구](Study/05-testing-and-tooling.md) |
| 백엔드 서버 | [06. net/http 서버](Study/06-http-server.md), [07. 데이터베이스](Study/07-database.md), [08. 실전 서버 구조](Study/08-production-server.md) |
| 시스템·인프라 | [09. gRPC](Study/09-grpc.md), [10. 관측성](Study/10-observability.md), [11. 컨테이너·쿠버네티스](Study/11-deploy-k8s.md), [12. 프로파일링](Study/12-profiling.md) |
| 심화 | [13. 아키텍처](Study/13-architecture.md) |

완전히 처음이라면 [00. 환경 설정](Study/00-setup.md)부터 시작하세요. 순서대로 밟는 것을 권하지만, 궁금한 층으로 건너뛰어도 됩니다.

## 캡스톤: 게시판 백엔드

같은 게시판 REST API를 세 가지 구조로 만들어 비교합니다.

| 예제 | 내용 |
|---|---|
| [`board`](examples/board/README.md) | 글 CRUD, 댓글, 페이지네이션, 검증, slog, graceful shutdown, 테스트를 한데 모은 완성형 |
| [`board-layered`](examples/board-layered/README.md) | 위 예제를 Handler / Service / Store 3계층으로 리팩터한 버전 |
| [`board-postgres`](examples/board-postgres/README.md) | 저장소만 Postgres로 교체한 버전 (메모리 ↔ Postgres 전환, Service·Handler는 그대로) |

## 빠른 시작

필요한 것: Go (설치는 [00. 환경 설정](Study/00-setup.md) 참고).

```bash
cd examples
go run ./01-hello          # 첫 예제
go test ./...              # 이 모듈의 테스트 전체
```

`07-database`, `board-postgres`는 pgx가 필요해서 **별도 모듈**입니다. 각 폴더로 이동해 `go mod tidy`를 먼저 실행하세요.
`09-grpc`는 `protoc`가, `11-deploy`는 Docker와 kubectl이 필요합니다. 자세한 실행법은 [`examples/README.md`](examples/README.md)에 있습니다.

## 학습 원칙

- 작게 만들어서 계속 돌려 보기. 각 문서 끝의 실습 과제는 직접 손으로 칩니다.
- `if err != nil`을 귀찮아하지 않기.
- `gofmt`와 `go vet`을 항상 켜 두기.
- 표준 라이브러리를 먼저 보기. Go는 프레임워크 없이도 서버를 만들 수 있습니다.

## 참고 자료

- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [표준 라이브러리](https://pkg.go.dev/std)
- [Go by Example](https://gobyexample.com/)

## 라이선스

TODO: 라이선스를 정해 주세요.
