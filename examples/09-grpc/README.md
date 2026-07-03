# 09-grpc — gRPC 참고 프로젝트

gRPC는 `.proto` 파일에서 **코드를 생성**해 쓰는 방식이라, 실행하려면 도구 설치가 필요합니다.
그래서 이 폴더는 계약 파일([`user.proto`](user.proto))과 이 안내만 둡니다.
아래 순서대로 하면 실제로 돌릴 수 있습니다. (지금 당장 안 돌려도 [Study/09-grpc.md](../../Study/09-grpc.md)로 개념은 이해 가능)

## 준비물 설치

```powershell
# 1) protoc (Protocol Buffers 컴파일러) 설치: https://github.com/protocolbuffers/protobuf/releases
# 2) Go 플러그인 2개
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
# (설치 위치 $GOPATH/bin 이 PATH 에 있어야 합니다)
```

## 코드 생성

```powershell
cd examples/09-grpc
go mod init goplayground/examples/09-grpc   # 아직 없다면
protoc --go_out=. --go-grpc_out=. user.proto
go get google.golang.org/grpc
go mod tidy
```
→ `userpb/` 폴더에 타입/서버스텁/클라이언트스텁이 **자동 생성**됩니다.

## 서버 코드 (server/main.go 로 저장)

```go
package main

import (
	"context"
	"log"
	"net"

	"goplayground/examples/09-grpc/userpb"
	"google.golang.org/grpc"
)

type server struct {
	userpb.UnimplementedUserServiceServer // 필수: 앞으로 추가될 메서드 호환용
}

// Unary 호출 구현
func (s *server) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.User, error) {
	return &userpb.User{Id: req.Id, Name: "로지"}, nil
}

// Server streaming 구현: stream.Send 로 여러 번 응답
func (s *server) ListUsers(_ *userpb.ListUsersRequest, stream userpb.UserService_ListUsersServer) error {
	for i := int64(1); i <= 3; i++ {
		if err := stream.Send(&userpb.User{Id: i, Name: "유저"}); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	lis, _ := net.Listen("tcp", ":50051")
	s := grpc.NewServer()
	userpb.RegisterUserServiceServer(s, &server{})
	log.Println("gRPC 서버: :50051")
	log.Fatal(s.Serve(lis))
}
```

## 클라이언트 코드 (client/main.go 로 저장)

```go
package main

import (
	"context"
	"log"
	"time"

	"goplayground/examples/09-grpc/userpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials())) // 예제라 TLS 없이
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := userpb.NewUserServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 원격 호출인데 로컬 함수처럼 보입니다.
	u, err := client.GetUser(ctx, &userpb.GetUserRequest{Id: 1})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("GetUser -> id=%d name=%s", u.Id, u.Name)
}
```

## 실행

```powershell
# 터미널 1
go run ./server
# 터미널 2
go run ./client
```
