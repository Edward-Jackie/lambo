import argparse
import hashlib
import json
import os
import re
import secrets
import shutil
import subprocess
import tarfile
import tempfile
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import parse_qsl, unquote, urlencode, urlsplit, urlunsplit

CASE = Path(__file__).resolve().parent
ROOT = CASE.parents[3]
ARTIFACTS = ROOT / "tools/lambo/.artifacts/blueprint-evolution"
CHANGED = (
    "tools/lambo/internal/command/blueprint/blueprint.go",
    "tools/lambo/internal/command/blueprint/draft.go",
    "tools/lambo/internal/command/blueprint/generate.go",
    "tools/lambo/internal/command/blueprint/preview.go",
    "tools/lambo/internal/command/blueprint/preview.html",
    "tools/lambo/internal/command/blueprint/publish.go",
    "tools/lambo/internal/command/create/schema.go",
    "tools/lambo/internal/contract/audit.go",
    "tools/lambo/internal/contract/contract.go",
    "tools/lambo/internal/contract/derive.go",
    "tools/lambo/internal/contract/design.go",
    "tools/lambo/internal/contract/evolution.go",
)
CONTRACT = Path("docs/contracts/category.json")
CASE_DIR = Path("docs/blueprints/category")
ENUM = Path("backend/internal/business/model/category_enum.go")
MODEL = Path("backend/internal/business/model/category.go")
CRUD = (
    MODEL,
    Path("backend/internal/business/repository/category.go"),
    Path("backend/internal/business/service/category.go"),
    Path("backend/internal/business/handler/category.go"),
    Path("backend/internal/business/seed/category.sql"),
    Path("frontend/apps/web-ele/src/api/business/category.ts"),
    Path("frontend/apps/web-ele/src/views/business/category/data.ts"),
    Path("frontend/apps/web-ele/src/views/business/category/form.vue"),
    Path("frontend/apps/web-ele/src/views/business/category/index.vue"),
    Path("frontend/apps/web-ele/src/router/routes/modules/business/category.ts"),
)
MANUAL = "// 字段设计备注由演练维护人核对。\n"
REGION_TAIL = "\n// 演练手写区：用于验证契约再生成保留生成区以外的内容。\nconst categoryEvolutionNote = \"保留手写区\"\n"


