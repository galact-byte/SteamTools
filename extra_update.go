package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"SteamTools/internal/httpx"
	"SteamTools/internal/models"

	"golang.org/x/mod/semver"
)

const (
	githubRepoURL             = "https://github.com/galact-byte/SteamTools"
	githubFallbackReleaseURL  = githubRepoURL + "/releases/latest"
	maxUpdateResponseBytes    = 512 * 1024
	updateCheckRequestTimeout = 12 * time.Second
)

// githubLatestReleaseURL 允许测试替换为本地 httptest 服务。
var githubLatestReleaseURL = "https://api.github.com/repos/galact-byte/SteamTools/releases/latest"

type githubReleasePayload struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	HTMLURL     string `json:"html_url"`
	Body        string `json:"body"`
	PublishedAt string `json:"published_at"`
}

func (a *App) CheckForUpdates(currentVersion string) (models.UpdateCheckResult, error) {
	return checkForUpdatesFrom(httpx.Client(), githubLatestReleaseURL, currentVersion)
}

func checkForUpdatesFrom(client *http.Client, endpoint, currentVersion string) (models.UpdateCheckResult, error) {
	currentVersion = normalizeVersion(currentVersion)
	if currentVersion == "" {
		return models.UpdateCheckResult{}, fmt.Errorf("当前版本号无效")
	}
	ctx, cancel := context.WithTimeout(context.Background(), updateCheckRequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return models.UpdateCheckResult{}, fmt.Errorf("构造更新请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "SteamTools-Desktop")

	resp, err := client.Do(req)
	if err != nil {
		return models.UpdateCheckResult{}, fmt.Errorf("检查更新失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return models.UpdateCheckResult{}, fmt.Errorf("检查更新失败: HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxUpdateResponseBytes))
	if err != nil {
		return models.UpdateCheckResult{}, fmt.Errorf("读取更新响应失败: %w", err)
	}

	var payload githubReleasePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return models.UpdateCheckResult{}, fmt.Errorf("解析更新信息失败: %w", err)
	}

	tag := strings.TrimSpace(payload.TagName)
	if tag == "" {
		tag = payload.Name
	}
	latest := normalizeVersion(tag)
	if latest == "" {
		return models.UpdateCheckResult{}, fmt.Errorf("未获取到有效版本号")
	}

	releaseURL := sanitizeReleaseURL(payload.HTMLURL)
	notes := strings.TrimSpace(payload.Body)
	if len([]rune(notes)) > 480 {
		notes = string([]rune(notes)[:480]) + "…"
	}

	return models.UpdateCheckResult{
		CurrentVersion: currentVersion,
		LatestVersion:  latest,
		HasUpdate:      compareSemver(latest, currentVersion) > 0,
		ReleaseURL:     releaseURL,
		Notes:          notes,
		PublishedAt:    strings.TrimSpace(payload.PublishedAt),
	}, nil
}

func sanitizeReleaseURL(raw string) string {
	u := strings.TrimSpace(raw)
	if strings.HasPrefix(u, githubRepoURL+"/") {
		return u
	}
	return githubFallbackReleaseURL
}

func normalizeVersion(v string) string {
	s := strings.TrimSpace(v)
	if strings.HasPrefix(s, "v") || strings.HasPrefix(s, "V") {
		s = s[1:]
	}
	// x/mod 允许 v1 和 v1.2 简写，产品版本必须包含完整三段。
	if !semver.IsValid("v"+s) || strings.Count(s, ".") < 2 {
		return ""
	}
	return s
}

func compareSemver(a, b string) int {
	return semver.Compare("v"+normalizeVersion(a), "v"+normalizeVersion(b))
}
