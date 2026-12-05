package trends

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type Signal struct {
	Title      string
	URL        string
	Summary    string
	Source     string
	Popularity float64
	Published  time.Time
}

type Topic struct {
	Name      string
	Category  string
	Score     int
	Mentions  int
	Sources   []string
	Summary   string
	URL       string
	Observed  time.Time
	Growth    string
}

type Collector struct {
	client *http.Client
}

func New(timeout time.Duration) *Collector {
	return &Collector{client: &http.Client{Timeout: timeout}}
}

func (c *Collector) Collect(ctx context.Context) ([]Topic, error) {
	collectors := []func(context.Context) ([]Signal, error){
		c.hackerNews,
		c.githubTrending,
		c.huggingFace,
		c.devTo,
		c.lobsters,
		c.reddit,
		c.googleTrends,
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var all []Signal
	var failures []string
	for _, collect := range collectors {
		wg.Add(1)
		go func(fn func(context.Context) ([]Signal, error)) {
			defer wg.Done()
			items, err := fn(ctx)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failures = append(failures, err.Error())
				return
			}
			all = append(all, items...)
		}(collect)
	}
	wg.Wait()
	if len(all) == 0 {
		return nil, fmt.Errorf("nenhuma fonte de tendências respondeu: %s", strings.Join(failures, "; "))
	}
	return aggregate(all, time.Now().UTC()), nil
}

func (c *Collector) get(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MisTers-News-TechTrends/1.0 (+https://github.com/mistowest/misters-news)")
	req.Header.Set("Accept", "application/json, application/rss+xml, application/atom+xml, application/xml, text/xml")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s: HTTP %d", hostOf(rawURL), resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 3<<20))
}

func hostOf(raw string) string {
	u, _ := url.Parse(raw)
	if u == nil {
		return raw
	}
	return u.Host
}

func (c *Collector) hackerNews(ctx context.Context) ([]Signal, error) {
	body, err := c.get(ctx, "https://hn.algolia.com/api/v1/search?tags=front_page&hitsPerPage=40")
	if err != nil {
		return nil, err
	}
	var data struct {
		Hits []struct {
			Title       string    `json:"title"`
			URL         string    `json:"url"`
			StoryText   string    `json:"story_text"`
			Points      int       `json:"points"`
			Comments    int       `json:"num_comments"`
			CreatedAt   time.Time `json:"created_at"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("Hacker News: %w", err)
	}
	out := make([]Signal, 0, len(data.Hits))
	for _, h := range data.Hits {
		if h.Title == "" {
			continue
		}
		out = append(out, Signal{Title: h.Title, URL: h.URL, Summary: h.StoryText, Source: "Hacker News", Popularity: popularity(float64(h.Points)*1.5+float64(h.Comments)), Published: h.CreatedAt})
	}
	return out, nil
}

func (c *Collector) githubTrending(ctx context.Context) ([]Signal, error) {
	since := time.Now().UTC().AddDate(0, 0, -7).Format("2006-01-02")
	q := url.QueryEscape("created:>" + since + " stars:>10")
	raw := "https://api.github.com/search/repositories?q=" + q + "&sort=stars&order=desc&per_page=40"
	body, err := c.get(ctx, raw)
	if err != nil {
		return nil, err
	}
	var data struct {
		Items []struct {
			FullName string `json:"full_name"`
			HTMLURL  string `json:"html_url"`
			Desc     string `json:"description"`
			Stars    int    `json:"stargazers_count"`
			Forks    int    `json:"forks_count"`
			Language string `json:"language"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("GitHub Trending: %w", err)
	}
	out := make([]Signal, 0, len(data.Items))
	for _, item := range data.Items {
		title := item.FullName
		if item.Language != "" {
			title += " " + item.Language
		}
		out = append(out, Signal{Title: title, URL: item.HTMLURL, Summary: item.Desc, Source: "GitHub Trending", Popularity: popularity(float64(item.Stars)+float64(item.Forks)*2)})
	}
	return out, nil
}

func (c *Collector) huggingFace(ctx context.Context) ([]Signal, error) {
	body, err := c.get(ctx, "https://huggingface.co/api/models?sort=trending&limit=40")
	if err != nil {
		return nil, err
	}
	var items []struct {
		ID           string   `json:"id"`
		Likes        int      `json:"likes"`
		Downloads    int      `json:"downloads"`
		TrendingScore float64  `json:"trendingScore"`
		PipelineTag  string   `json:"pipeline_tag"`
		Tags         []string `json:"tags"`
	}
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("Hugging Face: %w", err)
	}
	out := make([]Signal, 0, len(items))
	for _, item := range items {
		title := item.ID + " " + item.PipelineTag + " " + strings.Join(item.Tags, " ")
		raw := item.TrendingScore + float64(item.Likes)*2 + math.Log10(float64(item.Downloads)+1)*10
		out = append(out, Signal{Title: title, URL: "https://huggingface.co/" + item.ID, Summary: "Modelo em destaque no Hugging Face.", Source: "Hugging Face", Popularity: popularity(raw)})
	}
	return out, nil
}

func (c *Collector) devTo(ctx context.Context) ([]Signal, error) {
	body, err := c.get(ctx, "https://dev.to/api/articles?top=7&per_page=40")
	if err != nil {
		return nil, err
	}
	var items []struct {
		Title       string   `json:"title"`
		URL         string   `json:"url"`
		Description string   `json:"description"`
		Reactions   int      `json:"public_reactions_count"`
		Comments    int      `json:"comments_count"`
		Tags        []string `json:"tag_list"`
		Published   time.Time `json:"published_at"`
	}
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("DEV Community: %w", err)
	}
	out := make([]Signal, 0, len(items))
	for _, item := range items {
		out = append(out, Signal{Title: item.Title + " " + strings.Join(item.Tags, " "), URL: item.URL, Summary: item.Description, Source: "DEV Community", Popularity: popularity(float64(item.Reactions)+float64(item.Comments)*2), Published: item.Published})
	}
	return out, nil
}

