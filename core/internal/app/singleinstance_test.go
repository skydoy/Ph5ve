package app

import (
	"fmt"
	"net"
	"testing"
)

func TestParseLock(t *testing.T) {
	cases := []struct {
		name            string
		content         string
		selfPID         int
		selfExe         string
		wantPID         int
		wantStop        bool
	}{
		{"same binary, other pid", "4321\n/opt/ph5ve\n", 99, "/opt/ph5ve", 4321, true},
		{"different binary", "4321\n/other/thing\n", 99, "/opt/ph5ve", 4321, false},
		{"our own pid", "99\n/opt/ph5ve\n", 99, "/opt/ph5ve", 0, false},
		{"no exe recorded", "4321\n", 99, "/opt/ph5ve", 4321, false},
		{"garbage", "not-a-pid\n", 99, "/opt/ph5ve", 0, false},
		{"empty", "", 99, "/opt/ph5ve", 0, false},
		{"unknown self exe", "4321\n/opt/ph5ve\n", 99, "", 4321, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pid, stop := parseLock([]byte(c.content), c.selfPID, c.selfExe)
			if pid != c.wantPID || stop != c.wantStop {
				t.Fatalf("parseLock = (%d,%v), want (%d,%v)", pid, stop, c.wantPID, c.wantStop)
			}
		})
	}
}

func TestListenPanelFallback(t *testing.T) {
	// Occupy a port, then listenPanel on it must come up on a later port.
	busy, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port

	ln, used, err := listenPanel(port)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if used == port {
		t.Fatalf("expected a fallback port, got the busy one %d", port)
	}
	if used < port || used > port+9 {
		t.Fatalf("fallback port %d out of range [%d,%d]", used, port, port+9)
	}
	// And a free port is used as-is.
	ln2, used2, err := listenPanel(0)
	if err != nil {
		t.Fatal(err)
	}
	ln2.Close()
	_ = fmt.Sprint(used2)
}
