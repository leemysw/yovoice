"""校验 Linux .deb 的 Depends 声明是否覆盖打包二进制所需的最低 glibc 版本。"""

from pathlib import Path
import re
import subprocess
import sys


def parse_version(text: str) -> tuple[int, ...]:
    return tuple(int(part) for part in text.split("."))


def max_required_glibc(app_dir: Path) -> tuple[str, Path]:
    highest_version: tuple[int, ...] = ()
    highest_text = ""
    highest_file: Path | None = None
    for path in sorted(app_dir.rglob("*")):
        if path.is_symlink() or not path.is_file():
            continue
        with path.open("rb") as handle:
            if handle.read(4) != b"\x7fELF":
                continue
        output = subprocess.check_output(
            ["readelf", "-V", "--wide", str(path)],
            text=True,
            stderr=subprocess.DEVNULL,
        )
        for match in re.finditer(r"\bGLIBC_(\d+(?:\.\d+)+)\b", output):
            version_text = match.group(1)
            version = parse_version(version_text)
            if version > highest_version:
                highest_version = version
                highest_text = version_text
                highest_file = path
    if highest_file is None:
        raise SystemExit(f"未在 {app_dir} 中找到需要版本化 GLIBC 符号的 ELF 文件")
    return highest_text, highest_file


def check_deb(deb_path: Path, app_dir: Path) -> None:
    depends_raw = subprocess.check_output(
        ["dpkg-deb", "--field", str(deb_path), "Depends"],
        text=True,
    ).strip()
    entries = [item.strip() for item in depends_raw.split(",") if item.strip()]
    for required_pkg in ("libwebkit2gtk-4.1-0", "libgomp1"):
        if not any(re.fullmatch(rf"{re.escape(required_pkg)}(?:\s*\([^)]+\))?", e) for e in entries):
            raise SystemExit(f"{deb_path} 的 Depends 缺少 {required_pkg}：{depends_raw}")

    required_glibc, source_file = max_required_glibc(app_dir)
    libc_versions = []
    for entry in entries:
        match = re.fullmatch(r"libc6\s*\(\s*>=\s*(\d+(?:\.\d+)+)(?:-[^)\s]+)?\s*\)", entry)
        if match:
            libc_versions.append(match.group(1))
    if not libc_versions:
        raise SystemExit(
            f"{deb_path} 的 Depends 缺少 libc6 (>= {required_glibc})（{source_file} 需要 GLIBC_{required_glibc}）；当前为：{depends_raw}"
        )
    declared = max(libc_versions, key=parse_version)
    if parse_version(declared) < parse_version(required_glibc):
        raise SystemExit(
            f"{deb_path} 声明的 libc6 (>= {declared}) 低于 {source_file} 所需的 GLIBC_{required_glibc}"
        )
    print(
        f"deb 依赖校验通过：Depends={depends_raw}（覆盖 {source_file.relative_to(app_dir)} 所需的 GLIBC_{required_glibc}）"
    )


if __name__ == "__main__":
    repo = Path(__file__).resolve().parents[2]
    deb = Path(sys.argv[1]) if len(sys.argv) > 1 else repo / "artifacts/yovoice-linux-x64.deb"
    app = Path(sys.argv[2]) if len(sys.argv) > 2 else repo / "artifacts/linux-x64/yovoice"
    check_deb(deb, app)
