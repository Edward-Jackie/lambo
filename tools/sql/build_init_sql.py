#!/usr/bin/env python3
"""把 Lambo 的 PostgreSQL 版本迁移与字典种子按模块拼成静态 SQL。

只做原样拼接：每个建表、建索引和种子语句都取自仓库内的既有文件，不手写 DDL。
表的归属以 backend/internal/<模块>/model 中的 TableName 为准。写入前核对语句集合与来源一致。

输出 docs/sql/postgresql/：
  platform.sql  迁移版本表与版本登记
  system.sql    系统模块的表、角色菜单骨架、系统字典
  business.sql  业务模块的表与契约字典
  init.sql      按 platform → system → business 合并的总入口，在一个事务内执行

用法：python3 tools/sql/build_init_sql.py
"""
import re
import sys
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
MIGRATIONS = ROOT / "backend/migrations"
SEEDS = ROOT / "backend/internal"
TARGET = ROOT / "docs/sql/postgresql"
IAM_SQL = SEEDS / "system/repository/seed/iam.sql"

VERSIONS = [1, 2, 3, 4, 5, 6, 7]

# (分组标题, [表名])。顺序即输出顺序；版本 2–5 新增的表并入所属分组。
SYSTEM_GROUPS = [
    ("账号、会话与凭据", ["lambo_accounts", "lambo_sessions", "system_account_profile", "lambo_account_credential_holders"]),
    ("角色、菜单与授权关系", ["system_role", "system_menu", "lambo_account_roles", "lambo_role_menus",
                       "lambo_role_delegable_menus", "lambo_iam_migrations"]),
    ("部门、岗位与数据范围", ["system_dept", "system_post", "system_account_posts", "system_role_depts"]),
    ("字典", ["system_dict_type", "system_dict_item"]),
    ("参数配置", ["system_config"]),
    ("日志审计", ["system_audit_log"]),
    ("文件", ["system_file"]),
    ("定时任务", ["system_job", "system_job_run"]),
]
BUSINESS_GROUPS = [("分类与申请单", ["category", "leave_request"])]

# 各模块的种子文件。只列入不依赖 IAM 引导的种子；部门岗位等页面种子必须排在 InitializeIAM 之后，不能静态写入。
SYSTEM_SEEDS = [SEEDS / "system/repository/seed/dict_seed.sql"]
BUSINESS_SEEDS = [SEEDS / "business/seed/category_dict.sql", SEEDS / "business/seed/leave_request_dict.sql"]


def read(path):
    return path.read_text(encoding="utf-8")


def migration_path(version):
    return next(MIGRATIONS.glob(f"{version:06d}_*.up.sql"))


def migration_body(version):
    """去掉文件开头的整段说明注释，它与第一条语句之间没有空行。"""
    lines = read(migration_path(version)).splitlines()
    while lines and not lines[0].strip():
        lines.pop(0)
    while lines and lines[0].strip().startswith("--"):
        lines.pop(0)
    return "\n".join(lines) + "\n"


def chunks(version):
    """每块是一张表及其索引，前面的 -- 注释随块保留。
    来源文件的分块并不统一：有的用空行分隔，有的只靠换行，因此按语句边界切块。"""
    source = migration_body(version)
    blocks, current, started = [], [], False
    for line in source.splitlines():
        text = line.strip()
        opens = text.startswith(("CREATE TABLE", "ALTER TABLE"))
        if (opens and started) or (text.startswith("--") and current and current[-1].rstrip().endswith(";")):
            blocks.append("\n".join(current).strip("\n") + "\n")
            current, started = [], False
        if not text and started:
            blocks.append("\n".join(current).strip("\n") + "\n")
            current, started = [], False
            continue
        current.append(line)
        started = started or opens
    if current:
        blocks.append("\n".join(current).strip("\n") + "\n")
    return [block for block in blocks if block.strip()]


def table_of(block):
    match = re.search(r"(?:CREATE TABLE IF NOT EXISTS|ALTER TABLE) (\w+)", block)
    if not match:
        raise SystemExit(f"无法识别语句所属的表：{block[:80]!r}")
    return match.group(1)


def strip_comments(script):
    return "\n".join(line for line in script.splitlines() if not line.strip().startswith("--")).strip()


def normalize(script):
    """去掉注释与空白后按分号拆成语句，用于集合核对。"""
    lines = [line for line in script.splitlines() if not line.strip().startswith("--")]
    return Counter(" ".join(part.split()) for part in "\n".join(lines).split(";") if part.strip())


