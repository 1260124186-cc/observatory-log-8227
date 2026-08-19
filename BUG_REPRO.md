# 修复前故障复现（Docker）

## 项目与标准命令
项目使用 `go run ./cmd/observatory` 启动观测服务，标准构建命令为 `go build ./...`。

## 环境构建与编译
在当前 arm64 主机上镜像构建完成，容器内 `go build ./...` 通过。

## 故障触发步骤
在 `internal/domain` 运行定向摘要测试，输入两条有效温度读数和一条异常读数。

## 实际错误输出
`invalid value contaminated summary: ... ValidReadings:3 Mean:-323 Minimum:-999 Maximum:18 ... OutOfRange:1`

## 期望行为
异常读数应被计数，但不应参与有效计数、均值或最低/最高值。
