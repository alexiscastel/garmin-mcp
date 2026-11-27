package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/re3turn/garmin-mcp/internal/garmin"
)

func doctor(ctx context.Context, connectEnabled, readOnly bool) int {
	token, tokenErr := loadHTTPToken()
	switch {
	case tokenErr != nil:
		fmt.Fprintln(os.Stderr, tokenErr)
	case token != "":
		fmt.Println("MCP HTTP bearer authentication configured.")
	default:
		fmt.Println("MCP HTTP restricted to loopback. Remote access requires a bearer token file.")
	}
	path, err := garmin.ConnectTokenFile()
	if err == nil {
		dir := filepath.Dir(path)
		err = os.MkdirAll(dir, 0o700)
		if err == nil {
			var temp *os.File
			temp, err = os.CreateTemp(dir, ".doctor-*")
			if err == nil {
				err = temp.Close()
				removeErr := os.Remove(temp.Name())
				if err == nil {
					err = removeErr
				}
			}
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Garmin state storage: %v\n", err)
		return 1
	}
	fmt.Println("Garmin state directory is writable.")
	if tokenErr != nil {
		return 1
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if !connectEnabled {
		fmt.Println("Garmin Connect tools disabled.")
		return checkKey(ctx)
	}
	if readOnly {
		fmt.Println("Workout tools are in read-only mode.")
	} else {
		fmt.Println("Workout changes available over stdio and authenticated HTTP with client approval.")
	}
	return checkUnofficial(ctx)
}
