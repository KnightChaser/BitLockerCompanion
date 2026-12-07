//go:build windows

package app

import (
	"sort"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func listInstalledFonts() []string {
	seen := map[string]bool{"Consolas": true}
	roots := []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER}

	for _, root := range roots {
		k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		names, err := k.ReadValueNames(0)
		_ = k.Close()
		if err != nil {
			continue
		}
		for _, raw := range names {
			fam := normalizeFontName(raw)
			if fam != "" {
				seen[fam] = true
			}
		}
	}

	out := make([]string, 0, len(seen))
	for fam := range seen {
		out = append(out, fam)
	}
	sort.Strings(out)
	return out
}

func normalizeFontName(raw string) string {
	s := strings.TrimSpace(raw)
	if idx := strings.Index(s, "("); idx != -1 {
		s = strings.TrimSpace(s[:idx])
	}
	for {
		trimmed := false
		for _, suffix := range []string{
			" Bold", " Italic", " Regular", " Light", " Semibold", " SemiBold",
			" Medium", " Black", " Condensed", " Thin", " ExtraLight", " SemiLight",
			" Oblique",
		} {
			if strings.HasSuffix(s, suffix) {
				s = strings.TrimSpace(strings.TrimSuffix(s, suffix))
				trimmed = true
			}
		}
		if !trimmed {
			break
		}
	}
	if s == "" || strings.ContainsAny(s, `";<>`) {
		return ""
	}
	return s
}
