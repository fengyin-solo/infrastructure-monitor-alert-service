# Bug

首个探测的取消没有生效，其取消状态却污染紧随其后的健康请求。

# Trigger

取消第一个探测后立即发起第二个正常探测。

# Error

首请求返回 `<nil>`，第二请求返回 `context canceled`。
