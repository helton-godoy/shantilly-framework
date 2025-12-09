package components

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ExampleUsage demonstra como usar o LayoutContainer e componentes relacionados
// Este arquivo serve como exemplo e documentação de uso

// CreateSampleLayout cria um layout de exemplo com containers aninhados
func CreateSampleLayout() *LayoutContainer {
	// Cria o container principal (vertical)
	mainContainer := NewLayoutContainer("main_layout", Vertical)

	// Cria um container horizontal para o cabeçalho
	headerContainer := NewLayoutContainer("header", Horizontal)
	headerContainer.SetGap(2)

	// Adiciona componentes de texto ao cabeçalho
	titleText := NewTextComponent("title", "Shantilly TUI Framework")
	titleText.SetAlign(AlignCenter)
	titleText.SetTextStyle(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00FF00")).
		Bold(true))

	versionText := NewTextComponent("version", "v1.0.0")
	versionText.SetAlign(AlignRight)
	versionText.SetTextStyle(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888")))

	// Adiciona componentes ao cabeçalho
	headerContainer.AddChild(titleText)
	headerContainer.AddChild(versionText)

	// Cria área de conteúdo principal
	contentContainer := NewLayoutContainer("content", Horizontal)
	contentContainer.SetGap(1)

	// Adiciona componentes ao conteúdo
	leftPanel := NewTextComponent("left_panel", "Painel Esquerdo\n\nConteúdo do lado esquerdo\ncom múltiplas linhas")
	leftPanel.SetTextStyle(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(1))

	rightPanel := NewTextComponent("right_panel", "Painel Direito\n\nConteúdo do lado direito\ncom diferentes informações")
	rightPanel.SetTextStyle(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFF00")).
		Padding(1))

	contentContainer.AddChild(leftPanel)
	contentContainer.AddChild(rightPanel)

	// Cria rodapé
	footer := NewTextComponent("footer", "Use Tab para navegar • Enter para interagir • Ctrl+C para sair")
	footer.SetAlign(AlignCenter)
	footer.SetTextStyle(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888")).
		Italic(true))

	// Adiciona todas as seções ao container principal
	mainContainer.AddChild(headerContainer)
	mainContainer.AddChild(contentContainer)
	mainContainer.AddChild(footer)

	return mainContainer
}

// CreateNestedLayout demonstra layouts aninhados complexos
func CreateNestedLayout() *LayoutContainer {
	// Container raiz
	root := NewLayoutContainer("root", Vertical)

	// Primeiro nível - duas colunas
	columns := NewLayoutContainer("columns", Horizontal)

	// Coluna esquerda com layout vertical aninhado
	leftColumn := NewLayoutContainer("left_column", Vertical)
	leftColumn.AddChild(NewTextComponent("left_title", "Seção A"))
	leftColumn.AddChild(NewTextComponent("left_content", "Conteúdo A1"))
	leftColumn.AddChild(NewTextComponent("left_content2", "Conteúdo A2"))

	// Coluna direita com layout vertical aninhado
	rightColumn := NewLayoutContainer("right_column", Vertical)
	rightColumn.AddChild(NewTextComponent("right_title", "Seção B"))
	rightColumn.AddChild(NewTextComponent("right_content", "Conteúdo B1"))

	// Adiciona sub-container na coluna direita
	rightSubContainer := NewLayoutContainer("right_sub", Horizontal)
	rightSubContainer.AddChild(NewTextComponent("sub_b1", "B2.1"))
	rightSubContainer.AddChild(NewTextComponent("sub_b2", "B2.2"))

	rightColumn.AddChild(rightSubContainer)

	// Monta as colunas
	columns.AddChild(leftColumn)
	columns.AddChild(rightColumn)

	// Adiciona ao container raiz
	root.AddChild(columns)

	return root
}

// SampleModel demonstra como integrar com Bubble Tea
type SampleModel struct {
	layout *LayoutContainer
}

func NewSampleModel() *SampleModel {
	return &SampleModel{
		layout: CreateSampleLayout(),
	}
}

func (m *SampleModel) Init() tea.Cmd {
	return m.layout.Init()
}

func (m *SampleModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.layout.SetDimensions(msg.Width, msg.Height)
	}

	var cmd tea.Cmd
	var err error

	cmd, err = m.layout.Update(msg)
	if err != nil {
		return m, tea.Quit
	}

	return m, cmd
}

func (m *SampleModel) View() string {
	return m.layout.View()
}

// RunExample executa o exemplo (para ser usado em testes ou demonstrações)
func RunExample() error {
	model := NewSampleModel()

	p := tea.NewProgram(model)
	return p.Start()
}

// PrintLayoutInfo imprime informações sobre o layout para debug
func PrintLayoutInfo(layout *LayoutContainer, indent int) {
	indentStr := strings.Repeat("  ", indent)
	fmt.Printf("%sLayout: %s (%s) - %d filhos\n",
		indentStr, layout.ID(), layout.Direction(), len(layout.Children()))

	for _, child := range layout.Children() {
		if container, ok := child.(*LayoutContainer); ok {
			PrintLayoutInfo(container, indent+1)
		} else {
			fmt.Printf("%s  Component: %s (%s)\n",
				indentStr, child.ID(), child.Type())
		}
	}
}