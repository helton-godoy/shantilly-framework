# Componentes do Shantilly TUI Framework

Este diretório contém a implementação dos componentes reutilizáveis seguindo o princípio de componentes reutilizáveis (Princípio III) do Shantilly TUI Framework.

## Visão Geral

Os componentes implementam a interface `Component` definida em `interfaces.go` e seguem o padrão Model-View-Update (MVU) do Bubble Tea para máxima reutilização e consistência.

## Componentes Implementados

### LayoutContainer (`layout-container.go`)

**Descrição**: Componente principal de layout que permite organização espacial de componentes filhos através de containers aninhados.

**Características**:
- ✅ Suporte a layouts horizontais e verticais
- ✅ Containers aninhados ilimitados
- ✅ Gerenciamento automático de foco e navegação
- ✅ Sistema de proporções configurável
- ✅ Espaçamento personalizável entre componentes
- ✅ Conformidade total com padrão Bubble Tea MVU

**Uso Básico**:
```go
// Criar container vertical
container := NewLayoutContainer("meu_container", Vertical)

// Adicionar componentes filhos
container.AddChild(NewTextComponent("texto1", "Olá Mundo"))
container.AddChild(NewTextComponent("texto2", "Segundo texto"))

// Usar com Bubble Tea
type Model struct {
    layout *LayoutContainer
}

func (m Model) View() string {
    return m.layout.View()
}
```

**Configuração Avançada**:
```go
// Configurar proporções e espaçamento
container.SetSplit(70.0)  // 70% para primeiro filho
container.SetGap(2)       // 2 linhas de espaçamento

// Personalizar estilos
container.SetContainerStyle(lipgloss.NewStyle().Padding(1))
container.SetFocusedStyle(lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).
    BorderForeground(lipgloss.Color("#FF06B6")))
```

### TextComponent (`text-component.go`)

**Descrição**: Componente básico de texto com suporte a alinhamento e estilização.

**Características**:
- ✅ Alinhamento: esquerda, centro, direita
- ✅ Estilização personalizada via Lip Gloss
- ✅ Suporte a múltiplas linhas
- ✅ Estados visuais (normal/foco)
- ✅ Validação automática

**Uso**:
```go
texto := NewTextComponent("titulo", "Meu Título")
texto.SetAlign(AlignCenter)
texto.SetTextStyle(lipgloss.NewStyle().
    Foreground(lipgloss.Color("#00FF00")).
    Bold(true))
```

## Interface Component

Todos os componentes implementam a interface `Component`:

```go
type Component interface {
    // Identificação
    ID() string
    Type() string
    Name() string

    // Estado
    Visible() bool
    Disabled() bool
    Focusable() bool

    // Configuração
    SetVisible(bool)
    SetDisabled(bool)
    SetFocusable(bool)

    // Dimensões
    SetDimensions(width, height int)
    Dimensions() (width, height int)

    // Estilo
    SetStyle(lipgloss.Style)
    Style() lipgloss.Style

    // Foco e navegação
    Focus() tea.Cmd
    Blur()
    Focused() bool

    // Eventos
    HandleKey(tea.KeyMsg) tea.Cmd

    // Renderização
    View() string

    // Bubble Tea
    Init() tea.Cmd
    Update(tea.Msg) (tea.Cmd, error)

    // Validação
    Validate() error
    ValidationMessage() string

    // Eventos personalizados
    HandleCustomEvent(event string, data interface{}) tea.Cmd
}
```

## Princípios Seguidos

### Princípio III - Componentes Reutilizáveis
- **CR-001**: ✅ Interface Component implementada com métodos padronizados
- **CR-002**: ✅ Componentes independentes e reutilizáveis
- **CR-003**: ✅ Suporte à configuração declarativa via YAML (preparado)
- **CR-004**: ✅ Foco, validação e integração padronizados
- **CR-005**: ✅ Princípio da composição para interfaces complexas

### Padrão Bubble Tea MVU
- **Model**: Estado interno do componente (`LayoutContainer`, `TextComponent`)
- **View**: Função `View()` retorna string renderizada
- **Update**: Função `Update()` trata mensagens e retorna comandos

## Navegação e Foco

O sistema de foco implementa:
- **Tab/Shift+Tab**: Navegação sequencial entre componentes
- **Enter**: Ativa componente focado
- **Setas**: Navegação direcional em layouts verticais/horizontais
- **Mouse**: Suporte futuro para clique

## Estilos e Temas

Estilos são gerenciados através do Lip Gloss:
- **Container**: Estilo padrão do componente
- **Focused**: Estilo quando em foco
- **Custom**: Estilos personalizados por componente

## Validação

Sistema de validação híbrido:
- **Estrutural**: Validação de propriedades obrigatórias
- **Comportamental**: Validação específica de cada componente
- **Mensagens**: Mensagens contextuais de erro

## Próximos Passos (T013-T026)

Este componente estabelece a base para:

1. **T013**: Gerenciamento avançado de containers aninháveis
2. **T014**: Integração com configuração YAML hierárquica
3. **T015**: Cálculo dinâmico de proporções e redimensionamento
4. **T016**: Sistema avançado de gerenciamento de foco
5. **T017**: Integração completa com componentes filhos via YAML
6. **T018-T026**: Componentes específicos (form, menu, tabs, etc.)

## Exemplos

Consulte `example-usage.go` para exemplos completos de:
- Layouts simples e complexos
- Containers aninhados
- Integração com Bubble Tea
- Navegação e foco
- Estilização avançada

## Testes

Para executar os exemplos:
```bash
go run internal/components/example-usage.go
```

Para testar componentes individualmente:
```bash
go test ./internal/components/...