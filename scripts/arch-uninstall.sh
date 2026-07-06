#!/bin/bash
set -euo pipefail

# GoHowdy - Arch Linux 卸载脚本
# 用法: sudo ./scripts/arch-uninstall.sh

if [[ $EUID -ne 0 ]]; then
  echo "请以 root 身份运行: sudo $0"
  exit 1
fi

echo "==> 移除文件..."
rm -f /usr/bin/gohowdy
rm -f /usr/lib/gohowdy/gohowdy-auth
rm -f /usr/lib/security/pam_gohowdy.so
rm -f /usr/share/gohowdy/nn4.small2.v1.t7
rm -f /etc/logrotate.d/gohowdy

echo "==> 移除空目录..."
rmdir /usr/lib/gohowdy 2>/dev/null || true
rmdir /usr/share/gohowdy 2>/dev/null || true

echo ""
echo "已移除二进制、PAM 模块和模型文件。"
echo ""
echo "手动删除配置和数据（含人脸模型，请谨慎）:"
echo "  sudo rm -rf /etc/gohowdy"
echo "  sudo rm -rf /var/log/gohowdy"
