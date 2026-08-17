# Bug 复现

## Bug 是什么

批量修复在检查已提交幂等键之前执行工作回调，完全相同的重试仍会重复产生副作用。

## 如何触发

```bash
go test ./internal/application -run '^TestBatchRepairRetryDoesNotReplayWorkRegression$' -count=1
```

## 错误信息

失败信息为 `idempotent retry replayed mutations: writes=2`。
