# Bug 复现

## Bug 是什么

撤回失效封面时，候选筛选没有排除已过有效期的高优先级资产，导致另一张失效图再次生效。

## 如何触发

在 Bug 环境执行：

```bash
go test ./internal/transport/http -run '^TestWithdrawRejectsExpiredTopCandidateRegression$' -count=20
```

## 错误信息

稳定失败并报告 `expired candidate selected: expired-high`。
