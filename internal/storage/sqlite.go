package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/mistowest/misters-news/internal/model"
	"github.com/mistowest/misters-news/internal/trends"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return nil, fmt.Errorf("criar diretório do SQLite %q: %w", dir, err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("abrir SQLite %q: %w", path, err)
	}
	db.SetMaxOpenConns(1)

	schema := "CREATE TABLE IF NOT EXISTS news (id INTEGER PRIMARY KEY AUTOINCREMENT,source TEXT NOT NULL,title TEXT NOT NULL,description TEXT NOT NULL DEFAULT '',url TEXT NOT NULL,guid TEXT NOT NULL,published_at DATETIME NOT NULL,language TEXT NOT NULL,status TEXT NOT NULL DEFAULT 'pending',created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,source_type TEXT NOT NULL DEFAULT 'editorial',category TEXT NOT NULL DEFAULT 'general',tags TEXT NOT NULL DEFAULT '',priority TEXT NOT NULL DEFAULT 'normal',score INTEGER NOT NULL DEFAULT 35,image_url TEXT NOT NULL DEFAULT '',UNIQUE(url)); CREATE INDEX IF NOT EXISTS idx_news_status_date ON news(status,published_at DESC);"
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("criar schema SQLite em %q (verifique se o diretório e o arquivo permitem escrita): %w", path, err)
	}
	trendSchema := "CREATE TABLE IF NOT EXISTS trend_snapshots (id INTEGER PRIMARY KEY AUTOINCREMENT,topic TEXT NOT NULL,category TEXT NOT NULL,score INTEGER NOT NULL,mentions INTEGER NOT NULL,sources TEXT NOT NULL,summary TEXT NOT NULL DEFAULT '',url TEXT NOT NULL DEFAULT '',observed_at DATETIME NOT NULL); CREATE INDEX IF NOT EXISTS idx_trend_snapshots_time ON trend_snapshots(observed_at DESC); CREATE TABLE IF NOT EXISTS trend_reports (id INTEGER PRIMARY KEY AUTOINCREMENT,published_at DATETIME NOT NULL);"
	if _, err := db.Exec(trendSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("criar tabelas de tendências no SQLite: %w", err)
	}

	for name, definition := range map[string]string{
		"source_type": "TEXT NOT NULL DEFAULT 'editorial'",
		"category":    "TEXT NOT NULL DEFAULT 'general'",
		"tags":        "TEXT NOT NULL DEFAULT ''",
		"priority":    "TEXT NOT NULL DEFAULT 'normal'",
		"score":       "INTEGER NOT NULL DEFAULT 35",
		"image_url":   "TEXT NOT NULL DEFAULT ''",
	} {
		if err := ensureColumn(db, name, definition); err != nil {
			db.Close()
			return nil, err
		}
	}

	if _, err := db.Exec("CREATE INDEX IF NOT EXISTS idx_news_category_date ON news(category,published_at DESC)"); err != nil {
		db.Close()
		return nil, fmt.Errorf("criar índice de categoria no SQLite %q: %w", path, err)
	}

	return &Store{db: db}, nil
}

