package client_test

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/1995parham-teaching/P2P/internal/cluster"
	"github.com/1995parham-teaching/P2P/internal/config"
	"github.com/1995parham-teaching/P2P/internal/tcp/client"
	tcp "github.com/1995parham-teaching/P2P/internal/tcp/server"
	udp "github.com/1995parham-teaching/P2P/internal/udp/server"
	"github.com/1995parham-teaching/P2P/internal/utils"
)

const host = "127.0.0.1"

// serve shares a folder over TCP and returns its address.
func serve(t *testing.T, folder string) string {
	t.Helper()

	index := udp.New(host, 0, cluster.New(nil), time.NewTicker(time.Hour), 1, folder)
	port := make(chan int, 1)

	go func() { _ = tcp.New(host, index.GetFilePath).Up(t.Context(), port) }()

	return fmt.Sprintf("%s:%d", host, <-port)
}

// download asks addr for a file and returns the folder it is saved in, when the client is done.
func download(t *testing.T, addr, name string) string {
	t.Helper()

	folder := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	addrs, names, done := make(chan string), make(chan string), make(chan struct{})

	go func() {
		defer close(done)
		_ = client.New(folder).Connect(ctx, addrs, names)
	}()

	addrs <- addr
	names <- name
	// The client looks at ctx only between two downloads, so this waits for the download.
	cancel()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the client did not finish")
	}

	return folder
}

func TestDownload(t *testing.T) {
	content := bytes.Repeat([]byte("0123456789"), config.BufferSize)

	for title, path := range map[string]string{
		"file in the folder":     "a.txt",
		"file in a subfolder":    "sub/deep/b.txt",
		"comma in the name":      "a,b.txt",
		"name over the protocol": strings.Repeat("n", config.FileNameLength+10) + ".txt",
	} {
		t.Run(title, func(t *testing.T) {
			shared := t.TempDir()
			full := filepath.Join(shared, path)

			if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(full, content, 0o600); err != nil {
				t.Fatal(err)
			}

			name := filepath.Base(path)

			got, err := os.ReadFile(filepath.Join(download(t, serve(t, shared), name), name))
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, content) {
				t.Errorf("got %d bytes, want %d", len(got), len(content))
			}
		})
	}
}

func TestDownloadOutsideTheFolder(t *testing.T) {
	parent := t.TempDir()
	shared := filepath.Join(parent, "shared")

	if err := os.Mkdir(shared, 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	assertEmpty(t, download(t, serve(t, shared), "../secret.txt"))
}

// A peer that stops in the middle must not leave a file that looks complete.
func TestDownloadCutOff(t *testing.T) {
	listener, err := net.Listen("tcp", host+":0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		_, _ = conn.Read(make([]byte, config.UDPBufferSize))
		_, _ = fmt.Fprint(conn, utils.FillString("100", config.FileSizeLength, ':'),
			utils.FillString("a.txt", config.FileNameLength, ':'), "only this")
	}()

	assertEmpty(t, download(t, listener.Addr().String(), "a.txt"))
}

func assertEmpty(t *testing.T, folder string) {
	t.Helper()

	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Errorf("found %v in the folder, want nothing", entries)
	}
}
