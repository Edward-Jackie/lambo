"""定位公共绘图技能，缺少本地安装时缓存已核对的公共仓版本。"""

import os
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory


PACKAGE = "cathrynlavery-diagram-design"
REVISION = "c80e374f3a08ed1a36bc8b886fdcb273b1e82f7b"
REPOSITORY = "https://github.com/Edward-Jackie/funk_skills.git"


def usable(directory):
    required = ("SKILL.md", "assets/template.html", "references/type-flowchart.md",
                "scripts/verify_geometry.py")
    return all((directory / name).is_file() for name in required)


def resolve():
    home = Path.home()
    for tool in (".agents", ".codex", ".claude"):
        installed = home / tool / "skills" / PACKAGE
        if usable(installed):
            return installed.resolve()

    cache = Path(os.environ.get("XDG_CACHE_HOME") or home / ".cache") / "lambo" / PACKAGE
    target = cache / REVISION
    if usable(target):
        return target.resolve()

    cache.mkdir(parents=True, exist_ok=True)
    with TemporaryDirectory(dir=cache) as staging:
        # 稀疏检出公共技能目录，在完整性检查通过后一次性发布到缓存。
        def git(*args):
            subprocess.run(["git", "-C", staging, *args], check=True, stdout=sys.stderr)

        git("init", "--quiet")
        git("remote", "add", "origin", REPOSITORY)
        git("sparse-checkout", "set", PACKAGE)
        git("fetch", "--quiet", "--depth=1", "--filter=blob:none", "origin", REVISION)
        git("checkout", "--quiet", "--detach", "FETCH_HEAD")
        package = Path(staging) / PACKAGE
        if not usable(package):
            raise RuntimeError("公共仓中的绘图技能缺少模板、参考或校验脚本")
        try:
            package.rename(target)
        except OSError:
            # 并发初始化时，另一进程可能已经发布了同一版本。
            if not usable(target):
                raise
    return target.resolve()


if __name__ == "__main__":
    try:
        print(resolve())
    except (OSError, RuntimeError, subprocess.CalledProcessError) as error:
        sys.exit(f"无法加载 diagram-design，请检查本地安装、Git 和网络。{error}")
