# 修复前故障复现（Docker）

## 项目与标准命令
在项目目录执行 `go build ./...` 构建服务；测试命令为 `go test -count=1 -run TestSummaryHoursQueryUsesRequestedWindow ./internal/api`。

## 环境构建与编译
在 Darwin arm64 主机上使用项目 Docker 构建脚本构建镜像，容器内 `go build ./...` 通过。

## 故障触发步骤
运行定向测试，模拟两小时前和半小时前各有一条温度读数，再请求最近一小时的摘要。

## 实际错误输出
`status=200 body=..."readings":2...`

## 期望行为
最近一小时的摘要只应包含窗口内的一条读数。
