package cpufreq

import (
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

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

// GetNumCPUs returns the number of CPUs in the system
func GetNumCPUs() int {
	return getNumCPUs()
}

// ReadCPUFrequency reads the current frequency from the specified path
func ReadCPUFrequency(path string) (int, error) {
	return readCPUFrequency(path)
}