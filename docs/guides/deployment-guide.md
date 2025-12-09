# 🚀 Guia de Deployment e Operações - Shantilly Layout Manager

**Versão**: 1.0.0  
**Data**: 2025-12-09  
**Objetivo**: Guia completo para deployment, operações e administração em produção

---

## 📋 Índice

1. [Preparação para Produção](#preparação-para-produção)
2. [Deployment Strategies](#deployment-strategies)
3. [Configuração de Ambiente](#configuração-de-ambiente)
4. [Monitoramento e Observabilidade](#monitoramento-e-observabilidade)
5. [Backup e Recovery](#backup-e-recovery)
6. [Segurança](#segurança)
7. [Performance Tuning](#performance-tuning)
8. [Troubleshooting em Produção](#troubleshooting-em-produção)
9. [Manutenção Preventiva](#manutenção-preventiva)
10. [SLA e Disponibilidade](#sla-e-disponibilidade)

---

## 🎯 Preparação para Produção

### Checklist de Pré-Produção

#### ✅ Configurações Obrigatórias
- [ ] **Variáveis de Ambiente**: Todas as configurações sensíveis movidas para env vars
- [ ] **Configuração de Logging**: Níveis apropriados para produção (info, warn, error)
- [ ] **Timeout Configuration**: Timeouts definidos para operações de rede
- [ ] **Memory Limits**: Limites de memória configurados adequadamente
- [ ] **SSL/TLS**: Certificados configurados para modo remoto
- [ ] **Authentication**: Sistema de autenticação implementado

#### ✅ Performance
- [ ] **Benchmarks**: Performance testada em ambiente similar à produção
- [ ] **Memory Profiling**: Análise de uso de memória concluída
- [ ] **CPU Profiling**: Gargalos de CPU identificados e otimizados
- [ ] **Connection Pooling**: Pool de conexões configurado adequadamente

#### ✅ Segurança
- [ ] **Dependency Scanning**: Vulnerabilidades nas dependências verificadas
- [ ] **Code Analysis**: Análise estática de código realizada
- [ ] **Secret Management**: Segredos não hardcoded
- [ ] **Input Validation**: Validação robusta de todas as entradas

#### ✅ Observabilidade
- [ ] **Metrics**: Métricas de negócio e técnicas implementadas
- [ ] **Logging**: Logs estruturados configurados
- [ ] **Tracing**: Distributed tracing configurado (se aplicável)
- [ ] **Health Checks**: Endpoints de health check implementados

### Estrutura de Diretórios para Produção

```
/opt/shantilly/
├── bin/
│   ├── shantilly              # Binário principal
│   └── shantilly-admin        # Ferramentas administrativas
├── config/
│   ├── production.yaml        # Configuração de produção
│   ├── environments/          # Configurações por ambiente
│   │   ├── development.yaml
│   │   ├── staging.yaml
│   │   └── production.yaml
│   └── templates/             # Templates de configuração
├── logs/
│   ├── application.log        # Logs da aplicação
│   ├── error.log             # Logs de erro
│   └── audit.log             # Logs de auditoria
├── data/
│   ├── cache/                # Cache da aplicação
│   ├── temp/                 # Arquivos temporários
│   └── backups/              # Backups automáticos
├── themes/
│   ├── production-theme.yaml # Tema de produção
│   └── custom-themes/        # Temas customizados
└── plugins/
    ├── official/             # Plugins oficiais
    └── custom/               # Plugins customizados
```

### Variáveis de Ambiente de Produção

```bash
# /opt/shantilly/.env
# Configurações de aplicação
SHANTILLY_ENV=production
SHANTILLY_LOG_LEVEL=info
SHANTILLY_LOG_FORMAT=json

# Configurações de rede
SHANTILLY_BIND_ADDRESS=0.0.0.0
SHANTILLY_PORT=8080
SHANTILLY_READ_TIMEOUT=30s
SHANTILLY_WRITE_TIMEOUT=30s

# Configurações de segurança
SHANTILLY_JWT_SECRET=${JWT_SECRET_KEY}
SHANTILLY_ENCRYPTION_KEY=${ENCRYPTION_KEY}
SHANTILLY_SESSION_TIMEOUT=3600

# Configurações de banco de dados
SHANTILLY_DB_HOST=postgres.internal
SHANTILLY_DB_PORT=5432
SHANTILLY_DB_NAME=shantilly_prod
SHANTILLY_DB_USER=${DB_USER}
SHANTILLY_DB_PASSWORD=${DB_PASSWORD}
SHANTILLY_DB_SSL_MODE=require
SHANTILLY_DB_MAX_CONNECTIONS=25
SHANTILLY_DB_MAX_IDLE_CONNECTIONS=5

# Configurações de cache
SHANTILLY_CACHE_TYPE=redis
SHANTILLY_CACHE_HOST=redis.internal
SHANTILLY_CACHE_PORT=6379
SHANTILLY_CACHE_PASSWORD=${CACHE_PASSWORD}
SHANTILLY_CACHE_TTL=3600

# Configurações de monitoramento
SHANTILLY_METRICS_ENABLED=true
SHANTILLY_METRICS_PORT=9090
SHANTILLY_HEALTH_CHECK_ENABLED=true
SHANTILLY_TRACING_ENABLED=true

# Configurações de backup
SHANTILLY_BACKUP_ENABLED=true
SHANTILLY_BACKUP_SCHEDULE="0 2 * * *"  # Daily at 2 AM
SHANTILLY_BACKUP_RETENTION_DAYS=30
SHANTILLY_BACKUP_S3_BUCKET=${BACKUP_S3_BUCKET}
SHANTILLY_BACKUP_S3_REGION=${BACKUP_S3_REGION}

# Configurações de notificações
SHANTILLY_ALERT_WEBHOOK=${ALERT_WEBHOOK_URL}
SHANTILLY_EMAIL_FROM=noreply@shantilly.dev
SHANTILLY_EMAIL_SMTP_HOST=smtp.internal
SHANTILLY_EMAIL_SMTP_PORT=587
SHANTILLY_EMAIL_USERNAME=${EMAIL_USERNAME}
SHANTILLY_EMAIL_PASSWORD=${EMAIL_PASSWORD}
```

---

## 🏗️ Deployment Strategies

### 1. Deployment Blue-Green

```bash
#!/bin/bash
# scripts/deploy-blue-green.sh

set -e

APP_NAME="shantilly"
BLUE_VERSION=$1
GREEN_VERSION=$2

echo "🚀 Iniciando deployment Blue-Green..."

# Verificar se as versões existem
if [ ! -f "/opt/releases/${APP_NAME}-${BLUE_VERSION}" ]; then
    echo "❌ Versão azul não encontrada: ${BLUE_VERSION}"
    exit 1
fi

if [ ! -f "/opt/releases/${APP_NAME}-${GREEN_VERSION}" ]; then
    echo "❌ Versão verde não encontrada: ${GREEN_VERSION}"
    exit 1
fi

# Backup da versão atual
CURRENT_VERSION=$(systemctl show --property=MainPID ${APP_NAME} | cut -d= -f2)
echo "📦 Criando backup da versão atual..."
cp /opt/shantilly/bin/shantilly /opt/backups/shantilly-$(date +%Y%m%d-%H%M%S)

# Deploy versão verde
echo "🔧 Deploying versão verde: ${GREEN_VERSION}"
cp /opt/releases/${APP_NAME}-${GREEN_VERSION} /opt/shantilly/bin/shantilly
chmod +x /opt/shantilly/bin/shantilly

# Teste de saúde
echo "🏥 Verificando saúde da nova versão..."
sleep 5

if systemctl is-active --quiet ${APP_NAME}; then
    echo "✅ Nova versão está healthy"
    
    # Executar smoke tests
    if /opt/shantilly/bin/shantilly health-check; then
        echo "✅ Smoke tests passaram"
        
        # Migrar tráfego para versão verde
        echo "🔄 Migrando tráfego para versão verde..."
        systemctl reload nginx  # ou load balancer
        
        echo "✅ Deployment Blue-Green concluído com sucesso!"
        echo "📊 Azul: ${BLUE_VERSION} | Verde: ${GREEN_VERSION}"
    else
        echo "❌ Smoke tests falharam. Rollback necessário."
        /opt/shantilly/bin/shantilly rollback
        exit 1
    fi
else
    echo "❌ Nova versão não está healthy. Rollback automático."
    /opt/shantilly/bin/shantilly rollback
    exit 1
fi
```

### 2. Rolling Deployment

```bash
#!/bin/bash
# scripts/deploy-rolling.sh

set -e

NEW_VERSION=$1
MAX_UNAVAILABLE=${2:-1}
MAX Surge=${3:-1}

echo "🚀 Iniciando rolling deployment para versão ${NEW_VERSION}..."

# Verificar pré-requisitos
if ! kubectl get deployment shantilly &>/dev/null; then
    echo "❌ Deployment shantilly não encontrado"
    exit 1
fi

# Verificar se a nova imagem existe
if ! docker pull shantilly:${NEW_VERSION}; then
    echo "❌ Imagem shantilly:${NEW_VERSION} não encontrada"
    exit 1
fi

# Executar rolling update
echo "🔄 Executando rolling update..."
kubectl set image deployment/shantilly \
    shantilly=shantilly:${NEW_VERSION} \
    --record

# Aguardar conclusão
echo "⏳ Aguardando conclusão do rolling update..."
kubectl rollout status deployment/shantilly --timeout=300s

# Verificar se rollout foi bem-sucedido
if [ $? -eq 0 ]; then
    echo "✅ Rolling deployment concluído com sucesso!"
    
    # Executar smoke tests
    echo "🧪 Executando smoke tests..."
    if /opt/shantilly/bin/shantilly smoke-test; then
        echo "✅ Smoke tests passaram"
    else
        echo "❌ Smoke tests falharam. Rollback necessário."
        kubectl rollout undo deployment/shantilly
        exit 1
    fi
else
    echo "❌ Rolling deployment falhou"
    kubectl rollout undo deployment/shantilly
    exit 1
fi
```

### 3. Canary Deployment

```yaml
# kubernetes/canary-deployment.yaml
apiVersion: argoproj.io/v1alpha1
kind: Rollout
metadata:
  name: shantilly-rollout
spec:
  replicas: 10
  strategy:
    canary:
      steps:
      - setWeight: 10
      - pause: {duration: 30s}
      - setWeight: 50
      - pause: {duration: 60s}
      - setWeight: 100
      canaryService: shantilly-canary
      stableService: shantilly-stable
  selector:
    matchLabels:
      app: shantilly
  template:
    metadata:
      labels:
        app: shantilly
    spec:
      containers:
      - name: shantilly
        image: shantilly:stable
---
# Service para versões Canary
apiVersion: v1
kind: Service
metadata:
  name: shantilly-canary
spec:
  selector:
    app: shantilly
    version: canary
  ports:
  - port: 80
    targetPort: 8080
---
# Service para versões Stable
apiVersion: v1
kind: Service
metadata:
  name: shantilly-stable
spec:
  selector:
    app: shantilly
    version: stable
  ports:
  - port: 80
    targetPort: 8080
```

---

## ⚙️ Configuração de Ambiente

### 1. Configuração Multi-Ambiente

```yaml
# config/environments/production.yaml
metadata:
  environment: "production"
  version: "1.0.0"

globals:
  theme:
    name: "production"
    primary: "#1E3A8A"
    background: "#FFFFFF"
    foreground: "#1F2937"
  
  quality:
    test_coverage: 85
    error_handling: "strict"
    performance_monitoring: true
    security_scan: true
  
  monitoring:
    logging:
      level: "info"
      format: "json"
      output: "file"
      file_path: "/var/log/shantilly/application.log"
    metrics:
      enabled: true
      endpoint: "http://prometheus:9090"
      interval: 30s
    alerting:
      enabled: true
      webhook: "${ALERT_WEBHOOK_URL}"
      email: "${ALERT_EMAIL}"
  
  security:
    jwt_secret: "${JWT_SECRET}"
    encryption_key: "${ENCRYPTION_KEY}"
    session_timeout: 3600
    max_login_attempts: 5
    rate_limiting: true
  
  performance:
    cache_enabled: true
    cache_ttl: 3600
    connection_pool_size: 25
    query_timeout: 30s
    batch_size: 100

# config/environments/staging.yaml
metadata:
  environment: "staging"
  version: "1.0.0"

globals:
  theme:
    name: "staging"
    primary: "#7C3AED"
    background: "#F9FAFB"
    foreground: "#374151"
  
  quality:
    test_coverage: 80
    error_handling: "strict"
    performance_monitoring: true
    security_scan: false  # Desabilitado em staging
  
  monitoring:
    logging:
      level: "debug"
      format: "text"
      output: "stdout"  # Logs para console em staging
    metrics:
      enabled: true
      endpoint: "http://prometheus-staging:9090"
    alerting:
      enabled: false  # Alertas desabilitados em staging
  
  security:
    jwt_secret: "${STAGING_JWT_SECRET}"
    encryption_key: "${STAGING_ENCRYPTION_KEY}"
    session_timeout: 7200  # Sessões mais longas em staging
    max_login_attempts: 10
    rate_limiting: false
  
  performance:
    cache_enabled: true
    cache_ttl: 1800
    connection_pool_size: 10
    query_timeout: 60s
    batch_size: 50
```

### 2. Docker Configuration

```dockerfile
# Dockerfile.production
FROM golang:1.21-alpine AS builder

# Instalar dependências
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copiar go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s -extldflags '-static'" \
    -a -installsuffix cgo \
    -o shantilly cmd/layout-manager/main.go

# Imagem final
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copiar binário
COPY --from=builder /app/shantilly .

# Copiar configurações
COPY config/ ./config/
COPY templates/ ./templates/

# Criar usuário não-root
RUN addgroup -g 1001 shantilly && \
    adduser -D -u 1001 -G shantilly shantilly

# Definir permissões
RUN chown -R shantilly:shantilly /root/
USER shantilly

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ./shantilly health-check

EXPOSE 8080

CMD ["./shantilly", "run", "--config", "config/production.yaml"]
```

```yaml
# docker-compose.production.yml
version: '3.8'

services:
  shantilly:
    build:
      context: .
      dockerfile: Dockerfile.production
    image: shantilly:1.0.0
    container_name: shantilly-prod
    restart: unless-stopped
    environment:
      - SHANTILLY_ENV=production
      - SHANTILLY_DB_HOST=postgres
      - SHANTILLY_REDIS_HOST=redis
    volumes:
      - ./logs:/var/log/shantilly
      - ./data:/var/lib/shantilly
      - ./config/production.yaml:/opt/shantilly/config/production.yaml:ro
    ports:
      - "8080:8080"
    networks:
      - shantilly-network
    depends_on:
      - postgres
      - redis
    healthcheck:
      test: ["CMD", "./shantilly", "health-check"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  postgres:
    image: postgres:15-alpine
    container_name: shantilly-postgres
    restart: unless-stopped
    environment:
      POSTGRES_DB:_USER: ${      POSTGRES shantilly
DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init-scripts:/docker-entrypoint-initdb.d:ro
    networks:
      - shantilly-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER} -d shantilly"]
      interval: 30s
      timeout: 10s
      retries: 3

  redis:
    image: redis:7-alpine
    container_name: shantilly-redis
    restart: unless-stopped
    command: redis-server --appendonly yes --requirepass ${REDIS_PASSWORD}
    volumes:
      - redis_data:/data
    networks:
      - shantilly-network
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 30s
      timeout: 10s
      retries: 3

  nginx:
    image: nginx:alpine
    container_name: shantilly-nginx
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
      - ./nginx/ssl:/etc/nginx/ssl:ro
      - ./logs/nginx:/var/log/nginx
    networks:
      - shantilly-network
    depends_on:
      - shantilly

volumes:
  postgres_data:
  redis_data:

networks:
  shantilly-network:
    driver: bridge
```

### 3. Kubernetes Deployment

```yaml
# kubernetes/production.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shantilly
  labels:
    app: shantilly
    version: v1.0.0
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 1
  selector:
    matchLabels:
      app: shantilly
  template:
    metadata:
      labels:
        app: shantilly
        version: v1.0.0
    spec:
      containers:
      - name: shantilly
        image: shantilly:1.0.0
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: SHANTILLY_ENV
          value: "production"
        - name: SHANTILLY_DB_HOST
          valueFrom:
            secretKeyRef:
              name: shantilly-secrets
              key: db-host
        - name: SHANTILLY_DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: shantilly-secrets
              key: db-password
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
        volumeMounts:
        - name: config-volume
          mountPath: /opt/shantilly/config
          readOnly: true
        - name: logs-volume
          mountPath: /var/log/shantilly
        - name: data-volume
          mountPath: /var/lib/shantilly
      volumes:
      - name: config-volume
        configMap:
          name: shantilly-config
      - name: logs-volume
        emptyDir: {}
      - name: data-volume
        persistentVolumeClaim:
          claimName: shantilly-data-pvc
      securityContext:
        runAsNonRoot: true
        runAsUser: 1001
        fsGroup: 1001

---
apiVersion: v1
kind: Service
metadata:
  name: shantilly-service
  labels:
    app: shantilly
spec:
  selector:
    app: shantilly
  ports:
  - port: 80
    targetPort: 8080
    name: http
  type: ClusterIP

---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: shantilly-ingress
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  tls:
  - hosts:
    - shantilly.exemplo.com
    secretName: shantilly-tls
  rules:
  - host: shantilly.exemplo.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: shantilly-service
            port:
              number: 80

---
apiVersion: v1
kind: ConfigMap
metadata:
  name: shantilly-config
data:
  production.yaml: |
    metadata:
      environment: "production"
    globals:
      theme:
        name: "production"
      monitoring:
        logging:
          level: "info"
          format: "json"
        metrics:
          enabled: true

---
apiVersion: v1
kind: Secret
metadata:
  name: shantilly-secrets
type: Opaque
stringData:
  db-host: "postgres-service"
  db-password: "your-secure-password"
  jwt-secret: "your-jwt-secret"
  encryption-key: "your-encryption-key"

---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: shantilly-data-pvc
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
  storageClassName: fast-ssd
```

---

## 📊 Monitoramento e Observabilidade

### 1. Configuração de Métricas

```yaml
# config/monitoring.yaml
monitoring:
  # Configuração de métricas
  metrics:
    enabled: true
    endpoint: "http://prometheus:9090"
    interval: 30s
    timeout: 10s
    collectors:
      - "application"
      - "performance"
      - "business"
      - "infrastructure"

  # Métricas customizadas
  custom_metrics:
    # Métricas de negócio
    business:
      - name: "shantilly_configs_created_total"
        type: "counter"
        help: "Total de configurações criadas"
        labels: ["environment", "user_type"]
      
      - name: "shantilly_deployments_duration_seconds"
        type: "histogram"
        help: "Duração dos deployments"
        buckets: [1, 5, 10, 30, 60, 300, 600, 1800]
        labels: ["environment", "deployment_type"]
      
      - name: "shantilly_active_users"
        type: "gauge"
        help: "Usuários ativos na interface"
        labels: ["session_type"]

    # Métricas técnicas
    technical:
      - name: "shantilly_memory_usage_bytes"
        type: "gauge"
        help: "Uso de memória em bytes"
        labels: ["type"]  # heap, stack, goroutines
      
      - name: "shantilly_goroutines_count"
        type: "gauge"
        help: "Número de goroutines ativas"
      
      - name: "shantilly_gc_duration_seconds"
        type: "histogram"
        help: "Duração da coleta de lixo"
        buckets: [0.001, 0.01, 0.1, 1, 10]
      
      - name: "shantilly_request_duration_seconds"
        type: "histogram"
        help: "Duração das requisições HTTP"
        buckets: [0.01, 0.05, 0.1, 0.5, 1, 2, 5]
        labels: ["method", "endpoint", "status_code"]

  # Alertas
  alerting:
    enabled: true
    rules:
      - alert: "HighMemoryUsage"
        expr: "shantilly_memory_usage_bytes > 500*1024*1024"  # 500MB
        for: "5m"
        labels:
          severity: "warning"
        annotations:
          summary: "Alto uso de memória detectado"
          description: "Shantilly está usando mais de 500MB de memória"
      
      - alert: "HighErrorRate"
        expr: "rate(shantilly_requests_total{status_code=~'5..'}[5m]) > 0.1"
        for: "2m"
        labels:
          severity: "critical"
        annotations:
          summary: "Alta taxa de erros"
          description: "Taxa de erros > 10% nos últimos 5 minutos"
      
      - alert: "SlowResponseTime"
        expr: "histogram_quantile(0.95, shantilly_request_duration_seconds) > 2"
        for: "3m"
        labels:
          severity: "warning"
        annotations:
          summary: "Tempo de resposta lento"
          description: "95º percentil do tempo de resposta > 2s"

  # Dashboards
  dashboards:
    enabled: true
    grafana:
      datasource: "Prometheus"
      refresh_interval: "30s"
      
    # Dashboard de aplicação
    application:
      title: "Shantilly - Application Metrics"
      panels:
        - title: "Requests per Second"
          query: "rate(shantilly_requests_total[1m])"
          type: "graph"
        
        - title: "Error Rate"
          query: "rate(shantilly_requests_total{status_code=~'5..'}[5m]) / rate(shantilly_requests_total[5m])"
          type: "singlestat"
        
        - title: "Response Time P95"
          query: "histogram_quantile(0.95, shantilly_request_duration_seconds)"
          type: "graph"
        
        - title: "Active Users"
          query: "shantilly_active_users"
          type: "singlestat"
```

### 2. Health Checks Avançados

```go
// internal/health/health.go
package health

import (
    "context"
    "database/sql"
    "fmt"
    "net/http"
    "time"
)

type HealthChecker struct {
    db        *sql.DB
    redis     *redis.Client
    httpClient *http.Client
    config    *Config
}

type HealthStatus struct {
    Status     string            `json:"status"`
    Timestamp  time.Time         `json:"timestamp"`
    Version    string            `json:"version"`
    Uptime     string            `json:"uptime"`
    Components map[string]string `json:"components"`
    Metrics    map[string]interface{} `json:"metrics"`
}

func NewHealthChecker(db *sql.DB, redis *redis.Client) *HealthChecker {
    return &HealthChecker{
        db:         db,
        redis:      redis,
        httpClient: &http.Client{Timeout: 5 * time.Second},
        config:     loadConfig(),
    }
}

func (h *HealthChecker) Check(ctx context.Context) *HealthStatus {
    status := &HealthStatus{
        Timestamp: time.Now(),
        Version:   h.config.Version,
        Uptime:    h.calculateUptime(),
        Components: make(map[string]string),
        Metrics:    make(map[string]interface{}),
    }

    // Verificar banco de dados
    if h.checkDatabase(ctx) {
        status.Components["database"] = "healthy"
    } else {
        status.Components["database"] = "unhealthy"
        status.Status = "degraded"
    }

    // Verificar Redis
    if h.checkRedis(ctx) {
        status.Components["redis"] = "healthy"
    } else {
        status.Components["redis"] = "unhealthy"
        status.Status = "degraded"
    }

    // Verificar dependências externas
    if h.checkExternalDependencies(ctx) {
        status.Components["external_apis"] = "healthy"
    } else {
        status.Components["external_apis"] = "degraded"
        status.Status = "degraded"
    }

    // Definir status geral
    if status.Status == "" {
        status.Status = "healthy"
    }

    // Adicionar métricas
    status.Metrics = h.collectMetrics()

    return status
}

func (h *HealthChecker) checkDatabase(ctx context.Context) bool {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    err := h.db.PingContext(ctx)
    return err == nil
}

func (h *HealthChecker) checkRedis(ctx context.Context) bool {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    err := h.redis.Ping(ctx).Err()
    return err == nil
}

func (h *HealthChecker) checkExternalDependencies(ctx context.Context) bool {
    // Verificar APIs externas
    dependencies := []string{
        "https://api.github.com",
        "https://registry.npmjs.org",
    }

    for _, dep := range dependencies {
        req, err := http.NewRequestWithContext(ctx, "GET", dep, nil)
        if err != nil {
            return false
        }

        resp, err := h.httpClient.Do(req)
        if err != nil || resp.StatusCode >= 400 {
            return false
        }
        resp.Body.Close()
    }

    return true
}

func (h *HealthChecker) collectMetrics() map[string]interface{} {
    var m runtime.MemStats
    runtime.ReadMemStats(&m)

    return map[string]interface{}{
        "memory_alloc": m.Alloc,
        "memory_sys":   m.Sys,
        "goroutines":   runtime.NumGoroutine(),
        "gc_pause_ns":  m.PauseNs[(m.NumGC+255)%256],
        "cpu_count":    runtime.NumCPU(),
    }
}

// Endpoint HTTP para health check
func (h *HealthChecker) Handler(w http.ResponseWriter, r *http.Request) {
    status := h.Check(r.Context())
    
    w.Header().Set("Content-Type", "application/json")
    
    switch status.Status {
    case "healthy":
        w.WriteHeader(http.StatusOK)
    case "degraded":
        w.WriteHeader(http.StatusOK)  // Ainda OK, mas com limitações
    default:
        w.WriteHeader(http.StatusServiceUnavailable)
    }
    
    json.NewEncoder(w).Encode(status)
}
```

### 3. Logging Estruturado

```go
// internal/logging/structured.go
package logging

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os"
    "time"
)

type Logger struct {
    level   string
    output  *os.File
    context map[string]interface{}
}

type LogEntry struct {
    Timestamp    time.Time              `json:"timestamp"`
    Level        string                 `json:"level"`
    Message      string                 `json:"message"`
    Component    string                 `json:"component,omitempty"`
    UserID       string                 `json:"user_id,omitempty"`
    SessionID    string                 `json:"session_id,omitempty"`
    RequestID    string                 `json:"request_id,omitempty"`
    Duration     string                 `json:"duration,omitempty"`
    Error        string                 `json:"error,omitempty"`
    Context      map[string]interface{} `json:"context,omitempty"`
}

func NewLogger(level, outputFile string) *Logger {
    var output *os.File
    if outputFile != "" {
        var err error
        output, err = os.OpenFile(outputFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
        if err != nil {
            log.Printf("Erro ao abrir arquivo de log: %v", err)
        }
    }
    
    return &Logger{
        level:   level,
        output:  output,
        context: make(map[string]interface{}),
    }
}

func (l *Logger) WithContext(ctx context.Context) *Logger {
    newLogger := &Logger{
        level:   l.level,
        output:  l.output,
        context: make(map[string]interface{}),
    }
    
    // Copiar contexto existente
    for k, v := range l.context {
        newLogger.context[k] = v
    }
    
    // Adicionar informações do contexto HTTP
    if requestID := ctx.Value("request_id"); requestID != nil {
        newLogger.context["request_id"] = requestID
    }
    
    if userID := ctx.Value("user_id"); userID != nil {
        newLogger.context["user_id"] = userID
    }
    
    if sessionID := ctx.Value("session_id"); sessionID != nil {
        newLogger.context["session_id"] = sessionID
    }
    
    return newLogger
}

func (l *Logger) Info(component, message string, context ...map[string]interface{}) {
    l.log("INFO", component, message, context...)
}

func (l *Logger) Warn(component, message string, context ...map[string]interface{}) {
    l.log("WARN", component, message, context...)
}

func (l *Logger) Error(component, message string, err error, context ...map[string]interface{}) {
    logContext := make(map[string]interface{})
    if err != nil {
        logContext["error"] = err.Error()
    }
    
    if len(context) > 0 {
        for k, v := range context[0] {
            logContext[k] = v
        }
    }
    
    l.log("ERROR", component, message, logContext)
}

func (l *Logger) Debug(component, message string, context ...map[string]interface{}) {
    l.log("DEBUG", component, message, context...)
}

func (l *Logger) log(level, component, message string, context ...map[string]interface{}) {
    // Verificar se deve loggar este nível
    if !l.shouldLog(level) {
        return
    }
    
    entry := LogEntry{
        Timestamp: time.Now(),
        Level:     level,
        Message:   message,
        Component: component,
        Context:   make(map[string]interface{}),
    }
    
    // Adicionar contexto global
    for k, v := range l.context {
        entry.Context[k] = v
    }
    
    // Adicionar contexto específico
    if len(context) > 0 {
        for k, v := range context[0] {
            entry.Context[k] = v
        }
    }
    
    // Serializar e escrever
    jsonData, err := json.Marshal(entry)
    if err != nil {
        log.Printf("Erro ao serializar log: %v", err)
        return
    }
    
    logLine := string(jsonData) + "\n"
    
    if l.output != nil {
        l.output.WriteString(logLine)
    } else {
        log.Println(logLine)
    }
}

func (l *Logger) shouldLog(level string) bool {
    levels := map[string]int{
        "DEBUG": 0,
        "INFO":  1,
        "WARN":  2,
        "ERROR": 3,
    }
    
    currentLevel := levels[l.level]
    messageLevel := levels[level]
    
    return messageLevel >= currentLevel
}

func (l *Logger) Close() {
    if l.output != nil {
        l.output.Close()
    }
}
```

---

## 💾 Backup e Recovery

### 1. Estratégia de Backup Automatizada

```bash
#!/bin/bash
# scripts/backup-automated.sh

set -e

BACKUP_DIR="/opt/backups/shantilly"
DATE=$(date +%Y%m%d_%H%M%S)
RETENTION_DAYS=30
S3_BUCKET="${BACKUP_S3_BUCKET}"
S3_PREFIX="shantilly-backups"

echo "🚀 Iniciando backup automatizado - ${DATE}"

# Criar diretório de backup
mkdir -p "${BACKUP_DIR}/${DATE}"
cd "${BACKUP_DIR}/${DATE}"

# 1. Backup da configuração
echo "📁 Fazendo backup das configurações..."
tar -czf config.tar.gz /opt/shantilly/config/
echo "✅ Configurações salvas"

# 2. Backup do banco de dados
echo "🗄️ Fazendo backup do banco de dados..."
pg_dump -h "${DB_HOST}" -U "${DB_USER}" -d "${DB_NAME}" \
    --no-password --verbose --clean --create \
    > database.sql

# Comprimir backup do banco
gzip database.sql
echo "✅ Banco de dados salvo"

# 3. Backup dos logs importantes
echo "📋 Fazendo backup dos logs..."
tar -czf logs.tar.gz /var/log/shantilly/ --exclude="*.tmp" --exclude="cache/*"
echo "✅ Logs salvos"

# 4. Backup dos dados da aplicação
echo "💾 Fazendo backup dos dados..."
tar -czf application-data.tar.gz /var/lib/shantilly/ --exclude="cache/*" --exclude="temp/*"
echo "✅ Dados da aplicação salvos"

# 5. Criar manifesto de backup
cat > manifest.json << EOF
{
    "timestamp": "${DATE}",
    "version": "$(/opt/shantilly/bin/shantilly --version)",
    "components": {
        "config": "config.tar.gz",
        "database": "database.sql.gz",
        "logs": "logs.tar.gz",
        "application_data": "application-data.tar.gz"
    },
    "checksums": {
        "config.tar.gz": "$(sha256sum config.tar.gz | cut -d' ' -f1)",
        "database.sql.gz": "$(sha256sum database.sql.gz | cut -d' ' -f1)",
        "logs.tar.gz": "$(sha256sum logs.tar.gz | cut -d' ' -f1)",
        "application-data.tar.gz": "$(sha256sum application-data.tar.gz | cut -d' ' -f1)"
    }
}
EOF

# 6. Upload para S3 (se configurado)
if [ -n "${S3_BUCKET}" ]; then
    echo "☁️ Fazendo upload para S3..."
    aws s3 sync . "s3://${S3_BUCKET}/${S3_PREFIX}/${DATE}/" \
        --exclude "*" \
        --include "*.tar.gz" \
        --include "*.sql.gz" \
        --include "manifest.json"
    echo "✅ Upload para S3 concluído"
fi

# 7. Limpeza de backups antigos (local)
echo "🧹 Limpando backups antigos..."
find "${BACKUP_DIR}" -type d -name "*_*" -mtime +${RETENTION_DAYS} -exec rm -rf {} +
echo "✅ Limpeza concluída"

# 8. Verificação da integridade
echo "🔍 Verificando integridade dos backups..."
if sha256sum -c manifest.json; then
    echo "✅ Integridade verificada"
else
    echo "❌ Erro na verificação de integridade"
    exit 1
fi

# 9. Relatório de backup
cat > backup-report.txt << EOF
Relatório de Backup - ${DATE}
=====================================

Status: ✅ SUCESSO
Componentes:
- Configurações: $(ls -lh config.tar.gz | awk '{print $5}')
- Banco de Dados: $(ls -lh database.sql.gz | awk '{print $5}')
- Logs: $(ls -lh logs.tar.gz | awk '{print $5}')
- Dados: $(ls -lh application-data.tar.gz | awk '{print $5}')

Total: $(du -sh . | awk '{print $1}')

Localização: ${BACKUP_DIR}/${DATE}
$(if [ -n "${S3_BUCKET}" ]; then echo "S3: s3://${S3_BUCKET}/${S3_PREFIX}/${DATE}/"; fi)

Executado por: $(whoami)
Timestamp: $(date)
EOF

echo "📊 Backup concluído com sucesso!"
echo "📊 Relatório salvo em: backup-report.txt"
```

### 2. Processo de Recovery

```bash
#!/bin/bash
# scripts/restore-from-backup.sh

set -e

BACKUP_DATE=$1
BACKUP_DIR="/opt/backups/shantilly"
TARGET_DIR="/tmp/shantilly-restore-${BACKUP_DATE}"

if [ -z "${BACKUP_DATE}" ]; then
    echo "❌ Uso: $0 <YYYYMMDD_HHMMSS>"
    echo "Backups disponíveis:"
    ls -1 "${BACKUP_DIR}" | grep -E '^[0-9]{8}_[0-9]{6}$' || echo "Nenhum backup encontrado"
    exit 1
fi

BACKUP_PATH="${BACKUP_DIR}/${BACKUP_DATE}"

if [ ! -d "${BACKUP_PATH}" ]; then
    echo "❌ Backup não encontrado: ${BACKUP_PATH}"
    exit 1
fi

echo "🚨 INICIANDO PROCESSO DE RESTAURAÇÃO"
echo "⚠️  ATENÇÃO: Este processo irá substituir configurações atuais!"
echo "Data do backup: ${BACKUP_DATE}"
echo ""

read -p "Continuar? (y/N): " -n 1 -r
echo ""

if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "❌ Restauração cancelada pelo usuário"
    exit 1
fi

# Criar diretório temporário
mkdir -p "${TARGET_DIR}"
cd "${TARGET_DIR}"

echo "📁 Extraindo backup..."

# Copiar arquivos do backup
cp -r "${BACKUP_PATH}"/* .

# Verificar integridade
echo "🔍 Verificando integridade..."
if [ -f "manifest.json" ]; then
    if sha256sum -c <(grep -v '^{' manifest.json | grep -v '^}'); then
        echo "✅ Integridade verificada"
    else
        echo "❌ Erro na verificação de integridade"
        exit 1
    fi
else
    echo "⚠️  Manifesto não encontrado, pulando verificação"
fi

# Parar serviço
echo "⏹️  Parando serviço Shantilly..."
systemctl stop shantilly

# Backup das configurações atuais (por segurança)
echo "💾 Criando backup das configurações atuais..."
cp -r /opt/shantilly/config /opt/shantilly/config.backup.$(date +%Y%m%d_%H%M%S)

# Restaurar configurações
echo "📁 Restaurando configurações..."
tar -xzf config.tar.gz -C /

# Restaurar banco de dados
if [ -f "database.sql.gz" ]; then
    echo "🗄️  Restaurando banco de dados..."
    echo "⚠️  IMPORTANTE: O banco atual será APAGADO!"
    
    read -p "Continuar com restauração do banco? (y/N): " -n 1 -r
    echo ""
    
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        gunzip -c database.sql.gz | psql -h "${DB_HOST}" -U "${DB_USER}" -d postgres
        echo "✅ Banco de dados restaurado"
    else
        echo "⏭️  Pulando restauração do banco de dados"
    fi
fi

# Restaurar dados da aplicação
if [ -f "application-data.tar.gz" ]; then
    echo "💾 Restaurando dados da aplicação..."
    tar -xzf application-data.tar.gz -C /var/lib/shantilly/
    echo "✅ Dados restaurados"
fi

# Restaurar logs (opcional)
if [ -f "logs.tar.gz" ]; then
    echo "📋 Restaurando logs..."
    read -p "Deseja restaurar os logs? (y/N): " -n 1 -r
    echo ""
    
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        tar -xzf logs.tar.gz -C /
        echo "✅ Logs restaurados"
    else
        echo "⏭️  Pulando restauração dos logs"
    fi
fi

# Definir permissões corretas
echo "🔐 Definindo permissões..."
chown -R shantilly:shantilly /opt/shantilly/
chmod +x /opt/shantilly/bin/shantilly

# Reiniciar serviço
echo "▶️  Reiniciando serviço..."
systemctl start shantilly

# Aguardar inicialização
sleep 5

# Verificar se está rodando
if systemctl is-active --quiet shantilly; then
    echo "✅ Serviço iniciado com sucesso"
    
    # Executar verificação de saúde
    if /opt/shantilly/bin/shantilly health-check; then
        echo "✅ Verificação de saúde passou"
        echo "🎉 Restauração concluída com sucesso!"
    else
        echo "⚠️  Serviço iniciado, mas verificação de saúde falhou"
        echo "📊 Verifique os logs em /var/log/shantilly/"
    fi
else
    echo "❌ Erro ao iniciar serviço"
    echo "📊 Verifique os logs em /var/log/shantilly/"
    exit 1
fi

# Limpeza
echo "🧹 Limpando arquivos temporários..."
rm -rf "${TARGET_DIR}"

echo ""
echo "📊 RELATÓRIO DE RESTAURAÇÃO"
echo "=========================="
echo "Data do backup: ${BACKUP_DATE}"
echo "Data da restauração: $(date)"
echo "Status: ✅ CONCLUÍDA"
echo ""
echo "📁 Arquivos restaurados:"
ls -la | grep -E '\.(tar\.gz|sql\.gz)$' | awk '{print "  - " $9 " (" $5 " bytes)"}'
```

---

## 🔒 Segurança

### 1. Configuração de Segurança

```yaml
# config/security.yaml
security:
  # Autenticação
  authentication:
    enabled: true
    method: "jwt"  # jwt, oauth, ldap
    jwt:
      secret: "${JWT_SECRET}"
      algorithm: "HS256"
      expiration: 3600  # 1 hora
      refresh_expiration: 86400  # 24 horas
    session:
      timeout: 3600
      max_concurrent: 3
      cleanup_interval: 300
  
  # Autorização
  authorization:
    enabled: true
    rbac: true
    default_role: "viewer"
    roles:
      admin:
        permissions: ["*"]
      operator:
        permissions: ["read", "update", "deploy"]
      viewer:
        permissions: ["read"]
  
  # Rate Limiting
  rate_limiting:
    enabled: true
    global:
      requests: 1000
      window: 3600  # 1 hora
    per_ip:
      requests: 100
      window: 3600
    per_user:
      requests: 500
      window: 3600
  
  # Criptografia
  encryption:
    enabled: true
    algorithm: "AES-256-GCM"
    key_rotation: 86400  # 24 horas
  
  # Headers de segurança
  headers:
    enabled: true
    strict_transport_security: "max-age=31536000; includeSubDomains"
    content_security_policy: "default-src 'self'"
    x_frame_options: "DENY"
    x_content_type_options: "nosniff"
    referrer_policy: "strict-origin-when-cross-origin"
  
  # Validação de entrada
  input_validation:
    enabled: true
    max_request_size: "10MB"
    allowed_content_types:
      - "application/json"
      - "application/x-yaml"
      - "text/plain"
    sanitize_html: true
    escape_output: true
  
  # Auditoria
  audit:
    enabled: true
    log_level: "info"
    events:
      - "login"
      - "logout"
      - "config_change"
      - "deployment"
      - "user_creation"
      - "permission_change"
    retention: 2592000  # 30 dias
  
  # Configurações de rede
  network:
    allowed_hosts:
      - "localhost"
      - "127.0.0.1"
      - "*.exemplo.com"
    allowed_origins:
      - "https://shantilly.exemplo.com"
    cors:
      enabled: true
      allow_credentials: false
      allowed_methods: ["GET", "POST", "PUT", "DELETE"]
      allowed_headers: ["Authorization", "Content-Type"]
```

### 2. Configuração SSL/TLS

```nginx
# nginx/ssl.conf
server {
    listen 443 ssl http2;
    server_name shantilly.exemplo.com;
    
    # Certificados SSL
    ssl_certificate /etc/nginx/ssl/shantilly.crt;
    ssl_certificate_key /etc/nginx/ssl/shantilly.key;
    
    # Configurações SSL modernas
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512:ECDHE-RSA-AES256-GCM-SHA384:DHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;
    
    # HSTS
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload";
    
    # OCSP Stapling
    ssl_stapling on;
    ssl_stapling_verify on;
    resolver 8.8.8.8 8.8.4.4 valid=300s;
    resolver_timeout 5s;
    
    # Upstream para Shantilly
    upstream shantilly_backend {
        server shantilly:8080 max_fails=3 fail_timeout=30s;
        keepalive 32;
    }
    
    # Headers de segurança
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
    add_header Referrer-Policy "strict-origin-when-cross-origin";
    
    # Rate limiting
    limit_req_zone $binary_remote_addr zone=login:10m rate=5r/m;
    limit_req_zone $binary_remote_addr zone=api:10m rate=100r/m;
    
    # Proxy para Shantilly
    location / {
        proxy_pass http://shantilly_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        
        # Timeouts
        proxy_connect_timeout 30s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
    }
    
    # Rate limiting para endpoints sensíveis
    location /api/auth/login {
        limit_req zone=login burst=10 nodelay;
        proxy_pass http://shantilly_backend;
        # ... proxy headers
    }
    
    location /api/ {
        limit_req zone=api burst=50 nodelay;
        proxy_pass http://shantilly_backend;
        # ... proxy headers
    }
}

# Redirect HTTP to HTTPS
server {
    listen 80;
    server_name shantilly.exemplo.com;
    return 301 https://$server_name$request_uri;
}
```

### 3. Scanner de Vulnerabilidades

```bash
#!/bin/bash
# scripts/security-scan.sh

set -e

echo "🔒 Iniciando scanner de segurança..."

# 1. Scan de vulnerabilidades em dependências
echo "📦 Verificando vulnerabilidades em dependências..."
if command -v govulncheck &> /dev/null; then
    govulncheck ./...
    if [ $? -eq 0 ]; then
        echo "✅ Nenhuma vulnerabilidade encontrada em dependências"
    else
        echo "❌ Vulnerabilidades encontradas em dependências"
        exit 1
    fi
else
    echo "⚠️  govulncheck não encontrado, instalando..."
    go install golang.org/x/vuln/cmd/govulncheck@latest
    govulncheck ./...
fi

# 2. Scan de código estático
echo "🔍 Executando análise estática de código..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint run
    if [ $? -eq 0 ]; then
        echo "✅ Análise estática passou"
    else
        echo "❌ Problemas encontrados na análise estática"
        exit 1
    fi
else
    echo "⚠️  golangci-lint não encontrado"
fi

# 3. Verificar secrets no código
echo "🔑 Verificando se há secrets no código..."
if command -v gitleaks &> /dev/null; then
    gitleaks detect --source . --report-format json --report-path security-report.json
    if [ $? -eq 0 ]; then
        echo "✅ Nenhum secret encontrado"
    else
        echo "❌ Secrets encontrados no código"
        cat security-report.json
        exit 1
    fi
else
    echo "⚠️  gitleaks não encontrado, pulando verificação de secrets"
fi

# 4. Verificar permissões de arquivos
echo "🔐 Verificando permissões de arquivos..."
find /opt/shantilly -type f -name "*.yaml" -o -name "*.yml" | while read file; do
    perms=$(stat -c "%a" "$file")
    if [[ "$perms" =~ ^[0-9]*[2367]$ ]]; then
        echo "⚠️  Permissões permissivas em: $file ($perms)"
    fi
done

# 5. Verificar configuração SSL/TLS
echo "🔒 Verificando configuração SSL/TLS..."
if command -v openssl &> /dev/null; then
    echo | openssl s_client -connect shantilly.exemplo.com:443 -servername shantilly.exemplo.com 2>/dev/null | openssl x509 -noout -dates -subject -issuer
else
    echo "⚠️  OpenSSL não encontrado"
fi

# 6. Teste de penetração básico
echo "🛡️  Executando testes básicos de segurança..."
if command -v nikto &> /dev/null; then
    nikto -h https://shantilly.exemplo.com -output nikto-report.html
    echo "✅ Relatório Nikto salvo em nikto-report.html"
else
    echo "⚠️  Nikto não encontrado, pulando testes de penetração"
fi

echo "🎉 Scanner de segurança concluído!"
```

---

## ⚡ Performance Tuning

### 1. Otimização de Memória

```yaml
# config/performance.yaml
performance:
  # Otimização de memória
  memory:
    gc_percent: 100  # Frequência do GC
    max_heap_size: "512MB"  # Tamanho máximo do heap
    stack_size: "1MB"       # Tamanho da stack por goroutine
    optimization_level: "aggressive"  # conservative, balanced, aggressive
    
    # Cache
    cache:
      enabled: true
      type: "lru"  # lru, fifo, ttl
      max_size: 1000
      ttl: 3600  # 1 hora
      
    # Object pooling
    pooling:
      enabled: true
      buffer_size: 4096
      max_pools: 10
      
  # Otimização de CPU
  cpu:
    max_procs: 0  # 0 = automático (usar todos os cores)
    goroutine_limit: 1000
    
    # Paralelização
    parallel_processing:
      enabled: true
      max_workers: 4
      batch_size: 100
      
  # Otimização de I/O
  io:
    buffer_size: 8192
    max_open_files: 1024
    connection_pooling: true
    max_connections: 100
    
  # Otimização de rede
  network:
    keep_alive: true
    timeout: 30s
    read_timeout: 60s
    write_timeout: 60s
    max_header_bytes: 4096
    
  # Compressão
  compression:
    enabled: true
    algorithm: "gzip"  # gzip, deflate, br
    level: 6  # 1-9
    min_size: 1024  # bytes
```

### 2. Profile e Monitoramento de Performance

```go
// internal/performance/profiler.go
package performance

import (
    "context"
    "fmt"
    "net/http"
    _ "net/http/pprof"  # Import para pprof
    "runtime"
    "sync"
    "time"
)

type Profiler struct {
    mu         sync.Mutex
    enabled    bool
    interval   time.Duration
    maxSamples int
    samples    []Sample
}

type Sample struct {
    Timestamp   time.Time
    MemoryAlloc uint64
    MemorySys   uint64
    Goroutines  int
    GCPause     uint64
    CPUPercent  float64
}

func NewProfiler(interval time.Duration, maxSamples int) *Profiler {
    p := &Profiler{
        enabled:    true,
        interval:   interval,
        maxSamples: maxSamples,
        samples:    make([]Sample, 0, maxSamples),
    }
    
    // Iniciar coleta automática
    go p.startCollection()
    
    return p
}

func (p *Profiler) startCollection() {
    ticker := time.NewTicker(p.interval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            if p.enabled {
                p.collectSample()
            }
        }
    }
}

func (p *Profiler) collectSample() {
    p.mu.Lock()
    defer p.mu.Unlock()
    
    var m runtime.MemStats
    runtime.ReadMemStats(&m)
    
    sample := Sample{
        Timestamp:    time.Now(),
        MemoryAlloc:  m.Alloc,
        MemorySys:    m.Sys,
        Goroutines:   runtime.NumGoroutine(),
        GCPause:      m.PauseNs[(m.NumGC+255)%256],
    }
    
    p.samples = append(p.samples, sample)
    
    // Manter apenas os últimos samples
    if len(p.samples) > p.maxSamples {
        p.samples = p.samples[1:]
    }
}

func (p *Profiler) GetCurrentMetrics() Sample {
    p.mu.Lock()
    defer p.mu.Unlock()
    
    var m runtime.MemStats
    runtime.ReadMemStats(&m)
    
    return Sample{
        Timestamp:   time.Now(),
        MemoryAlloc: m.Alloc,
        MemorySys:   m.Sys,
        Goroutines:  runtime.NumGoroutine(),
        GCPause:     m.PauseNs[(m.NumGC+255)%256],
    }
}

func (p *Profiler) GetHistory() []Sample {
    p.mu.Lock()
    defer p.mu.Unlock()
    
    // Retornar cópia dos samples
    samples := make([]Sample, len(p.samples))
    copy(samples, p.samples)
    return samples
}

func (p *Profiler) GetMetricsSummary() map[string]interface{} {
    current := p.GetCurrent()
    history := p.GetHistory()
    
    if len(history) == 0 {
        return nil
    }
    
    // Calcular estatísticas
    var totalMem uint64
    var maxMem uint64
    var totalGoroutines int
    var maxGoroutines int
    
    for _, sample := range history {
        totalMem += sample.MemoryAlloc
        totalGoroutines += sample.Goroutines
        
        if sample.MemoryAlloc > maxMem {
            maxMem = sample.MemoryAlloc
        }
        
        if sample.Goroutines > maxGoroutines {
            maxGoroutines = sample.Goroutines
        }
    }
    
    avgMem := totalMem / uint64(len(history))
    avgGoroutines := totalGoroutines / len(history)
    
    return map[string]interface{}{
        "current_memory_alloc": current.MemoryAlloc,
        "current_goroutines":  current.Goroutines,
        "avg_memory_alloc":    avgMem,
        "max_memory_alloc":    maxMem,
        "avg_goroutines":      avgGoroutines,
        "max_goroutines":      maxGoroutines,
        "sample_count":        len(history),
        "collection_period":   p.interval.String(),
    }
}

// HTTP handlers para métricas
func (p *Profiler) MetricsHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    summary := p.GetMetricsSummary()
    if summary == nil {
        w.WriteHeader(http.StatusNoContent)
        return
    }
    
    json.NewEncoder(w).Encode(summary)
}

func (p *Profiler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
    switch r.URL.Query().Get("type") {
    case "cpu":
        pprofCPU(w, r)
    case "mem":
        pprofMem(w, r)
    case "goroutine":
        pprofGoroutine(w, r)
    default:
        http.Redirect(w, r, "/debug/pprof/", http.StatusMovedPermanently)
    }
}

func pprofCPU(w http.ResponseWriter, r *http.Request) {
    duration := r.URL.Query().Get("duration")
    if duration == "" {
        duration = "30s"
    }
    
    dur, err := time.ParseDuration(duration)
    if err != nil {
        dur = 30 * time.Second
    }
    
    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("Content-Disposition", `attachment; filename="cpu.pprof"`)
    
    if err := pprofCPUProfile(w, dur); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

func pprofMem(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("Content-Disposition", `attachment; filename="mem.pprof"`)
    
    if err := pprofHeap(w, r); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}
```

### 3. Benchmarks Automatizados

```bash
#!/bin/bash
# scripts/performance-benchmark.sh

set -e

BENCHMARK_DURATION=${1:-60}  # 60 segundos por padrão
CONCURRENT_USERS=${2:-10}    # 10 usuários por padrão

echo "🚀 Iniciando benchmarks de performance..."
echo "Duração: ${BENCHMARK_DURATION}s"
echo "Usuários concurrentes: ${CONCURRENT_USERS}"

# 1. Benchmark de CPU
echo "🖥️  Executando benchmark de CPU..."
go test -bench=BenchmarkCPU -benchtime=${BENCHMARK_DURATION}s -cpuprofile=cpu.prof ./...

# 2. Benchmark de memória
echo "💾 Executando benchmark de memória..."
go test -bench=BenchmarkMemory -benchtime=${BENCHMARK_DURATION}s -memprofile=mem.prof ./...

# 3. Benchmark de configuração YAML
echo "📄 Executando benchmark de parsing YAML..."
go test -bench=BenchmarkYAML -benchtime=${BENCHMARK_DURATION}s ./...

# 4. Benchmark de renderização TUI
echo "🎨 Executando benchmark de renderização..."
go test -bench=BenchmarkRender -benchtime=${BENCHMARK_DURATION}s ./...

# 5. Teste de carga com múltiplos usuários
echo "👥 Executando teste de carga..."
if command -v hey &> /dev/null; then
    hey -n ${CONCURRENT_USERS} -c ${CONCURRENT_USERS} -t ${BENCHMARK_DURATION}s \
        -o csv -report=csv \
        http://localhost:8080/health \
        > load-test-results.csv
    echo "✅ Teste de carga concluído"
else
    echo "⚠️  hey não encontrado, pulando teste de carga"
fi

# 6. Análise de resultados
echo "📊 Analisando resultados..."
go tool pprof cpu.prof
go tool pprof -http=:8081 mem.prof

# Gerar relatório
cat > performance-report.md << EOF
# Relatório de Performance - $(date)

## Benchmarks Executados

### CPU Performance
$(go test -list=BenchmarkCPU | grep -E "BenchmarkCPU" | wc -l) benchmarks executados
Duração: ${BENCHMARK_DURATION}s

### Memory Performance
$(go test -list=BenchmarkMemory | grep -E "BenchmarkMemory" | wc -l) benchmarks executados
Duração: ${BENCHMARK_DURATION}s

### Load Testing
- Usuários concurrentes: ${CONCURRENT_USERS}
- Duração: ${BENCHMARK_DURATION}s
- Resultados salvos em: load-test-results.csv

## Próximos Passos

1. Analisar perfis de CPU e memória
2. Verificar gargalos identificados
3. Otimizar código conforme necessário
4. Re-executar benchmarks
EOF

echo "📊 Relatório salvo em: performance-report.md"
echo "🎉 Benchmarks concluídos!"
```

---

**Última Atualização**: 2025-12-09  
**Versão do Documento**: 1.0.0

---

*Este guia de deployment e operações fornece as informações necessárias para executar o Shantilly Layout Manager em ambiente de produção com alta disponibilidade, segurança e performance.*