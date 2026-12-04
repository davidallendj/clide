package cmd

import (
	"bytes"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"davidallendj/clide/internal/deps"
)

func TestRegistryAccessLog(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "example")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "1.0.0.zip"), []byte("bundle"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler, err := deps.Registry(root)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	handler = registryAccessLog(handler, log.New(&output, "", 0))
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/v1/packages/example/versions", 200},
		{"GET", "/v1/packages/example/1.0.0.zip", 200},
		{"HEAD", "/v1/packages/example/1.0.0.zip", 200},
		{"GET", "/v1/packages/example/9.0.0.zip", 404},
		{"POST", "/v1/packages/example/versions", 405},
	} {
		output.Reset()
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path+"?secret=value", nil))
		if recorder.Code != tc.status {
			t.Fatalf("%s %s returned %d, want %d", tc.method, tc.path, recorder.Code, tc.status)
		}
		want := fmt.Sprintf("%s %q status=%d bytes=%d duration=", tc.method, tc.path, tc.status, recorder.Body.Len())
		if got := output.String(); !strings.Contains(got, want) || strings.Contains(got, "secret") {
			t.Fatalf("log = %q; want %q without the query string", got, want)
		}
	}
}
