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
	memoryUsageThreshold   = 80
	diskUsageThreshold     = 90
	networkUsageThreshold  = 90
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

		loadAvgStr := strings.TrimSpace(parts[0])
		loadAvg, err := strconv.ParseFloat(loadAvgStr, 64)
		if err != nil {
			failCount++
			if failCount >= maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		var nums [6]uint64
		bad := false
		for i := 0; i < 6; i++ {
			p := strings.TrimSpace(parts[i+1])
			v, err := strconv.ParseUint(p, 10, 64)
			if err != nil {
				bad = true
				break
			}
			nums[i] = v
		}
		if bad {
			failCount++
			if failCount >= maxConsecutiveFailures {
				fmt.Println("Unable to fetch server statistic")
			}
			time.Sleep(pollInterval)
			continue
		}

		failCount = 0

		totalMem := nums[0]
		usedMem := nums[1]
		totalDisk := nums[2]
		usedDisk := nums[3]
		totalNet := nums[4]
		usedNet := nums[5]

		if loadAvg > loadAverageThreshold {
			fmt.Printf("Load Average is too high: %d\n", int(loadAvg))
		}

		if totalMem > 0 {
			usedPercentMem := int((usedMem * 100) / totalMem)
			if usedPercentMem >= memoryUsageThreshold {
				fmt.Printf("Memory usage too high: %d%%\n", usedPercentMem)
			}
		}

		if totalDisk > 0 {
			usedPercentDisk := int((usedDisk * 100) / totalDisk)
			if usedPercentDisk >= diskUsageThreshold {
				freeBytes := totalDisk - usedDisk
				freeMB := freeBytes / (1024 * 1024)
				fmt.Printf("Free disk space is too low: %d Mb left\n", freeMB)
			}
		}

		if totalNet > 0 {
			netUsageRatio := int((usedNet * 100) / totalNet)
			if netUsageRatio >= networkUsageThreshold {
				freeBytes := totalNet - usedNet
				freeMbit := freeBytes / 1000000
				fmt.Printf("Network bandwidth usage high: %d Mbit/s available\n", freeMbit)
			}
		}

		time.Sleep(pollInterval)
	}
}
