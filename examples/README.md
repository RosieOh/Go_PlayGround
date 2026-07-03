# examples — 주제별 실행 가능한 예제 모음

`Study/` 의 각 강의에 대응하는 **실제로 돌아가는 코드**가 여기 있습니다.
각 폴더는 독립된 작은 프로그램입니다.

## 실행 방법 (매우 중요)

1. 먼저 Go를 설치하세요 → [Study/00-setup.md](../Study/00-setup.md)
2. 터미널(PowerShell 등)에서 **이 `examples` 폴더로 이동**합니다:
   ```powershell
   cd c:\Users\vrsoft\Desktop\DevRosieOh\study\GoPlayGround\examples
   ```
3. 원하는 예제를 실행합니다. `./` 뒤에 폴더 이름을 씁니다:
   ```powershell
   go run ./01-hello
   ```

> `go run ./01-hello` 은 "01-hello 폴더의 프로그램을 컴파일해서 바로 실행하라"는 뜻입니다.
> 폴더 이름만 바꾸면 다른 예제가 돌아갑니다: `go run ./02-types`, `go run ./03-concurrency` ...

## 폴더 목록 (강의 대응)

| 폴더 | 대응 강의 | 실행 | 내용 |
|---|---|---|---|
| `01-hello/` | 01. 사고방식 | `go run ./01-hello` | 첫 프로그램, 변수, 출력 |
| `02-types/` | 02. 타입·인터페이스 | `go run ./02-types` | struct, method, interface, 조합 |
| `03-concurrency/` | 03. 동시성 | `go run ./03-concurrency` | goroutine, channel, select, 워커풀, mutex |
| `04-errors/` | 04. 에러·context | `go run ./04-errors` | 에러 값, 래핑(%w), Is/As, context 타임아웃 |
| `05-testing/` | 05. 테스트 | `go test -v ./05-testing` | 테이블 드리븐 테스트, 벤치마크 |
| `06-http-server/` | 06. net/http | `go run ./06-http-server` | 인메모리 REST API + 미들웨어 |
| `07-database/` ※ | 07. DB | (별도 모듈, 아래 참고) | pgx + Postgres CRUD + 트랜잭션 |
| `08-production-server/` | 08. 실전 구조 | `go run ./08-production-server` | 설정/slog/타임아웃/graceful shutdown |
| `09-grpc/` ※ | 09. gRPC | (protoc 필요, README 참고) | .proto 계약 + 서버/클라이언트 |
| `10-observability/` | 10. 관측성 | `go run ./10-observability` | /metrics, /healthz, /readyz |
| `11-deploy/` ※ | 11. 컨테이너/K8s | (Docker/kubectl 필요) | Dockerfile + deployment.yaml |
| `12-pprof/` | 12. 프로파일링 | `go run ./12-pprof` | net/http/pprof + 부하 핸들러 |
| `board/` ★ | **캡스톤** | `go run ./board` | 게시판 REST API (글 CRUD·댓글·페이지네이션·테스트) |
| `board-layered/` ★ | 13. 아키텍처 | `go run ./board-layered` | 위를 Handler/Service/Store 3계층으로 리팩터 |
| `board-postgres/` ※ | 13 + 07 | (별도 모듈, `go run .`) | board-layered 의 저장소를 Postgres 로 교체(메모리↔DB 스위치) |

> ※ 표시 폴더는 외부 도구/모듈이 필요합니다:
> - `07-database`, `09-grpc` 는 **별도 go.mod** 를 가진 독립 모듈입니다. 각 폴더 안으로 `cd` 한 뒤 `go mod tidy` → 실행하세요.
> - `11-deploy` 는 Go 코드가 아니라 Docker/쿠버네티스 설정 파일입니다.
> - 나머지(01~06, 08, 10, 12)는 이 `examples` 폴더에서 바로 `go run ./<폴더>` 로 실행됩니다.

## 자주 쓰는 명령
```powershell
go run ./01-hello        # 컴파일 없이 바로 실행
go build ./01-hello      # 실행 파일(.exe) 생성
go test ./...            # 모든 테스트 실행
go fmt ./...             # 코드 자동 정렬
go vet ./...             # 흔한 실수 검사
```
