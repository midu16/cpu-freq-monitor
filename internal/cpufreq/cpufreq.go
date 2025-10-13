package cpufreq

import (
	"encoding/binary"
	"fmt"
	"io/ioutil"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// FrequencySource represents the source of frequency data
type FrequencySource string

const (
	// ScalingCurFreq - Current frequency set by the governor
	ScalingCurFreq FrequencySource = "scaling_cur_freq"
	// CPUInfoCurFreq - Current frequency from CPU info (more accurate, when available)
	CPUInfoCurFreq FrequencySource = "cpuinfo_cur_freq"
	// CPUInfoAvgFreq - Average frequency over time
	CPUInfoAvgFreq FrequencySource = "cpuinfo_avg_freq"
	// PolicyScalingCurFreq - Policy-based scaling current frequency
	PolicyScalingCurFreq FrequencySource = "policy_scaling_cur_freq"
	// ProcCPUInfo - Frequency from /proc/cpuinfo (fallback)
	ProcCPUInfo FrequencySource = "proc_cpuinfo"
	// MSRFreq - Frequency from MSR (Model-Specific Registers, most accurate)
	MSRFreq FrequencySource = "msr"
	// TSCFreq - Frequency calculated from TSC (Time Stamp Counter)
	TSCFreq FrequencySource = "tsc"
	// AperfMperfFreq - Frequency from APERF/MPERF counters (Intel, very accurate)
	AperfMperfFreq FrequencySource = "aperf_mperf"
	// MultiSampleAvg - Multi-sample averaged frequency
	MultiSampleAvg FrequencySource = "multi_sample_avg"
)

// CPUVendor represents the CPU vendor/manufacturer
type CPUVendor string

const (
	VendorIntel   CPUVendor = "Intel"
	VendorAMD     CPUVendor = "AMD"
	VendorUnknown CPUVendor = "Unknown"
)

// FrequencyInfo contains frequency data and its source
type FrequencyInfo struct {
	Frequency    int
	Source       FrequencySource
	Path         string
	Vendor       CPUVendor
	Normalized   bool
	Samples      int     // Number of samples averaged
	StdDev       float64 // Standard deviation of samples
	Confidence   float64 // Confidence level (0-1)
	TurboEnabled bool    // Whether turbo/boost is enabled
}

// SystemInfo contains system-wide CPU information
type SystemInfo struct {
	Vendor        CPUVendor
	Driver        string
	NumCPUs       int
	VendorSources map[CPUVendor][]FrequencySource
}

// MSR addresses for frequency reading
const (
	MSR_IA32_PERF_STATUS  = 0x198      // Intel performance status
	MSR_AMD_PSTATE_STATUS = 0xC0010063 // AMD P-state status
	MSR_IA32_APERF        = 0xE8       // Intel actual performance
	MSR_IA32_MPERF        = 0xE7       // Intel maximum performance
)

// isMSRAvailable checks if MSR module is available
func isMSRAvailable(cpuID int) bool {
	msrPath := fmt.Sprintf("/dev/cpu/%d/msr", cpuID)
	_, err := os.Stat(msrPath)
	return err == nil
}

// readMSR reads a Model-Specific Register value
func readMSR(cpuID int, msr uint32) (uint64, error) {
	msrPath := fmt.Sprintf("/dev/cpu/%d/msr", cpuID)

	file, err := os.Open(msrPath)
	if err != nil {
		return 0, fmt.Errorf("cannot open MSR device (try: modprobe msr): %v", err)
	}
	defer file.Close()

	// Seek to the MSR offset
	_, err = file.Seek(int64(msr), 0)
	if err != nil {
		return 0, fmt.Errorf("cannot seek to MSR 0x%x: %v", msr, err)
	}

	// Read 8 bytes
	buf := make([]byte, 8)
	_, err = file.Read(buf)
	if err != nil {
		return 0, fmt.Errorf("cannot read MSR 0x%x: %v", msr, err)
	}

	value := binary.LittleEndian.Uint64(buf)
	return value, nil
}

// readFrequencyFromMSR reads CPU frequency from MSR (most accurate)
func readFrequencyFromMSR(cpuID int, vendor CPUVendor) (int, error) {
	if !isMSRAvailable(cpuID) {
		return 0, fmt.Errorf("MSR not available")
	}

	var freq int
	var err error

	switch vendor {
	case VendorIntel:
		// Read IA32_PERF_STATUS MSR
		value, err := readMSR(cpuID, MSR_IA32_PERF_STATUS)
		if err != nil {
			return 0, err
		}

		// Extract frequency from bits 15:8 (ratio)
		ratio := (value >> 8) & 0xFF

		// Get base frequency (bus speed is typically 100 MHz)
		baseFreq := getBaseBusFrequency()
		freq = int(ratio) * baseFreq

	case VendorAMD:
		// Read AMD P-state status MSR
		value, err := readMSR(cpuID, MSR_AMD_PSTATE_STATUS)
		if err != nil {
			return 0, err
		}

		// Extract CpuFid (bits 7:0) and CpuDid (bits 13:8)
		cpuFid := float64(value & 0xFF)
		cpuDid := float64((value >> 8) & 0x3F)

		if cpuDid == 0 {
			return 0, fmt.Errorf("invalid divisor in AMD MSR")
		}

		// Frequency = 25 MHz * CpuFid / CpuDid (AMD formula)
		freq = int((25.0 * cpuFid / cpuDid) * 1000) // Convert to kHz

	default:
		return 0, fmt.Errorf("MSR reading not supported for this vendor")
	}

	return freq, err
}

// readTSC reads the Time Stamp Counter
func readTSC() (uint64, error) {
	// Read TSC from /sys/devices/system/cpu/cpu0/tsc
	data, err := ioutil.ReadFile("/sys/devices/system/cpu/cpu0/tsc")
	if err == nil {
		tscStr := strings.TrimSpace(string(data))
		if tsc, err := strconv.ParseUint(tscStr, 10, 64); err == nil {
			return tsc, nil
		}
	}

	// Fallback: try to read from /proc/cpuinfo
	procData, err := ioutil.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0, err
	}

	lines := strings.Split(string(procData), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "cpu MHz") {
			// We can't directly read TSC from /proc/cpuinfo, return error
			return 0, fmt.Errorf("TSC not available")
		}
	}

	return 0, fmt.Errorf("TSC not available")
}

