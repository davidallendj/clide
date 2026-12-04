package deps

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestResolveTransitiveGraph(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	publish := func(name, version string, requirements map[string]string) {
		t.Helper()
		m := Manifest{Schema: 1, Name: name, Version: version, Kind: HeaderOnly,
			IncludeDirs: []string{"include"}, Dependencies: requirements}
		dest := filepath.Join(root, name, version+".zip")
		if err := publishStarter(dest, m, map[string][]byte{"include/" + name + ".hpp": []byte("#pragma once")}); err != nil {
			t.Fatal(err)
		}
	}
	publish("shared", "1.0.0", nil)
	publish("shared", "2.0.0", nil)
	publish("alpha", "1.0.0", map[string]string{"shared": "^1.0.0"})
	publish("alpha", "1.1.0", map[string]string{"shared": "^2.0.0"})
	publish("beta", "1.0.0", map[string]string{"shared": "1.0.0"})
	publish("cycle-a", "1.0.0", map[string]string{"cycle-b": "1.0.0"})
	publish("cycle-b", "1.0.0", map[string]string{"cycle-a": "1.0.0"})
	registry, err := Registry(root)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(registry)
	defer server.Close()
	client := Client{ProjectDir: t.TempDir(), Registry: server.URL, Target: HostTarget("")}
	roots := map[string]string{"alpha": "^1.0.0", "beta": "1.0.0"}
	lock, err := client.ResolveGraph(ctx, roots, client.NewLock(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if lock.Packages["alpha"].Version != "1.0.0" || lock.Packages["shared"].Version != "1.0.0" {
		t.Fatalf("resolver did not backtrack: %+v", lock.Packages)
	}
	order, err := lock.LinkOrder(roots)
	if err != nil || !reflect.DeepEqual(order, []string{"alpha", "beta", "shared"}) {
		t.Fatalf("link order = %v, %v", order, err)
	}
	if _, err := client.ResolveGraph(ctx, map[string]string{"alpha": "1.1.0", "beta": "1.0.0"}, lock, nil); err == nil ||
		!strings.Contains(err.Error(), "alpha@1.1.0 requires ^2.0.0; beta@1.0.0 requires 1.0.0") {
		t.Fatalf("expected a useful conflict: %v", err)
	}
	if _, err := client.ResolveGraph(ctx, map[string]string{"cycle-a": "*"}, lock, nil); err == nil ||
		!strings.Contains(err.Error(), "dependency cycle: cycle-a -> cycle-b -> cycle-a") {
		t.Fatalf("expected a cycle: %v", err)
	}

	delete(roots, "beta")
	refreshed, err := client.ResolveGraph(ctx, roots, lock, []string{"alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if len(refreshed.Packages) != 2 || refreshed.Packages["shared"].Version != "2.0.0" {
		t.Fatalf("update did not follow changed requirements: %+v", refreshed.Packages)
	}
	server.Close()
	offline, err := client.ResolveGraph(ctx, roots, refreshed, nil)
	if err != nil || !reflect.DeepEqual(offline, refreshed) {
		t.Fatalf("unchanged graph should be usable offline: %v", err)
	}
}
