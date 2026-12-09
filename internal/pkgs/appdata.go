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

var cacheNames = nameSet(
	"cache", "caches", "code cache", "gpucache", "cacheddata", "cachedextensionvsixs",
	"cachedprofilesdata", "shadercache", "grshadercache", "dawncache", "crashpad",
	"crash reports", "crashes", "logs", "log", "tmp", "temp", "thumbnails",
	"blob_storage", "service worker", "cachestorage", "htmlcache", "media_cache",
	"minidumps", "gpu_cache", "dawndatacache", "dawngraphitecache", "shader_cache",
	"cache2", "startupcache", "jumpListCache", "OfflineCache", "thumbnails",
)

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
	case cacheNames[lower]:
		return Class{Label: ClassCache, Tier: "safe", Cache: true}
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
