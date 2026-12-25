package pulse

import "testing"

func TestInfo(t *testing.T) {
	info := Info()

	if info.Name != "pulse-go" {
		t.Fatalf("expected package name %q, got %q", "pulse-go", info.Name)
	}
	if info.PHPReference != "laravel/pulse" {
		t.Fatalf("expected PHP reference %q, got %q", "laravel/pulse", info.PHPReference)
	}
	if info.Target != "laravel-go" {
		t.Fatalf("expected target %q, got %q", "laravel-go", info.Target)
	}
	if info.Version == "" {
		t.Fatal("expected non-empty version")
	}
}
