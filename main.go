// 千巡 Chihiro — 自動海巡脆（Threads）。
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/m3chang/chihiro/internal/apify"
	"github.com/m3chang/chihiro/internal/config"
	"github.com/m3chang/chihiro/internal/store"
)

const (
	keywordSlots    = 3 // 海巡關鍵字輸入框數量
	apifyConsoleURL = "https://console.apify.com/settings/integrations"
	appAuthor       = "Niklas Chang"
	contactEmail    = "chihiro@en91.com"
)

func maskToken(t string) string {
	if len(t) <= 10 {
		return "已設定"
	}
	return t[:6] + "…" + t[len(t)-4:]
}

// openDebugLog 把 log 輸出（含 Fyne 的錯誤訊息）附加寫入工作目錄的 debug.log。
func openDebugLog() *os.File {
	f, err := os.OpenFile("debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		log.Printf("無法開啟 debug.log：%v", err)
		return nil
	}
	log.SetOutput(f)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Printf("===== 千巡啟動 =====")
	return f
}

func openStore() (*store.Store, error) {
	p, err := config.DBPath()
	if err != nil {
		return nil, err
	}
	log.Printf("資料庫：%s", p)
	return store.Open(p)
}

func main() {
	if f := openDebugLog(); f != nil {
		defer f.Close()
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic：%v\n%s", r, debug.Stack())
			panic(r)
		}
	}()

	a := app.NewWithID("io.github.m3chang.chihiro")
	a.Settings().SetTheme(draculaTheme{})

	w := a.NewWindow("千巡 Chihiro")
	bar := newStatusBar()
	db, err := openStore()
	if err != nil {
		log.Fatalf("開啟資料庫失敗：%v", err) // 沒有資料庫無法存海巡結果，直接結束
	}
	defer db.Close()
	tabs := container.NewAppTabs(
		container.NewTabItem("主頁", homePage(a, bar, db)),
		container.NewTabItem("設定", settingsPage(bar)),
		container.NewTabItem("關於", aboutPage()),
	)
	w.SetContent(container.NewBorder(nil, bar.Object(), nil, nil, tabs))
	w.Resize(fyne.NewSize(560, 720))
	w.ShowAndRun()
}

func settingsPage(bar *statusBar) fyne.CanvasObject {
	title := canvas.NewText("千巡 Chihiro", draculaPurple)
	title.TextSize = 24
	title.TextStyle.Bold = true
	subtitle := canvas.NewText("// 設定", draculaComment)

	fieldLabel := canvas.NewText("Apify API Token", draculaCyan)
	tokenInput := widget.NewPasswordEntry() // 內建顯示／隱藏切換
	hint := widget.NewRichTextFromMarkdown("到 [Apify Console → Integrations](" + apifyConsoleURL + ") 取得 token。")

	saved, err := config.Load()
	if err != nil {
		bar.Set("✗ 讀取設定失敗："+err.Error(), widget.DangerImportance)
	}
	showSaved := func() {
		if saved.ApifyToken != "" {
			tokenInput.SetPlaceHolder("已儲存：" + maskToken(saved.ApifyToken) + "（留空則沿用）")
		} else {
			tokenInput.SetPlaceHolder("apify_api_…")
		}
	}
	showSaved()
	bar.RefreshUsage(saved.ApifyToken)

	var testBtn *widget.Button
	testBtn = widget.NewButton("測試連結", func() {
		// 輸入框有值就測輸入值，否則測已儲存的 token
		token := strings.TrimSpace(tokenInput.Text)
		if token == "" {
			token = saved.ApifyToken
		}
		if token == "" {
			bar.Set("✗ 尚未輸入或儲存 API token", widget.DangerImportance)
			return
		}
		testBtn.Disable()
		bar.Set("連線中…", widget.LowImportance)
		go func() {
			username, err := apify.TestToken(context.Background(), token)
			fyne.Do(func() {
				testBtn.Enable()
				if err != nil {
					bar.Set("✗ 連線失敗："+err.Error(), widget.DangerImportance)
				} else {
					bar.Set("✓ 連線成功，帳號："+username, widget.SuccessImportance)
					bar.RefreshUsage(token)
				}
			})
		}()
	})

	save := func() {
		token := strings.TrimSpace(tokenInput.Text)
		if token == "" {
			bar.Set("✗ API token 不可為空", widget.DangerImportance)
			return
		}
		next := saved
		next.ApifyToken = token
		if err := config.Save(next); err != nil {
			bar.Set("✗ 儲存失敗："+err.Error(), widget.DangerImportance)
			return
		}
		saved = next
		tokenInput.SetText("")
		showSaved()
		bar.Set("✓ 已儲存", widget.SuccessImportance)
		bar.RefreshUsage(token)
	}
	saveBtn := widget.NewButton("儲存", save)
	saveBtn.Importance = widget.HighImportance
	tokenInput.OnSubmitted = func(string) { save() }

	// 海巡關鍵字
	kwLabel := canvas.NewText("海巡關鍵字", draculaCyan)
	kwInputs := make([]*widget.Entry, keywordSlots)
	kwBox := container.NewVBox(kwLabel)
	for i := range kwInputs {
		e := widget.NewEntry()
		e.SetPlaceHolder(fmt.Sprintf("關鍵字 %d", i+1))
		if i < len(saved.Keywords) {
			e.SetText(saved.Keywords[i])
		}
		kwInputs[i] = e
		kwBox.Add(e)
	}
	saveKeywords := func() {
		var kws []string
		for _, e := range kwInputs {
			if k := strings.TrimSpace(e.Text); k != "" {
				kws = append(kws, k)
			}
		}
		next := saved
		next.Keywords = kws
		if err := config.Save(next); err != nil {
			bar.Set("✗ 儲存失敗："+err.Error(), widget.DangerImportance)
			return
		}
		saved = next
		// 依儲存結果重排，空格往後移
		for i, e := range kwInputs {
			if i < len(kws) {
				e.SetText(kws[i])
			} else {
				e.SetText("")
			}
		}
		bar.Set(fmt.Sprintf("✓ 已儲存 %d 個關鍵字", len(kws)), widget.SuccessImportance)
	}
	for _, e := range kwInputs {
		e.OnSubmitted = func(string) { saveKeywords() }
	}
	kwSaveBtn := widget.NewButton("儲存關鍵字", saveKeywords)
	kwSaveBtn.Importance = widget.HighImportance
	kwBox.Add(container.NewHBox(kwSaveBtn))

	return container.NewPadded(container.NewVBox(
		title,
		subtitle,
		widget.NewSeparator(),
		fieldLabel,
		tokenInput,
		hint,
		container.NewHBox(testBtn, saveBtn),
		widget.NewSeparator(),
		kwBox,
	))
}

func aboutPage() fyne.CanvasObject {
	title := canvas.NewText("千巡 Chihiro", draculaPurple)
	title.TextSize = 24
	title.TextStyle.Bold = true
	subtitle := canvas.NewText("// 自動海巡脆（Threads）", draculaComment)

	row := func(label, value string) fyne.CanvasObject {
		return container.NewHBox(canvas.NewText(label, draculaCyan), widget.NewLabel(value))
	}
	email := widget.NewRichTextFromMarkdown("[" + contactEmail + "](mailto:" + contactEmail + ")")

	return container.NewPadded(container.NewVBox(
		title,
		subtitle,
		widget.NewSeparator(),
		row("App", "千巡 Chihiro"),
		row("作者", appAuthor),
		container.NewHBox(canvas.NewText("聯絡", draculaCyan), email),
	))
}
