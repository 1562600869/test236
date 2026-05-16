package github

import (
	"encoding/json"
	"fmt"
	"github-contribution-tracker/internal/model"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type CachedResponse struct {
	ETag      string
	Data      []byte
	UpdatedAt time.Time
}

type Client struct {
	httpClient *http.Client
	rateLimit  struct {
		remaining int
		reset     time.Time
		mu        sync.Mutex
	}
	etagCache map[string]*CachedResponse
	cacheMu   sync.RWMutex
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		etagCache: make(map[string]*CachedResponse),
	}
}

func (c *Client) makeRequest(url string) (*http.Response, []byte, error) {
	c.rateLimit.mu.Lock()
	
	if c.rateLimit.remaining <= 1 && time.Now().Before(c.rateLimit.reset) {
		waitTime := time.Until(c.rateLimit.reset)
		c.rateLimit.mu.Unlock()
		time.Sleep(waitTime)
	} else {
		c.rateLimit.mu.Unlock()
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, err
	}
	
	req.Header.Set("User-Agent", "GitHub-Contribution-Tracker")
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	c.cacheMu.RLock()
	if cached, ok := c.etagCache[url]; ok && cached.ETag != "" {
		req.Header.Set("If-None-Match", cached.ETag)
	}
	c.cacheMu.RUnlock()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}

	c.rateLimit.mu.Lock()
	if remaining := resp.Header.Get("X-RateLimit-Remaining"); remaining != "" {
		c.rateLimit.remaining, _ = strconv.Atoi(remaining)
	}
	if reset := resp.Header.Get("X-RateLimit-Reset"); reset != "" {
		resetUnix, _ := strconv.ParseInt(reset, 10, 64)
		c.rateLimit.reset = time.Unix(resetUnix, 0)
	}
	c.rateLimit.mu.Unlock()

	if resp.StatusCode == http.StatusForbidden {
		resp.Body.Close()
		c.rateLimit.mu.Lock()
		waitTime := time.Until(c.rateLimit.reset)
		c.rateLimit.mu.Unlock()
		time.Sleep(waitTime)
		return c.makeRequest(url)
	}

	if resp.StatusCode == http.StatusNotModified {
		c.cacheMu.RLock()
		if cached, ok := c.etagCache[url]; ok {
			return resp, cached.Data, nil
		}
	}

	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return resp, nil, err
	}

	etag := resp.Header.Get("ETag")
	if etag != "" {
		c.cacheMu.Lock()
		c.etagCache[url] = &CachedResponse{
			ETag:      etag,
			Data:      body,
			UpdatedAt: time.Now(),
		}
		c.cacheMu.Unlock()
	}

	return resp, body, nil
}

func (c *Client) ExtractOwnerAndRepo(githubURL string) (string, string, error) {
	re := regexp.MustCompile(`github\.com[:/]([^/]+)/([^/.]+)`)
	matches := re.FindStringSubmatch(githubURL)
	if len(matches) < 3 {
		return "", "", fmt.Errorf("invalid GitHub URL: %s", githubURL)
	}
	return matches[1], matches[2], nil
}

func (c *Client) GetRepo(owner, repo string) (*model.GitHubRepo, bool, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)
	resp, body, err := c.makeRequest(url)
	if err != nil {
		return nil, false, err
	}

	notModified := resp.StatusCode == http.StatusNotModified

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotModified {
		return nil, false, fmt.Errorf("failed to get repo: %s", resp.Status)
	}

	var repoData model.GitHubRepo
	if err := json.Unmarshal(body, &repoData); err != nil {
		return nil, false, err
	}

	return &repoData, notModified, nil
}

func (c *Client) GetContributors(owner, repo string) ([]model.GitHubContributor, bool, error) {
	var allContributors []model.GitHubContributor
	page := 1
	globalNotModified := true

	for {
		url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contributors?per_page=100&page=%d", owner, repo, page)
		resp, body, err := c.makeRequest(url)
		if err != nil {
			return nil, false, err
		}

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotModified {
			return nil, false, fmt.Errorf("failed to get contributors: %s", resp.Status)
		}

		if resp.StatusCode != http.StatusNotModified {
			globalNotModified = false
		}

		var contributors []model.GitHubContributor
		if err := json.Unmarshal(body, &contributors); err != nil {
			return nil, false, err
		}

		if len(contributors) == 0 {
			break
		}

		allContributors = append(allContributors, contributors...)
		page++
		
		if len(contributors) < 100 {
			break
		}
	}

	return allContributors, globalNotModified, nil
}

func (c *Client) GetContributorStats(owner, repo, login string) (map[string]int, bool, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/stats/contributors", owner, repo)
	resp, body, err := c.makeRequest(url)
	if err != nil {
		return nil, false, err
	}

	if resp.StatusCode == http.StatusAccepted {
		time.Sleep(2 * time.Second)
		return c.GetContributorStats(owner, repo, login)
	}

	notModified := resp.StatusCode == http.StatusNotModified

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotModified {
		return nil, false, fmt.Errorf("failed to get stats: %s", resp.Status)
	}

	var stats []struct {
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
		Weeks []struct {
			W int64 `json:"w"`
			C int   `json:"c"`
		} `json:"weeks"`
	}

	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, false, err
	}

	for _, s := range stats {
		if strings.EqualFold(s.Author.Login, login) {
			commitsByDate := make(map[string]int)
			for _, week := range s.Weeks {
				if week.C > 0 {
					date := time.Unix(week.W, 0).Format("2006-01-02")
					commitsByDate[date] = week.C
				}
			}
			return commitsByDate, notModified, nil
		}
	}

	return make(map[string]int), notModified, nil
}

func (c *Client) GetPackageJSON(owner, repo string) (map[string]interface{}, error) {
	url := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/main/package.json", owner, repo)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		url = fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/master/package.json", owner, repo)
		resp, err = c.httpClient.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("package.json not found")
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	return data, nil
}

func (c *Client) GetGoMod(owner, repo string) (string, error) {
	url := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/main/go.mod", owner, repo)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		url = fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/master/go.mod", owner, repo)
		resp, err = c.httpClient.Get(url)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("go.mod not found")
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
