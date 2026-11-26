# Repository Guidelines & Microservice Development Specification

本仓库是基于 **Go 1.24+**、**Kratos v2** 与自研基础框架 **Atreus** 构建的 **Multi-Module Monorepo（单仓多模块）** 微服务工程。
本文件是全仓库最高优先级的架构与编码契约，所有研发人员与 AI Coding Agents 在新增、修改或重构代码时必须严格遵守，并确保实现与本规范 100% 一致。

---

## 1. 仓库拓扑与模块职责边界

工作区通过根目录 `go.work` 串联三个职责正交的独立模块，**严禁引入任何外部私有网络仓库依赖**：

```text
atreus-layout/
├── AGENTS.md                        # 全仓统一架构与微服务研发规范（本文件）
├── CLAUDE.md -> AGENTS.md           # 跨 AI 工具规范软链
├── go.work                          # Go Workspace 多模块本地联调配置
├── Makefile                         # 全局研发编排入口 (init, api, config, wire, vet, test, build, run, all)
├── atreus/                          # [基础框架模块] module: github.com/atreus-go/atreus
│   ├── AGENTS.md                    # 框架层演进与中间件规范
│   ├── atreus.go                    # App 生命周期、信号监听、StopTimeout 与启停钩子
│   ├── config/                      # 多源配置加载（YAML 文件 + ATREUS_ 环境变量覆盖）
│   ├── log/                         # 线程安全 Console/NDJSON 结构化日志（自动注入 trace.id / span.id）
│   ├── errors/                      # Kratos 状态错误与原因码封装
│   ├── middleware/                  # 标准中间件链 (recovery, tracing, metadata, logging, validate, auth)
│   ├── transport/                   # HTTP (/healthz, CORS) 与 gRPC (Health, Reflection) Server/Client
│   └── pkg/                         # 数据库 GORM（慢查询审计）与 Redis 连接池封装
├── idl/                             # [契约中心模块] module: github.com/atreus-go/idl
│   ├── AGENTS.md                    # Protobuf 与兼容性演进规范
│   ├── Makefile                     # protoc 多插件一键生成脚本
│   ├── openapi.yaml                 # 自动生成的 OpenAPI v3 聚合规范
│   ├── third_party/                 # 标准公共 Proto 依赖 (google/api, validate, errors)
│   └── <domain>/<version>/          # 按领域与版本隔离的接口与错误枚举契约
└── app/                             # [业务微服务目录]
    └── <service>/                   # 遵循 kratos-layout 的独立微服务模块 (如 helloworld)
        ├── AGENTS.md                # 服务级研发规范与检查清单
        ├── Dockerfile               # 多阶段最小化容器构建（非 root 运行 + /healthz 探针）
        ├── Makefile                 # 单服务构建、配置生成、Wire 注入与测试入口
        ├── cmd/<service>/           # 唯一入口 main.go 与 Wire 依赖注入 (wire.go / wire_gen.go)
        ├── configs/config.yaml      # 本地/默认运行时配置（严禁提交任何敏感凭据）
        └── internal/                # 私有业务实现（Go 编译器级外部不可见保护）
            ├── arch_test.go         # AST 架构分层与依赖方向自动化守卫测试
            ├── conf/                # 服务私有配置 Proto 与生成结构
            ├── server/              # HTTP / gRPC Server 实例化与路由挂载
            ├── service/             # 传输适配层 (DTO ↔ DO)
            ├── biz/                 # 领域核心层 (DO, Usecase, Repo IF, Transaction IF, Typed Errors)
            └── data/                # 存储实现层 (PO, Repo Impl, Transaction Impl, DO ↔ PO)
```

### 模块间依赖方向（严禁逆向依赖）
- `atreus`：**零业务感知**，不依赖 `idl`、不依赖任何 `app/*`。
- `idl`：**纯契约与生成桩代码**，不依赖 `atreus`、不依赖任何 `app/*`。
- `app/<service>`：可依赖 `atreus` 与 `idl`；**不同微服务 `app/A` 与 `app/B` 之间严禁直接 import 代码**，跨服务交互必须且只能通过 `idl` 客户端（gRPC / HTTP）完成。

