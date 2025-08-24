package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type LoadTestConfig struct {
	BaseURL      string
	Concurrency  int
	Duration     time.Duration
	RequestsPerSecond int
}

type LoadTestResult struct {
	TotalRequests    int64
	SuccessfulRequests int64
	FailedRequests   int64
	AverageLatency   time.Duration
	MinLatency       time.Duration
	MaxLatency       time.Duration
	P95Latency       time.Duration
	P99Latency       time.Duration
}

func main() {
	config := LoadTestConfig{
		BaseURL:          "http://localhost:8080",
		Concurrency:      10,
		Duration:         30 * time.Second,
		RequestsPerSecond: 100,
	}

	fmt.Printf("Starting load test with configuration:\n")
	fmt.Printf("  Base URL: %s\n", config.BaseURL)
	fmt.Printf("  Concurrency: %d\n", config.Concurrency)
	fmt.Printf("  Duration: %v\n", config.Duration)
	fmt.Printf("  Requests per second: %d\n", config.RequestsPerSecond)
	fmt.Println()

	// Run the load test
	result := runLoadTest(config)

	// Print results
	printResults(result)
}

func runLoadTest(config LoadTestConfig) LoadTestResult {
	ctx, cancel := context.WithTimeout(context.Background(), config.Duration)
	defer cancel()

	var (
		totalRequests    int64
		successfulRequests int64
		failedRequests   int64
		latencies        []time.Duration
		latencyMutex     sync.Mutex
		wg               sync.WaitGroup
	)

	// Create worker pool
	requestChan := make(chan struct{}, config.Concurrency*2)
	
	// Start workers
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(ctx, config.BaseURL, requestChan, &totalRequests, &successfulRequests, &failedRequests, &latencies, &latencyMutex)
		}(i)
	}

	// Send requests at specified rate
	ticker := time.NewTicker(time.Second / time.Duration(config.RequestsPerSecond))
	defer ticker.Stop()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case requestChan <- struct{}{}:
				default:
					// Channel full, skip this request
				}
			}
		}
	}()

	// Wait for completion
	wg.Wait()

	// Calculate statistics
	return calculateStats(latencies, totalRequests, successfulRequests, failedRequests)
}

func worker(ctx context.Context, baseURL string, requestChan <-chan struct{}, 
	totalRequests, successfulRequests, failedRequests *int64, 
	latencies *[]time.Duration, latencyMutex *sync.Mutex) {
	
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-requestChan:
			// Increment total requests
			atomicAddInt64(totalRequests, 1)

			// Make request
			start := time.Now()
			resp, err := client.Get(fmt.Sprintf("%s/api/v1/flags/new-ui?userId=user%d", baseURL, time.Now().UnixNano()))
			latency := time.Since(start)

			// Record latency
			latencyMutex.Lock()
			*latencies = append(*latencies, latency)
			latencyMutex.Unlock()

			if err != nil {
				log.Printf("Request failed: %v", err)
				atomicAddInt64(failedRequests, 1)
			} else {
				resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					atomicAddInt64(successfulRequests, 1)
				} else {
					log.Printf("Request failed with status: %d", resp.StatusCode)
					atomicAddInt64(failedRequests, 1)
				}
			}
		}
	}
}

func calculateStats(latencies []time.Duration, totalRequests, successfulRequests, failedRequests int64) LoadTestResult {
	if len(latencies) == 0 {
		return LoadTestResult{}
	}

	// Sort latencies for percentile calculation
	sortDurations(latencies)

	result := LoadTestResult{
		TotalRequests:     totalRequests,
		SuccessfulRequests: successfulRequests,
		FailedRequests:    failedRequests,
		MinLatency:        latencies[0],
		MaxLatency:        latencies[len(latencies)-1],
	}

	// Calculate average
	var total time.Duration
	for _, latency := range latencies {
		total += latency
	}
	result.AverageLatency = total / time.Duration(len(latencies))

	// Calculate percentiles
	result.P95Latency = percentile(latencies, 95)
	result.P99Latency = percentile(latencies, 99)

	return result
}

func printResults(result LoadTestResult) {
	fmt.Println("=== Load Test Results ===")
	fmt.Printf("Total Requests: %d\n", result.TotalRequests)
	fmt.Printf("Successful Requests: %d\n", result.SuccessfulRequests)
	fmt.Printf("Failed Requests: %d\n", result.FailedRequests)
	fmt.Printf("Success Rate: %.2f%%\n", float64(result.SuccessfulRequests)/float64(result.TotalRequests)*100)
	fmt.Println()
	fmt.Println("Latency Statistics:")
	fmt.Printf("  Average: %v\n", result.AverageLatency)
	fmt.Printf("  Min: %v\n", result.MinLatency)
	fmt.Printf("  Max: %v\n", result.MaxLatency)
	fmt.Printf("  95th Percentile: %v\n", result.P95Latency)
	fmt.Printf("  99th Percentile: %v\n", result.P99Latency)
	fmt.Println()
	fmt.Printf("Throughput: %.2f requests/second\n", float64(result.TotalRequests)/30.0)
}

// Helper functions
func atomicAddInt64(addr *int64, delta int64) {
	*addr += delta
}

func sortDurations(durations []time.Duration) {
	for i := 0; i < len(durations)-1; i++ {
		for j := i + 1; j < len(durations); j++ {
			if durations[i] > durations[j] {
				durations[i], durations[j] = durations[j], durations[i]
			}
		}
	}
}

func percentile(durations []time.Duration, p int) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	index := int(float64(len(durations)-1) * float64(p) / 100.0)
	if index >= len(durations) {
		index = len(durations) - 1
	}
	return durations[index]
}
