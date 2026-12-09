package pkgs

import "strings"

// Data classes used for the rows of an application folder.
const (
	ClassApplication = "application"
	ClassDesktop     = "desktop entry"
	ClassIcon        = "icon"
	ClassAutostart   = "autostart entry"
	ClassUnit        = "systemd user unit"
	ClassCache       = "cache"
	ClassWorkspace   = "workspace data"
	ClassSettings    = "settings"
	ClassSignIn      = "sign in data"
	ClassAppData     = "app data"
)

var gpuCacheNames = nameSet("gpucache", "dawngraphitecache", "dawnwebgpucache", "grshadercache", "shadercache", "shader_cache", "dawncache", "dawncache", "gpu_cache", "dawndatacache")

var crashNames = nameSet("crashpad", "crash reports", "crashes", "minidumps")

var logNames = nameSet("logs", "log")

var electronCacheNames = nameSet("cache", "caches", "code cache", "cacheddata", "cachedextensionvsixs", "cachedprofilesdata", "blob_storage", "service worker", "cachestorage", "htmlcache", "media_cache", "cache2", "startupcache", "jumplistcache", "offlinecache")

var otherCacheNames = nameSet("tmp", "temp", "thumbnails")

var workspaceNames = nameSet(
	"workspacestorage", "history", "backups", "session restore", "sessions",
	"workspace storage", "userdata", "user data",
)

var settingsNames = nameSet(
	"user", "settings.json", "keybindings.json", "snippets", "preferences",
	"local state", "extensions", "profiles", "keymaps", "colors", "fileicons",
)

var signInNames = nameSet(
	"cookies", "local storage", "indexeddb", "leveldb", "session storage",
	"login data", "login data for account", "keyring", "tokens", "token",
	"tdata", "credentials", "network", "web data", "account",
)

func nameSet(values ...string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[strings.ToLower(value)] = true
	}
	return set
}

// CacheLabels are every label that counts as a regenerable cache.
var CacheLabels = []string{"cache", "electron cache", "gpu cache", "crash reports", "logs", "thumbnails", "temporary cache", "app cache", "browser cache"}

// IsCacheLabel reports whether a label is a cache label.
func IsCacheLabel(label string) bool {
	for _, value := range CacheLabels {
		if value == label {
			return true
		}
	}
	return false
}

// Class is one classification of a path inside an application folder.
type Class struct {
	Label string
	Tier  string
	Cache bool
	Data  bool
	Signs bool
}

// ClassifyName maps a child name to its class using the name rules.
func ClassifyName(name string) Class {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch {
	case gpuCacheNames[lower]:
		return Class{Label: "gpu cache", Tier: "safe", Cache: true}
	case crashNames[lower]:
		return Class{Label: "crash reports", Tier: "safe", Cache: true}
	case logNames[lower]:
		return Class{Label: "logs", Tier: "safe", Cache: true}
	case electronCacheNames[lower]:
		return Class{Label: "electron cache", Tier: "safe", Cache: true}
	case otherCacheNames[lower]:
		return Class{Label: "thumbnails", Tier: "safe", Cache: true}
	case signInNames[lower]:
		return Class{Label: ClassSignIn, Tier: "risk", Data: true, Signs: true}
	case workspaceNames[lower]:
		return Class{Label: ClassWorkspace, Tier: "review"}
	case settingsNames[lower]:
		return Class{Label: ClassSettings, Tier: "risk", Data: true}
	default:
		return Class{Label: ClassAppData, Tier: "review"}
	}
}

// KnownAppExtra returns extra roots for a known app family.
func KnownAppExtra(variant string) []struct {
	Path  string
	Class Class
} {
	lower := strings.ToLower(variant)
	switch {
	case lower == "code" || lower == "vscode" || lower == "visual studio code":
		return []struct {
			Path  string
			Class Class
		}{
			{Path: ".vscode/extensions", Class: Class{Label: ClassSettings, Tier: "risk", Data: true}},
			{Path: ".vscode", Class: Class{Label: ClassSettings, Tier: "risk", Data: true}},
		}
	case lower == "steam":
		return []struct {
			Path  string
			Class Class
		}{
			{Path: ".local/share/Steam/steamapps/shadercache", Class: Class{Label: ClassCache, Tier: "safe", Cache: true}},
			{Path: ".local/share/Steam/htmlcache", Class: Class{Label: ClassCache, Tier: "safe", Cache: true}},
			{Path: ".local/share/Steam/logs", Class: Class{Label: ClassCache, Tier: "safe", Cache: true}},
			{Path: ".local/share/Steam/config/htmlcache", Class: Class{Label: ClassCache, Tier: "safe", Cache: true}},
		}
	case lower == "jetbrains":
		return []struct {
			Path  string
			Class Class
		}{
			{Path: ".cache/JetBrains", Class: Class{Label: ClassCache, Tier: "safe", Cache: true}},
			{Path: ".config/JetBrains", Class: Class{Label: ClassSettings, Tier: "risk", Data: true}},
		}
	}
	return nil
}