---

## 2. 微服务内部分层与单向依赖铁律（DDD / Clean Architecture）

每个 `app/<service>` 内部严格划分为四层，三种数据模型在边界处显式转换，严禁跨层混用或透传：

```text
   Client ──► DTO ──► service ──► DO ──► biz ──► DO ──► data ──► PO ──► Storage
                                  ▲                ▲
                                  │ declares       │ implements
                                  └─── Repo IF / Transaction IF ───┘
```

- **DTO (Data Transfer Object)**：由 `idl/` 生成的 Protobuf Request / Response 消息结构体，仅停留在 `service` 边界以外。
- **DO (Domain Object)**：声明于 `internal/biz` 的纯 Go 业务领域实体。**严禁携带 `protobuf:"..."`、`gorm:"..."`、`db:"..."`、`redis:"..."` 等任何传输或存储结构体标签**。
- **PO (Persistent Object)**：声明于 `internal/data` 内部的未导出持久化模型（如 `greetingPO` 或 ORM 模型），**严禁逃逸出 `data` 包**。

### 层级职责与禁止项矩阵

| 层级目录 | 拥有对象 | 边界职责 | 允许导入的内部/契约包 | 严禁出现的依赖或坏味道 |
| :--- | :--- | :--- | :--- | :--- |
| **`internal/service`** | 无 | `DTO ↔ DO` 转换、解析 `FieldMask` / 分页参数 | `internal/biz`, `idl/...`, `atreus/log` | 严禁导入 `internal/data`；严禁接触 PO 或 DB/Redis 客户端；严禁编写业务规则或拼接业务文案；严禁重复打印请求出入参访问日志（已由中间件统一处理） |
| **`internal/biz`** | `DO` | 领域校验、业务编排、声明 `Repo` 与 `Transaction` 接口、`ListOption`、领域错误 | `idl/...`（**仅限错误枚举与错误构造函数**）, `atreus/log` | 严禁导入 `internal/service`、`internal/data`、`transport/*`、`gorm`、`redis`；严禁在方法签名中暴露 Protobuf DTO |
| **`internal/data`** | `PO` | 实现 `biz.*Repo` 与 `biz.Transaction`、`DO ↔ PO` 深拷贝、管理 `*Data` 连接 | `internal/biz`, `internal/conf`, `atreus/*` | 严禁导入 `internal/service` 或 DTO 消息；查无数据必须返回 `biz.Err...NotFound`，**严禁在存储层伪造业务默认兜底数据** |
| **`internal/server`** | Server | 读取 `conf.Server` 构造 Atreus HTTP/gRPC Server 并注册 Service | `internal/conf`, `internal/service`, `idl/...`, `atreus/transport/*` | 严禁包含任何业务处理或数据转换逻辑 |
| **`cmd/<service>`** | App | 配置加载、日志初始化、Google Wire 依赖组装、生命周期管理 | `internal/*` 全层 `ProviderSet` | 全工程唯一允许同时引用所有内部层级的包，严禁堆积业务代码 |

> **自动化强约束**：每个微服务的 `internal/arch_test.go` 会在 `make test` 时通过 Go AST 扫描校验上述全部规则，任何反向导包或 DO 标签污染都会直接阻断测试。

---

## 3. 各层编码实现细则

### 3.1 `internal/service`（传输适配层）
1. 结构体必须嵌入 `v1.Unimplemented<Service>Server` 以保证前向兼容，且保持精简（仅持有 Usecase 引用，不持有未使用的冗余字段）。
2. 入站转换统一命名为 `convert<Resource>(in *v1.<Resource>) *biz.<Resource>`（忽略只读服务端时间戳字段）；出站转换统一命名为 `convert<Resource>Reply(in *biz.<Resource>) *v1.<Resource>`（使用 `timestamppb.New` 转换 `time.Time`，删除接口返回 `&emptypb.Empty{}`）。
3. `PATCH` 更新接口支持 `google.protobuf.FieldMask`（`update_mask`）：当客户端传入 `update_mask.paths` 时，先读取当前资源再按掩码合并指定可变字段，最后交由 `biz` 校验持久化。

