# IDL Contract Module Guidelines

本目录（`idl/`，`module github.com/atreus-go/idl`）集中管理所有微服务的 Protobuf 接口契约、错误原因枚举与 OpenAPI 规范。
全局架构规范参见 [`../AGENTS.md`](../AGENTS.md)。

## 契约维护准则

1. **零反向依赖**：`idl` 仅包含 `.proto` 源文件、自动生成的桩代码与 `openapi.yaml`，严禁导入 `atreus` 或任何 `app/*`。
2. **兼容性演进**：已发布字段严禁修改字段编号（Tag Number）或类型；废弃字段使用 `reserved` 保留编号与名称；破坏性变更必须升版目录（如 `v1` -> `v2`）。
3. **生成流程**：修改任何 `.proto` 后必须执行 `make api` 同步刷新 `*.pb.go`、`*_http.pb.go`、`*_grpc.pb.go`、`*_errors.pb.go`、`*.pb.validate.go` 及 `openapi.yaml`，严禁手工编辑任何生成文件。
