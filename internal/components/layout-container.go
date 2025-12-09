package components

import (
	"fmt"
	"shantilly/internal/config"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// LayoutContainer implementa um componente de layout reutilizável
// seguindo o princípio de componentes reutilizáveis do Shantilly TUI Framework
type LayoutContainer struct {
	*BaseComponent

	// Propriedades específicas do layout
	direction Direction
	split     float64
	gap       int

	// Estado do componente
	focusIndex int
	children   []Component

	// Estilos
	containerStyle lipgloss.Style
	focusedStyle   lipgloss.Style

	// Controle avançado de containers aninhados
	maxDepth           int
	currentDepth       int
	parentContainer    *LayoutContainer
	nestedContainers   []*LayoutContainer

	// Configurações de layout responsivo
	proportions        []float64
	minDimensions      map[string]int
	responsive         bool

	// Controle de foco avançado
	focusPath          []string
	focusHistory       []string
	focusStack         []Component
}

// NewLayoutContainer cria uma nova instância de LayoutContainer
func NewLayoutContainer(id string, direction Direction) *LayoutContainer {
	base := NewBaseComponent(id, "layout", "layout_container")
	base.SetFocusable(true)

	container := &LayoutContainer{
		BaseComponent:    base,
		direction:        direction,
		split:            50.0,
		gap:              1,
		focusIndex:       0,
		children:         make([]Component, 0),
		containerStyle:   lipgloss.NewStyle().Padding(1),
		focusedStyle:     lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#FF06B6")),
		maxDepth:         100, // Profundidade máxima padrão
		currentDepth:     0,
		parentContainer:  nil,
		nestedContainers: make([]*LayoutContainer, 0),
		proportions:      make([]float64, 0),
		minDimensions:    make(map[string]int),
		responsive:       true,
		focusPath:        make([]string, 0),
		focusHistory:     make([]string, 0),
		focusStack:       make([]Component, 0),
	}

	return container
}

// Init implementa a interface Component para inicialização do Bubble Tea
func (l *LayoutContainer) Init() tea.Cmd {
	var cmds []tea.Cmd

	// Inicializa todos os componentes filhos
	for _, child := range l.children {
		if cmd := child.Init(); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...)
}

// Update implementa a interface Component para atualização do Bubble Tea
func (l *LayoutContainer) Update(msg tea.Msg) (tea.Cmd, error) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Atualiza dimensões quando a janela é redimensionada
		l.SetDimensions(msg.Width, msg.Height)
		l.updateChildrenDimensions()

	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "enter", "up", "down":
			return l.handleNavigation(msg)
		}
	}

	// Atualiza componentes filhos
	for _, child := range l.children {
		if cmd, err := child.Update(msg); err != nil {
			return nil, err
		} else if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...), nil
}

// View implementa a interface Component para renderização
func (l *LayoutContainer) View() string {
	if !l.Visible() {
		return ""
	}

	var sections []string

	// Renderiza cada componente filho
	for i, child := range l.children {
		childView := child.View()

		// Aplica foco visual se necessário
		if i == l.focusIndex && child.Focused() {
			childView = l.focusedStyle.Render(childView)
		}

		sections = append(sections, childView)
	}

	// Junta as seções baseado na direção
	var result string
	switch l.direction {
	case Horizontal:
		result = lipgloss.JoinHorizontal(lipgloss.Top, sections...)
	case Vertical:
		result = lipgloss.JoinVertical(lipgloss.Left, sections...)
	default:
		result = strings.Join(sections, strings.Repeat("\n", l.gap))
	}

	// Aplica estilo do container
	if l.Focused() {
		result = l.focusedStyle.Render(result)
	}

	return l.containerStyle.Render(result)
}

// HandleKey implementa tratamento específico de teclado
func (l *LayoutContainer) HandleKey(key tea.KeyMsg) tea.Cmd {
	switch key.String() {
	case "tab":
		return l.FocusNext()
	case "shift+tab":
		return l.FocusPrev()
	case "enter":
		// Foca no componente atual
		if l.focusIndex < len(l.children) {
			return l.children[l.focusIndex].Focus()
		}
	}

	return nil
}

// Métodos específicos de navegação e foco

