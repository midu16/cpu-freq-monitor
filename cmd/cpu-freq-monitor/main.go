package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	fmt.Println("Real-time CPU Frequency Monitor")
	fmt.Println("===============================")
	fmt.Println("Press Ctrl+C to exit")
	fmt.Println()
	
	// Get the number of CPUs
	numCPUs := getNumCPUs()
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
				displayCPUFrequencies(numCPUs)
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
func displayCPUFrequencies(numCPUs int) {
	// Clear screen and move cursor to top
	fmt.Print("\033[2J\033[H")
	fmt.Printf("Real-time CPU Frequency Monitor - %s\n", time.Now().Format("15:04:05"))
	fmt.Println("===============================")
	
	for i := 0; i < numCPUs; i++ {
		freqPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_cur_freq", i)
		freq, err := readCPUFrequency(freqPath)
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

// getNumCPUs determines the number of CPUs by checking /proc/cpuinfo
func getNumCPUs() int {
	data, err := ioutil.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0
	}
	
	lines := strings.Split(string(data), "\n")
	count := 0
	
	for _, line := range lines {
		if strings.HasPrefix(line, "processor") {
			count++
		}
	}
	
	return count
}

// readCPUFrequency reads the current frequency from the specified path
func readCPUFrequency(path string) (int, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return 0, err
	}
	
	// Remove newline and convert to int
	freqStr := strings.TrimSpace(string(data))
	freq, err := strconv.Atoi(freqStr)
	if err != nil {
		return 0, fmt.Errorf("invalid frequency value: %s", freqStr)
	}
	
	return freq, nil
}