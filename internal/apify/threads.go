package apify

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"
)

// threadsActor 是 Threads 海巡 actor（futurizerush/meta-threads-scraper-zh-tw）。
const threadsActor = "futurizerush~meta-threads-scraper-zh-tw"

// Post 是 actor 輸出的一則 Threads 貼文（只取千巡用到的欄位）。
type Post struct {
	Code       string    `json:"post_code"`
	Username   string    `json:"username"`
	Text       string    `json:"text_content"`
	CreatedAt  time.Time `json:"created_at"`
	LikeCount  int       `json:"like_count"`
	ReplyCount int       `json:"reply_count"`
	URL        string    `json:"post_url"`
	Keyword    string    `json:"search_keyword"`
}

const postFields = "post_code,username,text_content,created_at,like_count,reply_count,post_url,search_keyword"

// SearchPosts 以 search 模式執行 actor，依關鍵字抓最新的繁中貼文，
// 等待執行結束後回傳結果。maxPerKeyword 最少 10（actor 限制）；
// maxChargeUSD 是這次執行的費用上限（含啟動費），超過時平台會中止 run。
func SearchPosts(ctx context.Context, token string, keywords []string, maxPerKeyword int, maxChargeUSD float64) ([]Post, error) {
	input := map[string]any{
		"mode":            "search",
		"keywords":        keywords,
		"max_posts":       maxPerKeyword,
		"search_filter":   "recent",
		"search_language": "chinese",
	}
	// 不用 maxItems：平台會依它換算出只夠付結果、不夠付啟動費的上限，run 一啟動就被中止。
	q := url.Values{"maxTotalChargeUsd": {fmt.Sprint(maxChargeUSD)}}

	var run struct {
		ID            string `json:"id"`
		Status        string `json:"status"`
		StatusMessage string `json:"statusMessage"`
		DatasetID     string `json:"defaultDatasetId"`
	}
	if err := call(ctx, token, http.MethodPost, "/acts/"+threadsActor+"/runs?"+q.Encode(), input, &run, true, 30*time.Second); err != nil {
		return nil, fmt.Errorf("啟動 actor 失敗：%w", err)
	}
	log.Printf("actor run %s 已啟動，input=%v maxTotalChargeUsd=%s", run.ID, input, q.Get("maxTotalChargeUsd"))

	// 輪詢直到結束；waitForFinish 讓伺服器最多等 60 秒才回應
	for !isFinished(run.Status) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := call(ctx, token, http.MethodGet, "/actor-runs/"+run.ID+"?waitForFinish=60", nil, &run, true, 90*time.Second); err != nil {
			return nil, fmt.Errorf("查詢執行狀態失敗：%w", err)
		}
	}
	log.Printf("actor run %s 結束：%s %s", run.ID, run.Status, run.StatusMessage)
	if run.Status != "SUCCEEDED" {
		msg := run.Status
		if run.StatusMessage != "" {
			msg += "：" + run.StatusMessage
		}
		return nil, fmt.Errorf("actor 執行失敗（%s）", msg)
	}

	var posts []Post
	path := "/datasets/" + run.DatasetID + "/items?clean=true&fields=" + postFields
	if err := call(ctx, token, http.MethodGet, path, nil, &posts, false, 60*time.Second); err != nil {
		return nil, fmt.Errorf("讀取結果失敗：%w", err)
	}
	return posts, nil
}

// isFinished 判斷 run 是否已到終止狀態（READY、RUNNING、TIMING-OUT、ABORTING 都還沒結束）。
func isFinished(status string) bool {
	switch status {
	case "SUCCEEDED", "FAILED", "ABORTED", "TIMED-OUT":
		return true
	}
	return false
}