// FocusNext avança o foco para o próximo componente filho
func (l *LayoutContainer) FocusNext() tea.Cmd {
	if len(l.children) == 0 {
		return nil
	}

	// Remove foco do componente atual
	if l.focusIndex < len(l.children) {
		l.children[l.focusIndex].Blur()
	}

	// Avança índice
	l.focusIndex = (l.focusIndex + 1) % len(l.children)

	// Foca no próximo componente
	if l.focusIndex < len(l.children) {
		return l.children[l.focusIndex].Focus()
	}

	return nil
}

// FocusPrev volta o foco para o componente anterior
func (l *LayoutContainer) FocusPrev() tea.Cmd {
	if len(l.children) == 0 {
		return nil
	}

	// Remove foco do componente atual
	if l.focusIndex < len(l.children) {
		l.children[l.focusIndex].Blur()
	}

	// Volta índice
	l.focusIndex = (l.focusIndex - 1 + len(l.children)) % len(l.children)

	// Foca no componente anterior
	if l.focusIndex < len(l.children) {
		return l.children[l.focusIndex].Focus()
	}

	return nil
}

// handleNavigation trata eventos de navegação específicos
func (l *LayoutContainer) handleNavigation(key tea.KeyMsg) (tea.Cmd, error) {
	var cmd tea.Cmd

	switch key.String() {
	case "tab":
		cmd = l.FocusNext()
	case "shift+tab":
		cmd = l.FocusPrev()
	case "up":
		if l.direction == Vertical {
			cmd = l.FocusPrev()
		}
	case "down":
		if l.direction == Vertical {
			cmd = l.FocusNext()
		}
	}

	return cmd, nil
}

// Métodos específicos do container

// AddChild adiciona um componente filho ao layout
func (l *LayoutContainer) AddChild(child Component) error {
	// Configura o componente filho
	child.SetFocusable(true)

	// Adiciona à lista de filhos
	l.children = append(l.children, child)

	// Atualiza dimensões
	l.updateChildrenDimensions()

	return nil
}

// RemoveChild remove um componente filho pelo ID
func (l *LayoutContainer) RemoveChild(id string) error {
	for i, child := range l.children {
		if child.ID() == id {
			// Remove foco se necessário
			if i == l.focusIndex {
				child.Blur()
				l.focusIndex = 0
			}

			// Remove da lista
			l.children = append(l.children[:i], l.children[i+1:]...)

			// Ajusta índice de foco se necessário
			if l.focusIndex >= len(l.children) {
				l.focusIndex = len(l.children) - 1
			}

			break
		}
	}

	l.updateChildrenDimensions()
	return nil
}

// GetChild retorna um componente filho pelo ID
func (l *LayoutContainer) GetChild(id string) Component {
	for _, child := range l.children {
		if child.ID() == id {
			return child
		}
	}
	return nil
}

// Children retorna todos os componentes filhos
func (l *LayoutContainer) Children() []Component {
	return l.children
}

// SetDirection define a direção do layout
func (l *LayoutContainer) SetDirection(direction Direction) {
	l.direction = direction
	l.updateChildrenDimensions()
}

// SetSplit define a proporção de divisão (usado principalmente para layouts com split)
func (l *LayoutContainer) SetSplit(split float64) {
	if split < 0 {
		split = 0
	} else if split > 100 {
		split = 100
	}
	l.split = split
}

// Métodos para proporções dinâmicas e layouts responsivos

// SetProportions define proporções específicas para cada componente filho
func (l *LayoutContainer) SetProportions(proportions ...float64) {
	l.proportions = make([]float64, len(proportions))
	copy(l.proportions, proportions)

	// Normaliza proporções se necessário
	l.normalizeProportions()
	l.updateChildrenDimensions()
}

// GetProportions retorna as proporções atuais
func (l *LayoutContainer) GetProportions() []float64 {
	return l.proportions
}

// AddProportion adiciona uma proporção para um novo componente filho
func (l *LayoutContainer) AddProportion(proportion float64) {
	l.proportions = append(l.proportions, proportion)
	l.normalizeProportions()
	l.updateChildrenDimensions()
}

// SetResponsive ativa/desativa o modo responsivo
func (l *LayoutContainer) SetResponsive(responsive bool) {
	l.responsive = responsive
}

// IsResponsive retorna se o container está em modo responsivo
func (l *LayoutContainer) IsResponsive() bool {
	return l.responsive
}

// SetMinDimension define dimensão mínima para um componente específico
func (l *LayoutContainer) SetMinDimension(componentID string, dimension int) {
	l.minDimensions[componentID] = dimension
}

