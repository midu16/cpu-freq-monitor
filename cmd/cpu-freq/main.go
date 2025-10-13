package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/midu/cpu-freq-monitor/internal/cpufreq"
)

func main() {
	// Parse command-line flags
	liveMode := flag.Bool("live", false, "Enable live monitoring mode (real-time updates)")
	intervalSec := flag.Int("interval", 1, "Update interval in seconds for live mode (default: 1)")
	help := flag.Bool("help", false, "Show help message")
	flag.BoolVar(help, "h", false, "Show help message")

	flag.Parse()

	// Show help if requested
	if *help {
		showHelp()
		return
	}

	// Get system information
	systemInfo := cpufreq.GetSystemInfo()

	// Check if running in restricted mode
	restrictedMode := os.Getenv("RESTRICTED_MODE") == "true"

	// Check for enhanced accuracy mode
	enhancedMode := os.Getenv("ENHANCED_ACCURACY") == "true"

	// If live mode, start monitoring
	if *liveMode {
		runLiveMonitoring(systemInfo, restrictedMode, enhancedMode, *intervalSec)
		return
	}

	// Otherwise, run one-time check
	runOneTimeCheck(systemInfo, restrictedMode, enhancedMode)
}

func showHelp() {
	fmt.Println("CPU Frequency Monitor - Enhanced Accuracy")
	fmt.Println("=========================================")
	fmt.Println()
	fmt.Println("Usage: cpu-freq [OPTIONS]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --live              Enable live monitoring mode (real-time updates)")
	fmt.Println("  --interval N        Update interval in seconds for live mode (default: 1)")
	fmt.Println("  -h, --help          Show this help message")
	fmt.Println()
	fmt.Println("Environment Variables:")
	fmt.Println("  ENHANCED_ACCURACY=true    Enable multi-sample averaging (95%+ accuracy)")
	fmt.Println("  RESTRICTED_MODE=true      Use /proc/cpuinfo only (for restricted containers)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  cpu-freq                               # One-time frequency check")
	fmt.Println("  cpu-freq --live                        # Live monitoring (1 second updates)")
	fmt.Println("  cpu-freq --live --interval 2           # Live monitoring (2 second updates)")
	fmt.Println("  ENHANCED_ACCURACY=true cpu-freq        # One-time with multi-sampling")
	fmt.Println("  ENHANCED_ACCURACY=true cpu-freq --live # Live with multi-sampling")
	fmt.Println()
	fmt.Println("Accuracy Modes:")
	fmt.Println("  Standard:  100% confidence (fast, kernel-provided values)")
	fmt.Println("  Enhanced:  95-100% confidence (multi-sample averaging)")
	fmt.Println("  MSR:       100% confidence (requires: sudo modprobe msr)")
	fmt.Println()
}