def write_json(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n")


def next_migration_version(directory):
    # 与迁移器一致，只看临时工程根迁移目录里的升级脚本，忽略方言覆盖和回退脚本。
    return 1 + max(int(path.name.split("_", 1)[0]) for path in directory.glob("*.up.sql") if path.is_file())


def versioned_template(name, version, expected):
    # 仅替换示例里针对版本表的查询或删除条件。模板变化时停止，避免误删正式迁移记录。
    body, count = re.subn(
        r"(\bFROM schema_migrations WHERE version\s*=\s*)6\b",
        lambda match: f"{match[1]}{version}", (CASE / name).read_text(),
    )
    if count != expected:
        raise ValueError(f"{name} 的迁移版本条件已变化，请核对示例模板")
    return body


def install_migration(directory, version):
    up = directory / f"{version:06d}_category_evolution.up.sql"
    down = directory / f"{version:06d}_category_evolution.down.sql"
    down.write_text(versioned_template("000006_category_evolution.down.sql", version, 1))
    shutil.copy2(CASE / "000006_category_evolution.up.sql", up)
    return up, down


def evolve(value, old_hash, migration_version):
    value["version"] = "2.0.0"
    value["dataScope"]["rule"] = "保留归属范围，分类管理员可编辑，演练读者只查询"
    value["requirement"] = "历史分类继续可读。分类编码成为必填，读者保留查询权限。"
    disabled = next(item for item in value["enums"][0]["members"] if item["key"] == "Disabled")
    disabled.update(value=2, description="表示分类停用，可提交和筛选。历史存储值 0 在升级时改为 2")
    value["fields"].append({
        "name": "code", "label": "分类编码", "type": "string", "required": True, "search": True, "maxLength": 64,
        "modifyPolicy": "editable", "description": "管理员填写，用于检索分类；旧记录取 legacy- 加主键",
    })
    value["design"] = {
        "subjects": [
            {"name": "分类", "kind": "primary", "identity": "category.id，归属取创建人及部门",
             "responsibility": "保存名称、启停、排序、编码和备注"},
            {"name": "分类管理员", "kind": "actor", "identity": "登录账号与分类执行权限",
             "responsibility": "创建、查询和维护授权范围内的分类"},
            {"name": "读者", "kind": "actor", "identity": "演练 reader 角色及本人会话",
             "responsibility": "查询授权分类，改动请求被拒绝"},
            {"name": "分类状态字典", "kind": "related", "identity": "category_categorystatus + item_key",
             "responsibility": "维护状态标签与历史值回显"},
        ],
        "flows": [
            {"name": "管理员维护分类", "subject": "分类管理员", "kind": "main",
             "entry": "POST /api/categories", "steps": ["验证权限和编码", "按当前身份写入归属", "回读分类"],
             "expect": "新增 200，编码可查询"},
            {"name": "旧记录分支", "subject": "分类", "kind": "branch",
             "entry": "lambo-server migrate", "steps": ["校验旧状态", "改号并补编码", "同步字典"],
             "expect": "旧备注和主键保留"},
            {"name": "拒绝编辑", "subject": "读者", "kind": "denied", "entry": "PUT /api/categories/:id",
             "steps": ["校验编辑权限", "拒绝请求"], "expect": "403，原行保留"},
            {"name": "回退", "subject": "分类", "kind": "recovery", "entry": "执行同版本回退 SQL",
             "steps": ["还原状态和字典", "恢复本次撤销的权限", "保留新编码"], "expect": "v1 可正常操作"},
        ],
        "redundancy": [
            {"field": "dept_id", "source": "创建时业务所属部门", "reason": "按行过滤，保留历史归属",
             "consistency": "创建时后端同单写入，账号调部门不改历史行；未知历史保持空"},
        ],
    }
    value["evolution"] = {
        "from": old_hash,
        "data": "旧状态 0 改为 2，回填历史编码，按字典稳定键同步；保留 id、备注及归属",
        "callers": "管理员提交须提供 code，状态筛选从 0 改为 2，旧查询客户端同步升级",
        "roles": "核对分类管理员允许写；读者只查询，拒绝原有编辑权",
        "upgrade": f"暂停分类写入，校验旧值；版本 {migration_version} 在一笔事务内变更数据和授权。失败可修正后重跑",
        "rollback": "暂停写入，恢复旧状态、字典和实际撤销的授权，保留新编码；回到 v1 再回读",
    }
    value["scenarios"].extend([
        {"name": "管理员编辑分类成功", "kind": "success", "rule": "写入权限", "expect": "返回 200 且回读编辑结果"},
        {"name": "匿名分类查询拒绝", "kind": "failure", "rule": "登录校验", "expect": "未携带会话返回 401"},
    ])
    value["accessRules"] = [
        {"role": "分类管理员", "entry": "POST /api/categories", "permission": "catalog:category:create",
         "mode": "execute", "scope": "all", "allowScenario": "新增分类成功", "denyScenario": "越权写入拒绝"},
        {"role": "分类管理员", "entry": "PUT /api/categories/:id", "permission": "catalog:category:update",
         "mode": "execute", "scope": "all", "allowScenario": "管理员编辑分类成功", "denyScenario": "越权写入拒绝"},
        {"role": "读者", "entry": "GET /api/categories", "permission": "catalog:category:query",
         "mode": "execute", "scope": "all", "allowScenario": "组合查询与回显", "denyScenario": "匿名分类查询拒绝"},
    ]
    return value


def source_id(work, revision, migration_files):
    hasher = hashlib.sha256()
    paths = [work / name for name in (*CHANGED, CONTRACT, *CRUD, ENUM)]
    paths += sorted(migration_files)
    for file in paths:
        hasher.update(str(file.relative_to(work)).encode() + b"\0" + file.read_bytes() + b"\0")
    return f"{revision}+sha256:{hasher.hexdigest()}"


def replay(work, output, dsn, database, schema, check_frontend):
    env = {k: v for k, v in os.environ.items() if k != "APP_CONF" and not k.startswith("LAMBO_")}
    password = secrets.token_hex(24)
    env.update(CI="true", GIN_MODE="release", LAMBO_EVO_ACCOUNT_PASSWORD=password, LAMBO_EVO_DATABASE=database, LAMBO_EVO_SCHEMA=schema)
    report = output / "replay.log"

    def run(label, command, *, expect=0, data=None, cwd=work):
        result = subprocess.run(command, cwd=cwd, env=env, input=data, capture_output=True, text=True, timeout=180)
        message = (result.stdout + result.stderr).replace(dsn, "[DSN]").replace(password, "[密码]")
        connection_password = urlsplit(dsn).password
        if connection_password:
            message = message.replace(unquote(connection_password), "[密码]")
        with report.open("a") as log:
            log.write(f"\n### {label} · exit={result.returncode}\n{message}")
        print(f"{label} · exit={result.returncode}", flush=True)
        if result.returncode != expect:
            raise RuntimeError(f"{label}：退出码 {result.returncode}，见 {report}")
        return message

    cli = work / "lambo"
    server = work / "lambo-server"
    repo_version = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    with (work / "source.tar").open("wb") as archive:
        subprocess.run(["git", "archive", "HEAD"], stdout=archive, cwd=ROOT, check=True)
    with tarfile.open(work / "source.tar") as archive:
        archive.extractall(work, filter="data")
    for name in CHANGED:
        shutil.copy2(ROOT / name, work / name)
    migrations = work / "backend/migrations"
    migration_version = next_migration_version(migrations)
    (work / "backend/cmd/server/category_replay_test.go").write_text(
        versioned_template("category_replay_test.go.txt", migration_version, 2)
    )
    run("编译 CLI", ["go", "-C", "tools/lambo", "build", "-o", str(cli), "./cmd/lambo"])
    run("编译后端", ["go", "-C", "backend", "build", "-o", str(server), "./cmd/server"])

    conf = work / "replay-private.json"
    env["APP_CONF"] = str(conf)
    conf.touch(mode=0o600)

    def configuration(conn):
        write_json(conf, {
            "env": "test", "http": {"port": 8000},
            "data": {"driver": "postgres", "postgres": {"dsn": conn}, "auto_migrate": False},
            "bootstrap": {"enabled": False, "admin_username": "admin", "admin_password": password,
                          "reader_username": "reader", "reader_password": password},
            "log": {"log_level": "error", "encoding": "json"},
        })

    def backend_case(phase):
        env["LAMBO_EVO_PHASE"] = phase
        run(f"数据库与 HTTP {phase}", ["go", "-C", "backend", "test", "-count=1", "-v", "./cmd/server", "-run", "^TestCategoryEvolutionReplay$"])

    def command(step, *options, expect=0, label=None):
        return run(label or f"蓝图 {step}", [str(cli), "blueprint", step, "category", *options], expect=expect)

    def migrate(expect=0, label="执行版本迁移"):
        return run(label, [str(server), "migrate"], cwd=work / "backend", expect=expect)

    def evidence(snapshot, previous, actual, migration_files=()):
        return {
            "module": "category", "version": snapshot["version"], "from": previous,
            "contractHash": snapshot["contractHash"], "toolVersion": "lambo-blueprint/2",
            "source": source_id(work, repo_version, migration_files),
            "runner": "python3 tools/lambo/examples/category-evolution/replay.py --db-config <本地私有 JSON>",
            "scenarios": [{"name": item["name"], "result": "pass", "actual": detail}
                          for item, detail in zip(snapshot["contract"]["scenarios"], actual, strict=True)],
        }

    configuration(dsn)
    backend_case("prepare")
    info = urlsplit(dsn)
    query = dict(parse_qsl(info.query))
    query["search_path"] = schema
    configuration(urlunsplit(info._replace(query=urlencode(query))))
    run("空库 CLI 初始化", [str(cli), "db", "init", "--root", str(work)])
    assert "本次应用 0 个迁移版本" in run("重复 CLI 初始化", [str(cli), "db", "init", "--root", str(work)])
    backend_case("v1")
    command("generate", "--check", label="检查现有 v1 产物")
    v1 = json.loads((work / CASE_DIR / "frozen.json").read_text())
    v1files = {name: (work / name).read_bytes() for name in (*CRUD, ENUM)}
    base = v1["contractHash"]
    evidence_v1 = evidence(v1, "", (
        "管理员新增 200，回读 ID；读者的既有编辑权 PUT 200",
        "名称及 status=0 组合筛选总数为 1",
        "状态 9 新增被拒绝，HTTP 400",
        "读者新增返回 HTTP 403",
    ))
    v1_result = output / "category-v1.acceptance.json"
    write_json(v1_result, evidence_v1)
    command("publish", "--evidence", str(v1_result), label="登记经过验收的 v1 发布基线")
    released_file = work / CASE_DIR / "released.json"
    v1_release = released_file.read_bytes()

    edit = evolve(json.loads((work / CONTRACT).read_text()), base, migration_version)
    plan = edit.pop("evolution")
    write_json(work / CONTRACT, edit)
    command("draft", label="起草 v2 并对照 v1 发布版本")
    assert all(word in (work / CASE_DIR / "draft.md").read_text()
               for word in ("主体、职责", "不同流转", "基础字段", "历史分类", "部门", "冗余", "新增且必填", "已发布 v1.0.0"))
    assert "RELEASE_TRANSITION" in command("review", expect=1, label="缺升级与回退方案时审核阻断")
    command("freeze", expect=1, label="拒绝冻结未通过审核的草稿")
    assert released_file.read_bytes() == v1_release
    edit["evolution"] = plan
    write_json(work / CONTRACT, edit)
    command("draft")
    schema_fields = json.loads((work / CASE_DIR / "schema.json").read_text())["baseFields"]
    assert {field["name"] for field in schema_fields} == {"id", "createdAt", "updatedAt", "created_by", "dept_id"}
    command("review")
    command("freeze")
    status = command("status", label="重新冻结后仍显示 v1 的不兼容差异")
    assert "已发布基线：v1.0.0" in status and "新增且必填" in status and "数据范围" in status and "存储值" in status
    assert released_file.read_bytes() == v1_release

    old_model = work / MODEL
    old_model.write_text(MANUAL + old_model.read_text())
    old_enum = work / ENUM
    old_enum.write_text(old_enum.read_text() + REGION_TAIL)
    preview = command("generate", "--dry-run", expect=1, label="预览差异并标记需要手工合并的 CRUD 文件")
    assert "发布差异" in preview and "请手动合并" in preview
    command("generate", expect=1, label="生成遇手写冲突时拒绝覆盖")
    assert old_model.read_text().startswith(MANUAL) and old_enum.read_text().endswith(REGION_TAIL)
    for name in CRUD:
        (work / name).unlink()
    command("generate", label="生成独立候选产物并保留契约文件手写区")
    assert old_enum.read_text().endswith(REGION_TAIL)
    old_model.write_text(MANUAL + old_model.read_text())
    assert "分类编码：管理员填写" in old_model.read_text()
    command("generate", "--check", label="手工合并后验收候选产物")
    if check_frontend:
        frontend = work / "frontend"
        run("候选前端离线安装", ["pnpm", "install", "--offline", "--frozen-lockfile"], cwd=frontend)
        run("候选前端类型检查", ["pnpm", "--filter", "@vben/web-ele", "run", "typecheck"], cwd=frontend)
        run("候选前端生产构建", ["pnpm", "--filter", "@vben/web-ele", "run", "build"], cwd=frontend)
        assert (frontend / "apps/web-ele/dist/index.html").is_file()
    v2files = {name: (work / name).read_bytes() for name in v1files}
    v2 = json.loads((work / CASE_DIR / "frozen.json").read_text())
    up, down = install_migration(migrations, migration_version)
    backend_case("mark-invalid")
    migrate(1, "非法历史状态阻断迁移")
    backend_case("after-failure")
    migrate(label="真实 PostgreSQL 升级")
    assert "迁移已是最新" in migrate(label="重复升级幂等检查")
    backend_case("v2")

    run("版本化回退 SQL", [str(server), "exec-sql"], data=down.read_text(), cwd=work / "backend")
    for name, original in v1files.items():
        (work / name).write_bytes(original)
    backend_case("rollback")
    for name, updated in v2files.items():
        (work / name).write_bytes(updated)
    migrate(label="回退后重新升级")
    migrate(label="重升后重复执行")
    backend_case("reupgrade")

    report_v2 = evidence(v2, base, (
        "管理员新增返回 HTTP 200，写入分类编码；缺少编码返回 400",
        "按新状态及编码组合查询仅回读原历史记录，状态 2，旧备注不变",
        "旧状态 0 用于新建被拒绝，HTTP 400",
        "读者查询 HTTP 200，新增和编辑 HTTP 403，原记录未修改",
        "管理员编辑返回 HTTP 200，详情回读到新的备注",
        "未携带会话查询分类返回 HTTP 401",
    ), migration_files=(up, down))
    report_v2["upgrade"] = {"name": "真实库升级", "result": "pass", "actual": "非法旧值导致升级整体回滚；修正后成功回填历史编码并更新字典与授权，重复运行仅登记一次"}
    report_v2["rollback"] = {"name": "真实库回退与重升", "result": "pass", "actual": "用 v1 API 回读旧状态 0，旧编辑权限恢复，新编码保留，重升无重复迁移记录"}
    v2_result = output / "category-v2.acceptance.json"
    write_json(v2_result, report_v2)
    invalid = output / "rejected-evidence.json"
    broken = dict(report_v2, contractHash="stale")
    write_json(invalid, broken)
    command("publish", "--evidence", str(invalid), expect=1, label="拒绝过期候选证据")
    broken = dict(report_v2)
    del broken["rollback"]
    write_json(invalid, broken)
    command("publish", "--evidence", str(invalid), expect=1, label="拒绝缺少回退证据")
    assert released_file.read_bytes() == v1_release
    command("publish", "--evidence", str(v2_result), label="验收通过后登记 v2")
    actual_release = released_file.read_bytes()
    command("publish", "--evidence", str(v2_result), label="重复登记保留原时间和证据")
    assert actual_release == released_file.read_bytes()
    assert json.loads(actual_release)["contractHash"] == v2["contractHash"]
    for filename in ("draft.md", "frozen.json", "released.json", "review.json"):
        shutil.copy2(work / CASE_DIR / filename, output / filename)
    shutil.copy2(work / "tools/lambo/.artifacts/category/draft.html", output / "draft.html")
    shutil.copy2(work / CONTRACT, output / "category-v2.contract.json")
    write_json(output / "run.json", {
        "database": database, "schema": schema, "baseline": base, "candidate": v2["contractHash"],
        "migration_version": migration_version,
        "migration_sha256": {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in (up, down)},
    })
    print(f"验收通过，证据目录 {output}")


def main():
    parser = argparse.ArgumentParser(description="使用专用 PostgreSQL 数据库重放分类契约升级")
    parser.add_argument("--db-config", required=True, type=Path, help="包含 name、dsn 的本地私有 JSON")
    parser.add_argument("--check-frontend", action="store_true", help="在独立副本核对候选前端类型与生产构建")
    args = parser.parse_args()
    target = json.loads(args.db_config.read_text())
    info = urlsplit(target["dsn"])
    if (info.scheme not in ("postgres", "postgresql") or unquote(info.path.removeprefix("/")) != target["name"]
            or not re.fullmatch(r"lambo_evo_[a-zA-Z0-9_]+", target["name"])):
        parser.error("请使用专用 lambo_evo_ 数据库，并确保 DSN 与 name 一致")
    suffix = datetime.now(timezone.utc).strftime("%Y%m%d_%H%M%S") + "_" + secrets.token_hex(3)
    schema = f"evo_{suffix}"
    output = ARTIFACTS / "runs" / suffix
    output.mkdir(parents=True)
    with tempfile.TemporaryDirectory(prefix="lambo-category-evolution-") as temporary:
        replay(Path(temporary), output, target["dsn"], target["name"], schema, args.check_frontend)


if __name__ == "__main__":
    main()
