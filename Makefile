# Nome do executável
APP_NAME=server.exe

# Diretório principal
MAIN_PATH=./cmd/api

.PHONY: build run test vet tidy clean

# Compilar
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)
	@cls

run:
	go run cmd/api/main.go
	@cls

# Executar
r:
	powershell ./bin/$(APP_NAME)
	@cls

# Compilar e Executar
br:
	make build
	make r
	@cls

# Testar
test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

# Limpar
clean:
	powershell if ( Test-Path bin/'$(APP_NAME)' ) { Remove-Item -Force bin/'$(APP_NAME)' }