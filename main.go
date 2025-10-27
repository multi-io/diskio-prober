package main

import (
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	defaultNumberOfBytes  = 1024 * 1024 * 100 // 100MB
	defaultSleepDuration  = 30 * time.Second
	defaultOutputFileName = "output.bin"
	defaultMetricsPort    = "8080"
)

var (
	bytesWrittenPerSecond = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "diskio_prober_bytes_written_per_second",
		Help: "Number of bytes written per second to the output file",
	})
)

func main() {
	var n int64
	var outputFileName, metricsPort string
	var sleepDuration time.Duration
	flag.Int64Var(&n, "n", defaultNumberOfBytes, "number of bytes to write")
	flag.StringVar(&outputFileName, "o", defaultOutputFileName, "output file name")
	flag.DurationVar(&sleepDuration, "s", defaultSleepDuration, "sleep duration")
	flag.StringVar(&metricsPort, "metrics-port", defaultMetricsPort, "port for Prometheus metrics endpoint")
	flag.Parse()

	prometheus.MustRegister(bytesWrittenPerSecond)

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK"))
		})
		log.Printf("Starting Prometheus metrics server on port %s", metricsPort)
		log.Fatal(http.ListenAndServe(":"+metricsPort, nil))
	}()

	inFile, err := os.Open("/dev/urandom")
	if err != nil {
		log.Fatalf("Failed to open /dev/urandom: %v", err)
	}
	defer inFile.Close()

	outFile, err := os.OpenFile(outputFileName, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		log.Fatalf("Failed to create %s: %v", outputFileName, err)
	}
	defer outFile.Close()

	stat, err := outFile.Stat()
	if err != nil {
		log.Fatalf("Failed to stat %s: %v", outputFileName, err)
	}
	if stat.Size() < n {
		if _, err := outFile.Seek(0, io.SeekStart); err != nil {
			log.Fatalf("Failed to seek to start of %s: %v", outputFileName, err)
		}
		if _, err := io.CopyN(outFile, inFile, n); err != nil {
			log.Fatalf("Failed to copy: %v", err)
		}
	}

	for {
		if _, err := outFile.Seek(0, io.SeekStart); err != nil {
			log.Fatalf("Failed to seek to start of %s: %v", outputFileName, err)
		}

		startTime := time.Now()

		written, err := io.CopyN(outFile, inFile, n)
		if err != nil {
			log.Fatalf("Failed to copy: %v", err)
		}
		if err := outFile.Sync(); err != nil {
			log.Fatalf("Failed to sync: %v", err)
		}

		duration := time.Since(startTime)
		bytesPerSecond := float64(written) / duration.Seconds()

		bytesWrittenPerSecond.Set(bytesPerSecond)

		log.Printf("Written %d bytes in %v (%.2f bytes/sec)\n", written, duration, bytesPerSecond)

		time.Sleep(sleepDuration)
	}
}
