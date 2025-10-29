package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	serverURL              = "http://srv.msk01.gigacorp.local/_stats"
	loadAverageThreshold   = 30.0
	memoryUsageThreshold   = 0.80
	diskUsageThreshold     = 0.90
	networkUsageThreshold  = 0.90
	pollInterval           = 10 * time.Second
	maxConsecutiveFailures = 3
)

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func main() {
	failCount := 0

	for {
		resp, err := http.Get(serverURL)
		if err != nil {
			failCount++
			if failCount == maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			failCount++
			if failCount == maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			failCount++
			if failCount == maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		dataStr := strings.TrimSpace(string(body))
		parts := strings.Split(dataStr, ",")
		if len(parts) != 7 {
			failCount++
			if failCount == maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		values := make([]float64, 7)
		bad := false
		for i, p := range parts {
			v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
			if err != nil {
				bad = true
				break
			}
			values[i] = v
		}
		if bad {
			failCount++
			if failCount == maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		failCount = 0

		loadAvg := values[0]
		totalMem := values[1]
		usedMem := values[2]
		totalDisk := values[3]
		usedDisk := values[4]
		totalNet := values[5]
		usedNet := values[6]

		if loadAvg > loadAverageThreshold {
			fmt.Printf("Load Average is too high: %s\n", formatFloat(loadAvg))
		}

		if totalMem > 0 {
			memUsage := usedMem / totalMem
			if memUsage > memoryUsageThreshold {
				percent := memUsage * 100
				fmt.Printf("Memory usage too high: %s%%\n", formatFloat(percent))
			}
		}

		if totalDisk > 0 {
			diskUsage := usedDisk / totalDisk
			if diskUsage > diskUsageThreshold {
				freeBytes := totalDisk - usedDisk
				freeMB := freeBytes / (1024.0 * 1024.0)
				fmt.Printf("Free disk space is too low: %s Mb left\n", formatFloat(freeMB))
			}
		}

		if totalNet > 0 {
			netUsage := usedNet / totalNet
			if netUsage > networkUsageThreshold {
				freeBytesPerSec := totalNet - usedNet
				freeMbitPerSec := (freeBytesPerSec * 8.0) / (1024.0 * 1024.0)
				fmt.Printf("Network bandwidth usage high: %s Mbit/s available\n", formatFloat(freeMbitPerSec))
			}
		}

		time.Sleep(pollInterval)
	}
}
