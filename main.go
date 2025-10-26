package main

import (
	"flag"
	"io"
	"log"
	"os"
	"time"
)

const (
	defaultNumberOfBytes = 1024 * 1024 * 100 // 100MB
)

func main() {
	var n int
	flag.IntVar(&n, "n", defaultNumberOfBytes, "number of bytes to read")
	outputFileName := flag.String("o", "output.bin", "output file name")
	flag.Parse()

	inFile, err := os.Open("/dev/urandom")
	if err != nil {
		log.Fatalf("Failed to open /dev/urandom: %v", err)
	}
	defer inFile.Close()

	outFile, err := os.Create(*outputFileName)
	if err != nil {
		log.Fatalf("Failed to create %s: %v", *outputFileName, err)
	}
	defer outFile.Close()

	startTime := time.Now()

	written, err := io.CopyN(outFile, inFile, int64(n))
	if err != nil {
		log.Fatalf("Failed to copy: %v", err)
	}
	log.Printf("Written %d bytes in %v\n", written, time.Since(startTime))
}