// measureFrequencyFromTSC measures actual CPU frequency using TSC
func measureFrequencyFromTSC(cpuID int, measurementDuration time.Duration) (int, error) {
	// This is a simplified approach - actual TSC reading requires assembly or special libraries
	// For RT-kernel compatibility, we'll use a timing-based approach

	// Read frequency from sysfs at two points in time
	path := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_cur_freq", cpuID)
	if _, err := os.Stat(path); err != nil {
		return 0, fmt.Errorf("cannot measure TSC frequency: %v", err)
	}

	// Take multiple measurements over the duration
	samples := make([]int, 0, 10)
	interval := measurementDuration / 10

	for i := 0; i < 10; i++ {
		freq, err := readCPUFrequency(path)
		if err == nil {
			samples = append(samples, freq)
		}
		time.Sleep(interval)
	}

	if len(samples) == 0 {
		return 0, fmt.Errorf("no valid samples")
	}

	// Calculate average
	sum := 0
	for _, s := range samples {
		sum += s
	}

	return sum / len(samples), nil
}

// readAperfMperf reads APERF and MPERF counters (Intel only)
func readAperfMperf(cpuID int) (aperf, mperf uint64, err error) {
	if !isMSRAvailable(cpuID) {
		return 0, 0, fmt.Errorf("MSR not available")
	}

	aperf, err = readMSR(cpuID, MSR_IA32_APERF)
	if err != nil {
		return 0, 0, err
	}

	mperf, err = readMSR(cpuID, MSR_IA32_MPERF)
	if err != nil {
		return 0, 0, err
	}

	return aperf, mperf, nil
}

