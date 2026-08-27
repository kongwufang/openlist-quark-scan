#!/bin/bash
# 把 quark_uc 驱动应用到指定 OpenList 项目
# 用法: ./apply.sh /path/to/OpenList
set -e
TARGET="${1:-$PWD}"
if [ ! -d "$TARGET/drivers" ]; then
    echo "错误: $TARGET 不是 OpenList 项目根目录(缺少 drivers/ 目录)"
    exit 1
fi
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cp -r "$SCRIPT_DIR/quark_uc" "$TARGET/drivers/quark_uc"
echo "已复制 quark_uc 驱动到 $TARGET/drivers/quark_uc"
echo "下一步: 在 $TARGET 目录执行 CGO_ENABLED=0 go build -tags=jsoniter ."
