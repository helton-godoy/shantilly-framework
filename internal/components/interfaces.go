package components

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Component representa a interface base que todos os componentes devem implementar
// seguindo o princípio de componentes reutilizáveis do Shantilly TUI Framework
type Component interface {
	// Identificação e configuração básica
	ID() string
	Type() string
	Name() string

	// Estado do componente
	Visible() bool
	Disabled() bool
	Focusable() bool

	// Métodos de configuração
	SetVisible(visible bool)
	SetDisabled(disabled bool)
	SetFocusable(focusable bool)

	// Dimensões e posicionamento
	SetDimensions(width, height int)
	Dimensions() (width, height int)

	// Estilo e aparência
	SetStyle(style lipgloss.Style)
	Style() lipgloss.Style

	// Foco e navegação
	Focus() tea.Cmd
	Blur()
	Focused() bool

	// Eventos de teclado
	HandleKey(key tea.KeyMsg) tea.Cmd

	// Renderização
	View() string

	// Modelo Bubble Tea
	Init() tea.Cmd
	Update(tea.Msg) (tea.Cmd, error)

	// Validação
	Validate() error
	ValidationMessage() string

	// Eventos personalizados
	HandleCustomEvent(event string, data interface{}) tea.Cmd
}

// FocusableComponent representa componentes que podem receber foco
type FocusableComponent interface {
	Component

	// Navegação específica de foco
	CanFocus() bool
	FocusNext() tea.Cmd
	FocusPrev() tea.Cmd
}

// ContainerComponent representa componentes que podem conter outros componentes
type ContainerComponent interface {
	Component

	// Gerenciamento de filhos
	AddChild(child Component) error
	RemoveChild(id string) error
	GetChild(id string) Component
	Children() []Component

	// Layout específico
	SetDirection(direction Direction)
	Direction() Direction
	SetSplit(split float64)
	Split() float64
}

// Direction representa a direção do layout
type Direction string

const (
	Horizontal Direction = "horizontal"
	Vertical   Direction = "vertical"
	Grid       Direction = "grid"
	Flex       Direction = "flex"
)

// BaseComponent fornece implementação padrão para métodos comuns da interface Component
type BaseComponent struct {
	id         string
	componentType string
	name       string
	visible    bool
	disabled   bool
	focusable  bool
	focused    bool
	width      int
	height     int
	style      lipgloss.Style
	children   []Component
	direction  Direction
	split      float64
}

// NewBaseComponent cria uma nova instância de BaseComponent
func NewBaseComponent(id, componentType, name string) *BaseComponent {
	return &BaseComponent{
		id:            id,
		componentType: componentType,
		name:          name,
		visible:       true,
		disabled:      false,
		focusable:     false,
		focused:       false,
		width:         0,
		height:        0,
		style:         lipgloss.NewStyle(),
		children:      make([]Component, 0),
		direction:     Vertical,
		split:         50.0,
	}
}

// ID retorna o identificador único do componente
func (c *BaseComponent) ID() string {
	return c.id
}

// Type retorna o tipo do componente
func (c *BaseComponent) Type() string {
	return c.componentType
}

// Name retorna o nome do componente
func (c *BaseComponent) Name() string {
	return c.name
}

// Visible retorna se o componente está visível
func (c *BaseComponent) Visible() bool {
	return c.visible
}

// Disabled retorna se o componente está desabilitado
func (c *BaseComponent) Disabled() bool {
	return c.disabled
}

// Focusable retorna se o componente pode receber foco
func (c *BaseComponent) Focusable() bool {
	return c.focusable
}

// SetVisible define a visibilidade do componente
func (c *BaseComponent) SetVisible(visible bool) {
	c.visible = visible
}

// SetDisabled define se o componente está desabilitado
func (c *BaseComponent) SetDisabled(disabled bool) {
	c.disabled = disabled
}

// SetFocusable define se o componente pode receber foco
func (c *BaseComponent) SetFocusable(focusable bool) {
	c.focusable = focusable
}

// SetDimensions define as dimensões do componente
func (c *BaseComponent) SetDimensions(width, height int) {
	c.width = width
	c.height = height
}

// Dimensions retorna as dimensões atuais do componente
func (c *BaseComponent) Dimensions() (width, height int) {
	return c.width, c.height
}

// SetStyle define o estilo do componente
func (c *BaseComponent) SetStyle(style lipgloss.Style) {
	c.style = style
}

// Style retorna o estilo atual do componente
func (c *BaseComponent) Style() lipgloss.Style {
	return c.style
}

// Focus coloca o foco no componente
func (c *BaseComponent) Focus() tea.Cmd {
	c.focused = true
	return nil
}

// Blur remove o foco do componente
func (c *BaseComponent) Blur() {
	c.focused = false
}

// Focused retorna se o componente está em foco
func (c *BaseComponent) Focused() bool {
	return c.focused
}

// HandleKey trata eventos de teclado (implementação padrão)
func (c *BaseComponent) HandleKey(key tea.KeyMsg) tea.Cmd {
	return nil
}

// Init inicializa o componente (padrão vazio)
func (c *BaseComponent) Init() tea.Cmd {
	return nil
}

// Update atualiza o componente (implementação padrão)
func (c *BaseComponent) Update(msg tea.Msg) (tea.Cmd, error) {
	return nil, nil
}

// Validate valida o componente (implementação padrão)
func (c *BaseComponent) Validate() error {
	return nil
}

// ValidationMessage retorna mensagem de validação (padrão vazio)
func (c *BaseComponent) ValidationMessage() string {
	return ""
}

// HandleCustomEvent trata eventos personalizados (implementação padrão)
func (c *BaseComponent) HandleCustomEvent(event string, data interface{}) tea.Cmd {
	return nil
}

// View retorna a representação visual vazia (deve ser sobrescrito)
func (c *BaseComponent) View() string {
	return ""
}

// Métodos específicos de ContainerComponent

// AddChild adiciona um componente filho
func (c *BaseComponent) AddChild(child Component) error {
	c.children = append(c.children, child)
	return nil
}

// RemoveChild remove um componente filho pelo ID
func (c *BaseComponent) RemoveChild(id string) error {
	for i, child := range c.children {
		if child.ID() == id {
			c.children = append(c.children[:i], c.children[i+1:]...)
			return nil
		}
	}
	return nil
}

// GetChild retorna um componente filho pelo ID
func (c *BaseComponent) GetChild(id string) Component {
	for _, child := range c.children {
		if child.ID() == id {
			return child
		}
	}
	return nil
}

// Children retorna todos os componentes filhos
func (c *BaseComponent) Children() []Component {
	return c.children
}

// SetDirection define a direção do layout
func (c *BaseComponent) SetDirection(direction Direction) {
	c.direction = direction
}

// Direction retorna a direção atual do layout
func (c *BaseComponent) Direction() Direction {
	return c.direction
}

// SetSplit define a proporção de divisão do layout
func (c *BaseComponent) SetSplit(split float64) {
	c.split = split
}

// Split retorna a proporção atual de divisão
func (c *BaseComponent) Split() float64 {
	return c.split
}