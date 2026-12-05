package model

import "time"

type Source struct {
 Name string `json:"name"`
 URL string `json:"url"`
 Category string `json:"category"`
 Type string `json:"type"`
 Enabled bool `json:"enabled"`
 MaxItems int `json:"max_items"`
}

type News struct {
 ID int64
 Source string
 SourceType string
 Title string
 Description string
 URL string
 ImageURL string
 GUID string
 PublishedAt time.Time
 Language string
 Category string
 Tags []string
 Priority string
 Score int
}
