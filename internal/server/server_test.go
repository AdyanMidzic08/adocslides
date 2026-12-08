package server

import (
	"strings"
	"testing"
)

func TestInjectReload(t *testing.T) {
	got := string(injectReload([]byte("<html><body>x</body></html>")))
	if !strings.HasSuffix(got, reloadScript+"</body></html>") {
		t.Errorf("script not before </body>: %s", got)
	}
	got = string(injectReload([]byte("plain")))
	if got != "plain"+reloadScript {
		t.Errorf("no </body>: got %s", got)
	}
}
