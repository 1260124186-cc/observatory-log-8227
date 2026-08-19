# 修复前故障复现（Docker）

## 项目与标准命令
项目使用 `go run ./cmd/observatory` 启动观测服务，标准构建命令为 `go build ./...`。

## 环境构建与编译
在当前 arm64 主机上镜像构建完成，容器内 `go build ./...` 通过。

## 故障触发步骤
先写入一条较新的校准，再补录 AppliedAt 更早的历史校准，然后读取设备状态。

## 实际错误输出
`latest calibration moved backwards: 2026-08-19 ...`

## 期望行为
设备最近校准时间应保持时间上最新的记录，不因历史补录倒退。
