# board-layered — 계층형(layered) 아키텍처 버전

[`board`](../board/) 예제를 **Handler / Service / Store 3계층**으로 나눈 버전입니다.
"언제, 왜 계층을 나누는가"를 코드로 비교하는 게 목적입니다.

## board vs board-layered

| | `board` (flat에 가까움) | `board-layered` (3계층) |
|---|---|---|
| 검증 로직 위치 | Handler 안 | **Service 로 분리** |
| 비즈니스 규칙(금칙어/감사로그) | 없음 | **Service 에 모음** |
| Handler 역할 | HTTP + 검증 | **HTTP만** (아주 얇음) |
| 에러→상태코드 매핑 | 핸들러마다 | `handleServiceErr` 한 곳 |
| 테스트 | store 테스트 | store + **service 테스트**(HTTP 없이 규칙 검증) |

## 계층과 의존성 방향

```
   요청 ──▶ Handler ──▶ Service ──▶ Store ──▶ (메모리/DB)
            HTTP만       비즈니스     저장만
            (handlers)   규칙(service) (store)

   의존성:  Handler → Service → Store   (바깥이 안쪽을 의존, 안쪽은 바깥을 모름)
   조립:    main.go 에서만 (store → service → handler 순서로 주입)
```

- **Store**([store.go](store.go)) — 저장/조회만. 인터페이스라 DB로 교체 가능(07강).
- **Service**([service.go](service.go)) — 검증·금칙어·감사로그 등 **도메인 규칙**. HTTP를 전혀 모름 → gRPC/CLI에서도 재사용 가능.
- **Handler**([handlers.go](handlers.go)) — 요청 파싱 → Service 호출 → 에러를 상태코드로 매핑. **아주 얇음.**

## 실행

```powershell
cd c:\Users\vrsoft\Desktop\DevRosieOh\study\GoPlayGround\examples
go run ./board-layered
go test -v ./board-layered      # store + service 테스트
```

## 계층 분리를 체감하는 요청

```powershell
# 정상
curl -X POST http://localhost:8080/posts -d "{\"title\":\"안녕\",\"content\":\"내용\",\"author\":\"로지\"}"

# 검증 실패: title 없음 → Service 가 ErrValidation → Handler 가 400
curl -X POST http://localhost:8080/posts -d "{\"author\":\"로지\"}"

# 금칙어: content 에 spam → Service 규칙 위반 → 400
curl -X POST http://localhost:8080/posts -d "{\"title\":\"광고\",\"content\":\"이건 spam\",\"author\":\"로지\"}"
```

## 언제 이렇게 나눠야 하나? (중요)

- **비즈니스 로직이 거의 없다** → `board` 처럼 flat 하게. 계층은 오버엔지니어링.
- **로직이 쌓인다**(검증 + 알림 + 정산 + 권한 …) → 이렇게 Service 로 분리.
- 핵심: **미리 나누지 말고, 복잡해질 때 나눈다.** (Go의 "단순 우선" 철학)

> 개념 설명은 [Study/13-architecture.md](../../Study/13-architecture.md) 참고.
