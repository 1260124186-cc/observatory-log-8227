# Observatory Log

离线科研观测设备服务，帮助观测员登记传感器、采集读数、记录校准并查看健康摘要。

## 目录
- `cmd/observatory`：HTTP 服务入口。
- `internal/domain`：实体、状态和物理范围规则。
- `internal/store`：并发安全的内存存储。
- `internal/service`：业务流程编排。
- `internal/api`：JSON HTTP 接口。
- `internal/config`、`internal/validation`、`internal/telemetry`：配置、输入校验和运行指标。

## 运行
```bash
go run ./cmd/observatory
```
默认监听 `:18080`，可用 `OBSERVATORY_ADDR` 覆盖。构建和测试：`go build ./...`、`go test ./...`。

## API
`POST /sensors`、`POST /readings`、`POST /calibrations` 和 `GET /sensors/{id}/summary` 提供核心流程，`GET /healthz` 提供健康检查。
