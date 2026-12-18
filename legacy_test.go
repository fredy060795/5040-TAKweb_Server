package main

import (
	"os"
	"path/filepath"
	"testing"
)

// an installation from before the rename keeps its data; its default server name becomes the new one
func TestLegacyInstallationTakenOver(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "state.json"), []byte(`{"config":{"serverName":"`+legacyServerName+`","serverUid":"abc"}}`), 0o600)
	st, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c := st.Config(); c.ServerName != "TAKweb Server" || c.ServerUID != "abc" {
		t.Fatalf("got %q / %q", c.ServerName, c.ServerUID)
	}
	// a name chosen by the admin stays
	dir2 := t.TempDir()
	os.WriteFile(filepath.Join(dir2, "state.json"), []byte(`{"config":{"serverName":"TAK Alpha"}}`), 0o600)
	st2, _ := OpenStore(dir2)
	if st2.Config().ServerName != "TAK Alpha" {
		t.Fatal(st2.Config().ServerName)
	}
	// the data folder of an old installation moves to the new place, an existing new one is never overwritten
	old, nu := filepath.Join(t.TempDir(), "old"), filepath.Join(t.TempDir(), "new")
	os.MkdirAll(old, 0o700)
	os.WriteFile(filepath.Join(old, "state.json"), []byte(`{}`), 0o600)
	takeOverData(old, nu)
	if !fileExists(filepath.Join(nu, "state.json")) || fileExists(filepath.Join(old, "state.json")) {
		t.Fatal("data not moved")
	}
	os.MkdirAll(old, 0o700)
	os.WriteFile(filepath.Join(old, "state.json"), []byte(`{"x":1}`), 0o600)
	takeOverData(old, nu)
	if b, _ := os.ReadFile(filepath.Join(nu, "state.json")); string(b) != `{}` {
		t.Fatal("new data overwritten")
	}
}
