#!/usr/bin/env bash
set -euo pipefail

CURRENT_TAG="${1:-}"
if [[ -z "$CURRENT_TAG" ]]; then
  echo "用法: gen-release-notes.sh <current_tag>" >&2
  exit 1
fi
git rev-parse -q --verify "refs/tags/${CURRENT_TAG}" >/dev/null \
  || { echo "tag ${CURRENT_TAG} 不存在" >&2; exit 1; }

PREV_TAG="$(git describe --tags --abbrev=0 --match 'v[0-9]*' "${CURRENT_TAG}^" 2>/dev/null || true)"
if [[ -n "$PREV_TAG" ]]; then
  RANGE="${PREV_TAG}..${CURRENT_TAG}"
  COMPARE_URL_LINE=""
  if [[ -n "${GITHUB_REPOSITORY:-}" ]]; then
    COMPARE_URL_LINE="**Full Changelog**: https://github.com/${GITHUB_REPOSITORY}/compare/${PREV_TAG}...${CURRENT_TAG}"
  fi
else
  RANGE="${CURRENT_TAG}"
  COMPARE_URL_LINE=""
fi

declare -A GROUP_TITLES=(
  [feat]="### ✨ 新功能"
  [fix]="### 🐛 Bug 修复"
  [perf]="### ⚡ 性能优化"
  [refactor]="### ♻️ 重构"
  [docs]="### 📝 文档"
  [test]="### ✅ 测试"
  [build]="### 🔧 构建"
  [ci]="### 👷 CI"
  [chore]="### 🧹 杂项"
  [style]="### 💄 样式"
  [revert]="### ⏪ 回滚"
)
ORDER=(feat fix perf refactor docs test build ci chore style revert)

mapfile -t LINES < <(git log --no-merges --pretty=format:'%h|%s' "$RANGE")

declare -A BUCKETS
OTHERS=()

for line in "${LINES[@]}"; do
  sha="${line%%|*}"
  msg="${line#*|}"
  CC_RE='^([a-zA-Z]+)(\([^)]+\))?!?: (.+)$'
  if [[ "$msg" =~ $CC_RE ]]; then
    type="${BASH_REMATCH[1],,}"
    scope="${BASH_REMATCH[2]}"
    desc="${BASH_REMATCH[3]}"
    breaking=""
    [[ "$msg" == *"!:"* ]] && breaking="⚠️ [breaking] "
    item="- ${breaking}${scope:+**${scope//[()]/}**: }${desc} (${sha})"
    if [[ -n "${GROUP_TITLES[$type]:-}" ]]; then
      BUCKETS[$type]+="${item}"$'\n'
    else
      OTHERS+=("- ${msg} (${sha})")
    fi
  else
    OTHERS+=("- ${msg} (${sha})")
  fi
done

{
  echo "## ${CURRENT_TAG}"
  echo
  has_body="false"
  for t in "${ORDER[@]}"; do
    if [[ -n "${BUCKETS[$t]:-}" ]]; then
      echo "${GROUP_TITLES[$t]}"
      echo
      echo -n "${BUCKETS[$t]}"
      echo
      has_body="true"
    fi
  done
  if (( ${#OTHERS[@]} > 0 )); then
    echo "### 📦 其他"
    echo
    printf '%s\n' "${OTHERS[@]}"
    echo
    has_body="true"
  fi
  if [[ "$has_body" == "false" ]]; then
    echo "_此版本区间内没有常规提交。_"
    echo
  fi
  if [[ -n "$COMPARE_URL_LINE" ]]; then
    echo "$COMPARE_URL_LINE"
  fi
  cat <<'EOF'
---

### 📦 安装与校验

**方式一：单二进制（零依赖）**

1. 下载对应平台的压缩包（`linux-amd64.tar.gz` 或 `windows-amd64.zip`）并解压，无需安装 Go / Node 运行时。
2. 在解压目录运行 `./dingdong-pipeline-range`（Windows 运行 `.\dingdong-pipeline-range.exe`），打开 <http://127.0.0.1:18090/>。
3. 可用 `sha256sum -c SHA256SUMS.txt` 校验下载完整性。

**方式二：Docker 一体化镜像（linux/amd64 + linux/arm64）**

```bash
docker pull ghcr.io/githubnull/dingdong-pipeline-range:latest
docker run -d --name dingdong-pipeline-range \
  --read-only --tmpfs /tmp --cap-drop ALL --security-opt no-new-privileges:true \
  -p 127.0.0.1:18090:18090 \
  ghcr.io/githubnull/dingdong-pipeline-range:latest
```

也可下载本 Release 附带的 `docker-compose.yml` 执行 `docker compose up -d`。宿主机端口务必仅映射到 `127.0.0.1`。

### 📚 使用教程（随版本发布）

- `dingdong-pipeline-range-guide-*.md`：Markdown 源文档
- `dingdong-pipeline-range-guide-*.html`：自包含离线网页（内嵌样式与图标，零外部请求）
- `dingdong-pipeline-range-guide-*.pdf`：A4 排版 PDF（适合打印与分发）

> 仅限本机授权测试：所有内置密钥均为公开测试常量，严禁公网暴露。使用即视为同意仓库内法律免责声明。
EOF
}