func ensureColumn(db *sql.DB, name, definition string) error {
	rows, err := db.Query("PRAGMA table_info(news)")
	if err != nil {
		return fmt.Errorf("consultar schema SQLite: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid, notnull, pk int
		var column, dataType string
		var def any
		if err := rows.Scan(&cid, &column, &dataType, &notnull, &def, &pk); err != nil {
			return fmt.Errorf("ler schema SQLite: %w", err)
		}
		if column == name {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("percorrer schema SQLite: %w", err)
	}
	if _, err := db.Exec("ALTER TABLE news ADD COLUMN " + name + " " + definition); err != nil {
		return fmt.Errorf("migrar coluna %s: %w", name, err)
	}
	return nil
}

func (s *Store) Close() error { return s.db.Close() }

var titleToken = regexp.MustCompile("[^\\p{L}\\p{N}]+")

func similarTitle(a, b string) bool {
	aa := strings.Fields(strings.TrimSpace(titleToken.ReplaceAllString(strings.ToLower(a), " ")))
	bb := strings.Fields(strings.TrimSpace(titleToken.ReplaceAllString(strings.ToLower(b), " ")))
	if len(aa) < 5 || len(bb) < 5 {
		return false
	}
	set := map[string]bool{}
	for _, t := range aa {
		if len([]rune(t)) > 2 {
			set[t] = true
		}
	}
	intersection, union := 0, len(set)
	for _, t := range bb {
		if len([]rune(t)) <= 2 {
			continue
		}
		if set[t] {
			intersection++
		} else {
			union++
		}
	}
	return union > 0 && float64(intersection)/float64(union) >= 0.88
}

func (s *Store) Insert(n model.News) (bool, error) {
	rows, err := s.db.Query("SELECT title FROM news WHERE published_at >= ? ORDER BY published_at DESC LIMIT 600", time.Now().UTC().Add(-36*time.Hour))
	if err != nil {
		return false, err
	}
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			rows.Close()
			return false, err
		}
		if similarTitle(n.Title, title) {
			rows.Close()
			return false, nil
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return false, err
	}
	rows.Close()

	res, err := s.db.Exec("INSERT OR IGNORE INTO news(source,title,description,url,guid,published_at,language,source_type,category,tags,priority,score,image_url) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)", n.Source, n.Title, n.Description, n.URL, n.GUID, n.PublishedAt.UTC(), n.Language, n.SourceType, n.Category, strings.Join(n.Tags, ","), n.Priority, n.Score, n.ImageURL)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	return count > 0, err
}

func (s *Store) SetImageURLForURL(newsURL, imageURL string) error {
	_, err := s.db.Exec("UPDATE news SET image_url=? WHERE url=? AND image_url=''", imageURL, newsURL)
	return err
}

func (s *Store) Pending(limit int) ([]model.News, error) {
	rows, err := s.db.Query("SELECT id,source,title,description,url,guid,published_at,language,source_type,category,tags,priority,score,image_url FROM news WHERE status='pending' ORDER BY score DESC,published_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []model.News{}
	for rows.Next() {
		var n model.News
		var published time.Time
		var tags string
		if err := rows.Scan(&n.ID, &n.Source, &n.Title, &n.Description, &n.URL, &n.GUID, &published, &n.Language, &n.SourceType, &n.Category, &tags, &n.Priority, &n.Score, &n.ImageURL); err != nil {
			return nil, err
		}
		n.PublishedAt = published
		if tags != "" {
			n.Tags = strings.Split(tags, ",")
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

func (s *Store) MarkPublished(id int64) error {
	_, err := s.db.Exec("UPDATE news SET status='published' WHERE id=?", id)
	return err
}

// LatestTrendScores returns the scores from the most recent complete collection.
func (s *Store) LatestTrendScores() (map[string]int, error) {
	rows, err := s.db.Query("SELECT topic, score FROM trend_snapshots WHERE observed_at=(SELECT MAX(observed_at) FROM trend_snapshots)")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	scores := make(map[string]int)
	for rows.Next() {
		var topic string
		var score int
		if err := rows.Scan(&topic, &score); err != nil {
			return nil, err
		}
		scores[topic] = score
	}
	return scores, rows.Err()
}

// SaveTrendSnapshot persists a complete trend collection and retains 45 days.
func (s *Store) SaveTrendSnapshot(items []trends.Topic) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	for _, item := range items {
		_, err = tx.Exec("INSERT INTO trend_snapshots(topic,category,score,mentions,sources,summary,url,observed_at) VALUES(?,?,?,?,?,?,?,?)",
			item.Name, item.Category, item.Score, item.Mentions, strings.Join(item.Sources, ", "), item.Summary, item.URL, item.Observed.UTC())
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	if _, err = tx.Exec("DELETE FROM trend_snapshots WHERE observed_at < ?", time.Now().UTC().Add(-45*24*time.Hour)); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) TrendReportDue(interval time.Duration) (bool, error) {
	var recent int
	err := s.db.QueryRow("SELECT COUNT(*) FROM trend_reports WHERE published_at >= ?", time.Now().UTC().Add(-interval)).Scan(&recent)
	return recent == 0, err
}

func (s *Store) MarkTrendReportPublished() error {
	_, err := s.db.Exec("INSERT INTO trend_reports(published_at) VALUES(?)", time.Now().UTC())
	return err
}
