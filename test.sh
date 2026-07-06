#!/bin/bash
set -e

GOHOWDY_SRC="$(cd "$(dirname "$0")" && pwd)"
cd "$GOHOWDY_SRC"

# 确保数据文件存在
if [ ! -f data/pigo/facefinder ]; then
  mkdir -p data/pigo data/models
  PIGO_CASCADE=$(find /data/apps/gopath/pkg/mod/github.com/esimov -name facefinder 2>/dev/null | head -1)
  if [ -z "$PIGO_CASCADE" ]; then
    go mod download github.com/esimov/pigo@v1.4.6
    PIGO_CASCADE=$(find /data/apps/gopath/pkg/mod/github.com/esimov -name facefinder 2>/dev/null | head -1)
  fi
  if [ -n "$PIGO_CASCADE" ]; then
    cp "$PIGO_CASCADE" data/pigo/facefinder
    echo "[+] facefinder 已复制到 data/pigo/"
  fi
fi

if [ ! -f data/models/nn4.small2.v1.t7 ]; then
  echo "[*] 下载 OpenFace 模型 (~9MB)..."
  wget -q --show-progress \
    -O data/models/nn4.small2.v1.t7 \
    "https://storage.cmusatyalab.org/openface-models/nn4.small2.v1.t7" \
    2>&1 || echo "[-] 下载失败，手动执行: make download-model"
fi

# 默认配置
if [ ! -f config/config.ini ]; then
  mkdir -p config
  cat > config/config.ini << 'EOF'
[core]
detection_notice = false
no_confirmation = false
abort_if_ssh = false
abort_if_lid_closed = false

[video]
device_path = /dev/video0
certainty = 3.5
timeout = 10
dark_threshold = 60
max_height = 320
rotate = 0
EOF
  echo "[+] config/config.ini 已创建"
fi

# 重新构建（含嵌入数据）
mkdir -p internal/embed/pigo internal/embed/models
cp data/pigo/facefinder internal/embed/pigo/ 2>/dev/null || true
cp data/models/nn4.small2.v1.t7 internal/embed/models/ 2>/dev/null || true
make all 2>&1

echo ""
echo "=== GoHowdy 测试环境 ==="
echo "项目目录: $GOHOWDY_SRC"
echo "Data:     $GOHOWDY_SRC/data"
echo "Config:   $GOHOWDY_SRC/config"
echo "Log:      /tmp/gohowdy-test/log"
echo ""
echo "命令示例:"
echo "  GOHOWDY_DEV=1 ./build/gohowdy --help"
echo "  GOHOWDY_DEV=1 ./build/gohowdy snap"
echo "  GOHOWDY_DEV=1 ./build/gohowdy add \$USER"
echo "  GOHOWDY_DEV=1 ./build/gohowdy test"
echo ""

mkdir -p /tmp/gohowdy-test/log
export GOHOWDY_LOG_DIR=/tmp/gohowdy-test/log
exec $SHELL
