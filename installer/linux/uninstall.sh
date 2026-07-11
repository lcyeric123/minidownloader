#!/bin/bash
# MinID 下載器 Linux 解除安裝腳本

set -e

INSTALL_DIR="/usr/local/bin"
CLI_NAME="minid"
SERVER_NAME="minid-server"
SERVICE_NAME="minid"
SERVICE_FILE="/etc/systemd/system/${SERVICE_NAME}.service"

echo "🗑️  MinID 下載器解除安裝程式"
echo "================================"
echo ""

# 檢查是否有 root 權限
if [ "$EUID" -ne 0 ]; then
  echo "❌ 請使用 sudo 執行此腳本"
  exit 1
fi

echo "請選擇要解除安裝的版本："
echo "  1) 命令列版本 (CLI)"
echo "  2) 圖形介面版本 (Server)"
echo "  3) 兩個都解除安裝"
echo ""
read -p "請輸入選擇 [1-3]: " choice

case $choice in
  1)
    echo "🗑️  解除安裝 CLI 版本..."
    rm -f "${INSTALL_DIR}/${CLI_NAME}"
    echo "✅ CLI 版本已解除安裝"
    ;;
  2)
    echo "⏹️  停止服務..."
    systemctl stop "${SERVICE_NAME}" 2>/dev/null || true
    echo "🔄 禁用服務..."
    systemctl disable "${SERVICE_NAME}" 2>/dev/null || true
    echo "🗑️  移除服務檔案..."
    rm -f "${SERVICE_FILE}"
    systemctl daemon-reload
    echo "🗑️  移除 Server 版本..."
    rm -f "${INSTALL_DIR}/${SERVER_NAME}"
    echo "✅ Server 版本已解除安裝"
    ;;
  3)
    echo "⏹️  停止服務..."
    systemctl stop "${SERVICE_NAME}" 2>/dev/null || true
    echo "🔄 禁用服務..."
    systemctl disable "${SERVICE_NAME}" 2>/dev/null || true
    echo "🗑️  移除服務檔案..."
    rm -f "${SERVICE_FILE}"
    systemctl daemon-reload
    echo "🗑️  移除所有版本..."
    rm -f "${INSTALL_DIR}/${CLI_NAME}"
    rm -f "${INSTALL_DIR}/${SERVER_NAME}"
    echo "✅ 所有版本已解除安裝"
    ;;
  *)
    echo "❌ 無效的選擇"
    exit 1
    ;;
esac

echo ""
echo "✅ 解除安裝完成！"
