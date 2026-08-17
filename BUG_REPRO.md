# Bug 复现

## Bug 是什么

引用影响预览按资产过滤却忽略展示场景，详情页预览会混入检索页引用。

## 如何触发

```bash
go test ./internal/domain -run '^TestImpactPreviewDoesNotLeakAcrossScenesRegression$' -count=20
```

## 错误信息

稳定失败并报告 `cross-scene references leaked into impact: [detail-one search-only]`。
