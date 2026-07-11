#!/bin/bash
# MinID 下載器 Linux 安裝腳本

set -e

INSTALL_DIR="/usr/local/bin"
CLI_NAME="minid"
SERVER_NAME="minid-server"
SERVICE_NAME="minid"
SERVICE_FILE="/etc/systemd/system/${SERVICE_NAME}.service"

echo "🚀 MinID 下載器 Linux 安裝程式"
echo "================================"
echo ""

# 檢查是否有 root 權限
if [ "$EUID" -ne 0 ]; then
  echo "❌ 請使用 sudo 執行此腳本"
  exit 1
fi

# 檢查可執行檔是否存在
if [ ! -f "./minid-linux-cli" ] && [ ! -f "./minid-linux-server" ]; then
  echo "❌ 找不到可執行檔"
  echo "   請先編譯："
  echo "   go build -o minid-linux-cli ./cmd/cli/"
  echo "   go build -o minid-linux-server ./cmd/server/"
  exit 1
fi

echo "請選擇安裝版本："
echo "  1) 命令列版本 (CLI)"
echo "  2) 圖形介面版本 (Server)"
echo "  3) 兩個都安裝"
echo ""
read -p "請輸入選擇 [1-3]: " choice

case $choice in
  1)
    echo "📦 安裝 CLI 版本..."
    if [ -f "./minid-linux-cli" ]; then
      cp ./minid-linux-cli "${INSTALL_DIR}/${CLI_NAME}"
      chmod +x "${INSTALL_DIR}/${CLI_NAME}"
      echo "✅ CLI 版本已安裝到 ${INSTALL_DIR}/${CLI_NAME}"
    else
      echo "❌ 找不到 minid-linux-cli"
      exit 1
    fi
    ;;
  2)
    echo "📦 安裝 Server 版本..."
    if [ -f "./minid-linux-server" ]; then
      cp ./minid-linux-server "${INSTALL_DIR}/${SERVER_NAME}"
      chmod +x "${INSTALL_DIR}/${SERVER_NAME}"
      echo "✅ Server 版本已安裝到 ${INSTALL_DIR}/${SERVER_NAME}"
      
      echo "📝 建立 systemd 服務..."
      cat > "${SERVICE_FILE}" << EOF
[Unit]
Description=MinID 下載器服務
After=network.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/${SERVER_NAME}
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
      
      echo "🔄 重新載入 systemd..."
      systemctl daemon-reload
      echo "✅ 服務已建立"
    else
      echo "❌ 找不到 minid-linux-server"
      exit 1
    fi
    ;;
  3)
    echo "📦 安裝兩個版本..."
    if [ -f "./minid-linux-cli" ]; then
      cp ./minid-linux-cli "${INSTALL_DIR}/${CLI_NAME}"
      chmod +x "${INSTALL_DIR}/${CLI_NAME}"
      echo "✅ CLI 版本已安裝"
    fi
    if [ -f "./minid-linux-server" ]; then
      cp ./minid-linux-server "${INSTALL_DIR}/${SERVER_NAME}"
      chmod +x "${INSTALL_DIR}/${SERVER_NAME}"
      echo "✅ Server 版本已安裝"
      
      echo "📝 建立 systemd 服務..."
      cat > "${SERVICE_FILE}" << EOF
[Unit]
Description=MinID 下載器服務
After=network.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/${SERVER_NAME}
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
      
      echo "🔄 重新載入 systemd..."
      systemctl daemon-reload
      echo "✅ 服務已建立"
    fi
    ;;
  *)
    echo "❌ 無效的選擇"
    exit 1
    ;;
esac

echo ""
echo "✅ 安裝完成！"
echo ""
echo "使用方式："
if [ -f "${INSTALL_DIR}/${CLI_NAME}" ]; then
  echo "  CLI 版: ${CLI_NAME} <url1> <url2> ..."
fi
if [ -f "${INSTALL_DIR}/${SERVER_NAME}" ]; then
  echo "  Server 版:"
  echo "    啟動服務: sudo systemctl start ${SERVICE_NAME}"
  echo "    開機啟動: sudo systemctl enable ${SERVICE_NAME}"
  echo "    停止服務: sudo systemctl stop ${SERVICE_NAME}"
  echo "    查看狀態: sudo systemctl status ${SERVICE_NAME}"
  echo "    查看日誌: journalctl -u ${SERVICE_NAME} -f"
  echo "    打開瀏覽器訪問: http://localhost:9090"
fi
