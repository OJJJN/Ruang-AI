package main

// Ruang AI entry point.

import (
	"net"
	"net/http"
	"time"
)

func main() {
	ln, e := net.Listen("tcp", addr)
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
