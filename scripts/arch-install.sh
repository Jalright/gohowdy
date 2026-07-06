#!/bin/bash
set -euo pipefail

# GoHowdy - Arch Linux 手动安装脚本
# 用法: sudo ./scripts/arch-install.sh

if [[ $EUID -ne 0 ]]; then
  echo "请以 root 身份运行: sudo $0"
  exit 1
fi

cd "$(dirname "$0")/.."

echo "==> 检查依赖..."
for pkg in go opencv; do
  if ! pacman -Qi "$pkg" &>/dev/null; then
    echo "缺少依赖: $pkg"
    echo "安装: sudo pacman -S go opencv"
    exit 1
  fi
done

echo "==> 下载 OpenFace 模型..."
make download-model

echo "==> 编译..."
export CGO_ENABLED=1
make all

echo "==> 安装..."
# 二进制
install -d /usr/bin
install -m 755 build/gohowdy /usr/bin/gohowdy

install -d /usr/lib/gohowdy
install -m 755 build/gohowdy-auth /usr/lib/gohowdy/gohowdy-auth

# PAM 模块 (Arch 路径)
install -d /usr/lib/security
install -m 644 build/pam_gohowdy.so /usr/lib/security/pam_gohowdy.so

# 模型文件
install -d /usr/share/gohowdy
if [[ -f data/models/nn4.small2.v1.t7 ]]; then
  install -m 644 data/models/nn4.small2.v1.t7 /usr/share/gohowdy/nn4.small2.v1.t7
fi

# 配置目录
mkdir -p /etc/gohowdy/models /var/log/gohowdy

# 默认配置
if [[ ! -f /etc/gohowdy/config.ini ]]; then
  cat > /etc/gohowdy/config.ini << 'CONFIG'
[core]
detection-notice = false
no-confirmation = false
abort-if-ssh = true
abort-if-lid-closed = true

[video]
device-path = /dev/video0
certainty = 6.0
timeout = 4
dark-threshold = 60
max-height = 320
rotate = 0
CONFIG
  echo "已创建 /etc/gohowdy/config.ini"
fi

echo ""
echo "==> 安装完成!"
echo ""
echo "下一步:"
echo "  1. 添加人脸模型: sudo gohowdy add \$USER"
echo "  2. 配置 PAM:"
echo "     编辑 /etc/pam.d/system-auth 或 /usr/lib/pam.d/kde"
echo "     在 auth 区块开头加入:"
echo "       auth sufficient pam_gohowdy.so"
echo "  3. 测试: sudo gohowdy snap"
