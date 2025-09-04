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

// readCPUFrequencyFromProc reads CPU frequency from /proc/cpuinfo (restricted mode)
func readCPUFrequencyFromProc(cpuID int) (int, error) {
	data, err := ioutil.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0, err
	}
	
	lines := strings.Split(string(data), "\n")
	currentCPU := -1
	var freq int
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, "processor") {
			// Extract processor number
			parts := strings.Split(line, ":")
			if len(parts) == 2 {
				if procNum, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
					currentCPU = procNum
				}
			}
		} else if strings.HasPrefix(line, "cpu MHz") && currentCPU == cpuID {
			// Extract frequency
			parts := strings.Split(line, ":")
			if len(parts) == 2 {
				if freqFloat, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64); err == nil {
					freq = int(freqFloat * 1000) // Convert MHz to kHz
					break
				}
			}
		}
	}
	
	if freq == 0 {
		return 0, fmt.Errorf("could not find frequency for CPU %d", cpuID)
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

// ReadCPUFrequencyFromProc reads CPU frequency from /proc/cpuinfo (restricted mode)
func ReadCPUFrequencyFromProc(cpuID int) (int, error) {
	return readCPUFrequencyFromProc(cpuID)
}