package apify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchPosts(t *testing.T) {
	polls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("POST /acts/"+threadsActor+"/runs", func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); q.Get("maxTotalChargeUsd") != "0.5" || q.Has("maxItems") {
			t.Errorf("query = %v, want maxTotalChargeUsd=0.5 and no maxItems", q)
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["mode"] != "search" || in["search_filter"] != "recent" || in["search_language"] != "chinese" {
			t.Errorf("input = %v", in)
		}
		w.Write([]byte(`{"data":{"id":"r1","status":"READY","defaultDatasetId":"d1"}}`))
	})
	mux.HandleFunc("GET /actor-runs/r1", func(w http.ResponseWriter, r *http.Request) {
		polls++
		status := "RUNNING"
		if polls > 1 {
			status = "SUCCEEDED"
		}
		w.Write([]byte(`{"data":{"id":"r1","status":"` + status + `","defaultDatasetId":"d1"}}`))
	})
	mux.HandleFunc("GET /datasets/d1/items", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"post_code":"Abc","username":"u","text_content":"hi","created_at":"2026-12-02T05:13:44+00:00","like_count":3,"reply_count":1,"post_url":"https://www.threads.com/@u/post/Abc","search_keyword":"k"}]`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	baseURL = srv.URL

	posts, err := SearchPosts(context.Background(), "tok", []string{"k", "j"}, 10, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if polls != 2 || len(posts) != 1 || posts[0].Code != "Abc" || posts[0].LikeCount != 3 || posts[0].CreatedAt.IsZero() {
		t.Fatalf("polls=%d posts=%+v", polls, posts)
	}
}
