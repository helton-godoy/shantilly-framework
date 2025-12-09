package components

import (
	"fmt"
	"shantilly/internal/config"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TextComponent implementa um componente de texto reutilizável
type TextComponent struct {
	*BaseComponent

	// Conteúdo do texto
	text  string
	align TextAlign

	// Estilos
	textStyle lipgloss.Style
}

// TextAlign representa alinhamento de texto
type TextAlign string

const (
	AlignLeft   TextAlign = "left"
	AlignCenter TextAlign = "center"
	AlignRight  TextAlign = "right"
)

// NewTextComponent cria uma nova instância de TextComponent
func NewTextComponent(id, text string) *TextComponent {
	base := NewBaseComponent(id, "text", "text_component")
	base.SetFocusable(true)

	component := &TextComponent{
		BaseComponent: base,
		text:          text,
		align:         AlignLeft,
		textStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")),
	}

	return component
}

// Init implementa a interface Component
func (t *TextComponent) Init() tea.Cmd {
	return nil
}

// Update implementa a interface Component
func (t *TextComponent) Update(msg tea.Msg) (tea.Cmd, error) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		t.SetDimensions(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// Pode ser usado para interações futuras
			return nil, nil
		}
	}

	return nil, nil
}

// View implementa a interface Component
func (t *TextComponent) View() string {
	if !t.Visible() {
		return ""
	}

	// Aplica alinhamento
	var alignedText string
	switch t.align {
	case AlignCenter:
		alignedText = t.centerText(t.text)
	case AlignRight:
		alignedText = t.rightAlignText(t.text)
	default:
		alignedText = t.text
	}

	// Aplica estilo baseado no estado
	if t.Focused() {
		return t.textStyle.Copy().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF06B6")).
			Padding(0, 1).
			Render(alignedText)
	}

	return t.textStyle.Render(alignedText)
}

// HandleKey implementa tratamento de teclado
func (t *TextComponent) HandleKey(key tea.KeyMsg) tea.Cmd {
	// Pode ser expandido para interações específicas
	return nil
}

// Métodos específicos do componente de texto

// SetText define o conteúdo do texto
func (t *TextComponent) SetText(text string) {
	t.text = text
}

// GetText retorna o conteúdo atual do texto
func (t *TextComponent) GetText() string {
	return t.text
}

// SetAlign define o alinhamento do texto
func (t *TextComponent) SetAlign(align TextAlign) {
	t.align = align
}

// GetAlign retorna o alinhamento atual
func (t *TextComponent) GetAlign() TextAlign {
	return t.align
}

// SetTextStyle define o estilo do texto
func (t *TextComponent) SetTextStyle(style lipgloss.Style) {
	t.textStyle = style
}

// GetTextStyle retorna o estilo atual do texto
func (t *TextComponent) GetTextStyle() lipgloss.Style {
	return t.textStyle
}

// Validate implementa validação
func (t *TextComponent) Validate() error {
	if t.id == "" {
		return fmt.Errorf("text component deve ter um ID válido")
	}
	return nil
}

// Métodos auxiliares para alinhamento

func (t *TextComponent) centerText(text string) string {
	width, _ := t.Dimensions()
	if width <= 0 {
		return text
	}

	lines := strings.Split(text, "\n")
	var centeredLines []string

	for _, line := range lines {
		padding := (width - len(line)) / 2
		if padding > 0 {
			centeredLines = append(centeredLines, strings.Repeat(" ", padding)+line)
		} else {
			centeredLines = append(centeredLines, line)
		}
	}

	return strings.Join(centeredLines, "\n")
}

func (t *TextComponent) rightAlignText(text string) string {
	width, _ := t.Dimensions()
	if width <= 0 {
		return text
	}

	lines := strings.Split(text, "\n")
	var alignedLines []string

	for _, line := range lines {
		padding := width - len(line)
		if padding > 0 {
			alignedLines = append(alignedLines, strings.Repeat(" ", padding)+line)
		} else {
			alignedLines = append(alignedLines, line)
		}
	}

	return strings.Join(alignedLines, "\n")
}

// NewTextComponentFromConfig cria um TextComponent a partir de configuração YAML
func NewTextComponentFromConfig(componentConfig *config.Component) (*TextComponent, error) {
	if componentConfig.Type != "text" {
		return nil, fmt.Errorf("tipo de componente inválido: esperado 'text', recebido '%s'", componentConfig.Type)
	}

	// Cria o componente básico
	text := componentConfig.Content
	if text == "" {
		text = componentConfig.Label
	}
	if text == "" {
		text = "Texto vazio"
	}

	component := NewTextComponent(componentConfig.ID, text)

	// Aplica configurações básicas
	if componentConfig.Name != "" {
		component.name = componentConfig.Name
	}

	if componentConfig.Visible != nil {
		component.SetVisible(*componentConfig.Visible)
	}

	if componentConfig.Disabled != nil {
		component.SetDisabled(*componentConfig.Disabled)
	}

	if componentConfig.Focusable != nil {
		component.SetFocusable(*componentConfig.Focusable)
	}

	// Aplica alinhamento
	if componentConfig.Style != nil {
		if align, ok := componentConfig.Style["align"].(string); ok {
			switch align {
			case "left":
				component.SetAlign(AlignLeft)
			case "center":
				component.SetAlign(AlignCenter)
			case "right":
				component.SetAlign(AlignRight)
			}
		}
	}

	// Aplica dimensões
	if componentConfig.Dimensions != nil {
		if width, ok := componentConfig.Dimensions["width"].(int); ok {
			if height, ok := componentConfig.Dimensions["height"].(int); ok {
				component.SetDimensions(width, height)
			}
		}
	}

	// Aplica estilo visual
	if componentConfig.Style != nil {
		style := lipgloss.NewStyle()

		// Cor do texto
		if fg, ok := componentConfig.Style["foreground"].(string); ok {
			style = style.Foreground(lipgloss.Color(fg))
		}

		if bg, ok := componentConfig.Style["background"].(string); ok {
			style = style.Background(lipgloss.Color(bg))
		}

		// Estilos de texto
		if bold, ok := componentConfig.Style["bold"].(bool); ok && bold {
			style = style.Bold(true)
		}

		if italic, ok := componentConfig.Style["italic"].(bool); ok && italic {
			style = style.Italic(true)
		}

		if underline, ok := componentConfig.Style["underline"].(bool); ok && underline {
			style = style.Underline(true)
		}

		component.SetTextStyle(style)
	}

	return component, nil
}