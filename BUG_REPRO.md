# Bug

计划构建 panic 后，半成品仍被返回并进入缓存，下一次读取再次 panic。

# Trigger

构建含 email、webhook 的计划，在写入第一个目标后触发适配器失败，再读取同一计划。

# Error

首次返回非空半成品；随后出现 `index out of range [1] with length 1`。