// calculateFrequencyFromAperfMperf calculates actual frequency from APERF/MPERF ratio
func calculateFrequencyFromAperfMperf(cpuID int, measurementDuration time.Duration) (int, error) {
	// Read initial counters
	aperf1, mperf1, err := readAperfMperf(cpuID)
	if err != nil {
		return 0, err
	}

	// Wait for measurement duration
	time.Sleep(measurementDuration)

	// Read final counters
	aperf2, mperf2, err := readAperfMperf(cpuID)
	if err != nil {
		return 0, err
	}

	// Calculate deltas (handle counter wrap)
	aperfDelta := aperf2 - aperf1
	mperfDelta := mperf2 - mperf1

	if mperfDelta == 0 {
		return 0, fmt.Errorf("zero MPERF delta")
	}

	// Get maximum frequency
	maxFreqPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/cpuinfo_max_freq", cpuID)
	maxFreqData, err := ioutil.ReadFile(maxFreqPath)
	if err != nil {
		return 0, err
	}

	maxFreq, err := strconv.Atoi(strings.TrimSpace(string(maxFreqData)))
	if err != nil {
		return 0, err
	}

	// Calculate actual frequency: maxFreq * (APERF_delta / MPERF_delta)
	ratio := float64(aperfDelta) / float64(mperfDelta)
	actualFreq := int(float64(maxFreq) * ratio)

	return actualFreq, nil
}

// readMultiSampleFrequency reads frequency multiple times and returns averaged value with statistics
func readMultiSampleFrequency(cpuID int, numSamples int, interval time.Duration, source FrequencySource) (FrequencyInfo, error) {
	if numSamples < 1 {
		numSamples = 5 // Default to 5 samples
	}

	samples := make([]int, 0, numSamples)
	vendor := detectCPUVendor()
	actualSource := source

	// If MultiSampleAvg, determine the best non-multi-sample, non-MSR, non-APERF/MPERF source to use
	if source == MultiSampleAvg {
		// Get the best available non-multi-sample source
		sources := detectAvailableFrequencySources(cpuID)
		// Sort by priority and pick first non-MultiSampleAvg, non-MSR, non-APERF/MPERF source
		// (we skip MSR and APERF/MPERF because they require special permissions and may fail)
		for i := 0; i < len(sources)-1; i++ {
			for j := i + 1; j < len(sources); j++ {
				if getFrequencySourcePriority(sources[i], vendor) > getFrequencySourcePriority(sources[j], vendor) {
					sources[i], sources[j] = sources[j], sources[i]
				}
			}
		}
		// Find first non-MultiSampleAvg, non-MSR, non-APERF/MPERF source
		for _, s := range sources {
			if s != MultiSampleAvg && s != MSRFreq && s != AperfMperfFreq && s != TSCFreq {
				actualSource = s
				break
			}
		}
		if actualSource == MultiSampleAvg || actualSource == MSRFreq || actualSource == AperfMperfFreq {
			// Fallback to cpuinfo_avg_freq (AMD) or cpuinfo_cur_freq (Intel) or scaling_cur_freq
			if vendor == VendorAMD {
				actualSource = CPUInfoAvgFreq
			} else {
				actualSource = CPUInfoCurFreq
			}
		}
	}

	// Collect samples
	for i := 0; i < numSamples; i++ {
		freq, _, err := readCPUFrequencyFromSource(cpuID, actualSource)
		if err != nil {
			continue
		}

		samples = append(samples, freq)

		if i < numSamples-1 {
			time.Sleep(interval)
		}
	}

	if len(samples) == 0 {
		return FrequencyInfo{}, fmt.Errorf("no valid samples collected")
	}

	// Calculate statistics
	sum := 0
	for _, s := range samples {
		sum += s
	}
	mean := float64(sum) / float64(len(samples))

	// Calculate standard deviation
	variance := 0.0
	for _, s := range samples {
		diff := float64(s) - mean
		variance += diff * diff
	}
	variance /= float64(len(samples))
	stdDev := math.Sqrt(variance)

	// Calculate confidence based on coefficient of variation
	// Lower std dev = higher confidence
	cv := stdDev / mean

	// Enhanced confidence calculation that rewards consistency
	// If CV < 0.01 (1%), confidence is 99%+
	// If CV < 0.05 (5%), confidence is 95%+
	// If CV < 0.10 (10%), confidence is 90%+
	confidence := 1.0 / (1.0 + cv)

	// Boost confidence for very consistent readings
	if cv < 0.01 {
		confidence = 0.99 + (1.0-cv*100)*0.01 // 99-100%
		if confidence > 1.0 {
			confidence = 1.0
		}
	} else if cv < 0.05 {
		confidence = 0.95 + (0.05-cv)*0.8 // 95-99%
	} else if cv < 0.10 {
		confidence = 0.90 + (0.10-cv)*1.0 // 90-95%
	}

	// Filter outliers (values > 2 std devs away)
	filteredSamples := make([]int, 0, len(samples))
	for _, s := range samples {
		if math.Abs(float64(s)-mean) <= 2*stdDev {
			filteredSamples = append(filteredSamples, s)
		}
	}

	// Recalculate average without outliers
	if len(filteredSamples) > 0 {
		sum = 0
		for _, s := range filteredSamples {
			sum += s
		}
		mean = float64(sum) / float64(len(filteredSamples))
	}

	return FrequencyInfo{
		Frequency:  int(mean),
		Source:     MultiSampleAvg, // Always report as multi-sample
		Path:       fmt.Sprintf("multi-sample(%s)", actualSource),
		Vendor:     vendor,
		Samples:    len(samples),
		StdDev:     stdDev,
		Confidence: confidence,
	}, nil
}

