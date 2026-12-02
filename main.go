// 千巡 Chihiro — 自動海巡脆（Threads）。
package main

import (
	"context"
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/m3chang/chihiro/internal/apify"
	"github.com/m3chang/chihiro/internal/config"
)

const (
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

func main() {
	a := app.NewWithID("io.github.m3chang.chihiro")
	a.Settings().SetTheme(draculaTheme{})

	w := a.NewWindow("千巡 Chihiro")
	w.SetContent(container.NewAppTabs(
		container.NewTabItem("設定", settingsPage()),
		container.NewTabItem("關於", aboutPage()),
	))
	w.Resize(fyne.NewSize(560, 0))
	w.ShowAndRun()
}

func settingsPage() fyne.CanvasObject {
	title := canvas.NewText("千巡 Chihiro", draculaPurple)
	title.TextSize = 24
	title.TextStyle.Bold = true
	subtitle := canvas.NewText("// 設定", draculaComment)

	fieldLabel := canvas.NewText("Apify API Token", draculaCyan)
	tokenInput := widget.NewPasswordEntry() // 內建顯示／隱藏切換
	hint := widget.NewRichTextFromMarkdown("到 [Apify Console → Integrations](" + apifyConsoleURL + ") 取得 token。")

	status := canvas.NewText("", draculaFg)
	setStatus := func(text string, c color.Color) {
		status.Text = text
		status.Color = c
		status.Refresh()
	}

	usage := canvas.NewText("", draculaComment)
	setUsage := func(text string, c color.Color) {
		usage.Text = text
		usage.Color = c
		usage.Refresh()
	}
	// refreshUsage 在背景查詢 token 的本月用量並更新 usage 行。
	refreshUsage := func(token string) {
		setUsage("Apify 用量：查詢中…", draculaComment)
		go func() {
			u, err := apify.GetUsage(context.Background(), token)
			fyne.Do(func() {
				if err != nil {
					setUsage("Apify 用量：查詢失敗（"+err.Error()+"）", draculaRed)
					return
				}
				c := draculaComment
				if u.LimitUSD > 0 && u.UsedUSD >= u.LimitUSD*0.8 {
					c = draculaOrange
				}
				setUsage(fmt.Sprintf("Apify 本月用量：$%.2f / $%.2f（%s 重置）",
					u.UsedUSD, u.LimitUSD, u.EndAt.Local().Format("01/02")), c)
			})
		}()
	}

	saved, err := config.Load()
	if err != nil {
		setStatus("✗ 讀取設定失敗："+err.Error(), draculaRed)
	}
	showSaved := func() {
		if saved.ApifyToken != "" {
			tokenInput.SetPlaceHolder("已儲存：" + maskToken(saved.ApifyToken) + "（留空則沿用）")
		} else {
			tokenInput.SetPlaceHolder("apify_api_…")
		}
	}
	showSaved()
	if saved.ApifyToken != "" {
		refreshUsage(saved.ApifyToken)
	}

	var testBtn *widget.Button
	testBtn = widget.NewButton("測試連結", func() {
		// 輸入框有值就測輸入值，否則測已儲存的 token
		token := strings.TrimSpace(tokenInput.Text)
		if token == "" {
			token = saved.ApifyToken
		}
		if token == "" {
			setStatus("✗ 尚未輸入或儲存 API token", draculaRed)
			return
		}
		testBtn.Disable()
		setStatus("連線中…", draculaYellow)
		go func() {
			username, err := apify.TestToken(context.Background(), token)
			fyne.Do(func() {
				testBtn.Enable()
				if err != nil {
					setStatus("✗ 連線失敗："+err.Error(), draculaRed)
				} else {
					setStatus("✓ 連線成功，帳號："+username, draculaGreen)
					refreshUsage(token)
				}
			})
		}()
	})

	save := func() {
		token := strings.TrimSpace(tokenInput.Text)
		if token == "" {
			setStatus("✗ API token 不可為空", draculaRed)
			return
		}
		next := saved
		next.ApifyToken = token
		if err := config.Save(next); err != nil {
			setStatus("✗ 儲存失敗："+err.Error(), draculaRed)
			return
		}
		saved = next
		tokenInput.SetText("")
		showSaved()
		setStatus("✓ 已儲存", draculaGreen)
		refreshUsage(token)
	}
	saveBtn := widget.NewButton("儲存", save)
	saveBtn.Importance = widget.HighImportance
	tokenInput.OnSubmitted = func(string) { save() }

	return container.NewPadded(container.NewVBox(
		title,
		subtitle,
		widget.NewSeparator(),
		fieldLabel,
		tokenInput,
		hint,
		container.NewHBox(testBtn, saveBtn),
		status,
		usage,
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
