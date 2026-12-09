# 分类契约 v1 到 v2 的升级演练

演练复制 Git HEAD 和工作区的蓝图实现到临时工程。数据库使用指定的独立 PostgreSQL 库，每次创建新的 schema。演练源码包含编码回填、状态值改号和读者权限收紧，业务数据留在验收库供回看。项目的分类接口仍使用自己的 v1 契约。

为专用库创建一份本机私有 JSON，结构如下。连接用户需要能在该库中创建 schema 和表。

```json
{
  "name": "lambo_evo_example",
  "dsn": "postgres://<用户>:<密码>@127.0.0.1:<端口>/lambo_evo_example?sslmode=disable"
}
```

从仓库根目录执行。前端检查使用本机 pnpm 缓存。

```bash
python3 tools/lambo/examples/category-evolution/replay.py --db-config /绝对路径/验收库.json --check-frontend
```

验收输出在 `tools/lambo/.artifacts/blueprint-evolution/runs/`。其中 `draft.md` 记录主体、流转、字段说明和升级计划，`category-v2.acceptance.json` 可供发布命令校验。日志包括有数据的 v1 初始化、保留已发布基线、冲突处理、非法历史值回滚、真实数据库迁移、权限成功与拒绝、回退后的 v1 回读以及候选版本重升。回退脚本保留 v2 新写入的编码。
