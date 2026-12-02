// Package store 把海巡結果存進本機 SQLite 資料庫。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // 純 Go 的 SQLite driver，名稱 "sqlite"

	"github.com/m3chang/chihiro/internal/apify"
)

const schema = `
CREATE TABLE IF NOT EXISTS posts (
	code          TEXT PRIMARY KEY,  -- Threads post_code
	username      TEXT NOT NULL,
	text          TEXT NOT NULL,
	created_at    INTEGER NOT NULL,  -- 發文時間（Unix 秒）
	like_count    INTEGER NOT NULL,
	reply_count   INTEGER NOT NULL,
	url           TEXT NOT NULL,
	keyword       TEXT NOT NULL,     -- 第一次找到它的關鍵字
	first_seen_at INTEGER NOT NULL,  -- 第一次海巡到（Unix 秒）
	last_seen_at  INTEGER NOT NULL   -- 最近一次海巡到（Unix 秒）
);
CREATE INDEX IF NOT EXISTS posts_created_at ON posts(created_at DESC);
`

type Store struct{ db *sql.DB }

// Open 開啟（必要時建立）path 的資料庫。
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite 單一寫入者，避免 database is locked
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("建立資料表失敗：%w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Save 寫入一次海巡的結果：新貼文新增，已存在的更新互動數與 last_seen_at。回傳新增幾則。
func (s *Store) Save(posts []apify.Post, now time.Time) (added int, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO posts (code, username, text, created_at, like_count, reply_count, url, keyword, first_seen_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(code) DO UPDATE SET
			like_count   = excluded.like_count,
			reply_count  = excluded.reply_count,
			last_seen_at = excluded.last_seen_at
		RETURNING first_seen_at = last_seen_at`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	ts := now.Unix()
	for _, p := range posts {
		if p.Code == "" {
			continue
		}
		var isNew bool
		err := stmt.QueryRow(p.Code, p.Username, p.Text, p.CreatedAt.Unix(), p.LikeCount, p.ReplyCount,
			p.URL, p.Keyword, ts, ts).Scan(&isNew)
		if err != nil {
			return 0, fmt.Errorf("寫入貼文 %s 失敗：%w", p.Code, err)
		}
		if isNew {
			added++
		}
	}
	return added, tx.Commit()
}

// Recent 依發文時間由新到舊回傳最多 limit 則貼文。
func (s *Store) Recent(limit int) ([]apify.Post, error) {
	rows, err := s.db.Query(`
		SELECT code, username, text, created_at, like_count, reply_count, url, keyword
		FROM posts ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []apify.Post
	for rows.Next() {
		var p apify.Post
		var created int64
		if err := rows.Scan(&p.Code, &p.Username, &p.Text, &created, &p.LikeCount, &p.ReplyCount, &p.URL, &p.Keyword); err != nil {
			return nil, err
		}
		p.CreatedAt = time.Unix(created, 0)
		posts = append(posts, p)
	}
	return posts, rows.Err()
}
