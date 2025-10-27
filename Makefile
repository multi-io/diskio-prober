APPNAME=diskio-prober
GITTAG=$(shell git describe --tags --always)
REPO=oklischat

build:
	CGO_ENABLED=0 go build -o diskio-prober main.go

run:
	./diskio-prober

clean:
	rm -f diskio-prober

.PHONY: build run clean

docker-build: go.mod go.sum *.go Dockerfile
	 docker build --platform linux/amd64 -t $(REPO)/$(APPNAME):$(GITTAG) .
	 touch $@

docker-push: docker-build
	docker push $(REPO)/$(APPNAME):$(GITTAG)
	touch $@
