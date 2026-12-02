# 千巡 Chihiro（ちひろ）

自動海巡「脆」（Threads）的程式。

![千巡 Chihiro 截圖](screenshot.png)

## 名稱由來

- **千巡**：「千」次巡邏，代表不間斷地自動巡視脆上的內容。
- **Chihiro（ちひろ）**：千巡的日文名。

## 開發環境

- Go 1.26 以上
- [Fyne](https://fyne.io/) v2 GUI 框架（cgo，需要 C 編譯器與 OpenGL／X11 開發套件）
  - Arch / Manjaro：`sudo pacman -S gcc libxcursor libxrandr libxinerama libxi mesa`
  - Debian / Ubuntu：`sudo apt install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev wayland-protocols`
  - Windows：安裝 [MSYS2](https://www.msys2.org/) 的 `mingw-w64-x86_64-gcc`，並把 `C:\msys64\mingw64\bin` 加入 `PATH`，再執行 `go build -o chihiro.exe .`
- 中文顯示使用系統字型，需安裝 CJK 字型，例如 Noto Sans CJK

## 建置與啟動

```sh
go build -o chihiro .
./chihiro
```

第一次編譯需要較久時間，之後會使用快取。

也可用建置腳本（輸出到專案根目錄）：

- `./build_linux.sh`：產生 Linux amd64 的 `chihiro`
- `./build_windows.sh`：在 Linux 上交叉編譯 Windows amd64 的 `chihiro.exe`，需要 mingw-w64（Arch / Manjaro：`sudo pacman -S mingw-w64-gcc`；Debian / Ubuntu：`sudo apt install gcc-mingw-w64-x86-64`）。執行時不會開啟主控台視窗。

## 發佈 Release

推送 `v*` tag 會觸發 GitHub Actions（`.github/workflows/release.yml`），在 Linux 與 Windows runner 各自編譯，建立 Release 並附上 `chihiro-linux-amd64.tar.gz`、`chihiro-windows-amd64.zip`：

```sh
git tag v0.1.0
git push origin v0.1.0
```

## 申請 Apify API token

1. 到 [apify.com](https://apify.com/) 註冊帳號（可用 Email、Google 或 GitHub 登入）。免費方案每月有少量額度，可在 [Billing](https://console.apify.com/billing) 查看與升級。
2. 登入 [Apify Console](https://console.apify.com/)，進入 **Settings → API & Integrations**（[直接連結](https://console.apify.com/settings/integrations)）。
3. 複製 **Personal API tokens** 中的 token（可按「+ Create new token」另建一組專給千巡使用）。
4. 貼到千巡設定視窗，見下方「設定」。

token 等同帳號密碼，可直接花用帳號額度，不要公開或提交到 Git。外洩時到同一頁面刪除並重建。

## 設定

啟動後在設定視窗填入 Apify API token，按「測試連結」驗證，再按「儲存」。

- Token 存在 `os.UserConfigDir()/chihiro/config.json`（Linux 為 `~/.config/chihiro/config.json`，Windows 為 `%AppData%\chihiro\config.json`），權限 `0600`。
- 輸入框留空時，「測試連結」會測試已儲存的 token。
- 視窗底部狀態列：左側顯示操作訊息與錯誤，右側顯示 Apify 本月用量與上限（啟動、測試成功、儲存及海巡後更新；用量達 80% 轉橘色）。
- 海巡關鍵字：最多 3 個，按「儲存關鍵字」寫入設定檔（`keywords`），空白欄位會略過。
- 「關於」分頁顯示 App 名稱、作者與聯絡信箱。

## 主頁海巡

使用 Apify actor [`futurizerush/meta-threads-scraper-zh-tw`](https://apify.com/futurizerush/meta-threads-scraper-zh-tw) 的 search 模式（最新、繁中），以設定頁的關鍵字搜尋 Threads。

- 手動模式：按「開始海巡」執行一次。
- 每個關鍵字抓 10 則，依發文時間排序，點選開啟貼文。
- 結果存進本機 SQLite（Linux：`~/.config/chihiro/posts.db`；Windows：`%LocalAppData%\chihiro\posts.db`，表 `posts`，以 `post_code` 去重；再次海巡到時更新讚數、回覆數與 `last_seen_at`）。啟動時載入，主頁顯示最新 300 則。
- 費用依 actor 計價（每次啟動 + 每則結果），會計入 Apify 本月用量；單次執行上限 $0.50（`maxTotalChargeUsd`）。

## 專案結構

```
main.go                  主視窗：設定、關於分頁（Fyne）
home.go                  主頁：手動海巡與結果列表
statusbar.go             底部狀態列：訊息與 Apify 用量
theme.go                 Dracula 配色主題
internal/config/         設定檔讀寫
internal/store/          海巡結果 SQLite（modernc.org/sqlite，純 Go）
internal/apify/          Apify API（/v2/users/me 驗證 token、/v2/users/me/limits 查用量、執行 Threads 海巡 actor）
```

## 授權

[MIT](LICENSE) © Niklas Chang