type rssDocument struct {
	Channel struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
			PubDate     string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
	Entries []struct {
		Title     string `xml:"title"`
		Links     []struct { Href string `xml:"href,attr"` } `xml:"link"`
		Summary   string `xml:"summary"`
		Content   string `xml:"content"`
		Updated   string `xml:"updated"`
		Published string `xml:"published"`
	} `xml:"entry"`
}

func (c *Collector) rss(ctx context.Context, feedURL, source string) ([]Signal, error) {
	body, err := c.get(ctx, feedURL)
	if err != nil {
		return nil, err
	}
	var feed rssDocument
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("%s RSS: %w", source, err)
	}
	out := make([]Signal, 0, len(feed.Channel.Items)+len(feed.Entries))
	for _, item := range feed.Channel.Items {
		published, _ := time.Parse(time.RFC1123Z, item.PubDate)
		if published.IsZero() {
			published, _ = time.Parse(time.RFC1123, item.PubDate)
		}
		out = append(out, Signal{Title: item.Title, URL: item.Link, Summary: item.Description, Source: source, Popularity: 28, Published: published})
	}
	// Reddit exposes Atom feeds; parse entries as well as classic RSS items.
	for _, entry := range feed.Entries {
		link := ""
		if len(entry.Links) > 0 {
			link = entry.Links[0].Href
		}
		summary := entry.Summary
		if summary == "" {
			summary = entry.Content
		}
		date := entry.Published
		if date == "" {
			date = entry.Updated
		}
		published, _ := time.Parse(time.RFC3339, date)
		out = append(out, Signal{Title: entry.Title, URL: link, Summary: summary, Source: source, Popularity: 28, Published: published})
	}
	return out, nil
}

func (c *Collector) lobsters(ctx context.Context) ([]Signal, error) {
	return c.rss(ctx, "https://lobste.rs/rss", "Lobsters")
}

func (c *Collector) reddit(ctx context.Context) ([]Signal, error) {
	feeds := []string{
		"https://www.reddit.com/r/technology/top/.rss?t=day&limit=30",
		"https://www.reddit.com/r/programming/top/.rss?t=day&limit=30",
		"https://www.reddit.com/r/MachineLearning/top/.rss?t=day&limit=30",
	}
	var all []Signal
	var failures []string
	for _, feed := range feeds {
		items, err := c.rss(ctx, feed, "Reddit")
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		all = append(all, items...)
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("Reddit: %s", strings.Join(failures, "; "))
	}
	return all, nil
}

func (c *Collector) googleTrends(ctx context.Context) ([]Signal, error) {
	return c.rss(ctx, "https://trends.google.com/trending/rss?geo=US", "Google Trends")
}

type taxonomy struct {
	name     string
	category string
	terms    []string
}

