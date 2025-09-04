package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/midu/cpu-freq-monitor/internal/cpufreq"
)

func main() {
	fmt.Println("Real-time CPU Frequency Monitor")
	fmt.Println("===============================")
	fmt.Println("Press Ctrl+C to exit")
	fmt.Println()
	
	// Check if running in restricted mode
	restrictedMode := os.Getenv("RESTRICTED_MODE") == "true"
	
	// Auto-detect restricted mode if we can't access /sys/devices
	if !restrictedMode {
		// Try to access a sysfs file to determine if we're in restricted mode
		testPath := "/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq"
		if _, err := os.Stat(testPath); err != nil {
			restrictedMode = true
		}
	}
	
	// Get the number of CPUs
	numCPUs := cpufreq.GetNumCPUs()
	if numCPUs == 0 {
		fmt.Println("Error: Could not determine number of CPUs")
		os.Exit(1)
	}
	
	// Set up signal handling for graceful exit
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	// Start monitoring in a goroutine
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			default:
				displayCPUFrequencies(numCPUs, restrictedMode)
				time.Sleep(1 * time.Second)
			}
		}
	}()
	
	// Wait for interrupt signal
	<-sigChan
	done <- true
	fmt.Println("\nExiting...")
}

// displayCPUFrequencies displays the current frequency of all CPUs
func displayCPUFrequencies(numCPUs int, restrictedMode bool) {
	// Clear screen and move cursor to top
	fmt.Print("\033[2J\033[H")
	fmt.Printf("Real-time CPU Frequency Monitor - %s\n", time.Now().Format("15:04:05"))
	if restrictedMode {
		fmt.Println("Running in restricted mode (using /proc/cpuinfo)")
	}
	fmt.Println("===============================")
	
	for i := 0; i < numCPUs; i++ {
		var freq int
		var err error
		
		if restrictedMode {
			// Use /proc/cpuinfo in restricted mode
			freq, err = cpufreq.ReadCPUFrequencyFromProc(i)
		} else {
			// Use /sys/devices in privileged mode
			freqPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_cur_freq", i)
			freq, err = cpufreq.ReadCPUFrequency(freqPath)
		}
		
		if err != nil {
			fmt.Printf("CPU %2d: Error reading frequency: %v\n", i, err)
			continue
		}
		
		// Convert from kHz to MHz
		freqMHz := float64(freq) / 1000.0
		
		// Color coding based on frequency
		var color string
		if freqMHz > 3000 {
			color = "\033[31m" // Red for high frequency
		} else if freqMHz > 2000 {
			color = "\033[33m" // Yellow for medium frequency
		} else {
			color = "\033[32m" // Green for low frequency
		}
		reset := "\033[0m"
		
		fmt.Printf("CPU %2d: %s%7.2f MHz%s\n", i, color, freqMHz, reset)
	}
}