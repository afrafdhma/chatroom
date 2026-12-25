package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func readUntil(t *testing.T, r *bufio.Reader, substr string) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read error waiting for %q: %v", substr, err)
		}
		if strings.Contains(line, substr) {
			return line
		}
	}
	t.Fatalf("timeout waiting for %q", substr)
	return ""
}

func TestChatServerRoomsAndShutdown(t *testing.T) {
	srv := NewChatServer()
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	c1, err := net.Dial("tcp", addr.String())
	if err != nil {
		t.Fatalf("dial c1: %v", err)
	}
	defer c1.Close()
	c2, err := net.Dial("tcp", addr.String())
	if err != nil {
		t.Fatalf("dial c2: %v", err)
	}
	defer c2.Close()

	r1 := bufio.NewReader(c1)
	r2 := bufio.NewReader(c2)

	fmt.Fprintln(c1, "/nick Budi")
	fmt.Fprintln(c2, "/nick Ani")
	readUntil(t, r1, "Budi")
	readUntil(t, r2, "Ani")

	fmt.Fprintln(c1, "Halo semuanya")
	got := readUntil(t, r2, "Halo semuanya")
	if !strings.Contains(got, "Budi") {
		t.Fatalf("expected sender Budi in %q", got)
	}

	// Pindah room dan uji shutdown rapi
	fmt.Fprintln(c1, "/join teknis")
	readUntil(t, r1, "#teknis")

	srv.Shutdown()
}
