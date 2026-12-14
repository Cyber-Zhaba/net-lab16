.PHONY: tidy build linux clean

# Локальная сборка (в bin/).
build: tidy
	mkdir -p bin
	go build -o bin/wallet     ./wallet
	go build -o bin/attacker   ./attacker
	go build -o bin/webserver  ./webserver

# Сборка под VDS (linux/amd64) в bin/linux/.
linux: tidy
	mkdir -p bin/linux
	GOOS=linux GOARCH=amd64 go build -o bin/linux/wallet    ./wallet
	GOOS=linux GOARCH=amd64 go build -o bin/linux/attacker  ./attacker
	GOOS=linux GOARCH=amd64 go build -o bin/linux/webserver ./webserver

tidy:
	go mod tidy

clean:
	rm -rf bin
