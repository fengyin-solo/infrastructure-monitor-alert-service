# Bug

样本标签 map 在请求、服务和存储之间共享，后续修改会污染已保存数据。

# Trigger

批量转换样本后修改请求标签，再保存、修改查询结果并重新读取。

# Error

`batch labels changed with request buffer: "edge-b"`。