// GetMinDimension retorna dimensão mínima para um componente
func (l *LayoutContainer) GetMinDimension(componentID string) (int, bool) {
	dim, exists := l.minDimensions[componentID]
	return dim, exists
}

// normalizeProportions normaliza as proporções para somarem 100%
func (l *LayoutContainer) normalizeProportions() {
	if len(l.proportions) == 0 {
		return
	}

	sum := 0.0
	for _, prop := range l.proportions {
		sum += prop
	}

	if sum == 0 {
		// Se todas as proporções são zero, distribui igualmente
		equalProp := 100.0 / float64(len(l.proportions))
		for i := range l.proportions {
			l.proportions[i] = equalProp
		}
		return
	}

	if sum != 100.0 {
		// Normaliza para 100%
		for i := range l.proportions {
			l.proportions[i] = (l.proportions[i] / sum) * 100.0
		}
	}
}

// calculateResponsiveDimensions calcula dimensões baseado em proporções e restrições
func (l *LayoutContainer) calculateResponsiveDimensions() {
	if !l.responsive || len(l.proportions) == 0 {
		return
	}

	width, height := l.Dimensions()
	if width == 0 || height == 0 {
		return
	}

	switch l.direction {
	case Horizontal:
		l.calculateHorizontalResponsive(width, height)
	case Vertical:
		l.calculateVerticalResponsive(width, height)
	case Grid:
		l.calculateGridResponsive(width, height)
	case Flex:
		l.calculateFlexResponsive(width, height)
	}
}

// calculateHorizontalResponsive calcula layout horizontal responsivo
func (l *LayoutContainer) calculateHorizontalResponsive(totalWidth, totalHeight int) {
	availableWidth := totalWidth
	usedWidth := 0

	// Primeiro, aplica dimensões mínimas
	for _, child := range l.children {
		if minDim, exists := l.minDimensions[child.ID()]; exists {
			childWidth := minDim
			availableWidth -= childWidth
			child.SetDimensions(childWidth, totalHeight)
			usedWidth += childWidth
		}
	}

	// Distribui espaço restante baseado nas proporções
	remainingChildren := len(l.children) - len(l.minDimensions)
	if remainingChildren > 0 {
		remainingWidth := availableWidth
		remainingProportions := make([]float64, 0)

		// Coleta proporções dos componentes restantes
		propIndex := 0
		for _, child := range l.children {
			if _, hasMinDim := l.minDimensions[child.ID()]; !hasMinDim {
				if propIndex < len(l.proportions) {
					remainingProportions = append(remainingProportions, l.proportions[propIndex])
				}
				propIndex++
			}
		}

		// Calcula largura baseada nas proporções
		propIndex = 0
		for _, child := range l.children {
			if _, hasMinDim := l.minDimensions[child.ID()]; !hasMinDim {
				var childWidth int
				if propIndex < len(remainingProportions) && remainingChildren > 0 {
					proportion := remainingProportions[propIndex]
					childWidth = int(float64(remainingWidth) * proportion / 100.0)
				} else {
					childWidth = remainingWidth / remainingChildren
				}

				child.SetDimensions(childWidth, totalHeight)
				propIndex++
			}
		}
	}
}

// calculateVerticalResponsive calcula layout vertical responsivo
func (l *LayoutContainer) calculateVerticalResponsive(totalWidth, totalHeight int) {
	availableHeight := totalHeight
	usedHeight := 0

	// Primeiro, aplica dimensões mínimas
	for _, child := range l.children {
		if minDim, exists := l.minDimensions[child.ID()]; exists {
			childHeight := minDim
			availableHeight -= childHeight
			child.SetDimensions(totalWidth, childHeight)
			usedHeight += childHeight
		}
	}

	// Distribui espaço restante baseado nas proporções
	remainingChildren := len(l.children) - len(l.minDimensions)
	if remainingChildren > 0 {
		remainingHeight := availableHeight
		remainingProportions := make([]float64, 0)

		// Coleta proporções dos componentes restantes
		propIndex := 0
		for _, child := range l.children {
			if _, hasMinDim := l.minDimensions[child.ID()]; !hasMinDim {
				if propIndex < len(l.proportions) {
					remainingProportions = append(remainingProportions, l.proportions[propIndex])
				}
				propIndex++
			}
		}

		// Calcula altura baseada nas proporções
		propIndex = 0
		for _, child := range l.children {
			if _, hasMinDim := l.minDimensions[child.ID()]; !hasMinDim {
				var childHeight int
				if propIndex < len(remainingProportions) && remainingChildren > 0 {
					proportion := remainingProportions[propIndex]
					childHeight = int(float64(remainingHeight) * proportion / 100.0)
				} else {
					childHeight = remainingHeight / remainingChildren
				}

				child.SetDimensions(totalWidth, childHeight)
				propIndex++
			}
		}
	}
}