# 分类表的归属列与索引来自版本 3：建表语句内联这两列，并保留幂等加列语句，
# 让只建过早期版本的旧库也能补齐。
SCOPE_ALTER = "ALTER TABLE category ADD COLUMN IF NOT EXISTS created_by BIGINT, ADD COLUMN IF NOT EXISTS dept_id BIGINT;"
SCOPE_INDEXES = [
    "CREATE INDEX IF NOT EXISTS idx_category_created_by ON category (created_by);",
    "CREATE INDEX IF NOT EXISTS idx_category_dept_id ON category (dept_id);",
]


def merge_category_scope(category_block):
    # 版本 3 只有这三条语句；任何一条变化都说明合并不再成立。
    scope_lines = [line for line in strip_comments(read(migration_path(3))).splitlines() if line.strip()]
    if scope_lines != [SCOPE_ALTER, *SCOPE_INDEXES]:
        raise SystemExit("版本 3 的分类表变更语句已变化，需重新核对合并方式")
    if "CREATE TABLE IF NOT EXISTS category (" not in category_block or category_block.count("CREATE TABLE") != 1:
        raise SystemExit("版本 1 的分类表结构已变化，需重新核对合并方式")
    trailing = "    remark VARCHAR(500),\n    created_at TIMESTAMPTZ,\n    updated_at TIMESTAMPTZ\n);"
    if trailing not in category_block:
        raise SystemExit("版本 1 的分类表结尾已变化，需重新核对合并方式")
    body = category_block.replace(
        trailing,
        "    remark VARCHAR(500),\n    created_at TIMESTAMPTZ,\n    updated_at TIMESTAMPTZ,\n"
        "    -- 以下两列来自版本 3，与逐版本迁移得到的列顺序一致。\n"
        "    created_by BIGINT,\n    dept_id BIGINT\n);",
    )
    return (
        body.rstrip("\n") + "\n"
        "-- 版本 3 的幂等加列：保留给只建过早期版本分类表的旧库，新库执行时不再产生变化。\n"
        + SCOPE_ALTER + "\n" + "\n".join(SCOPE_INDEXES) + "\n"
    )


def table_owners():
    """表 → 模块，取自各模块 model 目录的 TableName。"""
    owners = {}
    for path in (ROOT / "backend/internal").glob("*/model/*.go"):
        if path.name.endswith("_test.go"):
            continue
        for table in re.findall(r'TableName\(\)\s*string\s*\{\s*return\s+"(\w+)"', read(path)):
            if owners.setdefault(table, path.parts[-3]) != path.parts[-3]:
                raise SystemExit(f"表 {table} 被多个模块声明")
    return owners


def schema_blocks():
    """按建表版本归集后续的列和索引变更，保留迁移顺序。"""
    pool = {}
    for version in VERSIONS:
        if version == 3:
            continue
        for block in chunks(version):
            # 后续的加列及索引迁移按顺序附在所属表后。
            change = re.match(r"(?:CREATE (?:UNIQUE )?INDEX IF NOT EXISTS \w+ ON|ALTER TABLE) (\w+) ", block)
            if change:
                table = change.group(1)
                if table not in pool:
                    raise SystemExit(f"版本 {version} 试图修改尚未创建的表 {table}")
                origin, previous = pool[table]
                pool[table] = (origin, previous + f"-- 来自版本 {version:06d}。\n" + block)
                continue
            table = table_of(block)
            if table in pool:
                raise SystemExit(f"表 {table} 在迁移中出现多次，需人工合并")
            pool[table] = (version, block)
    pool["category"] = (pool["category"][0], merge_category_scope(pool["category"][1]))
    return pool


def grouped_schema(pool, groups, module):
    """按分组取出表块，并核对每张表的归属模块；来自版本 2–5 的块补一行来源标注。"""
    owners = table_owners()
    parts, used = [], []
    for title, tables in groups:
        body = []
        for table in tables:
            origin, block = pool.pop(table)
            if owners.get(table) != module:
                raise SystemExit(f"表 {table} 的归属是 {owners.get(table)}，不能放入 {module} 模块的 SQL")
            if origin != 1:
                block = f"-- 来自版本 {origin:06d}。\n{block}"
            body.append(block.rstrip("\n"))
            used.append(block)
        parts.append(f"-- ── {title} ──\n" + "\n\n".join(body) + "\n")
    return "\n".join(parts), used


