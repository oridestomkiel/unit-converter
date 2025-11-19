.PHONY: help build run test clean docker-build docker-run dev install

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Instala as dependências do Go
	go mod download
	go mod tidy

build: ## Compila a aplicação
	go build -o bin/unit-converter main.go

run: ## Executa a aplicação
	go run main.go

dev: ## Executa em modo desenvolvimento com hot reload (requer air)
	@which air > /dev/null || (echo "Instalando air..." && go install github.com/cosmtrek/air@latest)
	air

test: ## Executa os testes
	go test -v ./...

test-coverage: ## Executa os testes com cobertura
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

fmt: ## Formata o código
	go fmt ./...

vet: ## Analisa o código para problemas potenciais
	go vet ./...

lint: ## Executa o linter (requer golangci-lint)
	@which golangci-lint > /dev/null || (echo "Instale golangci-lint: https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run

clean: ## Remove arquivos compilados
	rm -rf bin/
	rm -f coverage.out coverage.html

docker-build: ## Constrói a imagem Docker
	docker build -t unit-converter:latest .

docker-run: ## Executa o container Docker
	docker run -p 8080:8080 --env-file .env unit-converter:latest

docker-compose-up: ## Inicia com docker-compose
	docker-compose up -d

docker-compose-down: ## Para o docker-compose
	docker-compose down

docker-compose-logs: ## Mostra os logs do docker-compose
	docker-compose logs -f

all: clean install test build ## Executa clean, install, test e build
