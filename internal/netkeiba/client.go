package netkeiba

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const baseURL = "https://en.netkeiba.com"

// Client fetches pages from en.netkeiba.com, caching raw HTML on disk so that
// parsers can be re-run without hitting the site again.
type Client struct {
	HTTP     *http.Client
	CacheDir string
	// MaxAge is how long a cached page is considered fresh.
	MaxAge time.Duration
	// MinInterval is the minimum pause between requests to the site (cache hits are free).
	MinInterval time.Duration

	mu   sync.Mutex
	last time.Time
}

func NewClient(cacheDir string) *Client {
	return &Client{
		HTTP:        &http.Client{Timeout: 20 * time.Second},
		CacheDir:    cacheDir,
		MaxAge:      time.Hour,
		MinInterval: time.Second,
	}
}

// throttle blocks until MinInterval has passed since the previous request.
func (c *Client) throttle() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wait := c.MinInterval - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

// Get returns the body of path (e.g. "/race/race_list.html"), using the cache
// when a fresh copy exists.
func (c *Client) Get(path, cacheName string) ([]byte, error) {
	cached := filepath.Join(c.CacheDir, cacheName)
	if fi, err := os.Stat(cached); err == nil && time.Since(fi.ModTime()) < c.MaxAge {
		return os.ReadFile(cached)
	}

	c.throttle()
	req, err := http.NewRequest(http.MethodGet, baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "KeibaTrack/0.1 (personal hobby project)")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(c.CacheDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(cached, body, 0o644); err != nil {
		return nil, err
	}
	return body, nil
}
