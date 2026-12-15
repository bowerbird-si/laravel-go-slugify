package slugify

import (
	"os"
	"os/exec"
	"testing"
)

func TestSyncRuleSetsCheck(t *testing.T) {
	source := os.Getenv("SLUGIFY_SOURCE_DIR")
	if source == "" {
		t.Skip("set SLUGIFY_SOURCE_DIR to run the offline upstream sync check")
	}
	cmd := exec.Command("python3", "scripts/sync-rulesets.py", "--source-dir", source, "--check")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sync --check: %v\n%s", err, out)
	}
}
