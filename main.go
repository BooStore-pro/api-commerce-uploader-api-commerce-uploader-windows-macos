package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "local listen address")
	dataFlag := flag.String("data", "boostore-data", "data directory")
	noOpen := flag.Bool("no-open", false, "do not open browser")
	flag.Parse()

	dataDir := *dataFlag
	if !filepath.IsAbs(dataDir) {
		exe, err := os.Executable()
		if err == nil {
			dataDir = filepath.Join(filepath.Dir(exe), dataDir)
		}
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("data dir: %v", err)
	}

	svc, err := NewService(dataDir)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	srv := NewServer(svc, *addr)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen %s: %v", *addr, err)
	}
	url := "http://" + *addr
	fmt.Printf("Boostore.pro Manager: %s (data: %s)\n", url, dataDir)
	if !*noOpen {
		go func() {
			time.Sleep(300 * time.Millisecond)
			openBrowser(url)
		}()
	}

	httpServer := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 15 * time.Second}
	if err := httpServer.Serve(ln); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