def version_table():
    # 迁移版本表由迁移执行器创建，不在任何 .up.sql 里；从执行器源码取出同一条建表语句。
    runner = read(ROOT / "backend/internal/platform/database/migration.go")
    match = re.search(r"const createSchemaMigrationsSQL = `(.*?)`", runner, re.S)
    if not match or "schema_migrations" not in match.group(1):
        raise SystemExit("迁移执行器中的版本表建表语句已变化，需重新核对")
    ddl = match.group(1).strip()
    if ddl.rstrip().endswith(";"):
        raise SystemExit("版本表建表语句的结尾已变化，需重新核对拼接方式")
    rows = ",\n".join(f"    ({version}, CURRENT_TIMESTAMP)" for version in VERSIONS)
    return (
        "-- 迁移版本表由后端的迁移执行器创建，这里使用同一条建表语句；\n"
        "-- 源码常量不带结尾分号，拼接时补上。\n"
        f"{ddl};\n\n"
        "-- 登记已包含在各模块 SQL 中的版本，迁移器据此跳过它们。\n"
        "INSERT INTO schema_migrations (version, applied_at)\n"
        f"VALUES\n{rows}\n"
        "ON CONFLICT (version) DO NOTHING;\n"
    )


def iam_skeleton():
    statements = [strip_comments(part) + ";" for part in read(IAM_SQL).split(";") if strip_comments(part)]
    if len(statements) != 3:
        raise SystemExit(f"iam.sql 的语句数量发生变化（{len(statements)} 条），需重新核对")
    return (
        "-- 角色与基础菜单骨架。语句取自 backend/internal/system/repository/seed/iam.sql，不显式指定主键。\n"
        "-- 已有任一初始化标记时跳过；存在角色或菜单却没有任何标记时中止，避免在来源不明的库上重复写入。\n"
        "DO $iam$\n"
        "BEGIN\n"
        "    IF EXISTS (\n"
        "        SELECT 1 FROM lambo_iam_migrations\n"
        "        WHERE key IN ('rbac-base-sql-v1', 'rbac-v1')\n"
        "    ) THEN\n"
        "        RETURN;\n"
        "    END IF;\n\n"
        "    IF EXISTS (SELECT 1 FROM system_role) OR EXISTS (SELECT 1 FROM system_menu) THEN\n"
        "        RAISE EXCEPTION '检测到已有角色或菜单但缺少初始化标记，请核对目标库';\n"
        "    END IF;\n\n"
        + "\n\n".join("    " + statement.replace("\n", "\n    ") for statement in statements)
        + "\n\n    INSERT INTO lambo_iam_migrations (key) VALUES ('rbac-base-sql-v1');\n"
        "END;\n"
        "$iam$;\n"
    )


def seed_section(files, note):
    return f"-- ── 种子数据 ──\n-- {note}\n" + "\n\n".join(read(path).strip() for path in files) + "\n"


def comment(text):
    return "\n".join("--" + (" " + line if line else "") for line in text.strip().splitlines()) + "\n\n"


