import argparse
import os
from pathlib import Path
import re
import subprocess
import tempfile


TEMPLATE = Path(__file__).resolve().parents[1] / "assets" / "go-helpdesk"
TEMPLATE_MODULE = "example.com/ddd/helpdesk"
REQUIRED_FILES = (
    "go.mod", "README.md", "cmd/desk/main.go",
    "internal/intake/interfaces/cli/claim.go",
    "internal/intake/application/claim.go",
    "internal/intake/domain/ticket.go",
    "internal/intake/domain/repository.go",
    "internal/intake/infrastructure/memory/tickets.go",
)


def main():
    parser = argparse.ArgumentParser(description="在新目录生成包含 DDD 四层的离线 Go 工单项目")
    parser.add_argument("target", type=Path)
    parser.add_argument("--module", required=True, help="例如 example.com/team/helpdesk")
    args = parser.parse_args()
    label = r"[a-z0-9]+(?:-[a-z0-9]+)*"
    segment = r"[a-z0-9]+(?:[._-][a-z0-9]+)*"
    if not re.fullmatch(rf"{label}(?:\.{label})+(?:/{segment})+", args.module):
        parser.error("模块名须为小写域名/路径，不接受空白、绝对路径或相对路径")
    if not args.target.parent.is_dir():
        parser.error("目标的父目录不存在；请先确认路径")

    try:
        with tempfile.TemporaryDirectory() as scratch:
            env = dict(os.environ, GOWORK="off", GOPROXY="off", GOTOOLCHAIN="local",
                       GOTELEMETRY="off", GO111MODULE="on")
            checked = subprocess.run(["go", "mod", "init", args.module], cwd=scratch,
                                     env=env, capture_output=True, text=True)
            if checked.returncode != 0:
                parser.error(checked.stderr.strip() or "Go 模块名校验失败")
        sources = [path for path in TEMPLATE.rglob("*") if path.is_file() and
                   (path.suffix == ".go" or path.name in {"README.md", "go.mod"})]
        missing = [name for name in REQUIRED_FILES if not (TEMPLATE / name).is_file()]
        if missing:
            parser.error(f"四层模板缺少 {', '.join(missing)}，未创建项目")
        files = {source.relative_to(TEMPLATE): source.read_text(encoding="utf-8").replace(
            TEMPLATE_MODULE, args.module) for source in sources}
        args.target.mkdir()
    except FileExistsError:
        parser.error("拒绝覆盖已有目标（包括空目录或符号链接）")
    except OSError as error:
        parser.exit(1, f"{error}\n")

    try:
        for relative, content in files.items():
            output = args.target / relative
            output.parent.mkdir(parents=True, exist_ok=True)
            with output.open("x", encoding="utf-8") as stream:
                stream.write(content)
    except OSError as error:
        parser.exit(1, f"生成未完成，请检查本次新建目录 {args.target}: {error}\n")
    print(f"已生成 {args.target}；进入该目录运行 go test ./... 和 go run ./cmd/desk")


if __name__ == "__main__":
    main()