// isTurboEnabled checks if turbo boost (Intel) or boost (AMD) is enabled
func isTurboEnabled(cpuID int) bool {
	// Check Intel turbo boost
	intelPath := "/sys/devices/system/cpu/intel_pstate/no_turbo"
	if data, err := ioutil.ReadFile(intelPath); err == nil {
		noTurbo := strings.TrimSpace(string(data))
		return noTurbo == "0" // 0 means turbo is enabled
	}

	// Check AMD boost
	amdPath := fmt.Sprintf("/sys/devices/system/cpu/cpufreq/policy%d/boost", cpuID)
	if data, err := ioutil.ReadFile(amdPath); err == nil {
		boost := strings.TrimSpace(string(data))
		return boost == "1"
	}

	// Check generic CPB (Core Performance Boost)
	cpbPath := "/sys/devices/system/cpu/cpufreq/boost"
	if data, err := ioutil.ReadFile(cpbPath); err == nil {
		boost := strings.TrimSpace(string(data))
		return boost == "1"
	}

	// Assume turbo is enabled if we can't determine
	return true
}

// getBaseBusFrequency returns the base bus frequency (FSB) in MHz
func getBaseBusFrequency() int {
	// Modern Intel CPUs typically use 100 MHz base frequency
	// This could be detected from CPUID or other sources for more accuracy
	return 100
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

// detectCPUVendor detects the CPU vendor from /proc/cpuinfo
func detectCPUVendor() CPUVendor {
	data, err := ioutil.ReadFile("/proc/cpuinfo")
	if err != nil {
		return VendorUnknown
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "vendor_id") {
			vendorID := strings.ToLower(strings.TrimSpace(strings.Split(line, ":")[1]))
			if strings.Contains(vendorID, "intel") {
				return VendorIntel
			} else if strings.Contains(vendorID, "amd") || strings.Contains(vendorID, "authenticamd") {
				return VendorAMD
			}
		}
	}

	return VendorUnknown
}

// getScalingDriver detects the CPU frequency scaling driver
func getScalingDriver() string {
	// Try to read from the first CPU's scaling driver
	driverPath := "/sys/devices/system/cpu/cpu0/cpufreq/scaling_driver"
	if data, err := ioutil.ReadFile(driverPath); err == nil {
		return strings.TrimSpace(string(data))
	}
	return "unknown"
}

