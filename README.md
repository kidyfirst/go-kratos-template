# Atreus Kratos Multi-Module Monorepo

基于 **Go 1.24+** 与 **Kratos v2** 构建的现代化单仓多模块（Multi-Module Monorepo）微服务工程骨架。  
仓库完全独立自洽，**零外部私网仓库依赖**，开箱即支持代码生成、编译期依赖注入、并发竞态测试、OpenAPI v3 规范导出及健康检查。

---

## 架构概览

| 模块目录 | Go Module 路径 | 核心职责 |
| :--- | :--- | :--- |
| [`atreus/`](./atreus) | `github.com/atreus-go/atreus` | **企业级基础框架**：封装 `kratos/v2` 应用生命周期、多源配置（YAML + `ATREUS_` 环境变量覆盖）、Console/NDJSON 双模结构化日志（自动注入 OpenTelemetry `trace.id`/`span.id`）、标准中间件链（`recovery` 含协程堆栈捕获、`tracing`、`metadata`、`logging`、`validate`、`auth`）、HTTP（内置 `/healthz` 与 CORS）与 gRPC（内置 `grpc.health.v1` 与 Reflection）传输层封装，以及带慢查询审计的 GORM / Redis 客户端构建器。 |
| [`idl/`](./idl) | `github.com/atreus-go/idl` | **统一 IDL 契约仓库**：集中管理 Protobuf 定义与 `third_party` 标准依赖，一键生成 Go 消息体、gRPC Stub、Kratos HTTP 路由、PGV 参数校验、类型化业务错误（`protoc-gen-go-errors`）以及 [`openapi.yaml`](./idl/openapi.yaml)。 |
| [`app/helloworld/`](./app/helloworld) | `github.com/atreus-go/app/helloworld` | **标准示范微服务**：严格遵循 [`AGENTS.md`](./AGENTS.md) 中的 `kratos-layout` DDD 干净架构分层（`DTO -> service -> DO -> biz -> DO -> data -> PO`）与 Google Wire 依赖注入。 |

---

## 快速开始

### 1. 一键全量生成、静态检查、编译与竞态测试
```bash
make all
```

常用独立命令：
```bash
make api     # 重新编译 idl/ 下的 Protobuf 与 OpenAPI v3 文档
make config  # 重新编译微服务内部 conf.proto
make wire    # 重新生成 Google Wire 依赖注入代码
make test    # 运行全工作区单元测试 (启用 -race 竞态检测)
make build   # 编译二进制到 app/helloworld/bin/helloworld
make run     # 本地启动 helloworld 服务 (HTTP :8000, gRPC :9000)
```

### 2. 接口调用验证

启动服务（`make run`）后，可通过 `curl` 验证内置探针、经典问候接口与完整 RESTful Greeting 资源 CRUD：

```bash
# 1. 健康检查探针 (Atreus HTTP Server 默认内置)
curl -s http://127.0.0.1:8000/healthz
# {"status":"SERVING"}

# 2. 经典问候接口 (未定制时由 biz 层领域规则生成默认问候)
curl -s http://127.0.0.1:8000/helloworld/Antigravity

# 3. 创建自定义问候资源 (POST /v1/greetings)
curl -s -X POST http://127.0.0.1:8000/v1/greetings \
  -H "Content-Type: application/json" \
  -d '{"name":"Gopher","content":"Hello from refactored Atreus!"}'

# 4. 查询单个资源与分页列表
curl -s http://127.0.0.1:8000/v1/greetings/Gopher
curl -s "http://127.0.0.1:8000/v1/greetings?page_size=10&page_offset=0"

# 5. 更新与删除资源
curl -s -X PATCH http://127.0.0.1:8000/v1/greetings/Gopher \
  -H "Content-Type: application/json" \
  -d '{"content":"Updated greeting message!"}'
curl -s -X DELETE http://127.0.0.1:8000/v1/greetings/Gopher
```

---

## 演进与拆分说明

本工程通过根目录 [`go.work`](./go.work) 将三个独立 Go Module 串联开发。未来如需演进为独立多仓库（Multi-repo）：
1. 将 `atreus/` 与 `idl/` 分别推送至独立 Git 仓库并打语义化版本 Tag（如 `v1.0.0`）；
2. 移除 `app/helloworld/go.mod` 底部的本地 `replace` 指令并更新版本号即可，**业务代码与 import 路径无需改动一行**。
