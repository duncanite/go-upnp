package command_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/forkcloser/go-upnp/internal/command"
)

// proxy is a proxy the environment names for the whole of this test
// binary, and what it was asked. net/http reads the environment once for
// the process, at the first request that looks: a test of its own could
// set it too late, so it is set before any test runs.
var proxy struct { //nolint:gochecknoglobals // the environment is the process's: so is the proxy it names
	mu    sync.Mutex
	asked []string
}

func TestMain(m *testing.M) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		proxy.mu.Lock()
		proxy.asked = append(proxy.asked, request.Method+" "+request.RequestURI)
		proxy.mu.Unlock()

		http.Error(writer, "the proxy", http.StatusBadGateway)
	}))

	for _, name := range []string{"HTTP_PROXY", "http_proxy"} {
		if err := os.Setenv(name, server.URL); err != nil {
			panic(err)
		}
	}

	for _, name := range []string{"NO_PROXY", "no_proxy"} {
		if err := os.Unsetenv(name); err != nil {
			panic(err)
		}
	}

	m.Run()

	server.Close()
}

// TestItsOwnClientAsksNoProxy: a device is on the local network, where
// the proxy the environment names for the way out does not stand: the
// command's own client asks the device, and no proxy, whatever the
// environment says. The address is not one net/http keeps from a proxy,
// as it keeps the loopback, and is on no network: this host's port 1,
// where nothing listens.
func TestItsOwnClientAsksNoProxy(t *testing.T) {
	t.Parallel()

	code, said, failed := run(t, command.Environment{}, "describe", "http://0.0.0.0:1/description.xml")
	if code != command.Failed {
		t.Fatalf("code %d, want %d\n%s\n%s", code, command.Failed, said, failed)
	}

	proxy.mu.Lock()
	asked := slices.Clone(proxy.asked)
	proxy.mu.Unlock()

	if len(asked) != 0 {
		t.Fatalf("the environment's proxy was asked %q; the command said %q", asked, failed)
	}
}
