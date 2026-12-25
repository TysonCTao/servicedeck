//go:build darwin

package platform

import (
	"strings"
	"testing"
)

// The data root belongs in ~/Library/Application Support, never inside the
// .app bundle: writing there breaks the code signature.
func TestUserDataBaseDirsUsesApplicationSupport(t *testing.T) {
	dirs := UserDataBaseDirs()
	if len(dirs) == 0 {
		t.Fatal("UserDataBaseDirs returned no candidates")
	}
	if !strings.HasSuffix(dirs[0], "Library/Application Support") {
		t.Fatalf("first candidate = %q, want the application support directory", dirs[0])
	}
}
