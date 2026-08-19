# Observatory Log

## 项目目标
Observatory Log 是一个面向野外科研团队的本地观测设备服务，用于登记传感器、接收观测读数、记录校准事件并生成设备健康摘要。它不依赖外部服务，便于在无网络的观测站运行。

## 用户角色
- 观测员：登记设备并提交读数。
- 设备工程师：记录校准事件，维护设备状态。
- 研究负责人：查看时间窗口内的健康摘要。

## 核心实体
Sensor、Reading、Calibration、HealthSummary。

## 业务流程
1. register-sensor：观测员提交设备编号、位置和测量类型，服务校验后创建 active 设备。
2. ingest-reading：观测员为 active 设备提交带时间戳的读数，服务校验范围并保存，返回 reading 标识。
3. record-calibration：设备工程师记录校准前后偏移和执行人，设备最近校准时间随之更新。
4. inspect-health：研究负责人按设备和时间窗查询读数，服务计算均值、极值、异常数量和校准新鲜度。

## 状态与规则
设备状态为 active、paused、retired。暂停设备不可写入读数，退役设备不可恢复。温度、湿度和压力读数必须在设备类型对应的物理范围内。校准偏移必须是有限数值。

## 接口与验证
服务监听 18080。GET /healthz 检查进程；POST /sensors 登记设备；POST /readings 写入读数；POST /calibrations 写入校准；GET /sensors/{id}/summary 返回摘要。runtime 文件列出每个 workflow 的真实 HTTP 验证。
