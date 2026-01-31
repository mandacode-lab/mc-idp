# Mandacode IDP Helm Chart

Mandacode IDP 서비스를 위한 Kubernetes Helm 차트입니다.

## 특징

- **통합 Config 파일**: `config.yaml` 파일을 values에서 생성하여 마운트
- **Secret 관리**: 민감한 정보는 Kubernetes Secret으로 관리
- **환경변수 오버라이드**: config.yaml의 민감한 필드를 환경변수로 오버라이드
- **기존 Secret 지원**: 프로덕션 환경에서 external Secret 사용 가능 (existingSecret)
- **개발/프로덕션 모두 지원**: values 기반 Secret 생성(개발) 및 external Secret 참조(프로덕션)

## 아키텍처

### Config 로딩 방식

애플리케이션은 다음 순서로 설정을 로드합니다:

1. **ConfigMap 마운트**: `/app/config/config.yaml` 파일로 비민감한 설정 로드
2. **환경변수 오버라이드**: 민감한 필드를 환경변수로 덮어쓰기
   - `DB_PASSWORD` - 데이터베이스 비밀번호
   - `ENCRYPTOR_LOCAL_KEY` - 로컬 암호화 키
   - `ENCRYPTOR_AWS_REGION` - AWS 리전
   - `ENCRYPTOR_AWS_SECRET_NAME` - AWS Secrets Manager 이름
   - `JWK_STORE_REDIS_PASSWORD` - JWK Redis 비밀번호
   - `REFRESH_SESSION_STORE_REDIS_PASSWORD` - Refresh Session Redis 비밀번호
   - `TX_SESSION_STORE_REDIS_PASSWORD` - TX Session Redis 비밀번호

## 설치

### 기본 설치

```bash
helm install idp ./chart
```

### 사용자 정의 values로 설치

```bash
helm install idp ./chart -f values-prod.yaml --namespace idp --create-namespace
```

## 설정

### Values 구조

```yaml
# 1. 전체 애플리케이션 설정 (config.yaml)
config:
  logLevel: info
  auth:
    http:
      host: "0.0.0.0"
      port: 8080
    # ...
  db:
    host: localhost
    # ...
# 2. Secret 설정
secrets:
  db:
    password: ""           # 개발용: values에서 직접 설정
    existingSecret: ""     # 프로덕션용: 기존 Secret 참조
    secretKey: password
# 3. 서비스별 설정 (auth, mgmt)
auth:
  replicaCount: 1
  image:
    repository: registry.mandacode.com/mandacode/mc-idp/auth
# ...
```

### Secret 관리

#### 방법 1: Values에서 Secret 생성 (개발용)

```yaml
secrets:
  db:
    password: "dev-password-123"
    # existingSecret 비워둠
```

Helm이 자동으로 Secret을 생성합니다:
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: idp-mc-idp-db
stringData:
  password: dev-password-123
```

#### 방법 2: 기존 Secret 사용 (프로덕션용)

```yaml
secrets:
  db:
    password: ""  # 무시됨
    existingSecret: "production-db-credentials"
    secretKey: "db-password"
```

Deployment에서 기존 Secret을 참조합니다:
```yaml
env:
  - name: DB_PASSWORD
    valueFrom:
      secretKeyRef:
        name: production-db-credentials
        key: db-password
```

## 사용 예제

### 개발 환경

```yaml
# values-dev.yaml
config:
  logLevel: debug
  db:
    host: postgres.default.svc.cluster.local

secrets:
  db:
    password: "dev-password"
  encryptor:
    local:
      key: "dev-32-byte-hex-key"
  jwk:
    store:
      redis:
        password: "dev-redis-pass"
  refresh_session:
    store:
      redis:
        password: "dev-redis-pass"
  tx_session:
    store:
      redis:
        password: "dev-redis-pass"

migration:
  allowDirty: true  # 개발에서는 dirty 허용
