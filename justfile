appname := "diskio-prober"
git-tag := `git describe --tags --always`
repo := "oklischat"

docker := require("docker")

build:
	go build -o "{{appname}}"

run: build
	./"{{appname}}"

clean:
	rm -f "{{appname}}"

docker-build:
	docker build --platform linux/amd64 -t "{{repo}}/{{appname}}:{{git-tag}}" .

docker-push: docker-build
	docker push "{{repo}}/{{appname}}:{{git-tag}}"
