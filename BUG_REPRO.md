# Bug 复现

## Bug 是什么

封面发布未拒绝过期版本，旧审核页面能够覆盖已经发布的新封面并污染替换历史。

## 如何触发

```bash
go test ./internal/transport/http -run '^TestStalePublishDoesNotMutateCoverSlotRegression$' -count=1
```

## 错误信息

失败信息为 `want version conflict, got <nil>`，并可观察到槽位被旧请求修改。