func runOneTimeCheck(systemInfo cpufreq.SystemInfo, restrictedMode bool, enhancedMode bool) {
	fmt.Println("CPU Frequency Monitor - Enhanced Accuracy")
	fmt.Println("=========================================")
	fmt.Println()

	// Auto-detect restricted mode if we can't access /sys/devices
	if !restrictedMode {
		// Try to access a sysfs file to determine if we're in restricted mode
		testPath := "/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq"
		if _, err := os.Stat(testPath); err != nil {
			restrictedMode = true
		}
	}

	// Check MSR availability
	msrAvailable := cpufreq.IsMSRAvailable(0)
	turboEnabled := cpufreq.IsTurboEnabled(0)

	// Display system information
	fmt.Printf("System: %s CPU (%s driver)\n", cpufreq.GetCPUVendorDescription(systemInfo.Vendor), systemInfo.Driver)
	fmt.Printf("Found %d CPU(s)\n", systemInfo.NumCPUs)
	if restrictedMode {
		fmt.Println("Running in restricted mode (using /proc/cpuinfo)")
	}
	if msrAvailable {
		fmt.Println("MSR Support: Available (hardware register access)")
	} else {
		fmt.Println("MSR Support: Not available (run: sudo modprobe msr)")
	}
	if turboEnabled {
		fmt.Println("Turbo Boost/CPB: Enabled")
	} else {
		fmt.Println("Turbo Boost/CPB: Disabled")
	}
	if enhancedMode {
		fmt.Println("Mode: Enhanced accuracy (multi-sample averaging)")
	}
	fmt.Println()

	// Read frequency for each CPU using the best available source
	totalConfidence := 0.0
	totalSamples := 0

	for i := 0; i < systemInfo.NumCPUs; i++ {
		var freqInfo cpufreq.FrequencyInfo
		var err error

		if restrictedMode {
			// Use /proc/cpuinfo in restricted mode
			freq, err := cpufreq.ReadCPUFrequencyFromProc(i)
			if err != nil {
				fmt.Printf("CPU %d: Error reading frequency: %v\n", i, err)
				continue
			}
			freqInfo = cpufreq.FrequencyInfo{
				Frequency:  freq,
				Source:     cpufreq.ProcCPUInfo,
				Path:       "/proc/cpuinfo",
				Vendor:     systemInfo.Vendor,
				Normalized: false,
			}
		} else if enhancedMode {
			// Use enhanced accuracy mode with more samples
			freqInfo, err = cpufreq.ReadCPUFrequencyWithEnhancedAccuracy(i, 5)
			if err != nil {
				fmt.Printf("CPU %d: Error reading frequency: %v\n", i, err)
				continue
			}
		} else {
			// Use the best available source with vendor-specific optimization
			freqInfo, err = cpufreq.ReadCPUFrequencyWithSource(i)
			if err != nil {
				fmt.Printf("CPU %d: Error reading frequency: %v\n", i, err)
				continue
			}
		}

		// Convert from kHz to MHz
		freqMHz := float64(freqInfo.Frequency) / 1000.0

		// Display frequency with enhanced information
		sourceDesc := cpufreq.GetFrequencySourceDescription(freqInfo.Source)
		normalizedIndicator := ""
		if freqInfo.Normalized {
			normalizedIndicator = " [normalized]"
		}

		// Add confidence indicator
		confidenceIndicator := ""
		if freqInfo.Confidence > 0 {
			totalConfidence += freqInfo.Confidence
			confidenceIndicator = fmt.Sprintf(" [conf: %.1f%%]", freqInfo.Confidence*100)
		}

		// Add sample information
		sampleIndicator := ""
		if freqInfo.Samples > 1 {
			totalSamples += freqInfo.Samples
			sampleIndicator = fmt.Sprintf(" [samples: %d, σ: %.0f kHz]", freqInfo.Samples, freqInfo.StdDev)
		}

		fmt.Printf("CPU %d: %7.2f MHz (%s)%s%s%s\n", i, freqMHz, sourceDesc, normalizedIndicator, confidenceIndicator, sampleIndicator)
	}

	// Display accuracy summary
	if totalConfidence > 0 {
		avgConfidence := totalConfidence / float64(systemInfo.NumCPUs)
		fmt.Printf("\nOverall Accuracy: %.1f%% confidence", avgConfidence*100)
		if totalSamples > 0 {
			fmt.Printf(", %d total samples", totalSamples)
		}
		fmt.Println()
	}

	// Display vendor-specific frequency source information
	if !restrictedMode && systemInfo.NumCPUs > 0 {
		fmt.Printf("\nVendor-specific frequency sources for %s:\n", cpufreq.GetCPUVendorDescription(systemInfo.Vendor))
		vendorSources := systemInfo.VendorSources[systemInfo.Vendor]
		for i, source := range vendorSources {
			desc := cpufreq.GetFrequencySourceDescription(source)
			fmt.Printf("  %d. %s\n", i+1, desc)
		}

		fmt.Println("\nAvailable frequency sources for CPU 0:")
		sources := cpufreq.DetectAvailableFrequencySources(0)
		for _, source := range sources {
			desc := cpufreq.GetFrequencySourceDescription(source)
			fmt.Printf("  - %s\n", desc)
		}
	}

	fmt.Println("\nTip: Use --live flag for real-time monitoring")
}

func runLiveMonitoring(systemInfo cpufreq.SystemInfo, restrictedMode bool, enhancedMode bool, intervalSec int) {
	fmt.Println("CPU Frequency Monitor - Live Mode")
	fmt.Println("==================================")
	fmt.Printf("Update interval: %d second(s)\n", intervalSec)
	fmt.Println("Press Ctrl+C to exit")
	fmt.Println()

	// Check MSR availability
	msrAvailable := cpufreq.IsMSRAvailable(0)

	// Display initial system information
	fmt.Printf("System: %s CPU (%s driver)\n", cpufreq.GetCPUVendorDescription(systemInfo.Vendor), systemInfo.Driver)
	if restrictedMode {
		fmt.Println("Running in restricted mode (using /proc/cpuinfo)")
	}
	if msrAvailable {
		fmt.Println("MSR available - using enhanced accuracy (hardware registers)")
	} else {
		fmt.Println("MSR not available - using sysfs with multi-sampling")
		fmt.Println("For best accuracy, run: sudo modprobe msr")
	}
	if enhancedMode {
		fmt.Println("Enhanced accuracy mode enabled (multi-sample averaging)")
	}
	fmt.Println()

	// Set up signal handling for graceful exit
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Create ticker for updates
	interval := time.Duration(intervalSec) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Display initial frequencies
	displayLiveFrequencies(systemInfo, restrictedMode, enhancedMode)

	// Start monitoring loop
	done := false
	for !done {
		select {
		case <-sigChan:
			done = true
		case <-ticker.C:
			displayLiveFrequencies(systemInfo, restrictedMode, enhancedMode)
		}
	}

	fmt.Println("\nExiting...")
}