// calculateGridResponsive calcula layout em grid responsivo
func (l *LayoutContainer) calculateGridResponsive(totalWidth, totalHeight int) {
	// Implementação básica de grid - pode ser expandida
	cols := int(l.split)
	if cols <= 0 {
		cols = 2
	}

	childWidth := totalWidth / cols
	childHeight := totalHeight / (len(l.children)/cols+1)

	for i, child := range l.children {
		col := i % cols
		row := i / cols

		x := col * childWidth
		y := row * childHeight

		// Define posição se o componente suportar
		if positionable, ok := child.(interface{ SetPosition(x, y int) }); ok {
			positionable.SetPosition(x, y)
		}

		child.SetDimensions(childWidth, childHeight)
	}
}

// calculateFlexResponsive calcula layout flexível responsivo
func (l *LayoutContainer) calculateFlexResponsive(totalWidth, totalHeight int) {
	// Implementação básica de flexbox - pode ser expandida
	totalFlex := 0.0

	// Calcula flex total
	for _, child := range l.children {
		if flexChild, ok := child.(*LayoutContainer); ok {
			totalFlex += flexChild.split
		}
	}

	for _, child := range l.children {
		if flexChild, ok := child.(*LayoutContainer); ok {
			var childWidth, childHeight int

			if totalFlex > 0 {
				flexRatio := flexChild.split / totalFlex
				childWidth = int(float64(totalWidth) * flexRatio)
				childHeight = int(float64(totalHeight) * flexRatio)
			} else {
				childWidth = totalWidth / len(l.children)
				childHeight = totalHeight / len(l.children)
			}

			child.SetDimensions(childWidth, childHeight)
		}
	}
}

// SetGap define o espaçamento entre componentes filhos
func (l *LayoutContainer) SetGap(gap int) {
	if gap < 0 {
		gap = 0
	}
	l.gap = gap
}

// Métodos avançados para containers aninhados

// AddNestedContainer adiciona um container aninhado com controle de profundidade
func (l *LayoutContainer) AddNestedContainer(container *LayoutContainer) error {
	// Verifica se atingiu a profundidade máxima
	if l.currentDepth >= l.maxDepth {
		return fmt.Errorf("profundidade máxima de aninhamento (%d) atingida", l.maxDepth)
	}

	// Define o container pai
	container.parentContainer = l
	container.currentDepth = l.currentDepth + 1

	// Adiciona como filho regular também
	container.SetFocusable(true)
	l.children = append(l.children, container)
	l.nestedContainers = append(l.nestedContainers, container)

	// Atualiza dimensões
	l.updateChildrenDimensions()

	return nil
}

// SetParentContainer define o container pai para controle de hierarquia
func (l *LayoutContainer) SetParentContainer(parent *LayoutContainer) {
	l.parentContainer = parent
	if parent != nil {
		l.currentDepth = parent.currentDepth + 1
	} else {
		l.currentDepth = 0
	}
}

// GetParentContainer retorna o container pai
func (l *LayoutContainer) GetParentContainer() *LayoutContainer {
	return l.parentContainer
}

// GetNestedContainers retorna todos os containers aninhados
func (l *LayoutContainer) GetNestedContainers() []*LayoutContainer {
	return l.nestedContainers
}

// GetDepth retorna a profundidade atual do container
func (l *LayoutContainer) GetDepth() int {
	return l.currentDepth
}

// SetMaxDepth define a profundidade máxima permitida
func (l *LayoutContainer) SetMaxDepth(depth int) {
	if depth < 1 {
		depth = 1
	}
	l.maxDepth = depth
}

// GetMaxDepth retorna a profundidade máxima permitida
func (l *LayoutContainer) GetMaxDepth() int {
	return l.maxDepth
}

// FindContainerByID busca um container aninhado por ID em toda a hierarquia
func (l *LayoutContainer) FindContainerByID(id string) *LayoutContainer {
	// Busca nos filhos diretos
	for _, child := range l.children {
		if container, ok := child.(*LayoutContainer); ok && container.ID() == id {
			return container
		}
	}

	// Busca recursivamente nos containers aninhados
	for _, nested := range l.nestedContainers {
		if container := nested.FindContainerByID(id); container != nil {
			return container
		}
	}

	return nil
}

