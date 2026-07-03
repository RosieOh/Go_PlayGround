# 13. Go의 아키텍처 (프레임워크가 없다면 어떻게 짜나)

> 📁 비교 예제: [`examples/board/`](../examples/board/) (flat) ↔ [`examples/board-layered/`](../examples/board-layered/) (3계층)
>
> 목표: "Go는 아키텍처가 따로 없나?"라는 질문에 답합니다. 결론부터: **강요하는 아키텍처는 없지만, 관용적 패턴과 원칙은 분명히 있습니다.**

---

## 1. Go는 아키텍처를 "강요하지 않는다"

Spring(Java), Rails(Ruby), Django(Python), NestJS(Node)는 **프레임워크가 구조를 강제**합니다.
컨트롤러는 여기, 서비스는 저기, 폴더는 이렇게 — 정해진 길이 있죠.

Go는 그런 **"대장 프레임워크"가 없습니다.** 표준 라이브러리로 서버를 짜니까([06강](06-http-server.md)) 누구도
"이렇게 나눠라"라고 강제하지 않습니다. 그래서 처음엔 "그럼 뭘 기준으로 짜지?" 하고 당황하게 됩니다.

이건 **자유이자 책임**입니다. Go의 태도는 이렇습니다:

> **"구조는 프레임워크가 정하는 게 아니라, 네 문제(도메인)가 정한다.
> 단순하게 시작하고, 복잡해질 때 나눠라."**

---

## 2. 실무 아키텍처 스펙트럼 (복잡도 순)

강요는 없어도 커뮤니티가 즐겨 쓰는 패턴이 있습니다. 복잡도 순서로:

### ① Flat (단순)
작은 서비스. 파일 몇 개, 계층 구분 없이. → 우리 [`board`](../examples/board/) 예제가 여기에 가깝습니다.

### ② Layered / 3-tier (가장 흔함, 실무 표준)
```
Handler(HTTP 처리)  →  Service(비즈니스 로직)  →  Repository(DB 접근)
   요청/응답만            진짜 규칙/트랜잭션          저장/조회만
```
→ [`board-layered`](../examples/board-layered/) 예제가 이걸 보여줍니다.

### ③ Clean / Hexagonal (복잡한 도메인)
큰 서비스, 도메인이 핵심일 때. 의존성이 항상 **바깥 → 안(도메인)**으로만 향하게 설계.
도메인이 프레임워크·DB·HTTP를 전혀 모르게 격리합니다. 오버엔지니어링 위험이 있어 정말 필요할 때만.

> 대부분의 Go 백엔드는 **②번**에서 놉니다. ①로 시작해 필요하면 ②로 가고, ③은 도메인이 정말 복잡할 때만.

---

## 3. 프레임워크 대신 지키는 "Go의 아키텍처 원칙"

프레임워크가 규칙을 안 주니, 대신 이 관용구들이 규칙 역할을 합니다.

1. **인터페이스로 계층을 분리** — 교체·테스트가 필요한 경계(주로 저장소)를 인터페이스로.
   `Store` 인터페이스 → 메모리/Postgres 교체 가능([02강](02-types-and-interfaces.md), [07강](07-database.md)).
2. **의존성은 생성자로 주입, 조립은 `main`에서만** — DI 프레임워크 없이 `NewHandler(NewService(store))` 처럼
   손으로 조립([08강](08-production-server.md)). 전역 변수 대신 명시적 주입.
3. **"인터페이스는 쓰는 쪽(consumer)에 정의한다"** — 구현체 옆이 아니라 소비하는 패키지에 작은 인터페이스를 둠.
   "작은 인터페이스가 좋은 인터페이스"([02강](02-types-and-interfaces.md)).
4. **accept interfaces, return structs** — 함수는 인터페이스를 **받고**, 구체 타입(struct)을 **반환**하라.
   유연하게 받고, 명확하게 돌려줍니다.
5. **package by feature, not by layer** — 큰 프로젝트에선 `controllers/`, `services/`(계층별)보다
   `user/`, `order/`(기능별)로 나누는 걸 선호. 관련 코드가 한곳에 모임.
