package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
	"github.com/mistowest/misters-news/internal/model"
)

type Store struct { db *sql.DB }

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil { return nil, err }
	db, err := sql.Open("sqlite", path); if err != nil { return nil, err }
	db.SetMaxOpenConns(1)
	schema := `CREATE TABLE IF NOT EXISTS news (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		url TEXT NOT NULL,
		guid TEXT NOT NULL,
		published_at DATETIME NOT NULL,
		language TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(url)
	);
	CREATE INDEX IF NOT EXISTS idx_news_status_date ON news(status, published_at DESC);`
	if _, err := db.Exec(schema); err != nil { db.Close(); return nil, fmt.Errorf("criar schema: %w", err) }
	return &Store{db:db}, nil
}
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Insert(n model.News) (bool, error) {
	res, err := s.db.Exec(`INSERT OR IGNORE INTO news(source,title,description,url,guid,published_at,language) VALUES(?,?,?,?,?,?,?)`,
		n.Source,n.Title,n.Description,n.URL,n.GUID,n.PublishedAt.UTC(),n.Language)
	if err != nil { return false, err }
	count, err := res.RowsAffected(); return count > 0, err
}

func (s *Store) Pending(limit int) ([]model.News, error) {
	rows, err := s.db.Query(`SELECT id,source,title,description,url,guid,published_at,language FROM news WHERE status='pending' ORDER BY published_at ASC LIMIT ?`,limit)
	if err != nil { return nil, err }; defer rows.Close()
	var result []model.News
	for rows.Next() {
		var n model.News; var published time.Time
		if err := rows.Scan(&n.ID,&n.Source,&n.Title,&n.Description,&n.URL,&n.GUID,&published,&n.Language); err != nil { return nil, err }
		n.PublishedAt = published; result = append(result,n)
	}
	return result, rows.Err()
}
func (s *Store) MarkPublished(id int64) error {
	_, err := s.db.Exec(`UPDATE news SET status='published' WHERE id=?`,id); return err
}
