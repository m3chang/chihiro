package main

import (
	"context"
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/m3chang/chihiro/internal/apify"
)

// statusBar 是視窗底部的狀態列：左邊顯示各頁的訊息（含錯誤），右邊顯示 Apify 本月用量。
// 方法都要在 UI 執行緒呼叫。
type statusBar struct {
	msg   *widget.Label
	usage *widget.Label
}

func newStatusBar() *statusBar {
	msg := widget.NewLabel("")
	msg.Truncation = fyne.TextTruncateEllipsis // 長錯誤訊息不撐寬視窗
	usage := widget.NewLabel("Apify 用量：—")
	usage.Importance = widget.LowImportance
	return &statusBar{msg: msg, usage: usage}
}

// Object 回傳要放進視窗的狀態列元件。
func (s *statusBar) Object() fyne.CanvasObject {
	bg := canvas.NewRectangle(draculaBgDark)
	return container.NewStack(bg, container.NewBorder(nil, nil, nil, s.usage, s.msg))
}

// Set 顯示訊息；imp 決定顏色（Danger 紅、Success 綠、Warning 橘、Low 灰）。
func (s *statusBar) Set(text string, imp widget.Importance) {
	log.Printf("狀態列：%s", text)
	s.msg.Importance = imp
	s.msg.SetText(text)
	s.msg.Refresh()
}

// RefreshUsage 在背景查詢 token 的本月用量並更新右側；失敗時錯誤顯示在訊息區。
func (s *statusBar) RefreshUsage(token string) {
	if token == "" {
		return
	}
	go func() {
		u, err := apify.GetUsage(context.Background(), token)
		fyne.Do(func() {
			if err != nil {
				s.usage.SetText("Apify 用量：—")
				s.Set("✗ 查詢 Apify 用量失敗："+err.Error(), widget.DangerImportance)
				return
			}
			s.usage.Importance = widget.LowImportance
			if u.LimitUSD > 0 && u.UsedUSD >= u.LimitUSD*0.8 {
				s.usage.Importance = widget.WarningImportance
			}
			log.Printf("Apify 用量：$%.4f / $%.2f", u.UsedUSD, u.LimitUSD)
			s.usage.SetText(fmt.Sprintf("Apify $%.2f / $%.2f（%s 重置）",
				u.UsedUSD, u.LimitUSD, u.EndAt.Local().Format("01/02")))
			s.usage.Refresh()
		})
	}()
}
