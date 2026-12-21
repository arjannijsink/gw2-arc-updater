package gw2

import "golang.org/x/sys/windows/registry"

func candidates() []string {
	var out []string
	keys := []struct {
		root  registry.Key
		path  string
		value string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\ArenaNet\Guild Wars 2`, "Path"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\ArenaNet\Guild Wars 2`, "Path"},
		{registry.CURRENT_USER, `SOFTWARE\ArenaNet\Guild Wars 2`, "Path"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Guild Wars 2`, "InstallLocation"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\Guild Wars 2`, "InstallLocation"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Steam App 1284210`, "InstallLocation"},
	}
	for _, k := range keys {
		key, err := registry.OpenKey(k.root, k.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if v, _, err := key.GetStringValue(k.value); err == nil {
			out = append(out, v)
		}
		key.Close()
	}
	return append(out, commonDirs()...)
}
