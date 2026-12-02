package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/m3chang/chihiro/internal/apify"
	"github.com/m3chang/chihiro/internal/config"
	"github.com/m3chang/chihiro/internal/store"
)

const (
	patrolMaxPerKw   = 10  // 每個關鍵字抓幾則（actor 最少 10）
	patrolMaxCharge  = 0.5 // 單次海巡費用上限（美元，含啟動費）
	patrolShowPosts  = 300 // 主頁最多顯示幾則（資料庫全部保留）
	patrolRunTimeout = 30 * time.Minute
)

// homePage 是主頁：手動按「開始海巡」，用設定頁的關鍵字海巡 Threads 並列出最新貼文。
func homePage(a fyne.App, bar *statusBar, db *store.Store) fyne.CanvasObject {
	title := canvas.NewText("千巡 Chihiro", draculaPurple)
	title.TextSize = 24
	title.TextStyle.Bold = true
	subtitle := canvas.NewText(fmt.Sprintf("// 手動海巡（最新、繁中，每個關鍵字 %d 則）", patrolMaxPerKw), draculaComment)

	// 以下狀態只在 UI 執行緒（fyne.Do）讀寫
	var (
		posts   []apify.Post
		running bool
		list    *widget.List
		runBtn  *widget.Button
	)

	list = widget.NewList(
		func() int { return len(posts) },
		func() fyne.CanvasObject {
			meta := canvas.NewText("", draculaCyan)
			text := widget.NewLabel("")
			text.Truncation = fyne.TextTruncateEllipsis // 精簡：單行，超出省略
			return container.NewVBox(meta, text)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			p := posts[id]
			box := o.(*fyne.Container)
			meta := box.Objects[0].(*canvas.Text)
			meta.Text = fmt.Sprintf("@%s · %s · ♥ %d  💬 %d · #%s",
				p.Username, p.CreatedAt.Local().Format("01/02 15:04"), p.LikeCount, p.ReplyCount, p.Keyword)
			meta.Refresh()
			box.Objects[1].(*widget.Label).SetText(strings.Join(strings.Fields(p.Text), " "))
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		list.Unselect(id)
		if u, err := url.Parse(posts[id].URL); err == nil && posts[id].URL != "" {
			_ = a.OpenURL(u)
		}
	}

	patrol := func() {
		if running {
			return
		}
		cfg, err := config.Load()
		if err != nil {
			bar.Set("✗ 讀取設定失敗："+err.Error(), widget.DangerImportance)
			return
		}
		if cfg.ApifyToken == "" || len(cfg.Keywords) == 0 {
			bar.Set("請先到「設定」頁儲存 API token 與海巡關鍵字", widget.WarningImportance)
			return
		}
		running = true
		runBtn.Disable()
		bar.Set("海巡中…（"+strings.Join(cfg.Keywords, "、")+"），約需數分鐘", widget.WarningImportance)

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), patrolRunTimeout)
			defer cancel()
			got, err := apify.SearchPosts(ctx, cfg.ApifyToken, cfg.Keywords, patrolMaxPerKw, patrolMaxCharge)
			var added int
			var recent []apify.Post
			if err == nil {
				log.Printf("海巡取得 %d 則", len(got))
				if added, err = db.Save(got, time.Now()); err != nil {
					err = fmt.Errorf("寫入資料庫失敗：%w", err)
				} else if recent, err = db.Recent(patrolShowPosts); err != nil {
					err = fmt.Errorf("讀取資料庫失敗：%w", err)
				}
			}
			fyne.Do(func() {
				running = false
				runBtn.Enable()
				bar.RefreshUsage(cfg.ApifyToken) // 海巡會產生費用，更新用量
				now := time.Now().Format("15:04")
				if err != nil {
					bar.Set(fmt.Sprintf("✗ %s 海巡失敗：%v", now, err), widget.DangerImportance)
					return
				}
				posts = recent
				list.Refresh()
				bar.Set(fmt.Sprintf("✓ %s 海巡完成，新增 %d 則", now, added), widget.SuccessImportance)
			})
		}()
	}

	runBtn = widget.NewButton("開始海巡", patrol)
	runBtn.Importance = widget.HighImportance
	bar.Set("按「開始海巡」執行一次（每次執行會計入 Apify 用量）", widget.LowImportance)

	// 啟動時載入先前存下的結果
	if saved, err := db.Recent(patrolShowPosts); err != nil {
		bar.Set("✗ 讀取資料庫失敗："+err.Error(), widget.DangerImportance)
	} else {
		posts = saved
	}

	top := container.NewVBox(
		title,
		subtitle,
		widget.NewSeparator(),
		container.NewHBox(runBtn),
		widget.NewSeparator(),
	)
	return container.NewPadded(container.NewBorder(top, nil, nil, nil, list))
}
