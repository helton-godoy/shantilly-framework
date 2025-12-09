.PHONY: lint format test test-coverage clean

# Variáveis
GOLANGCI_LINT := $(shell go env GOPATH)/bin/golangci-lint
GOIMPORTS := $(shell go env GOPATH)/bin/goimports
COVERAGE_MIN := 2

# Instalação das ferramentas
install-tools:
	@echo "Instalando ferramentas de qualidade de código..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest

# Verificação e instalação automática das ferramentas
check-tools:
	@echo "Verificando ferramentas..."
	@if [ ! -f "$(GOLANGCI_LINT)" ]; then \
		echo "golangci-lint não encontrado. Instalando..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	@if [ ! -f "$(GOIMPORTS)" ]; then \
		echo "goimports não encontrado. Instalando..."; \
		go install golang.org/x/tools/cmd/goimports@latest; \
	fi

# Formatação do código
format: check-tools
	@echo "Formatando código..."
	find ./cmd -name "*.go" -exec gofmt -w -s {} \;
	find ./cmd -name "*.go" -exec $(GOIMPORTS) -w {} \;

# Lint do código
lint: check-tools
	@echo "Executando linter..."
	@for module in $$(find ./cmd -name "go.mod" -exec dirname {} \;); do \
		echo "Executando linter em $$module..."; \
		cd $$module && $(GOLANGCI_LINT) run; \
		cd $(PWD); \
	done

# Execução dos testes
test:
	@echo "Executando testes..."
	@for module in $$(find ./cmd -name "go.mod" -exec dirname {} \;); do \
		echo "Executando testes em $$module..."; \
		cd $$module && go test -v ./...; \
		cd $(PWD); \
	done

# Cobertura de testes
test-coverage:
	@echo "Executando testes com cobertura..."
	@for module in $$(find ./cmd -name "go.mod" -exec dirname {} \;); do \
		echo "Executando cobertura em $$module..."; \
		cd $$module && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html; \
		cd $(PWD); \
	done
	@echo "Relatório de cobertura gerado: coverage.html"

# Verificação de cobertura mínima
test-coverage-check: test-coverage
	@echo "Verificando cobertura mínima de $(COVERAGE_MIN)%..."
	@for module in $$(find ./cmd -name "go.mod" -exec dirname {} \;); do \
		echo "Verificando cobertura em $$module..."; \
		cd $$module && COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{print substr($$3, 1, length($$3)-1)}'); \
		echo "Cobertura atual: $${COVERAGE}%"; \
		if awk "BEGIN {exit !($${COVERAGE} >= $(COVERAGE_MIN))}"; then \
			echo "✅ Cobertura suficiente ($${COVERAGE}% >= $(COVERAGE_MIN)%)"; \
		else \
			echo "❌ Cobertura insuficiente ($${COVERAGE}% < $(COVERAGE_MIN)%)"; \
			exit 1; \
		fi; \
		cd $(PWD); \
	done

# Limpeza dos arquivos temporários
clean:
	@echo "Limpando arquivos temporários..."
	rm -f coverage.out coverage.html

# Target principal - executa todas as verificações de qualidade
quality: format lint test-coverage-check
	@echo "✅ Todas as verificações de qualidade passaram!"

# Ajuda
help:
	@echo "Comandos disponíveis:"
	@echo "  install-tools       - Instala as ferramentas necessárias"
	@echo "  format              - Formata o código com gofmt e goimports"
	@echo "  lint                - Executa o linter golangci-lint"
	@echo "  test                - Executa os testes"
	@echo "  test-coverage       - Gera relatório de cobertura"
	@echo "  test-coverage-check - Verifica se a cobertura está acima de $(COVERAGE_MIN)%"
	@echo "  clean               - Remove arquivos temporários"
	@echo "  quality             - Executa todas as verificações de qualidade"
	@echo "  help                - Mostra esta mensagem de ajuda"