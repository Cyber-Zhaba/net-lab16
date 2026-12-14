.PHONY: tidy build linux clean

# Локальная сборка (в bin/).
build: tidy
	mkdir -p bin
	go build -o bin/wallet     ./wallet
	go build -o bin/attacker   ./attacker
	go build -o bin/webserver  ./webserver

# Сборка под VDS (linux/amd64) в bin/linux/.
# CGO_ENABLED=0 — статический бинарник без завязки на версию glibc сервера.
linux: tidy
	mkdir -p bin/linux
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/linux/wallet    ./wallet
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/linux/attacker  ./attacker
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/linux/webserver ./webserver

tidy:
	go mod tidy

clean:
	rm -rf bin
