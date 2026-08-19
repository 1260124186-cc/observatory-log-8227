# 修复前故障复现（Docker）

## 项目与标准命令
在项目目录执行 `go build ./...` 构建服务；测试命令为 `go test -count=1 -run TestExportUsesStableSensorOrder ./internal/store`。

## 环境构建与编译
在 Darwin arm64 主机上使用项目 Docker 构建脚本构建镜像，容器内 `go build ./...` 通过。

## 故障触发步骤
创建三个传感器后连续导出相同内存快照并比较 JSON 字节顺序。

## 实际错误输出
`snapshot order changed: first=...sensor-z...sensor-a... current=...sensor-m...sensor-z...`

## 期望行为
相同数据连续导出时传感器、读数和校准记录的排列应保持稳定。