func displayLiveFrequencies(systemInfo cpufreq.SystemInfo, restrictedMode bool, enhancedMode bool) {
	// Clear screen and move cursor to top
	fmt.Print("\033[2J\033[H")
	fmt.Printf("CPU Frequency Monitor - Live Mode - %s\n", time.Now().Format("15:04:05"))
	fmt.Printf("System: %s CPU (%s driver)\n", cpufreq.GetCPUVendorDescription(systemInfo.Vendor), systemInfo.Driver)
	if restrictedMode {
		fmt.Println("Running in restricted mode (using /proc/cpuinfo)")
	}
	fmt.Println("===================================================")

	// Track frequency sources used for display
	sourceCounts := make(map[cpufreq.FrequencySource]int)
	normalizedCount := 0
	totalConfidence := 0.0
	totalSamples := 0

	for i := 0; i < systemInfo.NumCPUs; i++ {
		var freqInfo cpufreq.FrequencyInfo
		var err error

		if restrictedMode {
			// Use /proc/cpuinfo in restricted mode
			freq, err := cpufreq.ReadCPUFrequencyFromProc(i)
			if err != nil {
				fmt.Printf("CPU %2d: Error reading frequency: %v\n", i, err)
				continue
			}
			freqInfo = cpufreq.FrequencyInfo{
				Frequency:  freq,
				Source:     cpufreq.ProcCPUInfo,
				Path:       "/proc/cpuinfo",
				Vendor:     systemInfo.Vendor,
				Normalized: false,
			}
		} else if enhancedMode {
			// Use enhanced accuracy mode with more samples
			freqInfo, err = cpufreq.ReadCPUFrequencyWithEnhancedAccuracy(i, 5)
			if err != nil {
				fmt.Printf("CPU %2d: Error reading frequency: %v\n", i, err)
				continue
			}
		} else {
			// Use the best available source with vendor-specific optimization
			freqInfo, err = cpufreq.ReadCPUFrequencyWithSource(i)
			if err != nil {
				fmt.Printf("CPU %2d: Error reading frequency: %v\n", i, err)
				continue
			}
		}

		// Convert from kHz to MHz
		freqMHz := float64(freqInfo.Frequency) / 1000.0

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

		// Display frequency with enhanced source indicator
		sourceIndicator := getSourceIndicator(freqInfo.Source)
		normalizedIndicator := ""
		if freqInfo.Normalized {
			normalizedIndicator = "*"
			normalizedCount++
		}

		// Add confidence indicator
		confidenceIndicator := ""
		if freqInfo.Confidence > 0 {
			totalConfidence += freqInfo.Confidence
			if freqInfo.Confidence >= 0.95 {
				confidenceIndicator = "★" // High confidence
			} else if freqInfo.Confidence >= 0.85 {
				confidenceIndicator = "◆" // Medium-high confidence
			}
		}

		// Add sample count for multi-sample readings
		sampleIndicator := ""
		if freqInfo.Samples > 1 {
			sampleIndicator = fmt.Sprintf(" (n=%d)", freqInfo.Samples)
			totalSamples += freqInfo.Samples
		}

		fmt.Printf("CPU %2d: %s%7.2f MHz%s %s%s%s%s\n", i, color, freqMHz, reset, sourceIndicator, normalizedIndicator, confidenceIndicator, sampleIndicator)

		// Count sources for summary
		sourceCounts[freqInfo.Source]++
	}

	// Display enhanced frequency source summary
	fmt.Println("\nFrequency Sources:")
	for source, count := range sourceCounts {
		desc := cpufreq.GetFrequencySourceDescription(source)
		fmt.Printf("  %s: %d CPU(s)\n", desc, count)
	}

	// Display normalization information
	if normalizedCount > 0 {
		fmt.Printf("\nNormalized frequencies: %d CPU(s) [* indicates normalized]\n", normalizedCount)
		fmt.Printf("Vendor-specific optimization: %s\n", cpufreq.GetCPUVendorDescription(systemInfo.Vendor))
	}

	// Display accuracy information
	if totalConfidence > 0 {
		avgConfidence := totalConfidence / float64(systemInfo.NumCPUs)
		fmt.Printf("\nAccuracy: %.1f%% confidence", avgConfidence*100)
		if totalSamples > 0 {
			fmt.Printf(", %d total samples", totalSamples)
		}
		fmt.Println()
		fmt.Println("Confidence indicators: ★ = very high (≥95%), ◆ = high (≥85%)")
	}

	// Display turbo/boost status
	if systemInfo.NumCPUs > 0 && cpufreq.IsTurboEnabled(0) {
		fmt.Println("\nTurbo Boost / Core Performance Boost: ENABLED")
	}
}

func getSourceIndicator(source cpufreq.FrequencySource) string {
	switch source {
	case cpufreq.MSRFreq:
		return "[MSR]" // Hardware MSR
	case cpufreq.AperfMperfFreq:
		return "[A/M]" // APERF/MPERF
	case cpufreq.TSCFreq:
		return "[TSC]" // Time Stamp Counter
	case cpufreq.MultiSampleAvg:
		return "[MULTI]" // Multi-sample average
	case cpufreq.CPUInfoCurFreq:
		return "[CUR]" // Current
	case cpufreq.CPUInfoAvgFreq:
		return "[AVG]" // Average
	case cpufreq.ScalingCurFreq:
		return "[SCL]" // Scaling
	case cpufreq.PolicyScalingCurFreq:
		return "[POL]" // Policy
	case cpufreq.ProcCPUInfo:
		return "[PROC]" // Proc fallback
	default:
		return "[?]"
	}
}
