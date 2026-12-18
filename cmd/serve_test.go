package main

import (
	"strings"
	"testing"
)

// TestServeRefusesNonLoopbackAddr fails when the service would listen off
// the loopback interface.
func TestServeRefusesNonLoopbackAddr(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:47820", ":47820", "192.168.1.5:47820", "example.com:47820"} {
		t.Run(addr, func(t *testing.T) {
			t.Setenv("MEMPRO_SERVICE_ADDR", addr)
			err := execCLI(t.TempDir(), "serve")
			if err == nil || !strings.Contains(err.Error(), "not a loopback address") {
				t.Errorf("serve on %s: err = %v; want a loopback refusal", addr, err)
			}
		})
	}
}