### 3.2 `internal/biz`（领域核心层）
1. **依赖倒置接口**：在 `biz.go` 中声明通用事务接口 `Transaction`（`InTx(ctx context.Context, fn func(ctx context.Context) error) error`）；在各领域文件中声明 `<Resource>Repo` 仓储接口。
2. **查询选项模式**：在 `biz` 层提供 `ListOption`（`ListOffset`、`ListLimit`、`ResolveListOptions`），统一收敛默认分页大小与最大分页上限（如 `default=20, max=100`），严禁将底层 SQL/ORM 查询构建器泄漏到 `biz` 或 `service`。
3. **类型化领域错误**：错误码统一在 `idl/<domain>/<version>/error_reason.proto` 定义，在 `biz` 中使用 `protoc-gen-go-errors` 生成的 `v1.Error<Reason>(...)` 声明导出错误变量（如 `ErrGreetingNotFound`），使用 `v1.Is<Reason>(err)` 进行错误分支判断。
4. **日志规范**：仅在关键状态写操作或领域异常处使用结构化键值对日志 `uc.log.WithContext(ctx).Infow("msg", "...", "key", val)`，禁止使用非结构化字符串拼接。

### 3.3 `internal/data`（存储持久化层）
1. **接口返回约定**：所有仓储构造函数签名必须返回 `biz` 接口而非具体类型：`func New<Resource>Repo(data *Data, logger log.Logger) biz.<Resource>Repo`；事务构造函数同样返回 `biz.Transaction`。
2. **PO 隔离与深拷贝**：通过包内私有函数 `new<Resource>(do, ...)`（`DO -> PO`）与 `toBiz(po)`（`PO -> DO`）进行双向深拷贝转换，确保调用方修改返回的 DO 绝不污染内存或缓存状态。
3. **上下文传播**：所有存储读写方法第一行必须检查 `if err := ctx.Err(); err != nil { return ..., err }`（或将 `ctx` 传入底层 SQL/Redis 驱动），确保超时与取消信号即时生效。
4. **确定性分页**：列表查询必须具备全序确定性排序键（如 `CreatedAt` 升序 + 唯一主键兜底），严禁直接对无序结构（如 Go `map`）切片分页。

### 3.4 `cmd/<service>`（程序入口与 Wire 注入）
1. `main.go` 必须将启动逻辑封装在 `func run(confPath string) error` 中，确保 `defer cfg.Close()` 与 `defer cleanup()` 在任何错误返回路径上都能确定性执行，避免直接 `panic` 跳过资源清理。
2. `wire.go` 顶部仅使用现代标准构建约束 `//go:build wireinject`（不写已废弃的 `// +build`），并在 `main.go` 标注 `//go:generate wire`。

---

## 4. IDL 与 Protobuf 契约规范

1. **目录与包名**：位于 `idl/<domain>/<version>/<name>.proto`，`package <domain>.<version>;`，`option go_package = "github.com/atreus-go/idl/<domain>/<version>;<version>";`。
2. **双协议与 REST 语义**：
   - 查询单项：`GET /v1/<resources>/{id}`
   - 查询列表：`GET /v1/<resources>`（分页参数 `page_size`、`page_offset`）
   - 创建资源：`POST /v1/<resources>`（`body: "<resource>"`）
   - 局部更新：`PATCH /v1/<resources>/{<resource>.name}`（携带 `google.protobuf.FieldMask update_mask`）
   - 删除资源：`DELETE /v1/<resources>/{id}`（返回 `google.protobuf.Empty`）
