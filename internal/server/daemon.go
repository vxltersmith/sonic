package server

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/sonic-ai/sonic/internal/audio"
	"github.com/sonic-ai/sonic/internal/inference"
)

const SockAddr = "/tmp/sonic.sock"

func StartDaemon(bus *audio.AudioBus, engine inference.Provider) {
	// 1. Cleanup old socket
	_ = os.RemoveAll(SockAddr)

	l, err := net.Listen("unix", SockAddr)
	if err != nil {
		panic(err)
	}
	defer l.Close()

	fmt.Println("📡 Sonic Daemon listening on", SockAddr)

	for {
		conn, err := l.Accept()
		if err != nil {
			continue
		}
		// Handle each CLI command in its own thread
		go handleCommand(conn, bus, engine)
	}
}

func handleCommand(c net.Conn, bus *audio.AudioBus, engine inference.Provider) {
	defer c.Close()
	scanner := bufio.NewScanner(c)
	for scanner.Scan() {
		cmd := scanner.Text()
		switch cmd {
		case "START":
			fmt.Println("▶️ CLI requested: START")
			// Logic to trigger mic capture into bus
			go func() {
				// Process audio from bus and send to engine
				ticker := time.NewTicker(100 * time.Millisecond)
				defer ticker.Stop()
				for range ticker.C {
					samples := bus.Pop()
					if len(samples) > 0 {
						engine.AcceptWaveform(samples)
					}
				}
			}()
			c.Write([]byte("STARTED\n"))
		case "STATUS":
			status := fmt.Sprintf("Engine: ROCm / 7900XT | Bus: %d%% Full\n", len(bus.Pop())*100/32000)
			c.Write([]byte(status))
		}
	}
}
