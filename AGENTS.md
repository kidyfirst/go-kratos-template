# Repository Guidelines & Architecture Contract

本项目为基于 Go 语言与 Kratos 微服务生态构建的单仓多模块（Multi-Module Monorepo）工程。
严格遵循 Clean Architecture / DDD 与 kratos-layout 分层规范。

## 1. 仓库布局与职责边界

```text
├── go.work                  Go 工作区，本地统一联调 atreus、idl、app/helloworld
├── Makefile                 全局自动化脚本 (init, api, wire, build, test, run)
├── atreus/                  核心基础框架 (封装 Kratos v2、日志、中间件、传输层、存储客户端)
│   └── go.mod               module: github.com/atreus-go/atreus
├── idl/                     IDL 与 Protobuf 统一契约管理模块
│   ├── third_party/         公共 Proto 依赖 (google/api, validate, errors)
│   ├── helloworld/v1/       业务契约定义 (proto 与自动生成的 pb/http/grpc/errors 代码)
│   └── go.mod               module: github.com/atreus-go/idl
└── app/
    └── helloworld/          基于 kratos-layout 规范实现的微服务
        ├── cmd/             服务入口 main.go 与 Wire 依赖注入 (wire.go, wire_gen.go)
        ├── configs/         服务运行时配置 (config.yaml)
        ├── internal/
        │   ├── conf/        配置 Proto 定义与生成映射
        │   ├── biz/         领域业务模型层 (DO、Usecase、Repo 抽象接口、业务错误)
        │   ├── data/        数据访问层 (PO、Repo 实现、存储资源连接)
        │   ├── service/     契约传输适配层 (实现 IDL 定义的 HTTP/gRPC Server, DTO ↔ DO)
        │   └── server/      HTTP / gRPC 服务装配与 Atreus 中间件绑定
        └── go.mod           module: github.com/atreus-go/app/helloworld
```

## 2. 分层流转与依赖准则 (Layering & Dependency Rules)

系统内三种数据模型在三层间单向流动：
- **DTO (Data Transfer Object)**: IDL Proto 生成的 Request / Response 对象。
- **DO (Domain Object)**: 纯粹的领域业务对象，无 proto 标签，无存储层数据库 tags。
- **PO (Persistent Object)**: 存储持久化对象，严格归 `data` 层所有。

```text
Client ──► DTO ──► service ──► DO ──► biz ──► DO ──► data ──► PO ──► Storage
                               ▲                ▲
                               │ declares       │ implements
                               └─── Repo IF ────┘
```

| 层级 (Layer) | 拥有的核心对象 | 跨边界数据契约 | 严禁引用的内容 |
|:---|:---|:---|:---|
| **service** | 无 | DTO ↔ DO | 严禁接触 PO、严禁直连 DB/Cache 等 Storage Client |
| **biz** | DO | DO | 严禁依赖 service、严禁依赖 data、严禁接触 DTO/PO |
| **data** | PO | DO ↔ PO | 严禁依赖 service、严禁依赖 DTO |
| **cmd** | 依赖注入装配 | 全局依赖 | 仅做 Wire 装配，不写业务逻辑 |

### 各层详细设计约定

1. **service (DTO ↔ DO)**
   - 继承 `Unimplemented<Resource>Server`。
   - 接收 DTO，校验基础入参后调用 `biz` 层的 Usecase。
   - 返回时直接将 DO 装配为 DTO 返回。
   - 绝不编写具体的业务规则。

2. **biz (DO only)**
   - 声明领域对象 `type <Resource> struct`。
   - 声明仓储接口 `type <Resource>Repo interface`，由 data 层实现。
   - 拥有 `type <Resource>Usecase struct` 业务编排逻辑。
   - 拥有类型化业务错误（结合 IDL `error_reason.proto`）。

3. **data (DO ↔ PO)**
   - 实现 `biz.<Resource>Repo` 接口。构造函数必须返回接口：`func New<Resource>Repo(...) biz.<Resource>Repo`。
   - PO 类型只在 `data` 内部流转，通过 `new<Resource>(do)` 与 `toBiz(po)` 进行双向转换。
   - 聚合存储长连接资源（`*Data`）。

4. **server**
   - 通过 `atreus/transport/http` 与 `atreus/transport/grpc` 快速装配服务。
   - 挂载标准中间件：Panic 恢复（`recovery`）、访问日志（`logging`）、参数校验（`validate`）。

## 3. 代码生成与迭代准则

- 严禁手动修改 `*.pb.go`、`*_http.pb.go`、`*_grpc.pb.go` 及 `wire_gen.go`。
- 修改 Proto 契约：修改 `idl/` 对应文件后执行 `make api`。
- 修改依赖注入：修改各层的 `ProviderSet` 后执行 `make wire`。
- 保证无外部不可控私网依赖（不依赖任何内部私网仓库）。