def build():
    pool = schema_blocks()
    platform_body = version_table()
    system_tables, used_system = grouped_schema(pool, SYSTEM_GROUPS, "system")
    business_tables, used_business = grouped_schema(pool, BUSINESS_GROUPS, "business")
    if pool:
        raise SystemExit(f"以下迁移内容没有归属到任何模块：{', '.join(sorted(pool))}")

    system_seeds = iam_skeleton() + "\n" + seed_section(SYSTEM_SEEDS, "系统元字典只补缺失成员，保留人工编辑过的展示值。")
    business_seeds = seed_section(BUSINESS_SEEDS, "契约字典只补缺失成员；再次执行只同步展示属性。")
    system_body = system_tables + "\n" + system_seeds
    business_body = business_tables + "\n" + business_seeds

    # 来源迁移共有的开头说明不在任何表块中，核对时同样去掉。
    sources = "\n".join(migration_body(version) for version in VERSIONS)
    output_schema = "\n".join(used_system + used_business)
    # 分类表在输出中内联了版本 3 的两列；核对时换回版本 1 的原文。
    inlined = ("    updated_at TIMESTAMPTZ,\n    -- 以下两列来自版本 3，与逐版本迁移得到的列顺序一致。\n"
               "    created_by BIGINT,\n    dept_id BIGINT\n);")
    output_schema = output_schema.replace(inlined, "    updated_at TIMESTAMPTZ\n);")
    if normalize(output_schema) != normalize(sources):
        raise SystemExit("汇总 SQL 的建表语句与来源迁移不一致，已停止写入")
    for seeds in (SYSTEM_SEEDS, BUSINESS_SEEDS):
        for path in seeds:
            body = business_body if seeds is BUSINESS_SEEDS else system_body
            if normalize(read(path)) - normalize(body):
                raise SystemExit(f"种子文件 {path.name} 未完整进入所属模块的 SQL")
    if normalize(strip_comments(read(IAM_SQL))) - normalize(system_body):
        raise SystemExit("角色菜单骨架未完整进入系统模块的 SQL")

    latest = VERSIONS[-1]
    common = (
        "由 tools/sql/build_init_sql.py 从 backend/migrations 的建表语句和 backend/internal 下的种子文件原样拼接，\n"
        "请勿手工修改；新增迁移版本、表或种子后重新运行该脚本。\n"
        "全部语句可重复执行，已存在的角色、菜单和字典成员保持不变。\n"
    )
    scope = (
        "版本 6 将姓名普通索引替换为唯一索引。已有重名时会中止，请先核对处理。\n"
        "初始账号及其密码不在静态 SQL 中创建。按钮权限、角色授权、侧栏目录和各模块页面\n"
        "由服务按权限目录生成，部门岗位等页面种子也由服务安装。\n"
        "执行静态 SQL 后运行 `APP_CONF=/绝对路径/私有配置.yml lambo db init` 补齐这些内容，该命令可重复执行。\n"
    )
    files = {
        "platform.sql": comment(
            "Lambo 平台模块 SQL（PostgreSQL）：迁移版本表与版本登记\n\n" + common
            + "本文件不含事务，建议通过 init.sql 执行。单独执行时使用\n"
            "  psql -X -v ON_ERROR_STOP=1 -1 -d <数据库名> -f docs/sql/postgresql/platform.sql\n"
            "其中 -1 表示把整个文件放在一个事务里。"
        ) + platform_body,
        "system.sql": comment(
            "Lambo 系统模块 SQL（PostgreSQL）：表结构、角色菜单骨架与系统字典\n\n"
            "表的范围以 backend/internal/system/model 的 TableName 为准。\n"
            "本模块只依赖平台模块的迁移版本表，不引用业务模块的表。\n\n" + common + scope
            + "单独执行时使用\n"
            "  psql -X -v ON_ERROR_STOP=1 -1 -d <数据库名> -f docs/sql/postgresql/system.sql\n"
            "执行顺序在 platform.sql 之后。"
        ) + system_body,
        "business.sql": comment(
            "Lambo 业务模块 SQL（PostgreSQL）：表结构与契约字典\n\n"
            "表的范围以 backend/internal/business/model 的 TableName 为准。\n"
            "契约字典写入系统模块的字典表，因此必须在 system.sql 之后执行。\n\n" + common
            + "单独执行时使用\n"
            "  psql -X -v ON_ERROR_STOP=1 -1 -d <数据库名> -f docs/sql/postgresql/business.sql"
        ) + business_body,
        "init.sql": comment(
            "Lambo PostgreSQL 全量初始化脚本（platform → system → business）\n\n"
            f"本文件是总入口，内容依次取自 platform.sql、system.sql、business.sql，\n"
            f"在一个事务内执行，任一语句失败即全部回滚。执行后 schema_migrations 登记版本 1–{latest}，\n"
            "等价于逐版本执行 backend/migrations。\n\n" + common + scope
            + "用法：\n"
            "  psql -X -v ON_ERROR_STOP=1 -d <数据库名> -f docs/sql/postgresql/init.sql\n"
            "  APP_CONF=/绝对路径/私有配置.yml lambo db init\n\n"
            "MySQL 与 SQLite 继续使用 backend/migrations/<方言>/ 下的版本迁移。"
        ) + "BEGIN;\n\n-- 与服务内的 IAM 写锁使用同一把锁，避免脚本执行期间有进程同时修改权限数据。\n"
        "SELECT pg_advisory_xact_lock(1279345218);\n\n"
        "-- ═══ 平台模块 ═══\n" + platform_body + "\n-- ═══ 系统模块 ═══\n" + system_body
        + "\n-- ═══ 业务模块 ═══\n" + business_body + "\nCOMMIT;\n",
    }
    TARGET.mkdir(parents=True, exist_ok=True)
    for name, content in files.items():
        (TARGET / name).write_text(content, encoding="utf-8")
        print(f"已写入 docs/sql/postgresql/{name}（{len(content.splitlines())} 行）")
    return 0


if __name__ == "__main__":
    sys.exit(build())
