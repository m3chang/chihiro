// Package apify 包裝千巡用到的 Apify API。
package apify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const baseURL = "https://api.apify.com/v2"

// get 以 token 呼叫 GET baseURL+path，並把回應的 data 欄位解析到 out。
func get(ctx context.Context, token, path string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("無法連線到 Apify：%w", err)
	}
	defer res.Body.Close()

	var body struct {
		Data  json.RawMessage `json:"data"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)

	if res.StatusCode != http.StatusOK {
		if body.Error.Message != "" {
			return fmt.Errorf("%s", body.Error.Message)
		}
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	if err := json.Unmarshal(body.Data, out); err != nil {
		return fmt.Errorf("無法解析 Apify 回應：%w", err)
	}
	return nil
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
