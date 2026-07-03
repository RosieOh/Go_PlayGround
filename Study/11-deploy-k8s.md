# 11. 컨테이너 / 쿠버네티스 위에서 운영하기

> 📁 예제 아티팩트: [`examples/11-deploy/Dockerfile`](../examples/11-deploy/Dockerfile), [`examples/11-deploy/deployment.yaml`](../examples/11-deploy/deployment.yaml)
> ⚠️ 실행하려면 Docker(및 로컬 쿠버네티스)가 필요합니다. 지금은 **개념과 파일 구조**만 이해해도 됩니다.
>
> 목표: Go 서버를 **작은 컨테이너 이미지**로 만들고 쿠버네티스에 올리는 흐름을 잡습니다. [01강](01-go-mindset.md)에서 말한 "단일 바이너리"의 위력이 여기서 폭발합니다.

---

## 0. 용어 2개 (컨테이너/쿠버네티스가 처음이면)

- **컨테이너(Docker):** 앱 + 실행 환경을 통째로 담은 "표준 상자". 어느 서버에 올려도 똑같이 돕니다.
- **쿠버네티스(K8s):** 그 상자들을 **여러 서버에 자동으로 배치·복구·확장**해주는 오케스트레이터(지휘자).

Go는 이 둘과 궁합이 최고입니다. 이유는 아래에서.

---

## 1. Go + Docker: 멀티스테이지 빌드

Go의 단일 정적 바이너리 덕분에 **런타임이 필요 없는 초경량 이미지**를 만들 수 있습니다.
예제 [`Dockerfile`](../examples/11-deploy/Dockerfile)의 핵심:

```dockerfile
# 1단계: 빌드 (무거운 Go 컴파일러 이미지 사용)
FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download                    # 의존성 캐시 레이어 (코드 바뀌어도 재사용)
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app ./08-production-server
#   CGO_ENABLED=0 → C 의존 없는 순수 정적 바이너리

# 2단계: 실행 (바이너리 하나만 복사, 텅 빈 이미지)
FROM gcr.io/distroless/static:nonroot  # 셸도 패키지 매니저도 없는 최소 이미지
COPY --from=build /app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
```

**멀티스테이지란?** 1단계(빌드용, 무거움)에서 컴파일하고, **결과 바이너리만** 2단계(실행용, 가벼움)로 복사합니다.
그래서 최종 이미지에는 컴파일러도 소스도 없고 **바이너리 하나만** 남습니다.

- 결과 이미지가 **수 MB** (Node/Python은 수백 MB)
- `scratch`(완전 빈 이미지)나 `distroless` 를 쓸 수 있는 건 **Go가 정적 바이너리**라서
- 셸/패키지 매니저가 없으니 **공격 표면도 작아짐**(보안 이점)

---

## 2. 왜 Go가 "클라우드 네이티브의 언어"인가

Docker, Kubernetes, etcd, Prometheus, Grafana, Terraform, containerd, Helm… **전부 Go로 작성**됐습니다. 이유:

- 단일 바이너리 → 배포 간단
- 낮은 메모리 + 빠른 시작 → 컨테이너에 이상적
- 강력한 동시성([03강](03-concurrency.md)) → 네트워크 서버에 최적
- 크로스 컴파일이 쉬움: `GOOS=linux GOARCH=arm64 go build` 한 줄로 다른 OS/CPU용 빌드

---

## 3. 쿠버네티스 기본 오브젝트 (개념)

| 오브젝트 | 역할 |
|---|---|
| **Pod** | 컨테이너 실행 최소 단위 |
| **Deployment** | Pod를 몇 개 유지할지 선언 (자가 치유, 롤링 업데이트) |
| **Service** | Pod 집합에 안정적인 네트워크 주소 제공 (로드밸런싱) |
| **ConfigMap / Secret** | 설정/비밀값 주입 ([08강](08-production-server.md) 환경변수와 연결) |
| **Ingress** | 외부 트래픽을 Service로 라우팅 |

예제 [`deployment.yaml`](../examples/11-deploy/deployment.yaml)의 핵심:

