# 修复前故障复现（Docker）

## 项目与标准命令
在项目目录执行 `go build ./...` 构建服务；测试命令为 `go test -count=1 -run TestFillAlignsPartialWindowToBuckets ./internal/analysis`。

## 环境构建与编译
在 Darwin arm64 主机上使用项目 Docker 构建脚本构建镜像，容器内 `go build ./...` 通过。

## 故障触发步骤
以半小时为起点、覆盖一个半小时的范围填充小时序列，并提供位于下一个整点桶的观测点。

## 实际错误输出
`filled points=[{At:2026-01-01 00:30:00 +0000 UTC Value:0} {At:2026-01-01 01:30:00 +0000 UTC Value:0}]`

## 期望行为
序列应从 00:00 的整点桶开始，在 01:00 桶保留观测值，并为其他桶保留默认值。
