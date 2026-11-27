package main

import (
	"fmt"
	"io"
	"net/netip"
	"os"
	"regexp"
	"strings"
)

const httpTokenFileEnv = "GARMIN_MCP_HTTP_TOKEN_FILE"

var httpTokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{32,256}$`)

func loadHTTPToken() (string, error) {
	path, configured := os.LookupEnv(httpTokenFileEnv)
	if !configured {
		return "", nil
	}
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("could not open %s: %w", httpTokenFileEnv, err)
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 1025))
	if err != nil {
		return "", fmt.Errorf("could not read %s: %w", httpTokenFileEnv, err)
	}
	token := strings.TrimSpace(string(raw))
	if len(raw) > 1024 || !httpTokenPattern.MatchString(token) {
		return "", fmt.Errorf("%s must contain a 32 to 256 character URL-safe bearer token", httpTokenFileEnv)
	}
	return token, nil
}

func loopbackBind(host string) bool {
	if host == "localhost" {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.Unmap().IsLoopback()
}
