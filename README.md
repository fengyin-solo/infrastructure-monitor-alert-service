# MonitorAlert

监控告警系统（纯 Go 标准库实现）。

## 运行

```bash
cd origin
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

## 实体清单

1. **Metric** 指标定义
2. **Sample** 时序样本
3. **AlertRule** 告警规则
4. **Alert** 告警记录
5. **Channel** 通知渠道
6. **Notification** 通知投递记录

## API 列表

### Metric（指标）
- `POST /api/metrics` - 创建指标
- `GET /api/metrics` - 列表（支持 name/type/keyword 筛选）
- `GET /api/metrics/{id}` - 获取详情
- `PUT /api/metrics/{id}` - 更新
- `DELETE /api/metrics/{id}` - 删除

### Sample（样本）
- `POST /api/samples` - 上报样本
- `POST /api/samples/batch` - 批量上报
- `GET /api/samples` - 列表（支持 metric_id/时间范围筛选）
- `GET /api/samples/{id}` - 获取详情
- `POST /api/samples/aggregate` - 聚合（sum/avg/max/min/count）
- `DELETE /api/samples/{id}` - 删除

### AlertRule（告警规则）
- `POST /api/alert-rules` - 创建规则
- `GET /api/alert-rules` - 列表（支持 status/severity/metric_id/keyword 筛选）
- `GET /api/alert-rules/{id}` - 获取详情
- `PUT /api/alert-rules/{id}` - 更新
- `DELETE /api/alert-rules/{id}` - 删除

### Alert（告警记录）
- `POST /api/alerts` - 创建告警
- `GET /api/alerts` - 列表（支持 status/severity/rule_id/metric_id 筛选+分页）
- `GET /api/alerts/{id}` - 获取详情
- `PUT /api/alerts/{id}` - 更新（含状态机 firing↔resolved）
- `DELETE /api/alerts/{id}` - 删除

### Channel（通知渠道）
- `POST /api/channels` - 创建渠道
- `GET /api/channels` - 列表（支持 type/status/keyword 筛选）
- `GET /api/channels/{id}` - 获取详情
- `PUT /api/channels/{id}` - 更新
- `DELETE /api/channels/{id}` - 删除

### Notification（通知记录）
- `POST /api/notifications` - 创建通知
- `GET /api/notifications` - 列表（支持 alert_id/channel_id/status 筛选）
- `GET /api/notifications/{id}` - 获取详情
- `PUT /api/notifications/{id}/status` - 更新状态（sent/failed）
- `DELETE /api/notifications/{id}` - 删除

### 评估与报表
- `POST /api/evaluate` - 手动触发规则评估
- `GET /api/stats/severity` - 按严重级别统计告警数
- `GET /api/stats/metric` - 按指标统计触发次数
- `GET /api/stats/trend?start=...&end=...&slot_minutes=60` - 告警趋势
- `GET /api/stats/top-rules?n=10` - TOP N 触发最多的规则

## 响应格式

统一 JSON 响应：
```json
{"code": 0, "message": "ok", "data": ...}
```

错误码映射：
- 400 - 参数校验失败
- 404 - 记录不存在
- 409 - 记录冲突
- 500 - 服务器内部错误
