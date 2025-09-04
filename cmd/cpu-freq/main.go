package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("CPU Frequency Monitor")
	fmt.Println("====================")
	
	// Get the number of CPUs
	numCPUs := getNumCPUs()
	if numCPUs == 0 {
		fmt.Println("Error: Could not determine number of CPUs")
		os.Exit(1)
	}
	
	fmt.Printf("Found %d CPU(s)\n\n", numCPUs)
	
	// Read frequency for each CPU
	for i := 0; i < numCPUs; i++ {
		freqPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_cur_freq", i)
		freq, err := readCPUFrequency(freqPath)
		if err != nil {
			fmt.Printf("CPU %d: Error reading frequency: %v\n", i, err)
			continue
		}
		
		// Convert from kHz to MHz
		freqMHz := float64(freq) / 1000.0
		fmt.Printf("CPU %d: %.2f MHz\n", i, freqMHz)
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