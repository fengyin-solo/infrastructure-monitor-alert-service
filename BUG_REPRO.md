# Bug

旧版本告警重试可以回退已经恢复的终态，详情对象还会污染列表读取。

# Trigger

用版本 1 恢复告警，再用版本 1 回写 firing，随后修改详情并读取列表。

# Error

`handler dropped expected version: 0`，旧更新未被可靠拒绝。
