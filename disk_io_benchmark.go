package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/golang/snappy"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/push"
	"github.com/prometheus/prometheus/prompb"
	"gopkg.in/yaml.v3"
)

const (
	TestFileSize  = 1024 * 1024 * 1024 // 1GB
	BlockSize     = 4 * 1024           // 4KB
	RandomIoCount = 10000              // Random IO count
	TestFileName  = "disk_test_file.tmp"
	ConfigFile    = "config.yaml"
)

// Config 配置文件结构
type Config struct {
	Prometheus struct {
		Mode           string            `yaml:"mode"`
		PushgatewayURL string            `yaml:"pushgateway_url"`
		RemoteWriteURL string            `yaml:"remote_write_url"`
		BasicAuth      struct {
			Username string `yaml:"username"`
			Password string `yaml:"password"`
		} `yaml:"basic_auth"`
		JobName     string            `yaml:"job_name"`
		ExtraLabels map[string]string `yaml:"extra_labels"`
	} `yaml:"prometheus"`
}

// TestResult 测试结果结构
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

	// 加载配置
	config := loadConfig()

	// 获取本机 IP
	machineIP := getMachineIP()
	fmt.Printf("Machine IP:     %s\n", machineIP)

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

	// 推送指标到 Prometheus
	fmt.Println()
	fmt.Println("Pushing metrics to Prometheus...")
	if err := pushMetrics(config, results, machineIP, testDir); err != nil {
		fmt.Printf("Warning: Failed to push metrics: %v\n", err)
	} else {
		fmt.Println("Metrics pushed successfully!")
	}
}

// 加载配置文件
func loadConfig() Config {
	config := Config{}
	config.Prometheus.Mode = "pushgateway"
	config.Prometheus.JobName = "disk_io_benchmark"
	config.Prometheus.PushgatewayURL = "http://localhost:9091"
	config.Prometheus.RemoteWriteURL = "http://localhost:9090/api/v1/write"

	data, err := os.ReadFile(ConfigFile)
	if err != nil {
		fmt.Printf("Warning: Config file not found, using defaults\n")
		return config
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		fmt.Printf("Warning: Failed to parse config file: %v\n", err)
		return config
	}

	return config
}

// 获取本机 IP 地址
func getMachineIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return "unknown"
}

// 推送指标到 Prometheus
func pushMetrics(config Config, results []TestResult, machineIP, testDir string) error {
	switch config.Prometheus.Mode {
	case "remote_write":
		return pushMetricsRemoteWrite(config, results, machineIP, testDir)
	case "pushgateway":
		return pushMetricsPushgateway(config, results, machineIP, testDir)
	default:
		return fmt.Errorf("unknown push mode: %s", config.Prometheus.Mode)
	}
}

