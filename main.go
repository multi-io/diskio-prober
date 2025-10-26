package main

import (
	"flag"
	"io"
	"log"
	"os"
	"time"
)

const (
	defaultNumberOfBytes  = 1024 * 1024 * 100 // 100MB
	defaultSleepDuration  = 30 * time.Second
	defaultOutputFileName = "output.bin"
)

func main() {
	var n int
	flag.IntVar(&n, "n", defaultNumberOfBytes, "number of bytes to write")
	outputFileName := flag.String("o", defaultOutputFileName, "output file name")
	sleepDuration := flag.Duration("s", defaultSleepDuration, "sleep duration")
	flag.Parse()

	inFile, err := os.Open("/dev/urandom")
	if err != nil {
		log.Fatalf("Failed to open /dev/urandom: %v", err)
	}
	defer inFile.Close()

	outFile, err := os.OpenFile(*outputFileName, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		log.Fatalf("Failed to create %s: %v", *outputFileName, err)
	}
	defer outFile.Close()

	stat, err := outFile.Stat()
	if err != nil {
		log.Fatalf("Failed to stat %s: %v", *outputFileName, err)
	}
	needsInitialization := stat.Size() < int64(n)
	if needsInitialization {
		if _, err := outFile.Seek(0, io.SeekStart); err != nil {
			log.Fatalf("Failed to seek to start of %s: %v", *outputFileName, err)
		}
		if _, err := io.CopyN(outFile, inFile, int64(n)); err != nil {
			log.Fatalf("Failed to copy: %v", err)
		}
	}

	for {
		if _, err := outFile.Seek(0, io.SeekStart); err != nil {
			log.Fatalf("Failed to seek to start of %s: %v", *outputFileName, err)
		}

		startTime := time.Now()

		written, err := io.CopyN(outFile, inFile, int64(n))
		if err != nil {
			log.Fatalf("Failed to copy: %v", err)
		}
		if err := outFile.Sync(); err != nil {
			log.Fatalf("Failed to sync: %v", err)
		}
		log.Printf("Written %d bytes in %v\n", written, time.Since(startTime))

		time.Sleep(*sleepDuration)
	}
}
