build:
	go build -o diskio-prober main.go

run:
	./diskio-prober

clean:
	rm -f diskio-prober

.PHONY: build run clean