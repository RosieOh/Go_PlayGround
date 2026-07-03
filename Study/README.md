# Go 백엔드 / 인프라 학습 로드맵

> 대상: **백엔드 경험은 있으나 Go는 거의 처음**인 학습자
> 방식: **개념/철학 먼저 → 코드로 확인**
> 목표: Go 기반 **시스템 백엔드 및 인프라**

각 문서는 `개념 → 코드 → 체크포인트 → 실습 과제` 순서로 되어 있다.
순서대로 밟는 걸 권장하지만, 궁금한 층으로 건너뛰어도 된다.

> 🧪 **각 강의마다 실행 가능한 예제 프로젝트**가 [`../examples/`](../examples/) 에 있다.
> Go 설치 후 `examples` 폴더에서 `go run ./01-hello` 처럼 바로 돌려볼 수 있다. → [예제 실행법](../examples/README.md)
> **완전 처음이라면 [00. 환경 설정](00-setup.md)부터 시작할 것.**

---

## 진행 체크리스트

### 0층 — 준비
- [ ] [00. 환경 설정 (설치부터 첫 실행까지, 쌉기초)](00-setup.md)

### 1층 — Go 언어 (동시성이 핵심)
- [ ] [01. Go의 사고방식 (왜 이렇게 생겼나)](01-go-mindset.md)
- [ ] [02. 타입 시스템과 인터페이스 (조합의 철학)](02-types-and-interfaces.md)
- [ ] [03. 동시성 — goroutine / channel / select](03-concurrency.md)
- [ ] [04. 에러 처리와 context](04-errors-and-context.md)
- [ ] [05. 테스트와 도구 (test / race / pprof 맛보기)](05-testing-and-tooling.md)

### 2층 — 백엔드 서버
- [ ] [06. net/http 로 서버 만들기](06-http-server.md)
- [ ] [07. 데이터베이스 (pgx / sqlc / 트랜잭션)](07-database.md)
- [ ] [08. 실전 서버 구조 (설정 / 로깅 / graceful shutdown)](08-production-server.md)

### 3층 — 시스템 / 인프라
- [ ] [09. gRPC 와 protobuf](09-grpc.md)
- [ ] [10. 관측성 (Prometheus / OpenTelemetry)](10-observability.md)
- [ ] [11. 컨테이너 / 쿠버네티스 위에서 운영하기](11-deploy-k8s.md)
- [ ] [12. 성능 프로파일링과 튜닝 (pprof)](12-profiling.md)

### 심화
- [ ] [13. Go의 아키텍처 (프레임워크가 없다면)](13-architecture.md) — flat vs layered, Go의 설계 원칙

### 🏁 캡스톤 (종합 프로젝트)
- [ ] [게시판 백엔드 REST API](../examples/board/) — 글 CRUD·댓글·페이지네이션·검증·slog·graceful shutdown·테스트를 한데 모은 완성형 예제 (`go run ./board`)
- [ ] [게시판 — 계층형 버전](../examples/board-layered/) — 위를 Handler/Service/Store 3계층으로 리팩터한 비교 예제 (`go run ./board-layered`)
- [ ] [게시판 — Postgres 버전](../examples/board-postgres/) — 저장소만 실제 DB로 교체(메모리↔Postgres 스위치, Service/Handler 불변)

---

## 학습 원칙 (10년차의 잔소리)

1. **작게 만들어서 계속 돌려봐라.** 이론만 읽으면 안 남는다. 각 문서 끝의 실습 과제를 꼭 손으로 쳐라.
2. **`if err != nil`을 귀찮아하지 마라.** 그게 Go의 안정성이다.
3. **`gofmt` / `go vet`을 항상 켜둬라.** 스타일 논쟁이 사라진다.
4. **표준 라이브러리를 먼저 봐라.** Go는 표준 라이브러리가 강력해서, 프레임워크 없이도 서버가 만들어진다.
5. **동시성은 "공유 메모리로 통신하지 말고, 통신으로 메모리를 공유하라."** — 03강의 핵심 문장.

---

## 참고 자료
- 공식 투어: https://go.dev/tour/
- Effective Go: https://go.dev/doc/effective_go
- 표준 라이브러리: https://pkg.go.dev/std
- Go by Example: https://gobyexample.com/
