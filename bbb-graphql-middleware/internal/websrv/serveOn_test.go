package websrv

import (
	"errors"
	"net"
	"net/http"
	"os"
	"syscall"
	"testing"
)

// serveOn serves handler on the address of the repository's config.yml that the middleware calls.
// The middleware reads these addresses when its packages are initialized, so they cannot move to a
// free port. Outside CI, an address already in use (a BigBlueButton running on the machine) skips
// the test instead of failing it; in CI (CI=true, as GitHub Actions sets it) it still fails.
func serveOn(t *testing.T, address string, handler http.Handler) {
	t.Helper()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) && os.Getenv("CI") == "" {
			t.Skipf("listen on %s: %v (another service, such as BigBlueButton, uses the port)", address, err)
		}
		t.Fatalf("listen on %s: %v", address, err)
	}
	server := &http.Server{Handler: handler}
	go server.Serve(listener)
	t.Cleanup(func() { server.Close() })
}
