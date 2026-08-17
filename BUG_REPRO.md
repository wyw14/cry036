# Bug 复现

## Bug 是什么

下载授权只检查场景和有效期，没有拒绝版权说明为空的资产。

## 如何触发

```bash
go test ./internal/domain -run '^TestDownloadDeniesAssetWithoutCopyrightRegression$' -count=20
```

## 错误信息

稳定失败并报告 `unlicensed download allowed: <nil>`。
