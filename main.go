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

func toIntStr(f float64) string {
	return strconv.FormatInt(int64(f), 10)
}

func main() {
	failCount := 0

	for {
		resp, err := http.Get(serverURL)
		if err != nil {
			failCount++
			if failCount >= maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			failCount++
			if failCount >= maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			failCount++
			if failCount >= maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		s := strings.TrimSpace(string(body))
		parts := strings.Split(s, ",")
		if len(parts) != 7 {
			failCount++
			if failCount >= maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		var vals [7]float64
		ok := true
		for i, p := range parts {
			v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
			if err != nil {
				ok = false
				break
			}
			vals[i] = v
		}
		if !ok {
			failCount++
			if failCount >= maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		failCount = 0

		loadAvg := vals[0]
		totalMem := vals[1]
		usedMem := vals[2]
		totalDisk := vals[3]
		usedDisk := vals[4]
		totalNet := vals[5]
		usedNet := vals[6]

		if loadAvg > loadAverageThreshold {
			fmt.Printf("Load Average is too high: %s\n", toIntStr(loadAvg))
		}

		if totalMem > 0 {
			memUsageRatio := usedMem / totalMem
			if memUsageRatio >= memoryUsageThreshold {
				percent := int64((usedMem * 100.0) / totalMem)
				fmt.Printf("Memory usage too high: %d%%\n", percent)
			}
		}

		if totalDisk > 0 {
			diskUsageRatio := usedDisk / totalDisk
			if diskUsageRatio >= diskUsageThreshold {
				freeBytes := totalDisk - usedDisk
				freeMB := int64(freeBytes / (1024.0 * 1024.0))
				fmt.Printf("Free disk space is too low: %d Mb left\n", freeMB)
			}
		}

		if totalNet > 0 {
			netUsageRatio := usedNet / totalNet
			if netUsageRatio >= networkUsageThreshold {
				freeBytes := totalNet - usedNet
				freeMbit := int64((freeBytes * 8.0) / 1000000.0)
				fmt.Printf("Network bandwidth usage high: %d Mbit/s available\n", freeMbit)
			}
		}

		time.Sleep(pollInterval)
	}
}
