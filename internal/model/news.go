package model

import "time"

type Source struct {
	Name string `json:"name"`
	URL string `json:"url"`
}

type News struct {
	ID int64
	Source string
	Title string
	Description string
	URL string
	GUID string
	PublishedAt time.Time
	Language string
}
