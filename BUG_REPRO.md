# 修复前故障复现（Docker）

## 项目与标准命令
在项目目录执行 `go build ./...` 构建服务；测试命令为 `go test -count=1 -run TestInterpolateClampsOutsideObservationWindow ./internal/analysis`。

## 环境构建与编译
在 Darwin arm64 主机上使用项目 Docker 构建脚本构建镜像，容器内 `go build ./...` 通过。

## 故障触发步骤
以首尾相隔一小时的两个观测点请求区间外的前后插值。

## 实际错误输出
`before-window interpolation = 0`

## 期望行为
区间外的前插值应返回首点值 10，后插值应返回末点值 20。