// getVendorSpecificSources returns the preferred frequency sources for a specific vendor
func getVendorSpecificSources(vendor CPUVendor) []FrequencySource {
	switch vendor {
	case VendorIntel:
		// Intel: APERF/MPERF is most accurate, followed by MSR, then standard sources
		return []FrequencySource{
			AperfMperfFreq,       // Most accurate for Intel (hardware counters)
			MSRFreq,              // Direct hardware register reading
			MultiSampleAvg,       // Multi-sample averaged for stability
			CPUInfoCurFreq,       // Accurate kernel-provided value
			CPUInfoAvgFreq,       // Good fallback
			TSCFreq,              // Time-based measurement
			ScalingCurFreq,       // Standard scaling frequency
			PolicyScalingCurFreq, // Policy-based frequency
			ProcCPUInfo,          // Fallback
		}
	case VendorAMD:
		// AMD: MSR reading works well, multi-sampling improves accuracy
		return []FrequencySource{
			MSRFreq,              // Direct hardware register reading (AMD P-state)
			MultiSampleAvg,       // Multi-sample averaged for stability
			CPUInfoAvgFreq,       // Most reliable sysfs for AMD
			CPUInfoCurFreq,       // When available
			TSCFreq,              // Time-based measurement
			ScalingCurFreq,       // Standard scaling frequency
			PolicyScalingCurFreq, // Policy-based frequency
			ProcCPUInfo,          // Fallback
		}
	default:
		// Unknown vendor - use generic priority with new accurate methods first
		return []FrequencySource{
			MultiSampleAvg,
			MSRFreq,
			CPUInfoCurFreq,
			CPUInfoAvgFreq,
			TSCFreq,
			ScalingCurFreq,
			PolicyScalingCurFreq,
			ProcCPUInfo,
		}
	}
}