```yaml
kind: Deployment
spec:
  replicas: 3                    # 서버 인스턴스 3개 유지 (하나 죽으면 자동 복구)
  template:
    spec:
      containers:
        - name: myserver
          image: myserver:1.0.0
          livenessProbe:         # ← 10강 /healthz. 실패 시 파드 재시작
            httpGet: { path: /healthz, port: 8080 }
          readinessProbe:        # ← 10강 /readyz. 실패 시 트래픽만 차단
            httpGet: { path: /healthz, port: 8080 }
          resources:
            requests: { cpu: 100m, memory: 32Mi }   # 최소 보장
            limits:   { cpu: 500m, memory: 64Mi }   # 상한
```

---

## 4. 앞 강의들이 여기서 전부 연결된다 ⭐

지금까지 "왜 이렇게 하나?" 했던 것들이, 사실 **쿠버네티스 위에서 운영하려면 필수**였습니다:

- [08강 graceful shutdown](08-production-server.md) → K8s가 `SIGTERM` 보낼 때 **무중단 롤링 업데이트** 가능
- [08강 환경변수 설정](08-production-server.md) → ConfigMap/Secret 주입과 맞물림
- [10강 헬스체크](10-observability.md) → liveness/readiness probe
- [10강 메트릭](10-observability.md) → Prometheus가 자동 스크레이프

> 즉 이 커리큘럼의 조각들이 **여기서 하나의 그림으로 합쳐집니다.**

---

## 5. GOMAXPROCS 주의 (컨테이너 흔한 함정)

Go는 기본적으로 **호스트 전체 CPU 수**를 보고 스케줄러를 맞춥니다. 하지만 컨테이너는 CPU limit
(`500m` = 0.5코어)이 걸려 있어 **불일치**가 생깁니다(호스트는 16코어인데 컨테이너는 0.5코어만 허용 등).
→ `go.uber.org/automaxprocs` 라이브러리를 import 한 줄만 하면, 컨테이너 CPU limit에 맞춰
`GOMAXPROCS` 를 자동 조정합니다. 실무에서 흔히 넣는 안전장치입니다.

---

## 6. 체크포인트

1. Go가 `scratch`/`distroless` 같은 초소형 이미지를 쓸 수 있는 이유는?
2. Deployment와 Service의 역할 차이는?
3. 멀티스테이지 빌드가 하는 일은?
4. 컨테이너에서 `GOMAXPROCS` 관련 함정은?

<details>
<summary>정답 보기</summary>

1. 의존성이 전부 박힌 정적 바이너리(`CGO_ENABLED=0`)라 OS/런타임 레이어가 필요 없어서.
2. Deployment는 Pod 개수·업데이트를 관리(자가치유/롤링), Service는 그 Pod들에 안정적 주소·로드밸런싱 제공.
3. 무거운 빌드 이미지에서 컴파일하고, 결과 바이너리만 가벼운 실행 이미지로 복사해 최종 이미지를 작게 만듭니다.
4. Go가 호스트 전체 CPU를 기준으로 잡아 컨테이너 CPU limit과 어긋납니다. `automaxprocs`로 보정.
</details>

---

## 7. 실습 과제

1. **읽기:** [`Dockerfile`](../examples/11-deploy/Dockerfile)과 [`deployment.yaml`](../examples/11-deploy/deployment.yaml)의 주석을 한 줄씩 읽으세요.
2. **(도커 있으면) 빌드:** `examples` 폴더에서 `docker build -f 11-deploy/Dockerfile -t myserver:1.0.0 .` 후 `docker images myserver` 로 **이미지 크기**를 확인하세요(수 MB에 놀랄 겁니다).
3. **실행:** `docker run -p 8080:8080 myserver:1.0.0` 후 `curl http://localhost:8080/healthz`.
4. **(도전) K8s:** 로컬 쿠버네티스(kind/minikube)에 `kubectl apply -f 11-deploy/deployment.yaml` 로 배포하고, `kubectl rollout restart deployment/myserver` 로 롤링 업데이트가 무중단인지 확인하세요.

> 다음: [12. 성능 프로파일링](12-profiling.md)
