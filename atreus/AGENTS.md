# Atreus Framework Module Guidelines

本目录（`atreus/`，`module github.com/atreus-go/atreus`）是全工作区的企业级微服务基础框架，封装 `go-kratos/kratos/v2`。
全局架构规范参见 [`../AGENTS.md`](../AGENTS.md)。

## 设计准则

1. **零业务耦合**：`atreus` 严禁依赖 `idl` 或任何 `app/*` 业务包，所有扩展点均通过接口或 Functional Options（`Option` 模式）暴露。
2. **中间件顺序不变量**：`middleware.DefaultServer` 与 `middleware.DefaultClient` 必须保持 `recovery` 在最外层（捕获内部全部中间件与 Handler 的 Panic 并记录协程堆栈），随后依次为 `tracing -> metadata -> logging -> validate -> extra`。
3. **并发安全**：包级默认组件（如 `log.DefaultLogger` / `log.SetLogger`）必须保证无锁或原子并发安全，所有改动必须通过 `go test -race ./...`。
4. **避免重复注册内置 gRPC 服务**：`kratos/v2/transport/grpc` 已默认注册 `grpc.health.v1` 与 Server Reflection，封装层严禁重复调用 `reflection.Register` 或重复注册 Health 服务。
