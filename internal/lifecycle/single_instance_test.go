//go:build windows

package lifecycle

import (
	"fmt"
	"testing"
	"time"
)

func TestAcquireSingleInstance(t *testing.T) {
	name := fmt.Sprintf(`Local\BitLockerCompanion_Test_%d`, time.Now().UnixNano())

	rel1, already1, err := AcquireSingleInstance(name)
	if err != nil || already1 || rel1 == nil {
		t.Fatalf("first acquire failed: already=%v err=%v", already1, err)
	}

	rel2, already2, err := AcquireSingleInstance(name)
	if err != nil || !already2 || rel2 != nil {
		t.Fatalf("second acquire expected alreadyRunning=true, got already=%v err=%v", already2, err)
	}

	rel1()

	rel3, already3, err := AcquireSingleInstance(name)
	if err != nil || already3 || rel3 == nil {
		t.Fatalf("third acquire after release failed: already=%v err=%v", already3, err)
	}
	rel3()
}
