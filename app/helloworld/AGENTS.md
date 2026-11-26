# Helloworld Microservice Guidelines

本目录（`app/helloworld`）是基于 `kratos-layout` 与 `Atreus` 框架构建的标准示范微服务。
完整跨模块架构规范请一并遵循工作区根目录 [`../../AGENTS.md`](../../AGENTS.md)。

## 1. 目录职责速查

```text
cmd/helloworld/         入口 main.go (确定性 run() 生命周期) 与 Wire 注入 (wire.go / wire_gen.go)
configs/config.yaml     本地默认运行时配置（严禁写入真实密钥）
internal/arch_test.go   Go AST 架构分层与禁止反向依赖自动化守卫测试
internal/conf/          配置 Proto (conf.proto) 与生成映射代码
internal/server/        Atreus HTTP (:8000, 含 /healthz) 与 gRPC (:9000) Server 装配
internal/service/       DTO ↔ DO 边界转换、FieldMask 合并（严禁导入 data，严禁写业务规则）
internal/biz/           纯净 DO (零标签)、GreeterUsecase、GreeterRepo 接口、Transaction 接口
internal/data/          私有 PO (greetingPO)、DO ↔ PO 深拷贝转换、Repo 与 Transaction 实现
```

## 2. 本服务刚性约束

1. **禁止跨层导包**：
   - `service` 只导入 `biz` 与 `idl`，绝不导入 `data`（含 `*_test.go`）。
   - `biz` 只持有纯 Go DO，仅允许导入 `idl` 的错误构造函数与断言（`v1.Error...` / `v1.Is...`），绝不导入 `service` 或 `data`。
   - `data` 只导入 `biz` 与 `conf`，未命中记录一律返回 `biz.ErrGreetingNotFound`，绝不在存储层拼装默认业务问候文案。
2. **上下文与并发安全**：
   - `data` 层所有方法必须首先检查 `ctx.Err()`，所有共享内存或缓存读写必须并发安全并通过 `go test -race` 验证。
3. **只读生成文件**：
   - 严禁手改 `internal/conf/conf.pb.go` 与 `cmd/helloworld/wire_gen.go`，统一使用 `make config` 与 `make wire` 重新生成。

## 3. 常用研发命令

```bash
make config   # 编译 internal/conf/conf.proto
make wire     # 重新生成 cmd/helloworld/wire_gen.go
make test     # 运行分层单测 + AST 架构守卫测试 (-race)
make build    # 编译 ./bin/helloworld 二进制
make run      # 启动本地服务 (HTTP :8000, gRPC :9000)
```
