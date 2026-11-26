# Repository Guidelines & Layering Contract

本工程为基于 **Go 1.24+** 与 **Kratos v2** 构建的 **Multi-Module Monorepo（单仓多模块）** 微服务工作区。
所有研发与 AI Agent 协作均须严格遵守本文件声明的分层与依赖倒置契约。

---

## 1. 模块划分与目录结构

```text
├── go.work                        Go Workspace 定义（本地零侵入串联多模块）
├── Makefile                       统一研发入口 (api, config, wire, vet, test, build, run, all)
├── atreus/                        基础框架模块 (github.com/atreus-go/atreus)
│   ├── atreus.go                  App 生命周期与优雅停机钩子 (BeforeStart/AfterStart/StopTimeout)
│   ├── config/                    多源配置加载 (YAML 文件 + ATREUS_ 环境变量覆盖)
│   ├── log/                       并发安全 Console / NDJSON 结构化日志，自动注入 OpenTelemetry TraceID/SpanID
│   ├── errors/                    结构化状态码与错误原因封装
│   ├── middleware/                标准中间件链 (recovery -> tracing -> metadata -> logging -> validate -> auth)
│   ├── transport/                 HTTP (/healthz, CORS) 与 gRPC (grpc.health.v1, Reflection) Server/Client 封装
│   └── pkg/                       GORM (慢 SQL 审计与连接池) 与 Redis 客户端构建器
├── idl/                           IDL 契约中心模块 (github.com/atreus-go/idl)
│   ├── third_party/               标准公共 Proto (google/api, validate, errors)
│   ├── openapi.yaml               自动生成的 OpenAPI v3 接口规范
│   └── helloworld/v1/             业务服务 Proto 与生成代码 (pb, http, grpc, validate, errors)
└── app/
    └── helloworld/                遵循 kratos-layout 标准规范的业务微服务
        ├── cmd/helloworld/        入口 main.go 与 Google Wire 依赖注入装配 (wire.go / wire_gen.go)
        ├── configs/config.yaml    运行时配置（严禁提交真实密钥）
        └── internal/
            ├── conf/              配置 Proto 与生成结构
            ├── server/            HTTP / gRPC Server 注册与配置绑定
            ├── service/           传输适配层 (DTO ↔ DO 转换)
            ├── biz/               核心领域层 (DO、Usecase、Repo 接口、ListOption、类型化业务错误)
            └── data/              数据持久化层 (PO、Repo 实现、DO ↔ PO 转换、存储客户端)
```

---

## 2. 严格分层与依赖单向流转规则 (Layering & Dependency Rules)

系统存在三种严格隔离的数据形态，严禁跨层混用：

```text
   Client ──► DTO ──► service ──► DO ──► biz ──► DO ──► data ──► PO ──► Storage
                                  ▲                ▲
                                  │ declares       │ implements
                                  └─── Repo IF ────┘

   DTO (Data Transfer Object) : IDL 生成的 Protobuf Request / Response 消息
   DO  (Domain Object)        : 纯净业务领域模型（无 protobuf 标签、无 ORM/DB 标签）
   PO  (Persistent Object)    : 存储结构模型，严格私有于 internal/data 包内
```

| 层级 | 拥有模型 | 边界转换职责 | 严禁出现的行为或依赖 |
| :--- | :--- | :--- | :--- |
| **`service`** | — | `DTO ↔ DO` | 严禁导入 `data`；严禁接触 PO 或存储客户端；严禁编写业务规则或拼接业务文案 |
| **`biz`** | `DO` | `DO` | 严禁导入 `service` 或 `data`；仅允许导入 `idl/...` 的错误枚举/错误构造函数 |
| **`data`** | `PO` | `DO ↔ PO` | 严禁导入 `service` 或 DTO；查无记录必须返回 `biz.Err...NotFound`，严禁在存储层伪造业务兜底默认值 |
| **`server`** | — | 路由注册 | 仅构造 HTTP/gRPC Server 并注册 Service，不包含任何业务逻辑 |
| **`cmd`** | — | Wire 注入 | 全工程唯一组装各层 `ProviderSet` 的入口 |

---

## 3. 各层实现细则

1. **`service` 层**：
   - 嵌入 `v1.Unimplemented<Resource>Server`。
   - 使用 `convert<Resource>(dto)` 将请求转为 DO，使用 `convert<Resource>Reply(do)` 将结果转为响应 DTO。
2. **`biz` 层**：
   - 声明 `type <Resource>Repo interface`（依赖倒置边界）。
   - 提供 `ListOption`（`ListOffset`、`ListLimit`），避免上层感知底层存储查询原语。
   - 使用 `idl` 生成的类型化错误（如 `v1.ErrorGreetingNotFound`、`v1.IsGreetingNotFound`）。
3. **`data` 层**：
   - `New<Resource>Repo` 返回 `biz.<Resource>Repo` 接口类型，绝不暴露具体结构体。
   - 使用 `new<Resource>(do, ...)` 与 `toBiz(po)` 完成深拷贝转换，防止外部修改污染内部存储状态。
   - 列表分页查询必须具备确定性的全序排序键（例如 `CreatedAt` + 主键），严禁直接遍历无序 `map` 分页。
4. **代码生成与测试规范**：
   - 严禁手改任何 `*.pb.go`、`*.pb.validate.go`、`*_errors.pb.go`、`wire_gen.go`。
   - 每次契约或注入变更后执行 `make all`，确保代码生成、`go vet` 与 `go test -race` 全部通过。
