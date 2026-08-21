# Bug

通知发布失败前已经提交发送状态和成功审计，重试事件键也不稳定。

# Trigger

使用同一投递键先触发发布失败，再重试成功并读取持久审计。

# Error

`handler lost delivery attempt key: ""`，失败轮可留下成功状态。
