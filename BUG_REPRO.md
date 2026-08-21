# Bug

请求 scope 归池后仍被异步日志读取，复用会把下一请求身份写进上一请求日志。

# Trigger

请求 A 启动异步记录后归还对象，请求 B 复用同一对象，再放行 A 的日志。

# Error

`async record crossed request boundary: Tenant:"tenant-b", Labels:["warning"]`。
