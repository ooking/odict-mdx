#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 || ! $1 =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ || -z $2 || $2 == -* ]]; then
  echo "用法：./release.sh OWNER/REPO VERSION" >&2
  exit 2
fi
repo=$1
tag=$2
cd -- "$(dirname -- "$0")"

assets=(dist/ODict.mdx dist/ODict.css LICENSE-ECDICT.txt)
for asset in "${assets[@]}"; do
  if [[ ! -f $asset || ! -s $asset || ! -r $asset || -L $asset ]]; then
    echo "请先生成可读取的发布文件：$asset" >&2
    exit 1
  fi
done

if ! command -v gh >/dev/null; then
  echo "请先安装 GitHub CLI 并运行 gh auth login。" >&2
  exit 1
fi

if ! command -v zip >/dev/null; then
  echo "请先安装 zip。" >&2
  exit 1
fi

staging=$(mktemp -d)
trap 'rm -rf -- "$staging"' EXIT
archive="$staging/ODict.zip"
zip -q -X -j "$archive" "${assets[@]}"

gh release create "$tag" "$archive" --repo "$repo" \
  --title "oDict 英汉词典 $tag" \
  --notes "下载并解压 ODict.zip，用词典阅读器打开 ODict.mdx。压缩包内附词典样式和 ECDICT 数据许可证。"
