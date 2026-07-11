# MinID 下載器 Chrome 插件

迷你輕量多檔下載器瀏覽器插件，整合 MinID 伺服器。

## 安裝方式

### 方法一：開發者模式安裝

1. 打開 Chrome，前往 `chrome://extensions/`
2. 開啟右上角「開發者模式」
3. 點擊「載入未封裝項目」
4. 選擇 `extension` 資料夾

### 方法二：打包安裝

1. 打開 Chrome，前往 `chrome://extensions/`
2. 點擊「打包擴充功能」
3. 選擇 `extension` 資料夾
4. 產生 `.crx` 安裝檔

## 使用方式

### 1. 啟動 MinID 伺服器

```bash
./minid-server
```

### 2. 使用插件

- **手動下載**：點擊插件圖示，輸入網址後點擊「下載」
- **下載頁面連結**：點擊「下載頁面所有連結」自動偵測可下載檔案
- **右鍵選單**：
  - 在連結上右鍵 → 「使用 MinID 下載」
  - 在頁面上右鍵 → 「使用 MinID 下載頁面所有連結」

## 功能

- 手動輸入網址下載
- 自動偵測頁面上的可下載檔案
- 右鍵選單快速下載
- 即時進度顯示
- 可設定伺服器位址

## 支援檔案類型

`.zip` `.tar` `.gz` `.rar` `.7z` `.exe` `.msi` `.dmg` `.deb` `.rpm` `.pdf` `.doc` `.docx` `.xls` `.xlsx` `.mp3` `.mp4` `.avi` `.mkv` `.jpg` `.png` `.iso` 等

## 檔案結構

```
extension/
├── manifest.json    # 插件設定
├── popup.html       # 彈出視窗介面
├── popup.js         # 彈出視窗邏輯
├── background.js    # 後台腳本
├── content.js       # 內容腳本
└── icons/
    ├── icon.svg     # 原始圖示
    ├── icon16.png   # 16x16 圖示
    ├── icon48.png   # 48x48 圖示
    └── icon128.png  # 128x128 圖示
```
