# MinID 下載器

迷你輕量多檔下載器，支援 CLI 和 Web UI 兩種模式。

## 功能

- 多檔同時下載（並發）
- 進度顯示
- 自動使用 URL 中的檔名
- 支援 Windows / Linux
- Chrome 瀏覽器插件

## 版本

| 版本 | 說明 | 大小 |
|------|------|------|
| CLI 版 | 純命令列介面，無圖形介面 | ~4.7 MB |
| Server 版 | Web UI 介面，瀏覽器操作 | ~7.1 MB |
| Chrome 插件 | 瀏覽器擴充功能 | - |

## 快速開始

### CLI 版（命令列）

```bash
# Linux
./minid-linux-cli https://example.com/file1.zip https://example.com/file2.zip

# Windows
minid-windows-cli.exe https://example.com/file1.zip https://example.com/file2.zip
```

### Server 版（Web UI）

```bash
# Linux
./minid-linux-server

# Windows
minid-windows-server.exe

# 打開瀏覽器訪問
# http://localhost:9090
```

## 安裝

### Windows 安裝

#### 方法一：使用安裝程式（推薦）

1. 執行 `minid-setup.exe`
2. 選擇要安裝的版本：
   - 命令列版本 (CLI)
   - 圖形介面版本 (Server)
   - 兩個都安裝
3. 選擇安裝選項：
   - 桌面捷徑
   - 開始功能表捷徑

#### 方法二：使用 NSIS 自訂安裝

1. 安裝 [NSIS](https://nsis.sourceforge.io/)
2. 複製執行檔到 `installer/windows/`：
   ```bash
   cp minid-windows-cli.exe installer/windows/minid-cli.exe
   cp minid-windows-server.exe installer/windows/minid-server.exe
   ```
3. 編譯安裝程式：
   ```bash
   cd installer/windows
   makensis minid.nsi
   ```

### Linux 安裝（需要 root 權限）

#### 方法一：互動式安裝（推薦）

```bash
# 編譯
go build -o minid-linux-cli ./cmd/cli/
go build -o minid-linux-server ./cmd/server/

# 安裝（會提示選擇版本）
sudo ./installer/linux/install.sh
```

選擇選項：
1. 命令列版本 (CLI)
2. 圖形介面版本 (Server)
3. 兩個都安裝

#### 方法二：手動安裝

```bash
# 安裝 CLI 版
sudo cp minid-linux-cli /usr/local/bin/minid
sudo chmod +x /usr/local/bin/minid

# 安裝 Server 版
sudo cp minid-linux-server /usr/local/bin/minid-server
sudo chmod +x /usr/local/bin/minid-server

# 建立服務（Server 版）
sudo tee /etc/systemd/system/minid.service << EOF
[Unit]
Description=MinID 下載器服務
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/minid-server
Restart=always

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl start minid
sudo systemctl enable minid
```

### 解除安裝

```bash
# Linux
sudo ./installer/linux/uninstall.sh

# Windows
使用控制台 -> 新增或移除程式 -> MinID 下載器
```

## Chrome 插件安裝

### 開發者模式安裝

1. 打開 Chrome，前往 `chrome://extensions/`
2. 開啟右上角「開發者模式」
3. 點擊「載入未封裝項目」
4. 選擇 `extension` 資料夾

### 使用方式

- 點擊插件圖示，輸入網址後點擊「下載」
- 點擊「下載頁面所有連結」自動偵測可下載檔案
- 右鍵選單：
  - 在連結上右鍵 → 「使用 MinID 下載」
  - 在頁面上右鍵 → 「使用 MinID 下載頁面所有連結」

## API（Server 版）

### 新增下載

```bash
curl -X POST http://localhost:9090/api/add \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/file.zip"}'
```

### 查詢下載列表

```bash
curl http://localhost:9090/api/list
```

## 檔案結構

```
minid/
├── cmd/
│   ├── cli/
│   │   └── main.go          # CLI 版原始碼
│   └── server/
│       └── main.go          # Server 版原始碼
├── extension/               # Chrome 插件
│   ├── manifest.json
│   ├── popup.html
│   ├── popup.js
│   ├── background.js
│   ├── content.js
│   └── icons/
├── installer/
│   ├── linux/
│   │   ├── install.sh       # Linux 安裝腳本（支援選擇版本）
│   │   └── uninstall.sh     # Linux 解除安裝腳本
│   └── windows/
│       ├── minid.nsi        # NSIS 安裝腳本
│       ├── minid-cli.exe    # CLI 版執行檔
│       ├── minid-server.exe # Server 版執行檔
│       ├── minid-setup.exe  # Windows 安裝程式
│       ├── LICENSE.txt      # 授權條款
│       └── README.txt       # 安裝說明
├── go.mod                   # Go 模組檔案
├── minid-linux-cli          # Linux CLI 執行檔
├── minid-linux-server       # Linux Server 執行檔
├── minid-windows-cli.exe    # Windows CLI 執行檔
├── minid-windows-server.exe # Windows Server 執行檔
└── README.md                # 本檔案
```

## 常見問題

### Server 版無法啟動

檢查埠口是否被佔用：
```bash
# Linux
lsof -i :9090

# Windows
netstat -ano | findstr :9090
```

### 如何更改埠口？

編輯 `server/main.go`，修改最後一行的埠口號碼：
```go
http.ListenAndServe(":9090", nil)
```

## 授權條款

MIT License
