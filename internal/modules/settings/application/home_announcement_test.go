package settingsapp

import (
	"testing"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestHomeAnnouncementActiveDisabled(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)
	repo.store[constants.SettingKeyHomeAnnouncement] = jsonmap.JSON{
		"enabled": false,
		"type":    "info",
		"content": map[string]interface{}{"zh-CN": "<p>hi</p>"},
	}
	if _, ok := svc.GetActiveHomeAnnouncement(); ok {
		t.Fatalf("expected disabled announcement to be inactive")
	}
}

func TestHomeAnnouncementActiveEmptyContent(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)
	repo.store[constants.SettingKeyHomeAnnouncement] = jsonmap.JSON{
		"enabled": true,
		"type":    "info",
		"content": map[string]interface{}{"zh-CN": "   "},
	}
	if _, ok := svc.GetActiveHomeAnnouncement(); ok {
		t.Fatalf("expected empty-content announcement to be inactive")
	}
}

func TestHomeAnnouncementActiveOK(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)
	repo.store[constants.SettingKeyHomeAnnouncement] = jsonmap.JSON{
		"enabled": true,
		"type":    "warning",
		"title":   map[string]interface{}{"zh-CN": "维护通知"},
		"content": map[string]interface{}{"zh-CN": "<p>正文</p>"},
	}
	result, ok := svc.GetActiveHomeAnnouncement()
	if !ok {
		t.Fatalf("expected announcement to be active")
	}
	if result["type"] != "warning" {
		t.Fatalf("expected type warning, got %v", result["type"])
	}
	version, _ := result["version"].(string)
	if len(version) != 8 {
		t.Fatalf("expected 8-char version, got %q", version)
	}
}

func TestHomeAnnouncementBarOnlyUsesTitle(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)
	repo.store[constants.SettingKeyHomeAnnouncement] = jsonmap.JSON{
		"enabled":      true,
		"display_mode": "bar",
		"title":        map[string]interface{}{"zh-CN": "限时活动"},
		"content":      map[string]interface{}{"zh-CN": ""},
		"link":         "/products",
		"end_at":       "2026-12-31T23:59:59+08:00",
	}
	result, ok := svc.GetActiveHomeAnnouncement()
	if !ok {
		t.Fatalf("expected title-only top bar announcement to be active")
	}
	if result["display_mode"] != "bar" {
		t.Fatalf("expected display_mode bar, got %v", result["display_mode"])
	}
	if result["link"] != "/products" {
		t.Fatalf("expected link /products, got %v", result["link"])
	}
	if result["end_at"] != "2026-12-31T23:59:59+08:00" {
		t.Fatalf("expected end_at in public payload, got %v", result["end_at"])
	}
}

func TestHomeAnnouncementBothRequiresTitleAndContent(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)
	repo.store[constants.SettingKeyHomeAnnouncement] = jsonmap.JSON{
		"enabled":      true,
		"display_mode": "both",
		"title":        map[string]interface{}{"zh-CN": "限时活动"},
		"content":      map[string]interface{}{"zh-CN": ""},
	}
	if _, ok := svc.GetActiveHomeAnnouncement(); ok {
		t.Fatalf("expected both mode without content to be inactive")
	}

	repo.store[constants.SettingKeyHomeAnnouncement]["content"] = map[string]interface{}{"zh-CN": "<p>活动正文</p>"}
	if _, ok := svc.GetActiveHomeAnnouncement(); !ok {
		t.Fatalf("expected both mode with title and content to be active")
	}
}
