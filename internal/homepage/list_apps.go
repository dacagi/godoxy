// Package homepage provides functionality for managing the homepage dashboard.
// This file specifically handles the integration of app metadata from multiple sources.
package homepage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/yusing/go-proxy/internal/common"
	"github.com/yusing/go-proxy/internal/serialization"
	"github.com/yusing/go-proxy/internal/task"
)

// AppMeta represents the metadata for a self-hosted application.
// This data is sourced from the selfhst/apps repository and provides rich
// information about each application including website, repository, and activity metrics.
type (
	AppMeta struct {
		Project          string  `json:"Project"`           // Official project name
		Reference        string  `json:"Reference"`         // Unique identifier for the app
		Website          string  `json:"Website"`           // Official website URL
		RepositoryLink   string  `json:"Repository Link"`   // Source code repository URL
		Description      string  `json:"Description"`       // Brief description of the app
		StarsDisplay     string  `json:"Stars (Display)"`   // Formatted star count (e.g., "1.2k")
		LatestCommit     string  `json:"Latest Commit"`     // Date of the latest commit
		LatestCommitColor string `json:"Latest Commit Color"` // Activity indicator color
		Tags             string  `json:"Tags"`              // Comma-separated list of tags/categories
		DynamicFilter    string  `json:"Dynamic Filter"`    // Comma-separated list of dynamic filters
	}

	// AppCache maintains an in-memory cache of app metadata with periodic updates
	AppCache struct {
		Apps         map[string]*AppMeta  // Map of reference -> app metadata
		LastUpdate   time.Time            // Last successful update timestamp
		sync.RWMutex `json:"-"`           // Mutex for thread-safe access
	}

	// AppInfo combines icon metadata with app metadata to provide a complete
	// view of an application's information from all available sources.
	AppInfo struct {
		*IconMeta  // Icon information from selfhst/icons or walkxcode
		*AppMeta   // Rich metadata from selfhst/apps
	}
)

const (
	// softwareDataURL points to the selfhst/apps repository's software.json file
	// which contains rich metadata about self-hosted applications
	softwareDataURL = "https://raw.githubusercontent.com/selfhst/apps/main/data/software.json"
	// updateInterval defines how often the app metadata cache should be refreshed
	updateInterval = 2 * time.Hour
)

var appsCache = &AppCache{
	Apps: make(map[string]*AppMeta),
}

// InitAppListCache initializes the app metadata cache by loading existing data
// from disk and performing an initial update from the remote source.
func InitAppListCache() {
	appsCache.Lock()
	defer appsCache.Unlock()

	err := serialization.LoadJSONIfExist(common.AppListCachePath, appsCache)
	if err != nil {
		log.Error().Err(err).Msg("failed to load apps data")
	} else if len(appsCache.Apps) > 0 {
		log.Info().
			Int("apps", len(appsCache.Apps)).
			Msg("apps data loaded")
	}

	if err = updateApps(); err != nil {
		log.Error().Err(err).Msg("failed to update apps data")
	}

	task.OnProgramExit("save_apps_cache", func() {
		_ = serialization.SaveJSON(common.AppListCachePath, appsCache, 0o644)
	})
}

// ListAvailableApps returns the current cache of app metadata.
// If the cache is empty or stale, it will trigger an update from the remote source.
func ListAvailableApps() (*AppCache, error) {
	if common.IsTest {
		return appsCache, nil
	}

	appsCache.RLock()
	if time.Since(appsCache.LastUpdate) < updateInterval {
		if len(appsCache.Apps) == 0 {
			appsCache.RUnlock()
			return appsCache, nil
		}
	}
	appsCache.RUnlock()

	appsCache.Lock()
	defer appsCache.Unlock()

	log.Info().Msg("updating apps data")
	if err := updateApps(); err != nil {
		return nil, err
	}
	log.Info().Int("apps", len(appsCache.Apps)).Msg("apps list updated")

	appsCache.LastUpdate = time.Now()

	err := serialization.SaveJSON(common.AppListCachePath, appsCache, 0o644)
	if err != nil {
		log.Warn().Err(err).Msg("failed to save apps data")
	}
	return appsCache, nil
}

// GetAppInfo retrieves combined icon and app metadata for a given reference.
// It implements a priority-based data source selection:
// 1. App metadata from selfhst/apps (rich metadata)
// 2. Icon data from selfhst/icons (preferred icon source with display names)
// 3. Icon data from walkxcode (fallback icon source)
//
// The function returns:
// - nil, false if no data is found in any source
// - AppInfo with partial data if only some sources have information
// - Complete AppInfo if data is available from multiple sources
func GetAppInfo(ref string) (*AppInfo, bool) {
	info := &AppInfo{}

	// First try to get app metadata from selfhst/apps
	appsCache.RLock()
	appMeta, hasApp := appsCache.Apps[ref]
	appsCache.RUnlock()
	if hasApp {
		info.AppMeta = appMeta
	}

	// Then try to get icon data, prioritizing selfhst/icons over walkxcode
	iconsCache.RLock()
	defer iconsCache.RUnlock()

	// Try selfhst/icons first
	iconMeta, hasIcon := iconsCache.Icons[NewIconKey(IconSourceSelfhSt, ref)]
	if hasIcon {
		info.IconMeta = iconMeta
		return info, true
	}

	// Fallback to walkxcode icons
	iconMeta, hasIcon = iconsCache.Icons[NewIconKey(IconSourceWalkXCode, ref)]
	if hasIcon {
		info.IconMeta = iconMeta
		return info, true
	}

	// If we have app metadata but no icon, still return the info
	if hasApp {
		return info, true
	}

	return nil, false
}

// updateApps fetches the latest app metadata from the selfhst/apps repository
// and updates the in-memory cache.
func updateApps() error {
	clear(appsCache.Apps)

	body, err := httpGet(softwareDataURL)
	if err != nil {
		return err
	}

	var apps []AppMeta
	err = json.Unmarshal(body, &apps)
	if err != nil {
		return err
	}

	for _, app := range apps {
		appsCache.Apps[app.Reference] = &app
	}

	return nil
} 