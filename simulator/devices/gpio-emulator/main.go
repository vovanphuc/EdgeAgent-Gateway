package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// GPIO Emulator — creates a file-based GPIO interface.
// Each configured pin gets a directory with value and direction files.
// The GPIO adapter reads/writes these files directly.

func main() {
	pinsEnv := os.Getenv("PINS")
	if pinsEnv == "" {
		pinsEnv = "17,18,27"
	}
	gpioDir := os.Getenv("GPIO_DIR")
	if gpioDir == "" {
		gpioDir = "/gpio"
	}

	pins := strings.Split(pinsEnv, ",")

	for _, pin := range pins {
		pin = strings.TrimSpace(pin)
		if pin == "" {
			continue
		}
		dir := fmt.Sprintf("%s/pin%s", gpioDir, pin)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("failed to create pin directory %s: %v", dir, err)
		}
		if err := os.WriteFile(dir+"/value", []byte("0"), 0644); err != nil {
			log.Fatalf("failed to write value for pin %s: %v", pin, err)
		}
		if err := os.WriteFile(dir+"/direction", []byte("out"), 0644); err != nil {
			log.Fatalf("failed to write direction for pin %s: %v", pin, err)
		}
		log.Printf("Initialized GPIO pin %s at %s", pin, dir)
	}

	log.Printf("GPIO emulator ready: %d pins at %s", len(pins), gpioDir)

	// Keep running — GPIO adapter reads/writes files directly
	select {}
}