```

```bash
helm install idp ./chart -f values-dev.yaml --namespace idp-dev
```

### 프로덕션 환경

```yaml
# values-prod.yaml
config:
  logLevel: info
  db:
    host: prod-db.example.com
    # ...

secrets:
  db:
    existingSecret: "prod-db-credentials"
    secretKey: "password"

  encryptor:
    existingSecret: "prod-aws-credentials"
    secretKeys:
      aws_region: "region"
      aws_secret_name: "secret_name"

  jwk:
    store:
      redis:
        existingSecret: "prod-redis-credentials"
        secretKey: "jwk-password"

  refresh_session:
    store:
      redis:
        existingSecret: "prod-redis-credentials"
        secretKey: "refresh-password"

  tx_session:
    store:
      redis:
        existingSecret: "prod-redis-credentials"
        secretKey: "tx-password"

auth:
  replicaCount: 3
  autoscaling:
    enabled: true
    minReplicas: 3
    maxReplicas: 10
  resources:
    limits:
      cpu: 1000m
      memory: 1Gi
    requests:
      cpu: 500m
      memory: 512Mi

migration:
  allowDirty: false  # 프로덕션에서는 dirty 금지
```

```bash
helm install idp ./chart -f values-prod.yaml --namespace idp-prod
```

## Migration

Migration은 독립된 Job으로 실행되며, 환경변수를 통해 설정됩니다:

```bash
# Migration 상태 확인
kubectl get job -n idp idp-mc-idp-migration

# Migration 로그 확인
kubectl logs -n idp job/idp-mc-idp-migration

# Migration 재실행 (Job 삭제 후)
kubectl delete job -n idp idp-mc-idp-migration
```

### Migration 옵션

- `allowDirty`: `true`로 설정하면 dirty 상태의 DB에서도 migration 실행
- `dryRun`: `true`로 설정하면 실제로 적용하지 않고 시뮬레이션만 실행

## 검증

### Template 렌더링 테스트

```bash
# ConfigMap 확인
helm template test ./chart | grep -A 50 "kind: ConfigMap"

# Secret 확인
helm template test ./chart | grep -A 10 "kind: Secret"

# 생성된 config.yaml 확인
helm template test ./chart | grep -A 100 "config.yaml:"
```

### Values 검증

```bash
# JSON Schema로 values 검증
helm lint ./chart
```

## 업그레이드

```bash
helm upgrade idp ./chart -f values-prod.yaml --namespace idp
```

## 제거

```bash
helm uninstall idp --namespace idp
```

## 트러블슈팅

### Pod가 시작하지 않음

```bash
# Pod 상태 확인
kubectl get pods -n idp

# 로그 확인
kubectl logs -n idp deployment/idp-mc-idp-auth
kubectl logs -n idp deployment/idp-mc-idp-mgmt

# ConfigMap 확인
kubectl get configmap -n idp idp-mc-idp-config -o yaml

# Secret 확인
kubectl get secret -n idp
```

### Config 로딩 실패

1. ConfigMap이 올바르게 생성되었는지 확인:
   ```bash
   kubectl get configmap -n idp idp-mc-idp-config -o yaml
   ```

2. Secret이 올바르게 생성되었는지 확인:
   ```bash
   kubectl get secret -n idp idp-mc-idp-db -o yaml
   ```

3. 환경변수가 올바르게 주입되었는지 확인:
   ```bash
   kubectl exec -n idp deployment/idp-mc-idp-auth -- env | grep DB_
   ```

## 구성 요소

- **Auth Service**: 인증 서비스 (포트 8080)
- **Mgmt Service**: 관리 서비스 (포트 8081)
- **Migration Job**: 데이터베이스 마이그레이션 Job

## 추가 리소스

- [Helm Documentation](https://helm.sh/docs/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)
- 프로젝트 내부 구성: `internal/config/loader.go`, `internal/config/testdata/valid.config.yaml`