var topics = []taxonomy{
	{"AI Agents", "ai", []string{"ai agent", "ai agents", "agentic", "autonomous agent", "agent framework"}},
	{"Large Language Models", "ai", []string{"llm", "large language model", "language model", "transformer", "gpt", "claude", "gemini", "deepseek", "qwen"}},
	{"Generative AI", "ai", []string{"generative ai", "genai", "text to image", "diffusion model", "multimodal"}},
	{"Machine Learning", "ai", []string{"machine learning", "deep learning", "neural network", "pytorch", "tensorflow"}},
	{"Cybersecurity", "cybersecurity", []string{"cybersecurity", "cyber security", "ransomware", "zero-day", "zero day", "vulnerability", "cve-", "malware", "phishing"}},
	{"Rust", "development", []string{"rust", "rustlang"}},
	{"Python", "development", []string{"python", "pytorch", "django", "fastapi"}},
	{"JavaScript & TypeScript", "development", []string{"javascript", "typescript", "node.js", "nodejs", "react", "next.js", "vite"}},
	{"WebAssembly", "development", []string{"webassembly", "wasm"}},
	{"Kubernetes & Containers", "infrastructure", []string{"kubernetes", "k8s", "docker", "containerd", "podman"}},
	{"Cloud Infrastructure", "infrastructure", []string{"cloud infrastructure", "serverless", "terraform", "openstack", "cloudflare"}},
	{"Linux", "linux", []string{"linux", "kernel", "fedora", "ubuntu", "debian", "arch linux"}},
	{"Open Source", "linux", []string{"open source", "open-source", "opensource", "github", "gitlab"}},
	{"Databases", "data", []string{"database", "postgresql", "postgres", "sqlite", "redis", "mongodb", "vector database"}},
	{"GPU & AI Hardware", "hardware", []string{"gpu", "nvidia", "amd", "cuda", "accelerator", "blackwell", "chip"}},
	{"Quantum Computing", "science", []string{"quantum computing", "quantum computer", "qubit"}},
	{"Passkeys & Digital Identity", "privacy", []string{"passkey", "passkeys", "webauthn", "digital identity"}},
	{"Post-Quantum Cryptography", "cybersecurity", []string{"post-quantum", "post quantum", "pqc", "quantum-resistant"}},
	{"Robotics", "robotics", []string{"robotics", "humanoid robot", "robot"}},
	{"Space Technology", "space", []string{"spacex", "nasa", "satellite", "rocket", "space technology"}},
}

func aggregate(signals []Signal, now time.Time) []Topic {
	type aggregateState struct {
		topic    Topic
		sources  map[string]bool
		popTotal float64
		best     float64
	}
	grouped := map[string]*aggregateState{}
	for _, signal := range signals {
		if strings.TrimSpace(signal.Title) == "" {
			continue
		}
		t := classify(signal.Title + " " + signal.Summary)
		if t == nil {
			continue
		}
		state := grouped[t.name]
		if state == nil {
			state = &aggregateState{topic: Topic{Name: t.name, Category: t.category, Summary: cleanText(signal.Summary), URL: signal.URL, Observed: now}, sources: map[string]bool{}}
			grouped[t.name] = state
		}
		state.topic.Mentions++
		state.sources[signal.Source] = true
		state.popTotal += signal.Popularity
		if signal.Popularity > state.best {
			state.best = signal.Popularity
			if signal.URL != "" {
				state.topic.URL = signal.URL
			}
			if signal.Summary != "" {
				state.topic.Summary = cleanText(signal.Summary)
			}
		}
	}
	out := make([]Topic, 0, len(grouped))
	for _, state := range grouped {
		for source := range state.sources {
			state.topic.Sources = append(state.topic.Sources, source)
		}
		sort.Strings(state.topic.Sources)
		diversity := math.Min(float64(len(state.sources))*13, 39)
		volume := math.Min(float64(state.topic.Mentions)*5, 25)
		avgPopularity := state.popTotal / float64(state.topic.Mentions)
		state.topic.Score = int(math.Min(100, math.Round(diversity+volume+avgPopularity*0.36)))
		if state.topic.Score < 1 {
			state.topic.Score = 1
		}
		out = append(out, state.topic)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

var topicToken = regexp.MustCompile("[^\\p{L}\\p{N}]+")

func classify(text string) *taxonomy {
	text = " " + strings.TrimSpace(topicToken.ReplaceAllString(strings.ToLower(text), " ")) + " "
	var selected *taxonomy
	best := 0
	for i := range topics {
		for _, term := range topics[i].terms {
			normalized := strings.TrimSpace(topicToken.ReplaceAllString(strings.ToLower(term), " "))
			matched := strings.Contains(text, " "+normalized+" ")
			// Match common English plurals without matching substrings such as
			// "rust" inside "trust".
			if !matched && normalized != "" && !strings.HasSuffix(normalized, "s") {
				matched = strings.Contains(text, " "+normalized+"s ")
			}
			if matched && len(normalized) > best {
				selected = &topics[i]
				best = len(normalized)
			}
		}
	}
	return selected
}

func popularity(raw float64) float64 {
	if raw <= 0 {
		return 8
	}
	return math.Min(100, math.Log10(raw+1)*24)
}

func cleanText(value string) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > 500 {
		value = string(runes[:500])
	}
	return value
}
