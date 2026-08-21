# Bug

探测请求取消并返回后，后台重试和结果写入仍继续。

# Trigger

启动探测，等待调度器就绪，取消请求后再放行调度器。

# Error

`cancelled probe continued with 3 retries`，并有 3 条残留结果。
