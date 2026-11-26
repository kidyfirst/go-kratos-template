# Atreus Kratos 微服务单仓多模块工程 (Multi-Module Monorepo)

本项目是一个遵循标准 **Kratos-Layout** 与 Clean Architecture 架构规范的现代化 Go 微服务工作区。
仓库完全独立自洽，**零外部私网依赖**。

---

## 模块结构

- **`atreus/`** (`github.com/atreus-go/atreus`)  
  企业级基础框架库，基于 `go-kratos/kratos/v2` 封装：
  - 应用生命周期管理（`atreus.App`，优雅停机、信号监听）
  - 统一配置加载（`atreus/config`，支持 YAML/JSON，自动映射）
  - 结构化日志（`atreus/log`，自动提取链路追踪 TraceID、SpanID）
  - 常用中间件（`atreus/middleware`，含 recovery、logging、validate、auth）
  - 传输层封装（`atreus/transport/http`、`atreus/transport/grpc`，内置 CORS 及超时控制）
  - 存储客户端快速初始化（`atreus/pkg/database`、`atreus/pkg/redis`）

- **`idl/`** (`github.com/atreus-go/idl`)  
  统一契约管理模块：
  - 包含 `third_party/` 基础 Proto 库（`google/api`、`validate`、`errors`）
  - 定义 `helloworld/v1/helloworld.proto` 与 `error_reason.proto`
  - 自动编译生成标准 Go 结构、gRPC Client/Server、Kratos HTTP 路由适配与校验代码

- **`app/helloworld/`** (`github.com/atreus-go/app/helloworld`)  
  遵循 `kratos-layout` 标准规范实现的示例微服务：
  - `cmd/helloworld/`: 程序入口与 Google Wire 依赖注入装配
  - `configs/`: YAML 运行时配置
  - `internal/biz/`: 领域业务逻辑层（DO、Usecase、Repo 接口）
  - `internal/data/`: 数据持久化层（PO、Repo 实现、DTO ↔ PO 映射转换）
  - `internal/service/`: 契约传输适配层（DTO ↔ DO 转换，实现 HTTP/gRPC 路由）
  - `internal/server/`: HTTP 与 gRPC 服务启动与中间件装配

---

## 快速上手与命令

### 1. 运行测试
在根目录下执行：
```bash
make test
```
或者：
```bash
go test ./app/helloworld/... ./atreus/... ./idl/...
```

### 2. 构建微服务二进制
```bash
make build
```
编译产物将输出在 `app/helloworld/bin/helloworld`。

### 3. 运行微服务
```bash
make run
```
默认监听：
- **HTTP**: `http://localhost:8000`
- **gRPC**: `localhost:9000`

### 4. 验证接口调用
服务启动后，可以通过 curl 验证 HTTP GET 与 POST 接口：
```bash
# 测试 GET 请求
curl http://localhost:8000/helloworld/Kratos

# 响应
# {"message":"Hello, Kratos! Welcome to Kratos Atreus microservice.","timestamp":1732615000}

# 测试 POST 创建请求
curl -X POST http://localhost:8000/helloworld \
  -H "Content-Type: application/json" \
  -d '{"name": "Developer", "content": "Welcome to Atreus Framework"}'
```

---

## 依赖关系设计理念

```
+-----------------------------------------------------------+
|                      app/helloworld                       |
|  (cmd -> internal/server -> internal/service -> biz <- data)
+-----------------------------+-----------------------------+
                              |
              +---------------+---------------+
              |                               |
              v                               v
    +-------------------+           +-------------------+
    |      atreus       |           |        idl        |
    | (Foundation Lib)  |           | (Protobuf Hub)    |
    +-------------------+           +-------------------+
```

1. **Go 1.18+ 工作区 (`go.work`)**：本地直接引用模块，IDE 原生支持跨模块跳转与断点调试，无需配置外部私有源。
2. **零耦合与易拆分**：每个模块具备完整的独立 `go.mod`。若未来需拆分为独立 Git 仓库，可直接无缝迁移。
