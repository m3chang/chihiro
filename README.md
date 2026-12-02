# 千巡 Chihiro（ちひろ）

自動海巡「脆」（Threads）的程式。

## 名稱由來

- **千巡**：「千」次巡邏，代表不間斷地自動巡視脆上的內容。
- **Chihiro（ちひろ）**：千巡的日文名。

## 開發環境

- Go 1.24 以上
- [Fyne](https://fyne.io/) v2 GUI 框架（cgo，需要 C 編譯器與 OpenGL／X11 開發套件）
  - Arch / Manjaro：`sudo pacman -S gcc libxcursor libxrandr libxinerama libxi mesa`
  - Debian / Ubuntu：`sudo apt install gcc libgl1-mesa-dev xorg-dev`
- 中文顯示使用系統字型，需安裝 CJK 字型，例如 Noto Sans CJK

## 建置與啟動

```sh
go build -o chihiro .
./chihiro
```

第一次編譯需要較久時間，之後會使用快取。

## 設定

啟動後在設定視窗填入 Apify API token，按「測試連結」驗證，再按「儲存」。

- Token 存在 `os.UserConfigDir()/chihiro/config.json`（Linux 為 `~/.config/chihiro/config.json`），權限 `0600`。
- 輸入框留空時，「測試連結」會測試已儲存的 token。
- 設定頁底部顯示 Apify 本月用量與上限，啟動、測試成功及儲存後會自動更新。
- 「關於」分頁顯示 App 名稱、作者與聯絡信箱。

## 專案結構

```
main.go                  主視窗：設定、關於分頁（Fyne）
theme.go                 Dracula 配色主題
internal/config/         設定檔讀寫
internal/apify/          Apify API（/v2/users/me 驗證 token、/v2/users/me/limits 查用量）
```
