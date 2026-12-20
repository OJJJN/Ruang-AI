package main

// Shared application state and embedded UI.

import (
	"context"
	_ "embed"
	"os/exec"
	"sync"
)

//go:embed index.html
var page []byte

const addr = "127.0.0.1:17843"

var api string
var tags = []string{"qwen3.5:4b-q4_K_M", "qwen2.5-coder:1.5b", "hf.co/darrellbest/Qwen3.5-4B-Heretic-GGUF:Q4_K_M", "qwen3.5:9b-q4_K_M", "gemma4:e2b-it-q4_K_M"}

type Metrics struct{ Total, Free, GPU, Temp, RAM, CPU int }
type State struct {
	Ready              [5]bool
	Local              []modelFile
	Extra, Downloading string
	Metrics
	Stage                    string
	Errors                   [5]string
	Current, Percent, Loaded int
	Busy, Installing, Engine bool
}

var s = State{Current: -1, Loaded: -1}
var mu, gen sync.Mutex
var root, quit = context.WithCancel(context.Background())
var child *exec.Cmd

func snapshot() State  { mu.Lock(); defer mu.Unlock(); return s }
func stage(msg string) { mu.Lock(); s.Stage = msg; mu.Unlock() }
