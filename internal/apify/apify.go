// Package apify 包裝千巡用到的 Apify API。
package apify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

var baseURL = "https://api.apify.com/v2" // 測試時替換成 httptest 位址

// call 以 token 呼叫 Apify API。in 不為 nil 時以 JSON 送出；
// 回應若包在 {"data": …} 內（envelope=true）則解析 data，否則解析整個 body 到 out。
func call(ctx context.Context, token, method, path string, in any, out any, envelope bool, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var reqBody io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	start := time.Now()
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("apify %s %s 連線失敗（%s）：%v", method, path, time.Since(start).Round(time.Millisecond), err)
		return fmt.Errorf("無法連線到 Apify：%w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("讀取 Apify 回應失敗：%w", err)
	}
	log.Printf("apify %s %s → %d（%s，%d bytes）", method, path, res.StatusCode, time.Since(start).Round(time.Millisecond), len(raw))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		log.Printf("apify 錯誤回應：%.500s", raw)
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error.Message != "" {
			return fmt.Errorf("%s", e.Error.Message)
		}
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	if envelope {
		var body struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return fmt.Errorf("無法解析 Apify 回應：%w", err)
		}
		raw = body.Data
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("無法解析 Apify 回應：%w", err)
	}
	return nil
}

// get 呼叫回應包在 data 內的 GET API。
func get(ctx context.Context, token, path string, out any) error {
	return call(ctx, token, http.MethodGet, path, nil, out, true, 10*time.Second)
}

// TestToken 呼叫 GET /v2/users/me 驗證 token，成功時回傳 Apify 使用者名稱。
func TestToken(ctx context.Context, token string) (string, error) {
	var data struct {
		Username string `json:"username"`
	}
	if err := get(ctx, token, "/users/me", &data); err != nil {
		return "", err
	}
	return data.Username, nil
}

// Usage 是本月計費週期的用量（美元）。
type Usage struct {
	UsedUSD  float64
	LimitUSD float64
	EndAt    time.Time // 計費週期結束時間
}

// GetUsage 呼叫 GET /v2/users/me/limits 取得本月用量與上限。
func GetUsage(ctx context.Context, token string) (Usage, error) {
	var data struct {
		MonthlyUsageCycle struct {
			EndAt time.Time `json:"endAt"`
		} `json:"monthlyUsageCycle"`
		Limits struct {
			MaxMonthlyUsageUsd float64 `json:"maxMonthlyUsageUsd"`
		} `json:"limits"`
		Current struct {
			MonthlyUsageUsd float64 `json:"monthlyUsageUsd"`
		} `json:"current"`
	}
	if err := get(ctx, token, "/users/me/limits", &data); err != nil {
		return Usage{}, err
	}
	return Usage{
		UsedUSD:  data.Current.MonthlyUsageUsd,
		LimitUSD: data.Limits.MaxMonthlyUsageUsd,
		EndAt:    data.MonthlyUsageCycle.EndAt,
	}, nil
}