6. **`internal/`로 경계를 강제** — 외부 모듈이 못 건드리게([08강](08-production-server.md)).
7. **의존성 방향은 안쪽으로** — HTTP(바깥)가 도메인(안쪽)을 의존하지, 그 반대는 안 됩니다.

---

## 4. 두 예제로 보는 "계층을 나누는 순간"

같은 게시판을 두 방식으로 만들었습니다. [board](../examples/board/) 와 [board-layered](../examples/board-layered/)를 비교하세요.

| | `board` | `board-layered` |
|---|---|---|
| 검증 로직 | Handler 안 | **Service 로 분리** |
| 비즈니스 규칙(금칙어/감사로그) | 없음 | Service 에 모음 |
| Handler | HTTP + 검증(살짝 두꺼움) | **HTTP만**(아주 얇음) |
| 규칙 테스트 | — | HTTP 없이 Service 단위 테스트 |

**핵심 교훈:** `board`는 로직이 단순해서 **일부러 Service 계층을 안 만들었습니다.** 이게 Go스러운 겁니다 —
필요 없는 계층을 미리 만들지 않음. "글 작성 시 알림 + 포인트 적립 + 금칙어 필터" 같은 로직이 붙기 시작하면,
그때 [board-layered](../examples/board-layered/)처럼 **Service를 끼워 넣어 진화**시킵니다.

```
로직이 없다 ───────────────▶ 로직이 쌓인다
  board(flat)                 board-layered(3계층)
  "미리 나누지 마라"            "복잡해지면 나눠라"
```

---

## 5. 흔한 함정 (초보가 하기 쉬운 실수)

- ❌ **처음부터 Clean Architecture 5계층** — 대부분 오버엔지니어링. 인터페이스만 잔뜩 늘고 코드 읽기 어려워짐.
- ❌ **계층마다 똑같은 구조체를 3번 정의**(DTO 지옥) — 정말 경계가 다를 때만.
- ❌ **인터페이스를 "혹시 몰라서" 미리** — 구현이 하나뿐이면 인터페이스가 필요 없습니다. 두 번째 구현이 생길 때 뽑으세요.
- ✅ **단순하게 시작 → 아플 때 리팩터.** Go에서는 이게 정석입니다.

---

## 6. 체크포인트

1. Go에 "강제되는" 아키텍처가 있나요?
2. 실무에서 가장 흔한 아키텍처는 무엇이고 어떤 계층으로 이뤄지나요?
3. "인터페이스는 미리 만들어두는 게 좋다"가 맞나요?
4. 의존성 조립(wiring)은 보통 어디서 하나요?

<details>
<summary>정답 보기</summary>

1. 아니요. 프레임워크가 없어 강제되는 구조가 없습니다. 대신 관용적 원칙이 규칙 역할을 합니다.
2. Layered(3-tier): Handler → Service → Repository(Store).
3. 아니요. 구현이 하나뿐이면 불필요합니다. 교체/테스트가 필요한 경계에서, 두 번째 구현이 생길 때 뽑는 게 좋습니다.
4. `main` 에서. 생성자로 안쪽(저장)부터 바깥쪽(HTTP)으로 주입해 조립합니다.
</details>

---

## 7. 실습 과제

1. **비교 실행:** `go run ./board` 와 `go run ./board-layered` 를 각각 띄워 같은 API가 도는지 확인하고, 두 `handlers.go` 를 나란히 열어 차이를 보세요.
2. **규칙 추가:** [board-layered](../examples/board-layered/)의 Service 에 "제목은 100자 이하" 규칙을 추가하고, `service_test.go` 에 테스트 케이스를 넣으세요. (Handler 는 안 건드려도 됨을 체감)
3. **계층의 힘:** 같은 `BoardService` 를 호출하는 **CLI 버전**(HTTP 없이 표준 입력으로 글 작성)을 상상해서 스케치해보세요. Service 가 HTTP를 모르기에 가능합니다.
4. **(완성 예제)** [board-postgres](../examples/board-postgres/)를 보세요 — board-layered의 저장소를 실제 Postgres로 교체한 버전입니다. `main.go`의 저장소 선택 한 곳만 바뀌고 **Service/Handler는 그대로**인 걸 직접 확인하세요. (`DATABASE_URL` 환경변수로 메모리↔DB 스위치)

> 처음으로: [README 로드맵](README.md)