// GetHierarchyPath retorna o caminho hierárquico completo do container
func (l *LayoutContainer) GetHierarchyPath() []string {
	path := make([]string, 0)

	if l.parentContainer != nil {
		path = append(path, l.parentContainer.GetHierarchyPath()...)
	}

	path = append(path, l.ID())
	return path
}

// PropagateEvent propaga um evento personalizado através da hierarquia
func (l *LayoutContainer) PropagateEvent(event string, data interface{}) tea.Cmd {
	var cmds []tea.Cmd

	// Trata o evento no container atual
	if cmd := l.HandleCustomEvent(event, data); cmd != nil {
		cmds = append(cmds, cmd)
	}

	// Propaga para containers aninhados
	for _, nested := range l.nestedContainers {
		if cmd := nested.PropagateEvent(event, data); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	// Propaga para componentes filhos não-container
	for _, child := range l.children {
		if _, isContainer := child.(*LayoutContainer); !isContainer {
			if cmd := child.HandleCustomEvent(event, data); cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
	}

	return tea.Batch(cmds...)
}

// updateChildrenDimensions atualiza as dimensões dos componentes filhos
// baseado na direção e proporção do layout
func (l *LayoutContainer) updateChildrenDimensions() {
	if len(l.children) == 0 {
		return
	}

	width, height := l.Dimensions()
	if width == 0 || height == 0 {
		return
	}

	// Usa cálculos responsivos se ativado
	if l.responsive && len(l.proportions) > 0 {
		l.calculateResponsiveDimensions()
		return
	}

	switch l.direction {
	case Horizontal:
		// Divide largura igualmente entre filhos
		childWidth := width / len(l.children)
		childHeight := height

		for _, child := range l.children {
			child.SetDimensions(childWidth, childHeight)
		}

	case Vertical:
		// Divide altura igualmente entre filhos
		childWidth := width
		childHeight := height / len(l.children)

		for _, child := range l.children {
			child.SetDimensions(childWidth, childHeight)
		}

	case Grid:
		// Layout em grid básico
		cols := 2 // Número padrão de colunas
		childWidth := width / cols
		childHeight := height / ((len(l.children) / cols) + 1)

		for _, child := range l.children {
			child.SetDimensions(childWidth, childHeight)
		}

	case Flex:
		// Layout flexível básico
		totalSplit := l.split
		if totalSplit <= 0 {
			totalSplit = 100.0
		}

		for _, child := range l.children {
			childWidth := int(float64(width) * totalSplit / 100.0)
			childHeight := int(float64(height) * totalSplit / 100.0)
			child.SetDimensions(childWidth, childHeight)
		}
	}

	// Propaga atualização para containers aninhados
	for _, nested := range l.nestedContainers {
		nested.updateChildrenDimensions()
	}
}

// Validate implementa validação específica do componente
func (l *LayoutContainer) Validate() error {
	if l.id == "" {
		return fmt.Errorf("layout container deve ter um ID válido")
	}

	if len(l.children) == 0 {
		return fmt.Errorf("layout container deve conter pelo menos um componente filho")
	}

	// Valida componentes filhos
	for _, child := range l.children {
		if err := child.Validate(); err != nil {
			return fmt.Errorf("componente filho %s inválido: %w", child.ID(), err)
		}
	}

	return nil
}

// ValidationMessage retorna mensagem de erro de validação
func (l *LayoutContainer) ValidationMessage() string {
	if err := l.Validate(); err != nil {
		return err.Error()
	}
	return ""
}

// HandleCustomEvent trata eventos personalizados específicos do layout
func (l *LayoutContainer) HandleCustomEvent(event string, data interface{}) tea.Cmd {
	switch event {
	case "resize":
		if width, ok := data.(int); ok {
			if height, ok := data.(int); ok {
				l.SetDimensions(width, height)
				l.updateChildrenDimensions()
			}
		}
	case "add_child":
		if child, ok := data.(Component); ok {
			l.AddChild(child)
		}
	case "remove_child":
		if id, ok := data.(string); ok {
			l.RemoveChild(id)
		}
	case "focus_enter":
		// Entra no foco do container atual
		l.pushFocus(l.ID())
		if len(l.children) > 0 {
			return l.children[l.focusIndex].Focus()
		}
	case "focus_exit":
		// Sai do foco do container atual
		l.popFocus()
	case "focus_path":
		// Atualiza o caminho de foco
		if path, ok := data.([]string); ok {
			l.focusPath = path
		}
	}

	// Propaga evento para componentes filhos
	var cmds []tea.Cmd
	for _, child := range l.children {
		if cmd := child.HandleCustomEvent(event, data); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...)
}

// Focus implementa foco específico do componente
func (l *LayoutContainer) Focus() tea.Cmd {
	l.BaseComponent.Focus()

	// Foca no primeiro componente filho se disponível
	if len(l.children) > 0 && l.focusIndex < len(l.children) {
		return l.children[l.focusIndex].Focus()
	}

	return nil
}

// Blur implementa remoção de foco específica do componente
func (l *LayoutContainer) Blur() {
	l.BaseComponent.Blur()

	// Remove foco de todos os componentes filhos
	for _, child := range l.children {
		child.Blur()
	}
}

// CanFocus implementa verificação de capacidade de foco
func (l *LayoutContainer) CanFocus() bool {
	return l.Focusable() && l.Visible() && !l.Disabled() && len(l.children) > 0
}

// Métodos avançados de controle de foco

// pushFocus adiciona um componente à pilha de foco
func (l *LayoutContainer) pushFocus(componentID string) {
	l.focusHistory = append(l.focusHistory, componentID)
	l.focusPath = append(l.focusPath, componentID)
}

// popFocus remove um componente da pilha de foco
func (l *LayoutContainer) popFocus() {
	if len(l.focusHistory) > 0 {
		l.focusHistory = l.focusHistory[:len(l.focusHistory)-1]
	}
	if len(l.focusPath) > 0 {
		l.focusPath = l.focusPath[:len(l.focusPath)-1]
	}
}

// GetFocusPath retorna o caminho atual de foco
func (l *LayoutContainer) GetFocusPath() []string {
	return l.focusPath
}

// GetFocusHistory retorna o histórico de foco
func (l *LayoutContainer) GetFocusHistory() []string {
	return l.focusHistory
}

// SetFocusPath define um caminho específico de foco
func (l *LayoutContainer) SetFocusPath(path []string) {
	l.focusPath = path
	if len(path) > 0 {
		lastComponent := path[len(path)-1]
		l.setFocusByPath(lastComponent)
	}
}

// setFocusByPath configura o foco baseado no caminho
func (l *LayoutContainer) setFocusByPath(componentID string) {
	// Busca o componente no caminho atual
	for i, child := range l.children {
		if child.ID() == componentID {
			l.focusIndex = i
			break
		}
	}

	// Propaga para containers aninhados se necessário
	for _, nested := range l.nestedContainers {
		if len(nested.focusPath) > 0 {
			nested.setFocusByPath(componentID)
		}
	}
}

// NavigateToContainer navega para um container específico na hierarquia
func (l *LayoutContainer) NavigateToContainer(containerID string) tea.Cmd {
	target := l.FindContainerByID(containerID)
	if target == nil {
		return nil
	}

	// Constrói o caminho até o container alvo
	path := target.GetHierarchyPath()

	// Atualiza o caminho de foco
	l.SetFocusPath(path)

	return target.Focus()
}

// SetContainerStyle define o estilo do container
func (l *LayoutContainer) SetContainerStyle(style lipgloss.Style) {
	l.containerStyle = style
}

// ContainerStyle retorna o estilo atual do container
func (l *LayoutContainer) ContainerStyle() lipgloss.Style {
	return l.containerStyle
}

// Métodos para integração com configuração YAML (T014)

// NewLayoutContainerFromConfig cria um LayoutContainer a partir de configuração YAML
func NewLayoutContainerFromConfig(componentConfig *config.Component) (*LayoutContainer, error) {
	if componentConfig.Type != "layout" && componentConfig.Type != "container" {
		return nil, fmt.Errorf("tipo de componente inválido: esperado 'layout' ou 'container', recebido '%s'", componentConfig.Type)
	}

	// Determina direção baseada na configuração
	direction := Vertical
	if componentConfig.Style != nil {
		if dir, ok := componentConfig.Style["direction"].(string); ok {
			switch dir {
			case "horizontal":
				direction = Horizontal
			case "vertical":
				direction = Vertical
			case "grid":
				direction = Grid
			case "flex":
				direction = Flex
			}
		}
	}

	// Cria o container
	container := NewLayoutContainer(componentConfig.ID, direction)

	// Aplica configurações básicas
	if componentConfig.Name != "" {
		container.name = componentConfig.Name
	}

	if componentConfig.Visible != nil {
		container.SetVisible(*componentConfig.Visible)
	}

	if componentConfig.Disabled != nil {
		container.SetDisabled(*componentConfig.Disabled)
	}

	if componentConfig.Focusable != nil {
		container.SetFocusable(*componentConfig.Focusable)
	}

	// Aplica configurações específicas de layout
	if err := container.applyLayoutConfig(componentConfig); err != nil {
		return nil, fmt.Errorf("erro ao aplicar configuração de layout: %w", err)
	}

	// Processa componentes filhos
	if componentConfig.Children != nil {
		for _, childConfig := range componentConfig.Children {
			childComponent, err := CreateComponentFromConfig(childConfig)
			if err != nil {
				return nil, fmt.Errorf("erro ao criar componente filho %s: %w", childConfig.ID, err)
			}

			if err := container.AddChild(childComponent); err != nil {
				return nil, fmt.Errorf("erro ao adicionar componente filho %s: %w", childConfig.ID, err)
			}
		}
	}

	return container, nil
}

// applyLayoutConfig aplica configurações específicas de layout
func (l *LayoutContainer) applyLayoutConfig(componentConfig *config.Component) error {
	// Aplica direção
	if componentConfig.Style != nil {
		if dir, ok := componentConfig.Style["direction"].(string); ok {
			switch dir {
			case "horizontal":
				l.SetDirection(Horizontal)
			case "vertical":
				l.SetDirection(Vertical)
			case "grid":
				l.SetDirection(Grid)
			case "flex":
				l.SetDirection(Flex)
			}
		}

		// Aplica proporção de divisão
		if split, ok := componentConfig.Style["split"].(float64); ok {
			l.SetSplit(split)
		}

		// Aplica gap
		if gap, ok := componentConfig.Style["gap"].(int); ok {
			l.SetGap(gap)
		}

		// Aplica modo responsivo
		if responsive, ok := componentConfig.Style["responsive"].(bool); ok {
			l.SetResponsive(responsive)
		}

		// Aplica profundidade máxima
		if maxDepth, ok := componentConfig.Style["max_depth"].(int); ok {
			l.SetMaxDepth(maxDepth)
		}

		// Aplica proporções
		if proportions, ok := componentConfig.Style["proportions"].([]interface{}); ok {
			propSlice := make([]float64, len(proportions))
			for i, p := range proportions {
				if prop, ok := p.(float64); ok {
					propSlice[i] = prop
				}
			}
			l.SetProportions(propSlice...)
		}
	}

	// Aplica dimensões
	if componentConfig.Dimensions != nil {
		if width, ok := componentConfig.Dimensions["width"].(int); ok {
			if height, ok := componentConfig.Dimensions["height"].(int); ok {
				l.SetDimensions(width, height)
			}
		}
	}

	// Aplica dimensões mínimas
	if componentConfig.Style != nil {
		if minDimensions, ok := componentConfig.Style["min_dimensions"].(map[string]interface{}); ok {
			for componentID, minDim := range minDimensions {
				if dim, ok := minDim.(int); ok {
					l.SetMinDimension(componentID, dim)
				}
			}
		}
	}

	// Aplica estilo visual
	if err := l.applyVisualStyle(componentConfig); err != nil {
		return err
	}

	return nil
}

// applyVisualStyle aplica estilos visuais do componente
func (l *LayoutContainer) applyVisualStyle(componentConfig *config.Component) error {
	style := lipgloss.NewStyle()

	// Aplica configurações de borda
	if componentConfig.Border != nil {
		if borderStyle, ok := componentConfig.Border["style"].(string); ok {
			switch borderStyle {
			case "rounded":
				style = style.Border(lipgloss.RoundedBorder())
			case "thick":
				style = style.Border(lipgloss.ThickBorder())
			case "double":
				style = style.Border(lipgloss.DoubleBorder())
			case "normal":
				style = style.Border(lipgloss.NormalBorder())
			}
		}

		if borderFG, ok := componentConfig.Border["foreground"].(string); ok {
			style = style.BorderForeground(lipgloss.Color(borderFG))
		}

		if borderBG, ok := componentConfig.Border["background"].(string); ok {
			style = style.BorderBackground(lipgloss.Color(borderBG))
		}
	}

	// Aplica configurações de padding
	if componentConfig.Padding != nil {
		padding := 0
		if p, ok := componentConfig.Padding["all"].(int); ok {
			padding = p
		} else if p, ok := componentConfig.Padding["horizontal"].(int); ok {
			if p2, ok := componentConfig.Padding["vertical"].(int); ok {
				style = style.Padding(p2, p) // top/bottom, left/right
			}
		} else {
			if left, ok := componentConfig.Padding["left"].(int); ok {
				if right, ok := componentConfig.Padding["right"].(int); ok {
					if top, ok := componentConfig.Padding["top"].(int); ok {
						if bottom, ok := componentConfig.Padding["bottom"].(int); ok {
							style = style.Padding(bottom, right, top, left)
						}
					}
				}
			}
		}
		if padding > 0 {
			style = style.Padding(padding)
		}
	}

	// Aplica configurações de margem
	if componentConfig.Margin != nil {
		margin := 0
		if m, ok := componentConfig.Margin["all"].(int); ok {
			margin = m
		} else if m, ok := componentConfig.Margin["horizontal"].(int); ok {
			if m2, ok := componentConfig.Margin["vertical"].(int); ok {
				style = style.Margin(m2, m) // top/bottom, left/right
			}
		}
		if margin > 0 {
			style = style.Margin(margin)
		}
	}

	l.SetContainerStyle(style)

	// Aplica estilo de foco
	focusedStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#FF06B6"))
	if componentConfig.Style != nil {
		if focusColor, ok := componentConfig.Style["focus_color"].(string); ok {
			focusedStyle = focusedStyle.BorderForeground(lipgloss.Color(focusColor))
		}
	}
	l.SetFocusedStyle(focusedStyle)

	return nil
}

// ToConfig converte o LayoutContainer para configuração YAML
func (l *LayoutContainer) ToConfig() (*config.Component, error) {
	componentConfig := &config.Component{
		ID:   l.ID(),
		Type: "layout",
		Name: l.Name(),
		Style: map[string]interface{}{
			"direction": string(l.direction),
			"split":     l.split,
			"gap":       l.gap,
		},
		Visible:   &[]bool{l.Visible()}[0],
		Focusable: &[]bool{l.Focusable()}[0],
	}

	// Adiciona configurações avançadas
	if l.responsive {
		componentConfig.Style["responsive"] = l.responsive
	}

	if l.maxDepth != 100 { // Valor padrão
		componentConfig.Style["max_depth"] = l.maxDepth
	}

	if len(l.proportions) > 0 {
		componentConfig.Style["proportions"] = l.proportions
	}

	if len(l.minDimensions) > 0 {
		minDimensions := make(map[string]interface{})
		for id, dim := range l.minDimensions {
			minDimensions[id] = dim
		}
		componentConfig.Style["min_dimensions"] = minDimensions
	}

	// Converte filhos para configuração
	for _, child := range l.children {
		childConfig, err := childToConfig(child)
		if err != nil {
			return nil, fmt.Errorf("erro ao converter componente filho %s: %w", child.ID(), err)
		}
		componentConfig.Children = append(componentConfig.Children, childConfig)
	}

	return componentConfig, nil
}

// childToConfig converte um componente filho para configuração
func childToConfig(child Component) (*config.Component, error) {
	// Se for um LayoutContainer, usa seu método ToConfig
	if container, ok := child.(*LayoutContainer); ok {
		return container.ToConfig()
	}

	// Para outros tipos de componente, cria configuração básica
	return &config.Component{
		ID:   child.ID(),
		Type: child.Type(),
		Name: child.Name(),
	}, nil
}

// CreateComponentFromConfig cria um componente a partir de configuração YAML
func CreateComponentFromConfig(componentConfig *config.Component) (Component, error) {
	switch componentConfig.Type {
	case "layout", "container":
		return NewLayoutContainerFromConfig(componentConfig)
	case "text":
		return NewTextComponentFromConfig(componentConfig)
	default:
		return nil, fmt.Errorf("tipo de componente não suportado: %s", componentConfig.Type)
	}
}

// SetFocusedStyle define o estilo quando em foco
func (l *LayoutContainer) SetFocusedStyle(style lipgloss.Style) {
	l.focusedStyle = style
}

// FocusedStyle retorna o estilo quando em foco
func (l *LayoutContainer) FocusedStyle() lipgloss.Style {
	return l.focusedStyle
}