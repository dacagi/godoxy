package homepage_test

import (
	"testing"

	. "github.com/yusing/go-proxy/internal/homepage"
)

const softwareData = `[
	{
		"Id": 308,
		"Project": "n8n",
		"Reference": "n8n",
		"Website": "https://n8n.io",
		"Repository Link": "https://github.com/n8n-io/n8n",
		"Description": "Extendable workflow automation tool to easily automate tasks",
		"License": "Custom",
		"Language": "TypeScript",
		"Stars": 106024.0,
		"Stars (Display)": "106k",
		"Latest Commit": "2025-06-10",
		"Latest Commit Color": "Green",
		"Tags": "Workflow Automation",
		"Dynamic Filter": "IFTTT,Zapier",
		"CreatedAt": "2024-09-12 13:19:42+00:00"
	},
	{
		"Id": 309,
		"Project": "Portainer",
		"Reference": "portainer",
		"Website": "https://www.portainer.io",
		"Repository Link": "https://github.com/portainer/portainer",
		"Description": "Container management made simple",
		"License": "Zlib",
		"Language": "Go",
		"Stars": 25678.0,
		"Stars (Display)": "25.7k",
		"Latest Commit": "2025-06-08",
		"Latest Commit Color": "Green",
		"Tags": "Container Management",
		"Dynamic Filter": "Docker,Kubernetes",
		"CreatedAt": "2024-09-12 13:20:42+00:00"
	}
]`

type appTestCases struct {
	Reference string
	AppMeta
}

func runAppTests(t *testing.T, appsCache *AppCache, test []appTestCases) {
	t.Helper()

	for _, item := range test {
		app, ok := appsCache.Apps[item.Reference]
		if !ok {
			t.Fatalf("app %s not found", item.Reference)
		}
		if app.Project != item.Project {
			t.Fatalf("app %s project name mismatch, expect %s, got %s", item.Reference, item.Project, app.Project)
		}
		if app.Website != item.Website {
			t.Fatalf("app %s website mismatch, expect %s, got %s", item.Reference, item.Website, app.Website)
		}
		if app.RepositoryLink != item.RepositoryLink {
			t.Fatalf("app %s repository link mismatch, expect %s, got %s", item.Reference, item.RepositoryLink, app.RepositoryLink)
		}
		if app.Description != item.Description {
			t.Fatalf("app %s description mismatch, expect %s, got %s", item.Reference, item.Description, app.Description)
		}
		if app.StarsDisplay != item.StarsDisplay {
			t.Fatalf("app %s stars display mismatch, expect %s, got %s", item.Reference, item.StarsDisplay, app.StarsDisplay)
		}
		if app.LatestCommit != item.LatestCommit {
			t.Fatalf("app %s latest commit mismatch, expect %s, got %s", item.Reference, item.LatestCommit, app.LatestCommit)
		}
		if app.LatestCommitColor != item.LatestCommitColor {
			t.Fatalf("app %s latest commit color mismatch, expect %s, got %s", item.Reference, item.LatestCommitColor, app.LatestCommitColor)
		}
		if app.Tags != item.Tags {
			t.Fatalf("app %s tags mismatch, expect %s, got %s", item.Reference, item.Tags, app.Tags)
		}
	}
}

func TestListApps(t *testing.T) {
	MockHTTPGet([]byte(softwareData))
	if err := updateApps(); err != nil {
		t.Fatal(err)
	}
	appsCache, err := ListAvailableApps()
	if err != nil {
		t.Fatal(err)
	}
	if len(appsCache.Apps) != 2 {
		t.Fatalf("expect 2 apps, got %d", len(appsCache.Apps))
	}

	test := []appTestCases{
		{
			Reference: "n8n",
			AppMeta: AppMeta{
				Project:          "n8n",
				Website:          "https://n8n.io",
				RepositoryLink:   "https://github.com/n8n-io/n8n",
				Description:      "Extendable workflow automation tool to easily automate tasks",
				StarsDisplay:     "106k",
				LatestCommit:     "2025-06-10",
				LatestCommitColor: "Green",
				Tags:             "Workflow Automation",
			},
		},
		{
			Reference: "portainer",
			AppMeta: AppMeta{
				Project:          "Portainer",
				Website:          "https://www.portainer.io",
				RepositoryLink:   "https://github.com/portainer/portainer",
				Description:      "Container management made simple",
				StarsDisplay:     "25.7k",
				LatestCommit:     "2025-06-08",
				LatestCommitColor: "Green",
				Tags:             "Container Management",
			},
		},
	}
	runAppTests(t, appsCache, test)
}

func TestGetAppInfo(t *testing.T) {
	// Mock both icon and app data
	MockHTTPGet([]byte(softwareData))
	if err := updateApps(); err != nil {
		t.Fatal(err)
	}

	// Test cases for different data availability scenarios
	tests := []struct {
		name      string
		ref       string
		mockIcons string
		wantIcon  bool
		wantApp   bool
	}{
		{
			name:      "Both icon and app data available",
			ref:       "n8n",
			mockIcons: selfhstIcons,
			wantIcon:  true,
			wantApp:   true,
		},
		{
			name:      "Only app data available",
			ref:       "portainer",
			mockIcons: `[]`,
			wantIcon:  false,
			wantApp:   true,
		},
		{
			name:      "Only icon data available",
			ref:       "ars-technica",
			mockIcons: selfhstIcons,
			wantIcon:  true,
			wantApp:   false,
		},
		{
			name:      "No data available",
			ref:       "nonexistent",
			mockIcons: `[]`,
			wantIcon:  false,
			wantApp:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			MockHTTPGet([]byte(tt.mockIcons))
			if err := UpdateSelfhstIcons(); err != nil {
				t.Fatal(err)
			}

			info, exists := GetAppInfo(tt.ref)
			if exists != (tt.wantIcon || tt.wantApp) {
				t.Errorf("GetAppInfo() exists = %v, want %v", exists, tt.wantIcon || tt.wantApp)
			}
			if exists {
				if (info.IconMeta != nil) != tt.wantIcon {
					t.Errorf("GetAppInfo() has icon = %v, want %v", info.IconMeta != nil, tt.wantIcon)
				}
				if (info.AppMeta != nil) != tt.wantApp {
					t.Errorf("GetAppInfo() has app = %v, want %v", info.AppMeta != nil, tt.wantApp)
				}
			}
		})
	}
} 