// 使用 Remote Write 协议推送到 Prometheus
func pushMetricsRemoteWrite(config Config, results []TestResult, machineIP, testDir string) error {
	// 构建时间序列数据
	timestamp := time.Now().UnixMilli()
	timeseries := []prompb.TimeSeries{}

	// 为每个测试结果创建指标
	for _, result := range results {
		labels := []prompb.Label{
			{Name: "__name__", Value: "diskio_test_speed_mbps"},
			{Name: "test_type", Value: result.TestName},
			{Name: "machine_ip", Value: machineIP},
			{Name: "directory", Value: testDir},
			{Name: "job", Value: config.Prometheus.JobName},
		}
		// 添加额外标签
		for k, v := range config.Prometheus.ExtraLabels {
			labels = append(labels, prompb.Label{Name: k, Value: v})
		}
		timeseries = append(timeseries, prompb.TimeSeries{
			Labels: labels,
			Samples: []prompb.Sample{
				{Timestamp: timestamp, Value: result.SpeedMBps},
			},
		})

		labels = []prompb.Label{
			{Name: "__name__", Value: "diskio_test_iops"},
			{Name: "test_type", Value: result.TestName},
			{Name: "machine_ip", Value: machineIP},
			{Name: "directory", Value: testDir},
			{Name: "job", Value: config.Prometheus.JobName},
		}
		for k, v := range config.Prometheus.ExtraLabels {
			labels = append(labels, prompb.Label{Name: k, Value: v})
		}
		timeseries = append(timeseries, prompb.TimeSeries{
			Labels: labels,
			Samples: []prompb.Sample{
				{Timestamp: timestamp, Value: result.IOPS},
			},
		})

		labels = []prompb.Label{
			{Name: "__name__", Value: "diskio_test_duration_seconds"},
			{Name: "test_type", Value: result.TestName},
			{Name: "machine_ip", Value: machineIP},
			{Name: "directory", Value: testDir},
			{Name: "job", Value: config.Prometheus.JobName},
		}
		for k, v := range config.Prometheus.ExtraLabels {
			labels = append(labels, prompb.Label{Name: k, Value: v})
		}
		timeseries = append(timeseries, prompb.TimeSeries{
			Labels: labels,
			Samples: []prompb.Sample{
				{Timestamp: timestamp, Value: result.Duration.Seconds()},
			},
		})
	}

	// 添加时间戳指标
	labels := []prompb.Label{
		{Name: "__name__", Value: "diskio_test_timestamp"},
		{Name: "machine_ip", Value: machineIP},
		{Name: "directory", Value: testDir},
		{Name: "job", Value: config.Prometheus.JobName},
	}
	for k, v := range config.Prometheus.ExtraLabels {
		labels = append(labels, prompb.Label{Name: k, Value: v})
	}
	timeseries = append(timeseries, prompb.TimeSeries{
		Labels: labels,
		Samples: []prompb.Sample{
			{Timestamp: timestamp, Value: float64(time.Now().Unix())},
		},
	})

	// 构建 WriteRequest
	req := &prompb.WriteRequest{
		Timeseries: timeseries,
	}

	// 序列化并压缩
	data, err := req.Marshal()
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	compressed := snappy.Encode(nil, data)

	// 发送 HTTP 请求
	httpReq, err := http.NewRequest("POST", config.Prometheus.RemoteWriteURL, bytes.NewReader(compressed))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-protobuf")
	httpReq.Header.Set("Content-Encoding", "snappy")
	httpReq.Header.Set("X-Prometheus-Remote-Write-Version", "0.1.0")

	// 添加 Basic Auth
	if config.Prometheus.BasicAuth.Username != "" {
		auth := base64.StdEncoding.EncodeToString([]byte(config.Prometheus.BasicAuth.Username + ":" + config.Prometheus.BasicAuth.Password))
		httpReq.Header.Set("Authorization", "Basic "+auth)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("remote write failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// 推送到 Pushgateway
func pushMetricsPushgateway(config Config, results []TestResult, machineIP, testDir string) error {
	// 创建指标
	speedGauge := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "diskio_test_speed_mbps",
		Help: "Disk I/O test speed in MB/s",
	}, []string{"test_type", "machine_ip", "directory"})

	iopsGauge := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "diskio_test_iops",
		Help: "Disk I/O test IOPS",
	}, []string{"test_type", "machine_ip", "directory"})

	durationGauge := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "diskio_test_duration_seconds",
		Help: "Disk I/O test duration in seconds",
	}, []string{"test_type", "machine_ip", "directory"})

	timestampGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "diskio_test_timestamp",
		Help: "Unix timestamp of the test execution",
	})

	// 设置指标值
	for _, result := range results {
		speedGauge.WithLabelValues(result.TestName, machineIP, testDir).Set(result.SpeedMBps)
		iopsGauge.WithLabelValues(result.TestName, machineIP, testDir).Set(result.IOPS)
		durationGauge.WithLabelValues(result.TestName, machineIP, testDir).Set(result.Duration.Seconds())
	}
	timestampGauge.Set(float64(time.Now().Unix()))

	// 创建推送器
	pusher := push.New(config.Prometheus.PushgatewayURL, config.Prometheus.JobName).
		Collector(speedGauge).
		Collector(iopsGauge).
		Collector(durationGauge).
		Collector(timestampGauge).
		Grouping("machine_ip", machineIP).
		Grouping("directory", testDir)

	// 添加额外标签
	for key, value := range config.Prometheus.ExtraLabels {
		pusher = pusher.Grouping(key, value)
	}

	// 添加 Basic Auth（如果配置了）
	if config.Prometheus.BasicAuth.Username != "" {
		pusher = pusher.BasicAuth(config.Prometheus.BasicAuth.Username, config.Prometheus.BasicAuth.Password)
	}

	// 推送指标
	return pusher.Push()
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
