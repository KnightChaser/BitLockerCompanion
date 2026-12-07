package app

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAppServiceMethodAllowlist(t *testing.T) {
	allowed := map[string]bool{
		"ListVolumes":                true,
		"RefreshVolumes":             true,
		"LockVolume":                 true,
		"ForceLockVolume":            true,
		"CancelForceLock":            true,
		"ScanVolumeDiagnostics":      true,
		"RequestGracefulClose":       true,
		"UnlockWithPassphrase":       true,
		"UnlockWithRecoveryPassword": true,
		"GetPreferences":             true,
		"SetPreferences":             true,
		"ListSystemFonts":            true,
		"GetStartupEnabled":          true,
		"SetStartupEnabled":          true,
	}

	typ := reflect.TypeOf(&AppService{})
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		if !allowed[name] {
			t.Fatalf("AppService exposes unexpected exported method %q", name)
		}
	}
	if typ.NumMethod() != len(allowed) {
		t.Fatalf("AppService method count = %d, want %d", typ.NumMethod(), len(allowed))
	}
}

func TestWMIPackageHasNoShellFallback(t *testing.T) {
	wmiDir := filepath.Join("..", "wmi")
	entries, err := os.ReadDir(wmiDir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", wmiDir, err)
	}
	prohibited := []string{"os/exec", "manage-bde", "powershell", "cmd.exe", "wmic"}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(wmiDir, e.Name()))
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", e.Name(), err)
		}
		lower := strings.ToLower(string(data))
		for _, p := range prohibited {
			if strings.Contains(lower, p) {
				t.Fatalf("internal/wmi/%s contains prohibited reference %q", e.Name(), p)
			}
		}
	}
}

func TestFrontendHasNoExternalURLs(t *testing.T) {
	srcDir := filepath.Join("..", "..", "frontend", "src")
	err := filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := strings.ToLower(string(data))
		if strings.Contains(content, "http://") || strings.Contains(content, "https://") {
			t.Fatalf("frontend file %s contains external URL reference", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir(%s): %v", srcDir, err)
	}
}
