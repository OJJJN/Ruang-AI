package main

// Ruang AI entry point.

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--unpack-runtime" {
		exe, e := os.Executable()
		if e == nil {
			e = unpackBundle(filepath.Dir(exe))
		}
		if e != nil {
			fmt.Println(e)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--mcp" {
		serveMCP(os.Stdin, os.Stdout)
		return
	}
	ln, e := net.Listen("tcp", addr)
	if e != nil && takeOverOldInstance("http://"+addr) {
		// An older version held the port and was asked to exit;
		// wait for it to release the port, then serve this version
		// instead of opening the old server's UI.
		for i := 0; i < 50 && e != nil; i++ {
			time.Sleep(100 * time.Millisecond)
			ln, e = net.Listen("tcp", addr)
		}
	}
	if e != nil {
		openUI()
		return
	}
	port, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	api = "http://" + port.Addr().String()
	port.Close()
	if !engineMissing() {
		_ = setup(nil, false)
	} else {
		stage("Choose models to get started")
	}
	go monitor()
	go modelSync()
	go http.Serve(ln, http.HandlerFunc(handler))
	openUI()
	<-root.Done()
	time.Sleep(500 * time.Millisecond)
}
