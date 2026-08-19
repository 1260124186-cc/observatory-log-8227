# 修复前故障复现（Docker）

## 项目与标准命令
项目使用 `go run ./cmd/observatory` 启动观测服务，标准构建命令为 `go build ./...`。

## 环境构建与编译
在当前 arm64 主机上镜像构建完成，容器内 `go build ./...` 通过。

## 故障触发步骤
登记 active 温度设备，将其暂停后调用恢复，再提交 15 C 读数。

## 实际错误输出
`activated sensor rejected reading: sensor is not active`

## 期望行为
暂停设备恢复后应允许新的读数写入，退役设备仍不可恢复。
