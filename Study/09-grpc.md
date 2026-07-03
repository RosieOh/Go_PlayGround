# 09. gRPC 와 protobuf

> 📁 참고 프로젝트: [`examples/09-grpc/`](../examples/09-grpc/) — `.proto` 계약 + 서버/클라이언트 코드 + 실행 안내
> ⚠️ 실행하려면 `protoc`(코드 생성기) 설치가 필요합니다. 지금은 **개념만 이해**해도 충분합니다.
>
> 목표: 마이크로서비스 사이 통신의 사실상 표준인 **gRPC**를 이해합니다. Go는 gRPC의 1급 시민 언어입니다(gRPC 자체가 구글에서 나와 Go 지원이 최고 수준).

---

## 0. 이 강의는 언제 필요한가

지금까지 만든 REST 서버(06~08강)는 **브라우저나 외부 앱**과 통신하기 좋습니다.
그런데 서비스가 커지면 **내부 서버끼리** 대량으로 통신하게 됩니다(주문 서비스 ↔ 결제 서비스 ↔ 재고 서비스).
이때 JSON/REST보다 빠르고 엄격한 **gRPC**가 많이 쓰입니다. "내부 통신용 고속도로"라고 생각하세요.

> 아직 서비스 하나도 제대로 안 만들었다면 이 강의는 **가볍게 훑고 넘어가도** 됩니다. 나중에 필요할 때 돌아오세요.

---

## 1. 개념: REST vs gRPC

| | REST/JSON (06강) | gRPC |
|---|---|---|
| 데이터 포맷 | JSON (사람이 읽는 텍스트) | Protocol Buffers (기계용 바이너리) |
| 계약(약속) | 문서/OpenAPI (느슨) | `.proto` 파일 (엄격, 코드 자동 생성) |
| 전송 | HTTP/1.1 | HTTP/2 (한 연결에 여러 요청, 스트리밍) |
| 속도 | 보통 | 빠름 (작은 바이너리) |
| 주 용도 | 공개 API, 브라우저 | **내부 서비스 간 통신** |

> 정리: **바깥(브라우저/공개 API)엔 REST, 안(서비스끼리)엔 gRPC** 조합이 흔합니다.

**Protocol Buffers(protobuf)란?** JSON처럼 데이터를 주고받는 형식인데, **바이너리**라 훨씬 작고 빠릅니다.
대신 사람이 눈으로 못 읽죠. 그래서 "무슨 데이터인지"를 `.proto` 파일에 미리 정의합니다.

---

## 2. 핵심 흐름: `.proto` → 코드 생성 → 구현

gRPC의 가장 큰 특징: **코드를 직접 다 안 씁니다.** `.proto` 계약을 쓰면 도구가 대부분 생성해줍니다.

### 1단계: 계약 정의 ([`user.proto`](../examples/09-grpc/user.proto))

```protobuf
service UserService {
    rpc GetUser(GetUserRequest) returns (User);   // "GetUser 라는 원격 함수가 있다"
}

message GetUserRequest {
    int64 id = 1;   // 숫자 1 = "필드 번호"(바이너리에서 이 필드를 식별하는 태그)
}
message User {
    int64 id = 1;
    string name = 2;
}
```

- `service` = 원격 호출 가능한 함수 묶음
- `rpc GetUser(요청) returns (응답)` = 원격 함수 하나
- `message` = 주고받는 데이터 구조
- **필드 번호(`= 1`, `= 2`)** = 바이너리에서 필드를 식별하는 핵심. **한 번 정하면 바꾸거나 재사용하면 안 됩니다.**

### 2단계: 코드 생성

```powershell
protoc --go_out=. --go-grpc_out=. user.proto
```
→ 타입 안전한 Go 구조체 + 서버 뼈대 + 클라이언트 뼈대가 **자동 생성**됩니다.

### 3단계: 서버 구현 (생성된 인터페이스를 만족 — [02강](02-types-and-interfaces.md)!)

```go
func (s *server) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.User, error) {
    return &userpb.User{Id: req.Id, Name: "로지"}, nil
}
```

### 4단계: 클라이언트 호출 (원격인데 로컬 함수처럼)

```go
resp, err := client.GetUser(ctx, &userpb.GetUserRequest{Id: 1})
// resp.Name == "로지" — 네트워크 너머 서버를 함수처럼 부름
```

> 서버/클라이언트 전체 코드는 [`examples/09-grpc/README.md`](../examples/09-grpc/README.md)에 있습니다.

---

## 3. 4가지 통신 방식

gRPC는 HTTP/2 스트리밍 덕분에 4가지를 지원합니다:

1. **Unary** — 일반 요청 1 → 응답 1 (위 `GetUser`)
2. **Server streaming** — 요청 1 → 응답 여러 개 (예: 실시간 피드, 대량 목록)
3. **Client streaming** — 요청 여러 개 → 응답 1 (예: 업로드)
4. **Bidirectional** — 양방향 스트림 (예: 채팅)

예제 `.proto` 의 `ListUsers` 가 server streaming입니다.

---

## 4. 실무 팁

- 에러는 `status.Errorf(codes.NotFound, "...")` 로 gRPC 상태 코드에 매핑합니다. ([04강](04-errors-and-context.md) 에러와 연결)
- **인터셉터**(gRPC의 미들웨어, [06강](06-http-server.md) 미들웨어와 같은 개념)로 로깅/인증/메트릭을 붙입니다.
- `.proto` 는 **하위 호환**을 지키세요: 필드 번호를 삭제/재사용하지 말고 **새 필드만 추가**.
- 브라우저는 gRPC를 직접 못 씁니다 → 필요하면 `grpc-gateway` 로 REST를 자동 생성하거나 gRPC-Web을 씁니다.

---

## 5. 체크포인트

1. gRPC가 내부 서비스 통신에서 REST보다 선호되는 이유 2가지는?
2. `.proto` 의 필드 번호(`= 1`)는 왜 함부로 바꾸면 안 되나요?
3. gRPC의 4가지 통신 방식은?
4. gRPC 서버 코드를 우리가 직접 다 작성하나요?

<details>
<summary>정답 보기</summary>

1. 바이너리(protobuf)라 작고 빠르며, `.proto` 로 엄격한 타입 계약 + 코드 자동 생성이 됩니다. (HTTP/2 스트리밍도 정답)
2. 바이너리 와이어에서 필드를 식별하는 태그라, 바꾸면 기존 클라이언트와 호환이 깨집니다.
3. Unary, Server streaming, Client streaming, Bidirectional.
4. 아니요. `.proto` 에서 대부분 생성되고, 우리는 비즈니스 로직(메서드 본문)만 채웁니다.
</details>

---

## 6. 실습 과제

1. **읽기:** [`user.proto`](../examples/09-grpc/user.proto)와 [README](../examples/09-grpc/README.md)의 서버/클라이언트 코드를 읽고, "요청→응답"이 어떻게 이어지는지 그려보세요.
2. **(도구 있으면) 실행:** README의 준비 순서를 따라 코드 생성 → 서버·클라이언트 실행까지 해보세요.
3. **설계 연습:** [07강](07-database.md)의 DB store를 gRPC 서버 뒤에 붙인다면 `GetUser` 구현이 어떻게 바뀔지 코드로 스케치하세요.

> 다음: [10. 관측성](10-observability.md)
