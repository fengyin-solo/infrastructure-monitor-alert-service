# Bug

缺省通知配置会绕过空渠道校验，并在记录运行状态时 panic。

# Trigger

不配置通知渠道，先检查空渠道，再检查默认 email。

# Error

`channel validation panic: assignment to entry in nil map`。
