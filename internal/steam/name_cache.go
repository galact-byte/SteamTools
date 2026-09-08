package steam

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

type nameFile struct {
	Version int                `json:"version"`
	Names   map[string]nameRec `json:"names"`
}

type nameRec struct {
	AppID int    `json:"appId"`
	Name  string `json:"name"`
	At    string `json:"at"`
}

var nameFileMu sync.Mutex

func nameCachePath() string {
	return filepath.Join(settings.ConfigDir(), "app_names.json")
}

func isRealAppName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	if strings.HasPrefix(name, "AppID ") {
		rest := strings.TrimSpace(strings.TrimPrefix(name, "AppID "))
		if _, err := strconv.Atoi(rest); err == nil {
			return false
		}
	}
	return true
}

func emptyNameFile() nameFile {
	return nameFile{Version: 1, Names: map[string]nameRec{}}
}

func loadNameFileLocked() nameFile {
	raw, err := os.ReadFile(nameCachePath())
	if err != nil {
		return emptyNameFile()
	}
	var d nameFile
	if json.Unmarshal(raw, &d) != nil || d.Names == nil {
		return emptyNameFile()
	}
	d.Version = 1
	return d
}

func saveNameFileLocked(d nameFile) {
	d.Version = 1
	if d.Names == nil {
		d.Names = map[string]nameRec{}
	}
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(nameCachePath(), raw, 0o600)
}

func lookupAppName(appID int) string {
	if appID <= 0 {
		return ""
	}
	key := strconv.Itoa(appID)
	nameFileMu.Lock()
	d := loadNameFileLocked()
	nameFileMu.Unlock()
	if rec, ok := d.Names[key]; ok && isRealAppName(rec.Name) {
		return strings.TrimSpace(rec.Name)
	}
	return lookupNameFromPriceCache(appID)
}

func lookupNameFromPriceCache(appID int) string {
	file := loadPriceFile()
	prefix := fmt.Sprintf("%d:", appID)
	for k, rec := range file.Items {
		if strings.HasPrefix(k, prefix) && isRealAppName(rec.Name) {
			return strings.TrimSpace(rec.Name)
		}
	}
	return ""
}

func persistAppName(appID int, name string) {
	if appID <= 0 || !isRealAppName(name) {
		return
	}
	persistAppNames([]models.AppDetailItem{{AppID: appID, Name: strings.TrimSpace(name)}})
}

func persistAppNames(items []models.AppDetailItem) {
	if len(items) == 0 {
		return
	}
	nameFileMu.Lock()
	defer nameFileMu.Unlock()
	d := loadNameFileLocked()
	changed := false
	now := time.Now().UTC().Format(time.RFC3339)
	for _, item := range items {
		if item.AppID <= 0 || !isRealAppName(item.Name) {
			continue
		}
		key := strconv.Itoa(item.AppID)
		name := strings.TrimSpace(item.Name)
		if rec, ok := d.Names[key]; ok && rec.Name == name {
			continue
		}
		d.Names[key] = nameRec{AppID: item.AppID, Name: name, At: now}
		changed = true
	}
	if changed {
		saveNameFileLocked(d)
	}
}

func exportAppName(appID int, name string) string {
	if isRealAppName(name) {
		return strings.TrimSpace(name)
	}
	if n := lookupAppName(appID); isRealAppName(n) {
		return n
	}
	return ""
}
