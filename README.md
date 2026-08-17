# 内容资产封面治理与展示一致性平台

本项目以 Go 1.24、Gin、pgx、PostgreSQL 和 Vue 3 实现封面候选、审核发布、唯一生效、失效兜底、引用影响、版本审计及裁切预览闭环。业务规则位于 `internal/domain`，应用编排位于 `internal/application`，内存与 PostgreSQL 适配位于 `internal/repository`，HTTP 接口统一为 `/api/v1`。

## 启动与配置

复制 `.env.example` 为 `.env`，执行迁移及 `scripts/seed.sql` 后运行 `go run ./cmd/server`；也可执行 `docker compose up --build`。演示分类 `case-study` 的桌面封面为 `demo-landscape`。健康检查为 `/healthz` 和 `/readyz`。

## 状态与约束

同一分类与展示场景以复合主键保证唯一槽位。发布和撤回携带版本号；撤回只选择已审核、未过期且授权覆盖当前场景的候选，否则使用有效占位图。批量修复使用幂等键，引用影响按场景过滤并去重。

## 验证

已使用以下命令验证：`go test ./...`、`go test -race ./...`、`go vet ./...`；前端在 `web` 下执行 `npm ci && npm test && npm run build`。发布接口示例：`POST /api/v1/covers/publish`，请求含 `category`、`scene`、`asset_id` 与 `version`。