3. **参数校验**：所有外部入参字段必须声明 `[(validate.rules)...]` 约束（长度上下限、数值范围、必填项），由 Atreus `validate.Validator()` 中间件在进入 `service` 前自动拦截非法请求并返回 HTTP `400 VALIDATOR_FAILED`。
4. **时间类型**：契约层时间字段一律使用 `google.protobuf.Timestamp`，禁止新增裸 `int64` 时间戳字段。

---

## 5. Atreus 框架集成规范

1. **禁止手拼裸 Kratos Server**：微服务 `internal/server` 必须使用 `atreus/transport/http.NewServer` 与 `atreus/transport/grpc.NewServer`，自动继承固定顺序的标准中间件链：
   `recovery -> tracing -> metadata -> logging -> validate -> [extra...]`。
2. **内置探针约定**：
   - HTTP Server 默认暴露 `GET /healthz` 返回 `200 {"status":"SERVING"}`，业务路由严禁覆盖 `/healthz`。
   - gRPC Server 默认开启 `grpc.health.v1.Health` 与 Server Reflection。
3. **配置与环境变量**：统一通过 `atreus/config.LoadFile(path)` 加载配置，容器化部署时支持以 `ATREUS_` 前缀环境变量动态覆盖配置项，**严禁在 `configs/config.yaml` 中硬编码生产环境密码、Token 或私钥**。

---

## 6. 标准研发操作清单（Workflow Checklists）

### 新增业务资源（Add a Resource）
1. 在 `idl/<domain>/<version>/` 定义资源消息、CRUD RPC 与 `error_reason.proto` 错误码，执行 `make api` 生成 Go 桩代码与 `openapi.yaml`。
2. 在 `internal/biz/` 定义纯净 DO、`<Resource>Repo` 接口与 `<Resource>Usecase`，注册到 `biz.ProviderSet`。
3. 在 `internal/data/` 定义私有 PO、`new<Resource>` / `toBiz` 转换函数并实现 `biz.<Resource>Repo`，注册到 `data.ProviderSet`。
4. 在 `internal/service/` 实现 DTO ↔ DO 转换与 RPC 方法，注册到 `service.ProviderSet`，并在 `internal/server/http.go` 与 `grpc.go` 完成路由注册。
5. 为 `biz`、`data`、`service` 补齐分层隔离单元测试（`*_test.go`），在根目录执行 `make all` 确保生成、静态检查、架构测试与 `-race` 竞态单测全部绿灯。

### 新增独立微服务（Add a Microservice）
1. 在 `app/<new-service>/` 按 `app/helloworld` 标准骨架初始化目录与独立 `go.mod`（`module github.com/atreus-go/app/<new-service>`）。
2. 将 `./app/<new-service>` 加入根目录 `go.work` 的 `use (...)` 列表，并在根 `Makefile` 中接入 `config`、`wire`、`build`、`vet`、`test` 目标。
3. 复制 `internal/arch_test.go` 与服务级 `AGENTS.md`，执行 `make all` 完成全链路验证。

---

## 7. 代码生成、质量门禁与 Git 提交规范

1. **生成文件只读铁律**：严禁手工编辑任何 `*.pb.go`、`*.pb.validate.go`、`*_http.pb.go`、`*_grpc.pb.go`、`*_errors.pb.go`、`wire_gen.go` 与 `idl/openapi.yaml`。所有变更必须修改源 `.proto` 或 `wire.go` 后通过 `make all` 重新生成，且**生成产物必须与源文件在同一个 Commit 中原子提交**。
2. **提交前必跑门禁**：每次提交前必须在仓库根目录运行 `make all`（依次执行 `api -> config -> wire -> vet -> build -> test -race`），零错误、零警告方可提交。
3. **Conventional Commits**：提交信息遵循 `<type>(<scope>): <subject>`（如 `feat(helloworld): ...`、`fix(atreus): ...`、`refactor(idl): ...`、`test: ...`、`docs: ...`）。