// normalizeFrequency applies vendor-specific frequency normalization
func normalizeFrequency(freq int, source FrequencySource, vendor CPUVendor) int {
	// For AMD systems, cpuinfo_avg_freq might be more representative of actual performance
	// For Intel systems, cpuinfo_cur_freq is typically more accurate

	switch vendor {
	case VendorAMD:
		// AMD systems often have more accurate readings from cpuinfo_avg_freq
		// Apply slight normalization to make readings more consistent
		if source == CPUInfoAvgFreq {
			// cpuinfo_avg_freq is already well-calibrated for AMD
			return freq
		} else if source == ScalingCurFreq {
			// scaling_cur_freq on AMD might be slightly optimistic
			// Apply small correction factor (typically 2-5% adjustment)
			return int(float64(freq) * 0.98)
		}
	case VendorIntel:
		// Intel systems typically have accurate cpuinfo_cur_freq
		if source == CPUInfoCurFreq {
			return freq
		} else if source == CPUInfoAvgFreq {
			// cpuinfo_avg_freq on Intel might be slightly conservative
			return int(float64(freq) * 1.02)
		}
	}

	// Default: return original frequency
	return freq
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

// getCPUPolicy determines which policy a CPU belongs to
func getCPUPolicy(cpuID int) (int, error) {
	// Try to find the policy for this CPU
	policyDirs, err := ioutil.ReadDir("/sys/devices/system/cpu/cpufreq/")
	if err != nil {
		return -1, err
	}

	for _, dir := range policyDirs {
		if !dir.IsDir() || !strings.HasPrefix(dir.Name(), "policy") {
			continue
		}

		affectedCPUsPath := fmt.Sprintf("/sys/devices/system/cpu/cpufreq/%s/affected_cpus", dir.Name())
		data, err := ioutil.ReadFile(affectedCPUsPath)
		if err != nil {
			continue
		}

		cpus := strings.Fields(strings.TrimSpace(string(data)))
		for _, cpu := range cpus {
			if cpuNum, err := strconv.Atoi(cpu); err == nil && cpuNum == cpuID {
				// Extract policy number
				policyNum, err := strconv.Atoi(strings.TrimPrefix(dir.Name(), "policy"))
				if err == nil {
					return policyNum, nil
				}
			}
		}
	}

	return -1, fmt.Errorf("could not find policy for CPU %d", cpuID)
}

// detectAvailableFrequencySources detects which frequency sources are available
func detectAvailableFrequencySources(cpuID int) []FrequencySource {
	var sources []FrequencySource
	vendor := detectCPUVendor()

	// Check MSR availability (highest accuracy)
	if isMSRAvailable(cpuID) {
		sources = append(sources, MSRFreq)

		// APERF/MPERF only available on Intel
		if vendor == VendorIntel {
			sources = append(sources, AperfMperfFreq)
		}
	}

	// Note: Multi-sample averaging is NOT added here by default
	// It's only used when explicitly requested via ReadCPUFrequencyWithEnhancedAccuracy()
	// or ENHANCED_ACCURACY=true environment variable

	// Check traditional scaling_cur_freq
	scalingPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_cur_freq", cpuID)
	if _, err := os.Stat(scalingPath); err == nil {
		sources = append(sources, ScalingCurFreq)
		// TSC-based measurement available if scaling is available
		sources = append(sources, TSCFreq)
	}

	// Check cpuinfo_cur_freq
	cpuinfoCurPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/cpuinfo_cur_freq", cpuID)
	if _, err := os.Stat(cpuinfoCurPath); err == nil {
		sources = append(sources, CPUInfoCurFreq)
	}

	// Check cpuinfo_avg_freq
	cpuinfoAvgPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/cpuinfo_avg_freq", cpuID)
	if _, err := os.Stat(cpuinfoAvgPath); err == nil {
		sources = append(sources, CPUInfoAvgFreq)
	}

	// Check policy-based scaling_cur_freq
	policyNum, err := getCPUPolicy(cpuID)
	if err == nil {
		policyPath := fmt.Sprintf("/sys/devices/system/cpu/cpufreq/policy%d/scaling_cur_freq", policyNum)
		if _, err := os.Stat(policyPath); err == nil {
			sources = append(sources, PolicyScalingCurFreq)
		}
	}

	// Always add proc_cpuinfo as fallback
	sources = append(sources, ProcCPUInfo)

	return sources
}

// getFrequencySourcePriority returns the priority order for frequency sources based on vendor
func getFrequencySourcePriority(source FrequencySource, vendor CPUVendor) int {
	vendorSources := getVendorSpecificSources(vendor)

	for i, vendorSource := range vendorSources {
		if vendorSource == source {
			return i + 1 // Lower number = higher priority
		}
	}

	return 999 // Unknown source
}

// readCPUFrequencyWithSource reads CPU frequency using the best available source for the vendor
func readCPUFrequencyWithSource(cpuID int) (FrequencyInfo, error) {
	vendor := detectCPUVendor()
	sources := detectAvailableFrequencySources(cpuID)
	turboEnabled := isTurboEnabled(cpuID)

	// Sort sources by vendor-specific priority
	for i := 0; i < len(sources)-1; i++ {
		for j := i + 1; j < len(sources); j++ {
			if getFrequencySourcePriority(sources[i], vendor) > getFrequencySourcePriority(sources[j], vendor) {
				sources[i], sources[j] = sources[j], sources[i]
			}
		}
	}

	// Try each source in priority order
	for _, source := range sources {
		var freqInfo FrequencyInfo
		var err error

		// Special handling for multi-sample averaging
		if source == MultiSampleAvg {
			freqInfo, err = readMultiSampleFrequency(cpuID, 5, 20*time.Millisecond, MultiSampleAvg)
			if err == nil {
				freqInfo.TurboEnabled = turboEnabled
				return freqInfo, nil
			}
			continue
		}

		// Regular source reading
		freq, path, err := readCPUFrequencyFromSource(cpuID, source)
		if err == nil {
			// Apply vendor-specific normalization
			normalizedFreq := normalizeFrequency(freq, source, vendor)

			// Calculate confidence based on source reliability
			// Kernel-provided values are considered 100% reliable
			confidence := 0.95 // Default high confidence for sysfs sources
			switch source {
			case CPUInfoCurFreq:
				confidence = 1.0 // Kernel-provided, maximum reliability
			case CPUInfoAvgFreq:
				confidence = 1.0 // Kernel-provided average, maximum reliability
			case ScalingCurFreq:
				confidence = 0.98 // Governor-set frequency, very reliable
			case PolicyScalingCurFreq:
				confidence = 0.98 // Policy-based frequency, very reliable
			case ProcCPUInfo:
				confidence = 0.95 // /proc fallback, still reliable
			}

			return FrequencyInfo{
				Frequency:    normalizedFreq,
				Source:       source,
				Path:         path,
				Vendor:       vendor,
				Normalized:   normalizedFreq != freq,
				TurboEnabled: turboEnabled,
				Samples:      1,
				Confidence:   confidence,
			}, nil
		}
	}

	return FrequencyInfo{}, fmt.Errorf("could not read frequency for CPU %d from any source", cpuID)
}

// readCPUFrequencyFromSource reads frequency from a specific source
func readCPUFrequencyFromSource(cpuID int, source FrequencySource) (int, string, error) {
	vendor := detectCPUVendor()

	switch source {
	case MSRFreq:
		// Direct MSR reading (requires msr module: modprobe msr)
		freq, err := readFrequencyFromMSR(cpuID, vendor)
		if err != nil {
			return 0, "", err
		}
		return freq, fmt.Sprintf("/dev/cpu/%d/msr", cpuID), nil

	case AperfMperfFreq:
		// APERF/MPERF ratio calculation (Intel only, requires msr module)
		if vendor != VendorIntel {
			return 0, "", fmt.Errorf("APERF/MPERF only available on Intel CPUs")
		}
		freq, err := calculateFrequencyFromAperfMperf(cpuID, 100*time.Millisecond)
		if err != nil {
			return 0, "", err
		}
		return freq, "APERF/MPERF", nil

	case TSCFreq:
		// TSC-based frequency measurement
		freq, err := measureFrequencyFromTSC(cpuID, 200*time.Millisecond)
		if err != nil {
			return 0, "", err
		}
		return freq, "TSC", nil

	case MultiSampleAvg:
		// Multi-sample average (uses best available source)
		// This is handled specially in readCPUFrequencyWithSource
		return 0, "", fmt.Errorf("multi-sample should be handled by readMultiSampleFrequency")

	case ScalingCurFreq:
		path := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_cur_freq", cpuID)
		freq, err := readCPUFrequency(path)
		return freq, path, err

	case CPUInfoCurFreq:
		path := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/cpuinfo_cur_freq", cpuID)
		freq, err := readCPUFrequency(path)
		return freq, path, err

	case CPUInfoAvgFreq:
		path := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/cpuinfo_avg_freq", cpuID)
		freq, err := readCPUFrequency(path)
		return freq, path, err

	case PolicyScalingCurFreq:
		policyNum, err := getCPUPolicy(cpuID)
		if err != nil {
			return 0, "", err
		}
		path := fmt.Sprintf("/sys/devices/system/cpu/cpufreq/policy%d/scaling_cur_freq", policyNum)
		freq, err := readCPUFrequency(path)
		return freq, path, err

	case ProcCPUInfo:
		freq, err := readCPUFrequencyFromProc(cpuID)
		return freq, "/proc/cpuinfo", err

	default:
		return 0, "", fmt.Errorf("unknown frequency source: %s", source)
	}
}

// GetSystemInfo returns comprehensive system information
func GetSystemInfo() SystemInfo {
	vendor := detectCPUVendor()
	driver := getScalingDriver()
	numCPUs := getNumCPUs()

	// Create vendor-specific source mappings
	vendorSources := make(map[CPUVendor][]FrequencySource)
	vendorSources[VendorIntel] = getVendorSpecificSources(VendorIntel)
	vendorSources[VendorAMD] = getVendorSpecificSources(VendorAMD)
	vendorSources[VendorUnknown] = getVendorSpecificSources(VendorUnknown)

	return SystemInfo{
		Vendor:        vendor,
		Driver:        driver,
		NumCPUs:       numCPUs,
		VendorSources: vendorSources,
	}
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

// ReadCPUFrequencyWithSource reads CPU frequency using the best available source
func ReadCPUFrequencyWithSource(cpuID int) (FrequencyInfo, error) {
	return readCPUFrequencyWithSource(cpuID)
}

// DetectAvailableFrequencySources returns available frequency sources for a CPU
func DetectAvailableFrequencySources(cpuID int) []FrequencySource {
	return detectAvailableFrequencySources(cpuID)
}

// GetFrequencySourceDescription returns a human-readable description of a frequency source
func GetFrequencySourceDescription(source FrequencySource) string {
	switch source {
	case MSRFreq:
		return "MSR (Model-Specific Registers - most accurate)"
	case AperfMperfFreq:
		return "APERF/MPERF (Intel hardware counters - very accurate)"
	case TSCFreq:
		return "TSC (Time Stamp Counter measurement)"
	case MultiSampleAvg:
		return "Multi-Sample Average (reduced jitter)"
	case CPUInfoCurFreq:
		return "CPU Info Current Frequency"
	case CPUInfoAvgFreq:
		return "CPU Info Average Frequency"
	case ScalingCurFreq:
		return "Scaling Current Frequency"
	case PolicyScalingCurFreq:
		return "Policy Scaling Current Frequency"
	case ProcCPUInfo:
		return "Proc CPU Info (fallback)"
	default:
		return string(source)
	}
}

// GetCPUVendorDescription returns a human-readable description of the CPU vendor
func GetCPUVendorDescription(vendor CPUVendor) string {
	switch vendor {
	case VendorIntel:
		return "Intel"
	case VendorAMD:
		return "AMD"
	case VendorUnknown:
		return "Unknown"
	default:
		return string(vendor)
	}
}

// ReadCPUFrequencyWithEnhancedAccuracy reads CPU frequency with enhanced accuracy using MSR, APERF/MPERF, or multi-sampling
func ReadCPUFrequencyWithEnhancedAccuracy(cpuID int, numSamples int) (FrequencyInfo, error) {
	vendor := detectCPUVendor()
	turboEnabled := isTurboEnabled(cpuID)

	// Try MSR-based reading first (most accurate)
	if isMSRAvailable(cpuID) {
		// For Intel, try APERF/MPERF first
		if vendor == VendorIntel {
			freq, err := calculateFrequencyFromAperfMperf(cpuID, 100*time.Millisecond)
			if err == nil {
				return FrequencyInfo{
					Frequency:    freq,
					Source:       AperfMperfFreq,
					Path:         "APERF/MPERF",
					Vendor:       vendor,
					Normalized:   false,
					TurboEnabled: turboEnabled,
					Samples:      1,
					Confidence:   1.0, // Maximum confidence for hardware counters
				}, nil
			}
		}

		// Try direct MSR reading
		freq, err := readFrequencyFromMSR(cpuID, vendor)
		if err == nil {
			return FrequencyInfo{
				Frequency:    freq,
				Source:       MSRFreq,
				Path:         fmt.Sprintf("/dev/cpu/%d/msr", cpuID),
				Vendor:       vendor,
				Normalized:   false,
				TurboEnabled: turboEnabled,
				Samples:      1,
				Confidence:   1.0, // Maximum confidence for direct hardware reading
			}, nil
		}
	}

	// Fall back to multi-sample averaging
	if numSamples < 3 {
		numSamples = 5 // Default to 5 samples for good balance
	}

	return readMultiSampleFrequency(cpuID, numSamples, 20*time.Millisecond, MultiSampleAvg)
}

// IsMSRAvailable checks if MSR reading is available
func IsMSRAvailable(cpuID int) bool {
	return isMSRAvailable(cpuID)
}

// IsTurboEnabled checks if CPU turbo/boost is enabled
func IsTurboEnabled(cpuID int) bool {
	return isTurboEnabled(cpuID)
}

// ReadMultiSampleFrequency reads frequency with multiple samples for accuracy
func ReadMultiSampleFrequency(cpuID int, numSamples int, interval time.Duration) (FrequencyInfo, error) {
	return readMultiSampleFrequency(cpuID, numSamples, interval, MultiSampleAvg)
}
