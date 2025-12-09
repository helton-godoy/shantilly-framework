# 📚 Documentação Técnica - Shantilly Layout Manager

**Versão**: 1.0.0
**Data**: 2025-12-09
**Status**: Documentação Completa

---

## 📋 Índice

1. [Visão Geral](#visão-geral)
2. [Arquitetura do Sistema](#arquitetura-do-sistema)
3. [Funcionalidades Principais](#funcionalidades-principais)
4. [Estrutura do Projeto](#estrutura-do-projeto)
5. [Requisitos e Dependências](#requisitos-e-dependências)
6. [Componentes Principais](#componentes-principais)
7. [Configuração e Implantação](#configuração-e-implantação)
8. [Fluxos de Trabalho](#fluxos-de-trabalho)
9. [API e Interfaces](#api-e-interfaces)
10. [Testes e Qualidade](#testes-e-qualidade)
11. [Manutenção e Operação](#manutenção-e-operação)
12. [Troubleshooting](#troubleshooting)
13. [Referências](#referências)

---

## 🎯 Visão Geral

O **Shantilly Layout Manager** é um framework avançado para construção de interfaces de terminal (TUI) em Go, utilizando o paradigma de layout declarativo com suporte a configuração YAML. O framework foi projetado para facilitar a criação de aplicações complexas de terminal com layouts flexíveis, componentes reutilizáveis e gerenciamento de estado eficiente.

### Objetivos Principais

- **Declaratividade**: Configuração baseada em YAML para layouts complexos
- **Flexibilidade**: Suporte a layouts aninhados e responsivos
- **Performance**: Otimizado para aplicações de terminal com baixo consumo de recursos
- **Extensibilidade**: Arquitetura modular para fácil extensão
- **Portabilidade**: Compatível com diferentes sistemas operacionais e terminais

### Casos de Uso

- **Ferramentas de administração de sistemas**
- **Interfaces de configuração complexa**
- **Dashboards de monitoramento**
- **Assistentes de instalação**
- **Aplicações de gerenciamento de infraestrutura**

---

## 🏗️ Arquitetura do Sistema

### Visão Geral da Arquitetura

```
┌───────────────────────────────────────────────────────────────────────────────┐
│                                                                               │
│   ┌───────────────────────────────────────────────────────────────────────┐   │
│   │                        Shantilly Layout Manager                      │   │
│   │                                                                       │   │
│   │   ┌─────────────┐    ┌─────────────┐    ┌───────────────────────────┐   │   │
│   │   │  Config     │    │  Components │    │  Layout Containers       │   │   │
│   │   │  Manager    │    │  Registry   │    │  (Nested Hierarchy)      │   │   │
│   │   └─────────────┘    └─────────────┘    └───────────────────────────┘   │   │
│   │                                                                       │   │
│   │   ┌─────────────┐    ┌─────────────┐    ┌───────────────────────────┐   │   │
│   │   │  Event      │    │  State      │    │  Rendering Engine        │   │   │
│   │   │  System     │    │  Manager    │    │  (Bubble Tea Integration)│   │   │
│   │   └─────────────┘    └─────────────┘    └───────────────────────────┘   │   │
│   │                                                                       │   │
│   └───────────────────────────────────────────────────────────────────────┘   │
│                                                                               │
│   ┌───────────────────────────────────────────────────────────────────────┐   │
│   │                        External Interfaces                         │   │
│   │                                                                       │   │
│   │   ┌─────────────┐    ┌─────────────┐    ┌───────────────────────────┐   │   │
│   │   │  YAML       │    │  JSON       │    │  Terminal I/O            │   │   │
│   │   │  Parser     │    │  Schema     │    │  (Bubble Tea)            │   │   │
│   │   └─────────────┘    └─────────────┘    └───────────────────────────┘   │   │
│   │                                                                       │   │
│   └───────────────────────────────────────────────────────────────────────┘   │
│                                                                               │
└───────────────────────────────────────────────────────────────────────────────┘
```

### Camadas da Arquitetura

1. **Camada de Configuração**
   - Parsing de YAML
   - Validação de schema
   - Gerenciamento de configurações

2. **Camada de Componentes**
   - Registro de componentes
   - Ciclo de vida de componentes
   - Comunicação entre componentes

3. **Camada de Layout**
   - Gerenciamento de containers
   - Layouts aninhados
   - Cálculo de dimensões

4. **Camada de Eventos**
   - Sistema de eventos
   - Propagação de eventos
   - Manipulação de eventos

5. **Camada de Estado**
   - Gerenciamento de estado
   - Persistência de estado
   - Sincronização de estado

6. **Camada de Renderização**
   - Integração com Bubble Tea
   - Renderização de componentes
   - Atualização de interface

### Fluxo de Dados

```
Configuração YAML → Parser → Validação → Config Manager → Layout Engine → Rendering → Terminal
```

---

## ✨ Funcionalidades Principais

### 1. Sistema de Layout Declarativo

- **Configuração YAML**: Definição completa de layouts em YAML
- **Layouts Aninhados**: Suporte a hierarquia complexa de containers
- **Layouts Flexíveis**: Horizontal, vertical e grid
- **Proporções Dinâmicas**: Distribuição de espaço baseada em proporções

### 2. Componentes Reutilizáveis

- **Biblioteca de Componentes**: Text, Input, Button, List, Table, etc.
- **Componentes Customizados**: Suporte a componentes personalizados
- **Estilização Avançada**: Integração com Lip Gloss para estilos
- **Gerenciamento de Estado**: Estado local e global

### 3. Sistema de Eventos

- **Eventos de Teclado**: Suporte completo a atalhos e navegação
- **Eventos de Mouse**: Suporte a interações com mouse
- **Eventos Customizados**: Definição de eventos personalizados
- **Propagação de Eventos**: Sistema de eventos hierárquico

### 4. Gerenciamento de Estado

- **Estado Local**: Gerenciamento de estado por componente
- **Estado Global**: Gerenciamento de estado da aplicação
- **Persistência**: Salvar e restaurar estado
- **Sincronização**: Sincronização entre componentes

### 5. Validação e Segurança

- **Validação de Configuração**: Validação baseada em schema JSON
- **Validação de Dados**: Validação de entrada de dados
- **Segurança de Tipos**: Tipagem forte em Go
- **Tratamento de Erros**: Sistema robusto de tratamento de erros

### 6. Performance e Otimização

- **Renderização Eficiente**: Otimização de renderização
- **Gerenciamento de Memória**: Controle de alocação de memória
- **Cache de Layouts**: Cache de cálculos de layout
- **Pooling de Objetos**: Reutilização de objetos

---

## 📁 Estrutura do Projeto

```
shantilly/
├── cmd/layout-manager/           # Ponto de entrada, comandos CLI
│   ├── main.go                  # Aplicação principal
│   ├── main_test.go            # Testes da aplicação
│   ├── go.mod                  # Dependências do módulo
│   └── coverage.html           # Relatório de cobertura
├── internal/
│   ├── components/             # Widgets de UI reutilizáveis
│   │   ├── interfaces.go       # Interface Component
│   │   ├── layout-container.go # Container principal de layout
│   │   ├── text-component.go   # Componente de texto
│   │   ├── example-usage.go    # Exemplos de uso
│   │   └── README.md          # Documentação dos componentes
│   └── config/                # Parsing de configuração YAML
│       ├── layout-manager.go   # Lógica de configuração
│       ├── config_test.go     # Testes de configuração
│       ├── example-config.yaml # Exemplo de configuração
│       └── README.md          # Guia do usuário
├── contracts/
│   └── config.schema.json      # Schema de validação
├── configs/
│   └── layout-manager.yaml     # Configuração declarativa
├── specs/
│   ├── 001-especificação-funcional-aprimorada/
│   │   └── spec.md
│   ├── 002-especificação-funcional-aprimorada/
│   │   └── spec.md
│   └── 003-especificação-funcional-aprimorada/
│       └── spec.md
├── docs/
│   ├── DOCUMENTACAO_TECNICA.md
│   ├── GUIA_DEPLOYMENT_OPERACOES.md
│   ├── GUIA_PRATICO_USO.md
│   └── INDICE_DOCUMENTACAO.md
├── examples/
│   └── quickstart-config.yaml
├── go.mod
├── go.sum
├── README.md
└── Makefile
```

### Descrição dos Diretórios

- **cmd/**: Ponto de entrada da aplicação e comandos CLI
- **internal/**: Código interno do framework (componentes e configuração)
- **contracts/**: Schemas de validação e contratos de API
- **configs/**: Arquivos de configuração de exemplo
- **specs/**: Especificações funcionais e técnicas
- **docs/**: Documentação completa do projeto
- **examples/**: Exemplos de uso e configuração

---

## 📋 Requisitos e Dependências

### Requisitos do Sistema

- **Go 1.21+**: Versão mínima do Go
- **Terminal ANSI**: Suporte a cores e formatação
- **Sistema Operacional**: Linux, macOS, Windows (WSL)

### Dependências Externas

- **Bubble Tea**: Framework TUI
- **Lip Gloss**: Estilização de componentes
- **go-yaml**: Parsing de YAML
- **gojsonschema**: Validação de schemas

### Dependências de Desenvolvimento

- **golangci-lint**: Linter para Go
- **mockgen**: Geração de mocks
- **testify**: Framework de testes
- **trunk**: Ferramenta de qualidade de código

---

## 🧩 Componentes Principais

### 1. Layout Container

**Arquivo**: `internal/components/layout-container.go`

```go
type LayoutContainer struct {
    *BaseComponent
    direction Direction
    split     float64
    gap       int
    focusIndex int
    children   []Component
    containerStyle lipgloss.Style
    focusedStyle   lipgloss.Style

    // Controle avançado
    maxDepth           int
    currentDepth       int
    parentContainer    *LayoutContainer
    nestedContainers   []*LayoutContainer

    // Configurações responsivas
    proportions        []float64
    minDimensions      map[string]int
    responsive         bool

    // Controle de foco avançado
    focusPath          []string
    focusHistory       []string
    focusStack         []Component
}
```

**Funcionalidades**:
- Gerenciamento de layouts aninhados
- Controle de foco avançado
- Layouts responsivos
- Distribuição de espaço dinâmica

### 2. Sistema de Configuração

**Arquivo**: `internal/config/layout-manager.go`

```go
type Config struct {
    Metadata struct {
        Version     string `yaml:"version" json:"version"`
        Name        string `yaml:"name" json:"name"`
        Description string `yaml:"description" json:"description"`
    } `yaml:"metadata" json:"metadata"`

    Globals struct {
        Theme struct {
            Name      string `yaml:"name" json:"name"`
            Primary   string `yaml:"primary" json:"primary"`
            Background string `yaml:"background" json:"background"`
            Foreground string `yaml:"foreground" json:"foreground"`
        } `yaml:"theme" json:"theme"`

        Quality struct {
            TestCoverage      int    `yaml:"test_coverage" json:"test_coverage"`
            ErrorHandling     string `yaml:"error_handling" json:"error_handling"`
            PerformanceMonitoring bool `yaml:"performance_monitoring" json:"performance_monitoring"`
            SecurityScan      bool   `yaml:"security_scan" json:"security_scan"`
        } `yaml:"quality" json:"quality"`
    } `yaml:"globals" json:"globals"`

    Components []Component `yaml:"components" json:"components"`
}
```

**Funcionalidades**:
- Parsing de configuração YAML
- Validação de schema
- Gerenciamento de temas
- Configurações globais

### 3. Interface de Componentes

**Arquivo**: `internal/components/interfaces.go`

```go
type Component interface {
    ID() string
    Type() string
    Init() tea.Cmd
    Update(msg tea.Msg) (tea.Model, tea.Cmd)
    View() string
    Focus()
    Blur()
    IsFocused() bool
    SetParent(parent Component)
    GetParent() Component
    AddChild(child Component)
    RemoveChild(child Component)
    GetChildren() []Component
    SetStyle(style lipgloss.Style)
    GetStyle() lipgloss.Style
    SetData(data interface{})
    GetData() interface{}
    Validate() error
    GetValidationErrors() []error
    SetValidationErrors(errors []error)
    ClearValidationErrors()
}
```

**Funcionalidades**:
- Interface comum para todos os componentes
- Ciclo de vida de componentes
- Gerenciamento de estilo
- Validação de dados

---

## ⚙️ Configuração e Implantação

### Estrutura de Configuração

```yaml
metadata:
  version: "1.0.0"
  name: "Aplicação TUI"
  description: "Descrição detalhada"

globals:
  theme:
    name: "moderno"
    primary: "#4A90E2"
    background: "#1C1C1E"

  navigation:
    tab_navigation: true
    wrap_around: true

components:
  - id: "layout_principal"
    type: "layout"
    direction: "horizontal"
    children:
      - id: "painel_esquerdo"
        type: "form"
        # configurações...
      - id: "painel_direito"
        type: "menu"
        # configurações...
```

### Processo de Implantação

1. **Configuração do Ambiente**
   - Instalar dependências
   - Configurar variáveis de ambiente
   - Preparar arquivos de configuração

2. **Build da Aplicação**
   - Compilar código Go
   - Gerar binários
   - Criar pacotes de distribuição

3. **Deployment**
   - Estratégias de deployment (Blue-Green, Rolling, Canary)
   - Configuração de ambientes
   - Monitoramento e observabilidade

4. **Manutenção**
   - Atualizações de versão
   - Backup e recovery
   - Troubleshooting

---

## 🔄 Fluxos de Trabalho

### Fluxo de Desenvolvimento

```
1. Definir requisitos → 2. Criar especificação → 3. Implementar componentes →
4. Configurar layouts → 5. Testar funcionalidade → 6. Validar configuração →
7. Documentar código → 8. Revisar qualidade → 9. Integrar com CI/CD →
10. Deploy para produção
```

### Fluxo de Configuração

```
1. Criar arquivo YAML → 2. Definir estrutura → 3. Configurar componentes →
4. Definir estilos → 5. Configurar eventos → 6. Validar schema →
7. Testar configuração → 8. Aplicar em produção
```

---

## 🔌 API e Interfaces

### API de Componentes

```go
// Criar novo componente
func NewComponent(id, componentType string) Component

// Adicionar componente filho
func (c *BaseComponent) AddChild(child Component)

// Remover componente filho
func (c *BaseComponent) RemoveChild(child Component)

// Definir estilo
func (c *BaseComponent) SetStyle(style lipgloss.Style)

// Obter estilo
func (c *BaseComponent) GetStyle() lipgloss.Style

// Validar componente
func (c *BaseComponent) Validate() error
```

### API de Layout

```go
// Criar novo layout
func NewLayout(id, direction string) *LayoutContainer

// Adicionar componente ao layout
func (l *LayoutContainer) AddComponent(component Component)

// Remover componente do layout
func (l *LayoutContainer) RemoveComponent(component Component)

// Calcular dimensões
func (l *LayoutContainer) CalculateDimensions(width, height int)

// Renderizar layout
func (l *LayoutContainer) Render() string
```

---

## 🧪 Testes e Qualidade

### Estratégia de Testes

- **Testes Unitários**: Testes de componentes individuais
- **Testes de Integração**: Testes de interação entre componentes
- **Testes de Configuração**: Validação de arquivos YAML
- **Testes de Performance**: Benchmarks de renderização
- **Testes de Usabilidade**: Validação de UX

### Ferramentas de Qualidade

- **golangci-lint**: Análise estática de código
- **testify**: Framework de testes
- **mockgen**: Geração de mocks
- **trunk**: Ferramenta de qualidade de código

### Métricas de Qualidade

- **Cobertura de testes**: 85%+
- **Complexidade ciclomática**: < 10
- **Tamanho de funções**: < 50 linhas
- **Documentação**: 100% de funções documentadas

---

## 🔧 Manutenção e Operação

### Manutenção Preventiva

- **Atualizações regulares**: Manter dependências atualizadas
- **Monitoramento contínuo**: Verificar performance e erros
- **Backup automático**: Configurações e dados
- **Testes de regressão**: Antes de atualizações

### Operações em Produção

- **Monitoramento**: Métricas de performance
- **Logging**: Logs estruturados
- **Alertas**: Notificações de problemas
- **Recovery**: Procedimentos de recuperação

---

## ❓ Troubleshooting

### Problemas Comuns

1. **Configuração inválida**: Verificar schema YAML
2. **Erros de renderização**: Validar dimensões de componentes
3. **Problemas de foco**: Verificar hierarquia de componentes
4. **Performance lenta**: Otimizar cálculos de layout

### Soluções

- **Verificar logs**: Logs detalhados de erros
- **Validar configuração**: Usar ferramenta de validação
- **Testar componentes**: Isolar componentes problemáticos
- **Consultar documentação**: Guia de troubleshooting

---

## 📚 Referências

### Documentação Relacionada

- [Bubble Tea Documentation](https://github.com/charmbracelet/bubbletea)
- [Lip Gloss Documentation](https://github.com/charmbracelet/lipgloss)
- [Go Documentation](https://golang.org/doc/)
- [YAML Specification](https://yaml.org/spec/)

### Padrões e Boas Práticas

- [The Elm Architecture](https://guide.elm-lang.org/architecture/)
- [JSON Schema Specification](https://json-schema.org/specification)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

---

**Última Atualização**: 2025-12-09
**Versão do Documento**: 1.0.0
**Status**: Documentação Completa e Atualizada

---

*Esta documentação técnica fornece uma visão completa do Shantilly Layout Manager, incluindo arquitetura, componentes, APIs e melhores práticas para desenvolvimento e implantação.*