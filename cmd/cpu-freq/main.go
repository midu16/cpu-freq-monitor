package main

import (
	"fmt"
	"os"

	"github.com/midu/cpu-freq-monitor/internal/cpufreq"
)

func main() {
	fmt.Println("CPU Frequency Monitor")
	fmt.Println("====================")
	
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
	
	fmt.Printf("Found %d CPU(s)\n", numCPUs)
	if restrictedMode {
		fmt.Println("Running in restricted mode (using /proc/cpuinfo)")
	}
	fmt.Println()
	
	// Read frequency for each CPU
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
			fmt.Printf("CPU %d: Error reading frequency: %v\n", i, err)
			continue
		}
		
		// Convert from kHz to MHz
		freqMHz := float64(freq) / 1000.0
		fmt.Printf("CPU %d: %.2f MHz\n", i, freqMHz)
	}
}