# 🤝 Guia de Contribuição - Shantilly TUI Framework

Obrigado pelo seu interesse em contribuir para o Shantilly TUI Framework! Este documento fornece diretrizes e informações para contributors.

## 📋 Índice

- [Código de Conduta](#código-de-conduta)
- [Como Contribuir](#como-contribuir)
- [Configuração do Ambiente](#configuração-do-ambiente)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Padrões de Código](#padrões-de-código)
- [Processo de Desenvolvimento](#processo-de-desenvolvimento)
- [Testes](#testes)
- [Documentação](#documentação)
- [Submissão de Pull Requests](#submissão-de-pull-requests)

## 📜 Código de Conduta

Este projeto adere ao [Código de Conduta do Contributor Covenant](CODE_OF_CONDUCT.md). Ao participar, espera-se que você mantenha este código.

## 🚀 Como Contribuir

Há várias maneiras de contribuir com o projeto:

### 🐛 Reportar Bugs
- Use o [issue tracker](https://github.com/shantilly/tui-framework/issues)
- Forneça informações detalhadas sobre o bug
- Inclua passos para reproduzir
- Especifique ambiente (OS, versão do Go, etc.)

### 💡 Sugerir Funcionalidades
- Abra uma issue com a tag `enhancement`
- Descreva claramente a funcionalidade desejada
- Explique por que seria útil para a comunidade

### 🔧 Contribuir com Código
- Corrigir bugs existentes
- Implementar novas funcionalidades
- Melhorar documentação
- Adicionar testes

## ⚙️ Configuração do Ambiente

### Pré-requisitos

- Go 1.21 ou superior
- Git
- Editor de código (VS Code recomendado)

### Setup Inicial

```bash
# Clone o repositório
git clone https://github.com/shantilly/tui-framework.git
cd shantilly-tui-framework

# Instale dependências
go mod download

# Instale ferramentas de desenvolvimento
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install mvdan.cc/gofumpt@latest
```

### Configuração do Editor

Para VS Code, instale as extensões:
- Go
- YAML
- EditorConfig

## 📁 Estrutura do Projeto

```
shantilly-framework/
├── cmd/                    # Aplicações principais
│   └── layout-manager/     # CLI principal
├── internal/               # Código interno (não importável)
│   ├── components/         # Componentes TUI
│   ├── config/            # Sistema de configuração
│   └── ...
├── docs/                  # Documentação
├── examples/             # Exemplos
├── configs/              # Configurações de exemplo
├── contracts/            # Schemas e contratos
├── specs/               # Especificações
├── .github/             # Workflows do GitHub
└── ...
```

## 📝 Padrões de Código

### Convenções Go

- Siga [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofumpt` para formatação
- Mantenha funções pequenas e focadas
- Use interfaces quando apropriado
- Prefira composição sobre herança

### Nomenclatura

```go
// Pacotes: minúsculos, simples
package components

// Tipos: CamelCase
type LayoutManager struct{}

// Funções: CamelCase
func NewComponent() *Component

// Variáveis e constantes: mixedCase ou PascalCase para exported
var DefaultTheme Theme
const MaxRetries = 3

// Campos privados: mixedCase
type Component struct {
    id       string
    children []Component
}
```

### Estrutura de Arquivos

```go
package components

import (
    // Stdlib
    "fmt"
    
    // Third-party
    "github.com/charmbracelet/bubbletea"
    
    // Internal
    "github.com/shantilly/tui-framework/internal/config"
)

// Type definitions
type Component interface{}

// Factory functions
func NewComponent() Component {
    return &component{}
}

// Methods
func (c *component) Render() string {
    return "content"
}
```

## 🔄 Processo de Desenvolvimento

### Branch Strategy

- `main`: Branch principal, sempre estável
- `develop`: Branch de desenvolvimento
- `feature/descricao`: Novas funcionalidades
- `bugfix/descricao`: Correções de bugs
- `hotfix/descricao`: Correções urgentes

### Workflow

```bash
# 1. Crie uma branch
git checkout -b feature/nova-funcionalidade

# 2. Desenvolva e teste
# ... suas alterações ...

# 3. Commit com mensagens descritivas
git commit -m "feat: adiciona novo componente de slider"

# 4. Push e abra PR
git push origin feature/nova-funcionalidade
```

### Conventional Commits

```
<tipo>(<escopo>): <descrição>

[corpo opcional]

[rodapé opcional]
```

Tipos:
- `feat`: Nova funcionalidade
- `fix`: Correção de bug
- `docs`: Documentação
- `style`: Formatação (não afeta funcionalidade)
- `refactor`: Refatoração de código
- `test`: Adicionar ou modificar testes
- `chore`: Tarefas de manutenção

Exemplos:
```
feat(components): adiciona componente ColorPicker
fix(config): corrige validação de schemas YAML
docs(quickstart): atualiza exemplos de instalação
```

## 🧪 Testes

### Executando Testes

```bash
# Todos os testes
go test ./...

# Testes verbosos
go test -v ./...

# Cobertura
go test -cover ./...

# Testes específicos
go test ./internal/components/...
```

### Escrevendo Testes

```go
package components

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestNewComponent(t *testing.T) {
    component := NewComponent()
    assert.NotNil(t, component)
    assert.Equal(t, "default", component.GetType())
}

func TestComponentValidation(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected bool
    }}{
        {"valid input", "test", true},
        {"invalid input", "", false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Validate(tt.input)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

### Padrões de Teste

- Use table-driven tests
- Teste casos de erro e sucesso
- Mock dependências externas
- Mantenha testes independentes

## 📚 Documentação

### Documentação de Código

```go
// NewComponent creates a new component with default settings.
//
// Example:
//
//     comp := NewComponent()
//     comp.SetType("layout")
//
// Returns a new Component instance.
func NewComponent() Component {
    return &component{}
}
```

### Documentação de Funcionalidades

- Atualize README.md se necessário
- Adicione exemplos em docs/
- Documente breaking changes
- Mantenha CHANGELOG.md atualizado

## 🔍 Qualidade de Código

### Linting

```bash
# Executar linter
golangci-lint run

# Verificar formatação
gofumpt -l .
```

### Checklist de Qualidade

- [ ] Código formatado com `gofumpt`
- [ ] Passa no `golangci-lint`
- [ ] Testes passing com cobertura adequada
- [ ] Documentação atualizada
- [ ] Mensagens de commit seguindo conventional commits

## 📤 Submissão de Pull Requests

### Antes de Submeter

1. **Teste sua funcionalidade**
   ```bash
   go test ./...
   go build ./...
   ```

2. **Verifique a cobertura**
   ```bash
   go test -cover ./...
   ```

3. **Execute linting**
   ```bash
   golangci-lint run
   ```

4. **Teste manualmente**
   - Execute exemplos afetados
   - Teste em diferentes terminais

### Template do PR

```markdown
## 📝 Descrição

Breve descrição das mudanças.

## 🎯 Tipo de Mudança

- [ ] 🐛 Bug fix (non-breaking change)
- [ ] ✨ Nova funcionalidade (non-breaking change)
- [ ] 💥 Breaking change (fix ou feature que causa mudança de comportamento)
- [ ] 📚 Documentação
- [ ] 🔧 Refatoração

## 🧪 Testes

- [ ] Testes unitários adicionados/atualizados
- [ ] Testes manuais realizados
- [ ] Testado em diferentes terminais

## 📋 Checklist

- [ ] Seguiu as convenções de código
- [ ] Código auto-documentado
- [ ] Comentários adicionados para código complexo
- [ ] Documentação atualizada
- [ ] Testes passing
- [ ] Linting passing
```

### Processo de Review

1. **Automated checks** devem passar
2. **Code review** por pelo menos um maintainer
3. **Testes** devem ser executados
4. **Documentação** deve ser revisada
5. **Merge** após aprovação

## 🎓 Recursos para Contribuidores

### Documentação Técnica

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Go Testing](https://golang.org/doc/tutorial/add-a-test)

### Ferramentas

- [golangci-lint](https://golangci-lint.run/)
- [gofumpt](https://mvdan.cc/gofumpt/)
- [go test](https://golang.org/cmd/go/#hdr-Test_packages)

### Comunidade

- [Discord](https://discord.gg/shantilly)
- [GitHub Discussions](https://github.com/shantilly/tui-framework/discussions)
- [Stack Overflow](https://stackoverflow.com/questions/tagged/shantilly)

## 🙏 Reconhecimento

Contribuidores são reconhecidos em:
- README.md do projeto
- Releases notes
- Website do projeto

## ❓ Dúvidas?

Se tiver dúvidas sobre como contribuir:

1. Abra uma [Discussion](https://github.com/shantilly/tui-framework/discussions)
2. Junte-se ao [Discord](https://discord.gg/shantilly)
3. Leia issues similares
4. Entre em contato: contributors@shantilly.dev

---

**Obrigado por contribuir com o Shantilly TUI Framework!** 🎉