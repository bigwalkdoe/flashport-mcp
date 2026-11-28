package tunnel

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"time"

	"github.com/bigwalkdoe/flashport-mcp/internal/proxy"
)

var cfURLRe = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)

func startPublicTunnel(ctx context.Context, port int, ins *proxy.Inspector) (string, error) {
	// listen on random local port to receive from cloudflared
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	localAddr := ln.Addr().String()

	srv := &http.Server{Handler: ins}
	go func() {
		_ = srv.Serve(ln)
	}()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	// start cloudflared pointing to our local inspector listener
	cmd := exec.CommandContext(ctx, "cloudflared", "tunnel", "--url", "http://"+localAddr)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start cloudflared (is it installed?): %w", err)
	}

	urlCh := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if m := cfURLRe.FindString(scanner.Text()); m != "" {
				select {
				case urlCh <- m:
				default:
				}
			}
		}
	}()
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			if m := cfURLRe.FindString(scanner.Text()); m != "" {
				select {
				case urlCh <- m:
				default:
				}
			}
		}
	}()

	select {
	case u := <-urlCh:
		go func() {
			<-ctx.Done()
			_ = cmd.Process.Kill()
			_ = srv.Shutdown(context.Background())
		}()
		return u, nil
	case <-time.After(25 * time.Second):
		_ = cmd.Process.Kill()
		_ = srv.Shutdown(context.Background())
		return "", fmt.Errorf("timeout waiting for cloudflared URL (is cloudflared installed and working?)")
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		_ = srv.Shutdown(context.Background())
		return "", ctx.Err()
	}
}
