# Bug

批量投递的循环资源未及时释放，失败又被延迟提交覆盖并留下成功审计。

# Trigger

在连接槽上限为 1 时依次处理 email 和失败的 webhook，然后提交下一健康批次。

# Error

失败批次返回 status=202、err=nil，同时 committed=1、audit=1。
