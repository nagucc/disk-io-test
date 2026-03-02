package main

import (
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

const (
	TestFileSize  = 1024 * 1024 * 1024 // 1GB
	BlockSize     = 4 * 1024           // 4KB
	RandomIoCount = 10000              // Random IO count
	TestFileName  = "disk_test_file.tmp"
)

type TestResult struct {
	TestName   string
	Duration   time.Duration
	TotalBytes int64
	SpeedMBps  float64
	IOPS       float64
}

func main() {
	fmt.Println("========================================")
	fmt.Println("      Linux Disk I/O Benchmark Tool")
	fmt.Println("========================================")
	fmt.Println()

	// Get test directory
	testDir := "."
	if len(os.Args) > 1 {
		testDir = os.Args[1]
	}

	testFilePath := filepath.Join(testDir, TestFileName)

	// Check if directory exists
	if _, err := os.Stat(testDir); os.IsNotExist(err) {
		fmt.Printf("Error: Directory '%s' does not exist\n", testDir)
		os.Exit(1)
	}

	fmt.Printf("Test Directory: %s\n", testDir)
	fmt.Printf("Test File:      %s\n", testFilePath)
	fmt.Printf("Test File Size: %d MB\n", TestFileSize/1024/1024)
	fmt.Println()

	// Execute tests
	results := []TestResult{}

	// 1. Sequential Write Test
	fmt.Println("[1/4] Running Sequential Write Test...")
	result := sequentialWriteTest(testFilePath)
	results = append(results, result)
	printResult(result)
	fmt.Println()

	// 2. Sequential Read Test
	fmt.Println("[2/4] Running Sequential Read Test...")
	result = sequentialReadTest(testFilePath)
	results = append(results, result)
	printResult(result)
	fmt.Println()

	// 3. Random Read Test
	fmt.Println("[3/4] Running Random Read Test...")
	result = randomReadTest(testFilePath)
	results = append(results, result)
	printResult(result)
	fmt.Println()

	// 4. Random Write Test
	fmt.Println("[4/4] Running Random Write Test...")
	result = randomWriteTest(testFilePath)
	results = append(results, result)
	printResult(result)
	fmt.Println()

	// Cleanup test file
	fmt.Println("Cleaning up test file...")
	os.Remove(testFilePath)

	// Print summary
	printSummary(results)
}

// Sequential Write Test
func sequentialWriteTest(filePath string) TestResult {
	file, err := os.Create(filePath)
	if err != nil {
		fmt.Printf("Failed to create file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// Pre-allocate file size
	if err := file.Truncate(int64(TestFileSize)); err != nil {
		fmt.Printf("Failed to truncate file: %v\n", err)
		os.Exit(1)
	}

	// Generate test data
	data := make([]byte, BlockSize)
	rand.Read(data)

	start := time.Now()
	var totalWritten int64 = 0

	for totalWritten < int64(TestFileSize) {
		n, err := file.Write(data)
		if err != nil {
			fmt.Printf("Write failed: %v\n", err)
			os.Exit(1)
		}
		totalWritten += int64(n)
	}

	// Force sync to disk
	file.Sync()

	duration := time.Since(start)
	speed := float64(totalWritten) / duration.Seconds() / 1024 / 1024

	return TestResult{
		TestName:   "Seq Write",
		Duration:   duration,
		TotalBytes: totalWritten,
		SpeedMBps:  speed,
		IOPS:       float64(totalWritten/int64(BlockSize)) / duration.Seconds(),
	}
}

// Sequential Read Test
func sequentialReadTest(filePath string) TestResult {
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Failed to open file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	buf := make([]byte, BlockSize)
	start := time.Now()
	var totalRead int64 = 0

	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("Read failed: %v\n", err)
			os.Exit(1)
		}
		totalRead += int64(n)
	}

	duration := time.Since(start)
	speed := float64(totalRead) / duration.Seconds() / 1024 / 1024

	return TestResult{
		TestName:   "Seq Read",
		Duration:   duration,
		TotalBytes: totalRead,
		SpeedMBps:  speed,
		IOPS:       float64(totalRead/int64(BlockSize)) / duration.Seconds(),
	}
}

// Random Read Test
func randomReadTest(filePath string) TestResult {
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Failed to open file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	fileInfo, _ := file.Stat()
	fileSize := fileInfo.Size()
	maxOffset := fileSize - int64(BlockSize)

	buf := make([]byte, BlockSize)
	start := time.Now()
	var totalRead int64 = 0

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < RandomIoCount; i++ {
		offset := r.Int63n(maxOffset)
		file.Seek(offset, 0)
		n, err := file.Read(buf)
		if err != nil {
			fmt.Printf("Read failed: %v\n", err)
			os.Exit(1)
		}
		totalRead += int64(n)
	}

	duration := time.Since(start)
	speed := float64(totalRead) / duration.Seconds() / 1024 / 1024

	return TestResult{
		TestName:   "Random Read",
		Duration:   duration,
		TotalBytes: totalRead,
		SpeedMBps:  speed,
		IOPS:       float64(RandomIoCount) / duration.Seconds(),
	}
}

// Random Write Test
func randomWriteTest(filePath string) TestResult {
	file, err := os.OpenFile(filePath, os.O_RDWR, 0644)
	if err != nil {
		fmt.Printf("Failed to open file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	fileInfo, _ := file.Stat()
	fileSize := fileInfo.Size()
	maxOffset := fileSize - int64(BlockSize)

	// Generate test data
	data := make([]byte, BlockSize)
	rand.Read(data)

	start := time.Now()
	var totalWritten int64 = 0

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < RandomIoCount; i++ {
		offset := r.Int63n(maxOffset)
		file.Seek(offset, 0)
		n, err := file.Write(data)
		if err != nil {
			fmt.Printf("Write failed: %v\n", err)
			os.Exit(1)
		}
		totalWritten += int64(n)
	}

	// Force sync to disk
	file.Sync()

	duration := time.Since(start)
	speed := float64(totalWritten) / duration.Seconds() / 1024 / 1024

	return TestResult{
		TestName:   "Random Write",
		Duration:   duration,
		TotalBytes: totalWritten,
		SpeedMBps:  speed,
		IOPS:       float64(RandomIoCount) / duration.Seconds(),
	}
}

func printResult(result TestResult) {
	fmt.Printf("  Test:       %s\n", result.TestName)
	fmt.Printf("  Duration:   %v\n", result.Duration)
	fmt.Printf("  Total Data: %.2f MB\n", float64(result.TotalBytes)/1024/1024)
	fmt.Printf("  Speed:      %.2f MB/s\n", result.SpeedMBps)
	fmt.Printf("  IOPS:       %.2f\n", result.IOPS)
}

func printSummary(results []TestResult) {
	fmt.Println("========================================")
	fmt.Println("           Benchmark Summary")
	fmt.Println("========================================")
	fmt.Printf("%-14s %-12s %-12s %-12s\n", "Test", "Speed(MB/s)", "IOPS", "Duration")
	fmt.Println("--------------------------------------------------------")
	for _, r := range results {
		fmt.Printf("%-14s %-12.2f %-12.2f %-12v\n", r.TestName, r.SpeedMBps, r.IOPS, r.Duration)
	}
	fmt.Println("========================================")
}
