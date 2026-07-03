# ============================================================
# 11강 예제 — Go 서버용 멀티스테이지 Dockerfile
# 이 파일은 examples 모듈의 08-production-server 를 컨테이너 이미지로 만듭니다.
#
# 빌드(예시):  examples 폴더에서
#   docker build -f 11-deploy/Dockerfile -t myserver:1.0.0 .
# 실행:
#   docker run -p 8080:8080 myserver:1.0.0
# 이미지 크기 확인:
#   docker images myserver
# ============================================================

# ---- 1단계: 빌드 ----
FROM golang:1.23 AS build
WORKDIR /src

# 의존성 파일을 먼저 복사 → 이 레이어는 코드가 바뀌어도 캐시가 유지됨(빌드 빨라짐)
COPY go.mod ./
RUN go mod download

# 나머지 소스 복사 후 빌드
COPY . .
# CGO_ENABLED=0 : C 라이브러리 의존이 없는 "순수 정적 바이너리"를 만듦 → 아래 빈 이미지에서도 돎
# GOOS=linux    : 컨테이너(리눅스)용으로 크로스 컴파일
RUN CGO_ENABLED=0 GOOS=linux go build -o /app ./08-production-server

# ---- 2단계: 실행 (바이너리 하나만 담은 초경량 이미지) ----
# distroless/static: 셸도 패키지 매니저도 없는 최소 이미지 → 작고 안전(공격 표면 최소)
FROM gcr.io/distroless/static:nonroot
COPY --from=build /app /app
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app"]

# 결과 이미지는 보통 수 MB. (Node/Python 이미지가 수백 MB 인 것과 대비)
# 이게 가능한 이유 = Go 가 의존성 다 박힌 단일 정적 바이너리를 만들기 때문 (01강).
