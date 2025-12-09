// Package config fornece funcionalidades básicas para parsing e validação
// de configurações YAML do Shantilly TUI Layout Manager.
//
// Esta implementação oferece:
//   - Parsing simples de arquivos YAML
//   - Validações básicas com mensagens claras
//   - Cache de configurações
//   - Estruturas essenciais para o layout manager
//
// Uso básico:
//
//	config, err := LoadConfig("configs/layout-manager.yaml")
//	if err != nil {
//	    log.Fatal("Erro na configuração:", err)
//	}
//
// Para documentação completa:
//
//	Consulte: internal/config/README.md
package config

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config representa a estrutura básica de configuração
type Config struct {
	Metadata   *Metadata              `yaml:"metadata" json:"metadata"`
	Globals    *Globals               `yaml:"globals" json:"globals"`
	Components []*Component           `yaml:"components" json:"components"`
	Navigation *Navigation            `yaml:"navigation" json:"navigation"`
	Templates  map[string]*LayoutTemplate `yaml:"layout_templates" json:"layout_templates"`
}

// Metadata contém informações básicas sobre a configuração
type Metadata struct {
	Version     string   `yaml:"version" json:"version"`
	Name        string   `yaml:"name" json:"name"`
	Description string   `yaml:"description" json:"description"`
	Author      string   `yaml:"author" json:"author"`
	Tags        []string `yaml:"tags" json:"tags"`
	CreatedAt   string   `yaml:"created_at" json:"created_at"`
	UpdatedAt   string   `yaml:"updated_at" json:"updated_at"`
}

// Globals contém configurações globais da aplicação
type Globals struct {
	Theme   *Theme   `yaml:"theme" json:"theme"`
	Layout  *Layout  `yaml:"layout" json:"layout"`
	I18n    *I18n    `yaml:"i18n" json:"i18n"`
}

// Theme define o sistema de temas visuais
type Theme struct {
	Name   string            `yaml:"name" json:"name"`
	Colors map[string]string `yaml:"colors" json:"colors"`
}

// Layout contém configurações padrão de layout
type Layout struct {
	DefaultDirection string `yaml:"default_direction" json:"default_direction"`
	DefaultGap       int    `yaml:"default_gap" json:"default_gap"`
	DefaultJustify   string `yaml:"default_justify" json:"default_justify"`
	DefaultAlign     string `yaml:"default_align" json:"default_align"`
	MinWidth         int    `yaml:"min_width" json:"min_width"`
	MinHeight        int    `yaml:"min_height" json:"min_height"`
	MaxWidth         int    `yaml:"max_width" json:"max_width"`
	MaxHeight        int    `yaml:"max_height" json:"max_height"`
}

// I18n gerencia internacionalização
type I18n struct {
	Locale         string            `yaml:"locale" json:"locale"`
	FallbackLocale string            `yaml:"fallback_locale" json:"fallback_locale"`
	Messages       map[string]string `yaml:"messages" json:"messages"`
}

// LayoutTemplate representa um template reutilizável de layout
type LayoutTemplate struct {
	ID          string      `yaml:"id" json:"id"`
	Name        string      `yaml:"name" json:"name"`
	Description string      `yaml:"description" json:"description"`
	Direction   string      `yaml:"direction" json:"direction"`
	Split       int         `yaml:"split" json:"split"`
	Gap         int         `yaml:"gap" json:"gap"`
	Children    []*Component `yaml:"children" json:"children"`
}

// Component representa um componente da interface
type Component struct {
	ID          string                 `yaml:"id" json:"id"`
	Type        string                 `yaml:"type" json:"type"`
	Name        string                 `yaml:"name" json:"name"`
	Label       string                 `yaml:"label" json:"label"`
	Placeholder string                 `yaml:"placeholder" json:"placeholder"`
	Help        string                 `yaml:"help" json:"help"`
	Content     string                 `yaml:"content" json:"content"`
	Title       string                 `yaml:"title" json:"title"`
	Style       map[string]interface{} `yaml:"style" json:"style"`
	Border      map[string]interface{} `yaml:"border" json:"border"`
	Margin      map[string]interface{} `yaml:"margin" json:"margin"`
	Padding     map[string]interface{} `yaml:"padding" json:"padding"`
	Dimensions  map[string]interface{} `yaml:"dimensions" json:"dimensions"`
	Position    map[string]interface{} `yaml:"position" json:"position"`
	Visible     *bool                  `yaml:"visible" json:"visible"`
	Disabled    *bool                  `yaml:"disabled" json:"disabled"`
	Focusable   *bool                  `yaml:"focusable" json:"focusable"`
	Children    []*Component           `yaml:"children" json:"children"`
	// Campos específicos por tipo de componente
	Items       []interface{}          `yaml:"items" json:"items"`
	Tabs        []*Tab                 `yaml:"tabs" json:"tabs"`
	Fields      []*Field               `yaml:"fields" json:"fields"`
	Options     []*Option              `yaml:"options" json:"options"`
	Value       interface{}            `yaml:"value" json:"value"`
	Multiselect *bool                  `yaml:"multiselect" json:"multiselect"`
	Searchable  *bool                  `yaml:"searchable" json:"searchable"`
	Filterable  *bool                  `yaml:"filterable" json:"filterable"`
	Shortcut    string                 `yaml:"shortcut" json:"shortcut"`
}

// Tab representa uma aba em um componente de abas
type Tab struct {
	ID       string     `yaml:"id" json:"id"`
	Title    string     `yaml:"title" json:"title"`
	Content  *Component `yaml:"content" json:"content"`
	Closable *bool      `yaml:"closable" json:"closable"`
	Disabled *bool      `yaml:"disabled" json:"disabled"`
}

// Field representa um campo de formulário
type Field struct {
	ID          string                 `yaml:"id" json:"id"`
	Type        string                 `yaml:"type" json:"type"`
	Name        string                 `yaml:"name" json:"name"`
	Label       string                 `yaml:"label" json:"label"`
	Placeholder string                 `yaml:"placeholder" json:"placeholder"`
	Help        string                 `yaml:"help" json:"help"`
	Style       map[string]interface{} `yaml:"style" json:"style"`
	Border      map[string]interface{} `yaml:"border" json:"border"`
	Padding     map[string]interface{} `yaml:"padding" json:"padding"`
	Dimensions  map[string]interface{} `yaml:"dimensions" json:"dimensions"`
	Options     []*Option              `yaml:"options" json:"options"`
	Value       interface{}            `yaml:"value" json:"value"`
	Required    *bool                  `yaml:"required" json:"required"`
}

// Option representa uma opção em selects, radio buttons, etc.
type Option struct {
	Label string `yaml:"label" json:"label"`
	Value string `yaml:"value" json:"value"`
}

// Navigation gerencia navegação e atalhos
type Navigation struct {
	InitialFocus string            `yaml:"initial_focus" json:"initial_focus"`
	FocusOrder   []string          `yaml:"focus_order" json:"focus_order"`
	FocusCycle   string            `yaml:"focus_cycle" json:"focus_cycle"`
	Shortcuts    map[string]*Shortcut `yaml:"shortcuts" json:"shortcuts"`
}

// Shortcut representa um atalho de teclado
type Shortcut struct {
	Key       string `yaml:"key" json:"key"`
	Action    string `yaml:"action" json:"action"`
	Component string `yaml:"component" json:"component"`
	Global    *bool  `yaml:"global" json:"global"`
}

// ConfigError representa um erro de configuração com contexto detalhado
type ConfigError struct {
	Field      string `json:"field"`
	Message    string `json:"message"`
	Code       string `json:"code"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	Suggestion string `json:"suggestion"`
}

func (e *ConfigError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("Erro na linha %d, coluna %d: %s", e.Line, e.Column, e.Message)
	}
	return fmt.Sprintf("Erro no campo '%s': %s", e.Field, e.Message)
}

// ValidationResult representa o resultado de uma validação
type ValidationResult struct {
	Valid  bool           `json:"valid"`
	Errors []*ConfigError `json:"errors"`
}

// ConfigLoader gerencia o carregamento e validação de configurações
type ConfigLoader struct {
	cache map[string]*Config
}

// NewConfigLoader cria um novo carregador de configurações
func NewConfigLoader() (*ConfigLoader, error) {
	return &ConfigLoader{
		cache: make(map[string]*Config),
	}, nil
}

// LoadConfig carrega e valida um arquivo de configuração
func (cl *ConfigLoader) LoadConfig(configPath string) (*Config, error) {
	// Verificar cache primeiro
	if config, exists := cl.cache[configPath]; exists {
		return config, nil
	}

	// Expandir caminho se necessário
	expandedPath, err := cl.expandPath(configPath)
	if err != nil {
		return nil, &ConfigError{
			Field:      "config_path",
			Message:    fmt.Sprintf("Caminho de configuração inválido: %s", configPath),
			Code:       "INVALID_PATH",
			Suggestion: "Verifique se o arquivo existe e o caminho está correto",
		}
	}

	// Ler arquivo YAML
	yamlData, err := ioutil.ReadFile(expandedPath)
	if err != nil {
		return nil, &ConfigError{
			Field:      "file",
			Message:    fmt.Sprintf("Não foi possível ler o arquivo de configuração: %v", err),
			Code:       "FILE_NOT_FOUND",
			Suggestion: "Certifique-se de que o arquivo existe e você tem permissões de leitura",
		}
	}

	// Fazer parsing inicial do YAML
	var rawConfig map[string]interface{}
	if err := yaml.Unmarshal(yamlData, &rawConfig); err != nil {
		return nil, cl.createYAMLError(err, yamlData)
	}

	// Fazer parsing estruturado
	config, err := cl.parseStructuredConfig(yamlData)
	if err != nil {
		return nil, err
	}

	// Aplicar validações básicas
	if err := cl.basicValidation(config); err != nil {
		return nil, err
	}

	// Armazenar no cache
	cl.cache[configPath] = config

	return config, nil
}

// expandPath expande variáveis de ambiente e caminhos relativos
func (cl *ConfigLoader) expandPath(path string) (string, error) {
	// Expandir variáveis de ambiente
	expanded := os.ExpandEnv(path)

	// Se for caminho relativo, tornar absoluto baseado no diretório de trabalho
	if !filepath.IsAbs(expanded) {
		absPath, err := filepath.Abs(expanded)
		if err != nil {
			return "", err
		}
		expanded = absPath
	}

	return expanded, nil
}

// createYAMLError cria um erro detalhado para problemas de parsing YAML
func (cl *ConfigLoader) createYAMLError(err error, yamlData []byte) *ConfigError {
	var line, column int

	return &ConfigError{
		Field:      "yaml",
		Message:    fmt.Sprintf("Erro de sintaxe no arquivo YAML: %v", err),
		Code:       "YAML_SYNTAX_ERROR",
		Line:       line,
		Column:     column,
		Suggestion: "Verifique a indentação, aspas e estrutura do arquivo YAML. Consulte a documentação em internal/config/README.md",
	}
}

// extractSnippet extrai um trecho do arquivo para mostrar o contexto do erro
func (cl *ConfigLoader) extractSnippet(data []byte, lineNum, contextLines int) string {
	lines := strings.Split(string(data), "\n")

	start := lineNum - contextLines - 1
	if start < 0 {
		start = 0
	}

	end := lineNum + contextLines
	if end > len(lines) {
		end = len(lines)
	}

	var snippet strings.Builder
	for i := start; i < end; i++ {
		if i == lineNum-1 {
			snippet.WriteString(fmt.Sprintf(">>> %4d: %s\n", i+1, lines[i]))
		} else {
			snippet.WriteString(fmt.Sprintf("    %4d: %s\n", i+1, lines[i]))
		}
	}

	return strings.TrimSpace(snippet.String())
}

// parseStructuredConfig faz o parsing estruturado da configuração YAML
func (cl *ConfigLoader) parseStructuredConfig(yamlData []byte) (*Config, error) {
	var config Config

	// Primeiro parsing para map[string]interface{}
	var rawConfig map[string]interface{}
	if err := yaml.Unmarshal(yamlData, &rawConfig); err != nil {
		return nil, err
	}

	// Parsing estruturado com validação adicional
	if err := cl.parseMetadata(rawConfig, &config); err != nil {
		return nil, err
	}

	if err := cl.parseGlobals(rawConfig, &config); err != nil {
		return nil, err
	}

	if err := cl.parseComponents(rawConfig, &config); err != nil {
		return nil, err
	}

	if err := cl.parseNavigation(rawConfig, &config); err != nil {
		return nil, err
	}

	// Parsing opcional dos templates
	cl.parseOptionalFields(rawConfig, &config)

	return &config, nil
}

// parseMetadata faz parsing dos metadados
func (cl *ConfigLoader) parseMetadata(rawConfig map[string]interface{}, config *Config) error {
	if metadataData, exists := rawConfig["metadata"]; exists {
		metadataBytes, err := yaml.Marshal(metadataData)
		if err != nil {
			return &ConfigError{
				Field:      "metadata",
				Message:    "Erro ao processar metadados",
				Code:       "METADATA_PROCESSING_ERROR",
			}
		}

		var metadata Metadata
		if err := yaml.Unmarshal(metadataBytes, &metadata); err != nil {
			return &ConfigError{
				Field:      "metadata",
				Message:    fmt.Sprintf("Formato inválido nos metadados: %v", err),
				Code:       "INVALID_METADATA",
				Suggestion: "Verifique os campos de metadados: version, name, description, author, tags",
			}
		}

		// Validações básicas dos metadados
		if err := cl.validateMetadata(&metadata); err != nil {
			return err
		}

		config.Metadata = &metadata
	}
	return nil
}

// validateMetadata valida os metadados
func (cl *ConfigLoader) validateMetadata(metadata *Metadata) error {
	if metadata.Version == "" {
		return &ConfigError{
			Field:      "metadata.version",
			Message:    "Versão é obrigatória",
			Code:       "MISSING_VERSION",
			Suggestion: "Defina a versão da configuração (ex: '1.0.0')",
		}
	}

	if metadata.Name == "" {
		return &ConfigError{
			Field:      "metadata.name",
			Message:    "Nome é obrigatório",
			Code:       "MISSING_NAME",
			Suggestion: "Defina um nome descritivo para a configuração",
		}
	}

	// Validar formato de versão (semver básico)
	versionPattern := `^(\d+)\.(\d+)\.(\d+)(?:-([a-zA-Z0-9-]+))?(?:\+([a-zA-Z0-9-]+))?$`
	matched, _ := regexp.MatchString(versionPattern, metadata.Version)
	if !matched {
		return &ConfigError{
			Field:      "metadata.version",
			Message:    "Formato de versão inválido",
			Code:       "INVALID_VERSION_FORMAT",
			Suggestion: "Use formato semver (ex: 1.0.0, 2.1.3-beta.1)",
		}
	}

	return nil
}

// parseGlobals faz parsing das configurações globais
func (cl *ConfigLoader) parseGlobals(rawConfig map[string]interface{}, config *Config) error {
	if globalsData, exists := rawConfig["globals"]; exists {
		globalsBytes, err := yaml.Marshal(globalsData)
		if err != nil {
			return &ConfigError{
				Field:      "globals",
				Message:    "Erro ao processar configurações globais",
				Code:       "GLOBALS_PROCESSING_ERROR",
			}
		}

		var globals Globals
		if err := yaml.Unmarshal(globalsBytes, &globals); err != nil {
			return &ConfigError{
				Field:      "globals",
				Message:    fmt.Sprintf("Formato inválido nas configurações globais: %v", err),
				Code:       "INVALID_GLOBALS",
				Suggestion: "Verifique as configurações globais: theme, layout, i18n",
			}
		}

		// Validações básicas das configurações globais
		if err := cl.validateGlobals(&globals); err != nil {
			return err
		}

		config.Globals = &globals
	}
	return nil
}

// validateGlobals valida as configurações globais
func (cl *ConfigLoader) validateGlobals(globals *Globals) error {
	if globals.Theme != nil {
		if err := cl.validateTheme(globals.Theme); err != nil {
			return err
		}
	}

	if globals.Layout != nil {
		if err := cl.validateLayout(globals.Layout); err != nil {
			return err
		}
	}

	return nil
}

// validateTheme valida configurações de tema
func (cl *ConfigLoader) validateTheme(theme *Theme) error {
	if theme.Name == "" {
		return &ConfigError{
			Field:      "globals.theme.name",
			Message:    "Nome do tema é obrigatório",
			Code:       "MISSING_THEME_NAME",
			Suggestion: "Defina um nome para o tema",
		}
	}

	// Validação básica de cores (simplificada)
	// Nota: Validação completa será implementada posteriormente

	return nil
}

// validateLayout valida configurações de layout
func (cl *ConfigLoader) validateLayout(layout *Layout) error {
	validDirections := map[string]bool{
		"horizontal": true,
		"vertical":   true,
		"grid":       true,
		"flex":       true,
	}

	if layout.DefaultDirection != "" && !validDirections[layout.DefaultDirection] {
		return &ConfigError{
			Field:      "globals.layout.default_direction",
			Message:    "Direção de layout inválida",
			Code:       "INVALID_LAYOUT_DIRECTION",
			Suggestion: "Use: horizontal, vertical, grid ou flex",
		}
	}

	// Validar intervalos de dimensões
	if layout.MinWidth > 0 && layout.MaxWidth > 0 && layout.MinWidth > layout.MaxWidth {
		return &ConfigError{
			Field:      "globals.layout",
			Message:    "Largura mínima maior que máxima",
			Code:       "INVALID_DIMENSION_RANGE",
			Suggestion: "Certifique-se de que min_width <= max_width",
		}
	}

	if layout.MinHeight > 0 && layout.MaxHeight > 0 && layout.MinHeight > layout.MaxHeight {
		return &ConfigError{
			Field:      "globals.layout",
			Message:    "Altura mínima maior que máxima",
			Code:       "INVALID_DIMENSION_RANGE",
			Suggestion: "Certifique-se de que min_height <= max_height",
		}
	}

	return nil
}

// isValidColor valida formato de cor básico
func (cl *ConfigLoader) isValidColor(color string) bool {
	// Regex para cores hexadecimais
	hexPattern := `^#([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$`
	if matched, _ := regexp.MatchString(hexPattern, color); matched {
		return true
	}

	// Regex para cores rgb/rgba
	rgbPattern := `^rgb\(\d{1,3},\d{1,3},\d{1,3}\)$`
	if matched, _ := regexp.MatchString(rgbPattern, color); matched {
		return true
	}

	rgbaPattern := `^rgba\(\d{1,3},\d{1,3},\d{1,3},(0\.\d{1,2}|1|0)\)$`
	if matched, _ := regexp.MatchString(rgbaPattern, color); matched {
		return true
	}

	return false
}

// parseComponents faz parsing dos componentes
func (cl *ConfigLoader) parseComponents(rawConfig map[string]interface{}, config *Config) error {
	if componentsData, exists := rawConfig["components"]; exists {
		componentsBytes, err := yaml.Marshal(componentsData)
		if err != nil {
			return &ConfigError{
				Field:      "components",
				Message:    "Erro ao processar componentes",
				Code:       "COMPONENTS_PROCESSING_ERROR",
			}
		}

		var components []*Component
		if err := yaml.Unmarshal(componentsBytes, &components); err != nil {
			return &ConfigError{
				Field:      "components",
				Message:    fmt.Sprintf("Formato inválido nos componentes: %v", err),
				Code:       "INVALID_COMPONENTS",
				Suggestion: "Verifique a definição dos componentes e suas propriedades",
			}
		}

		// Validações básicas dos componentes
		for _, component := range components {
			if err := cl.validateComponent(component); err != nil {
				return err
			}
		}

		config.Components = components
	}
	return nil
}

// validateComponent valida um componente individual
func (cl *ConfigLoader) validateComponent(component *Component) error {
	if component.ID == "" {
		return &ConfigError{
			Field:      "component.id",
			Message:    "ID do componente é obrigatório",
			Code:       "MISSING_COMPONENT_ID",
			Suggestion: "Todo componente deve ter um ID único",
		}
	}

	if component.Type == "" {
		return &ConfigError{
			Field:      "component.type",
			Message:    "Tipo do componente é obrigatório",
			Code:       "MISSING_COMPONENT_TYPE",
			Suggestion: "Defina o tipo do componente (layout, button, text, etc.)",
		}
	}

	// Validar tipo de componente
	validTypes := map[string]bool{
		"layout":     true,
		"button":     true,
		"text":       true,
		"input":      true,
		"textarea":   true,
		"select":     true,
		"checkbox":   true,
		"radio":      true,
		"form":       true,
		"tabs":       true,
		"table":      true,
		"list":       true,
		"container":  true,
		"menu":       true,
		"progress":   true,
		"spinner":    true,
		"chart":      true,
		"image":      true,
	}

	if !validTypes[component.Type] {
		return &ConfigError{
			Field:      fmt.Sprintf("component.%s.type", component.ID),
			Message:    fmt.Sprintf("Tipo de componente inválido: %s", component.Type),
			Code:       "INVALID_COMPONENT_TYPE",
			Suggestion: "Use um dos tipos válidos: layout, button, text, input, textarea, select, checkbox, radio, form, tabs, table, list, container, menu, progress, spinner, chart, image",
		}
	}

	// Validações específicas por tipo
	switch component.Type {
	case "button":
		if component.Label == "" {
			return &ConfigError{
				Field:      fmt.Sprintf("component.%s.label", component.ID),
				Message:    "Label é obrigatório para botões",
				Code:       "MISSING_BUTTON_LABEL",
				Suggestion: "Defina um texto para o botão",
			}
		}
	case "input", "textarea", "select":
		if component.Label == "" {
			return &ConfigError{
				Field:      fmt.Sprintf("component.%s.label", component.ID),
				Message:    "Label é obrigatório para campos de entrada",
				Code:       "MISSING_FIELD_LABEL",
				Suggestion: "Defina um texto descritivo para o campo",
			}
		}
	}

	return nil
}

// parseNavigation faz parsing das configurações de navegação
func (cl *ConfigLoader) parseNavigation(rawConfig map[string]interface{}, config *Config) error {
	if navigationData, exists := rawConfig["navigation"]; exists {
		navigationBytes, err := yaml.Marshal(navigationData)
		if err != nil {
			return &ConfigError{
				Field:      "navigation",
				Message:    "Erro ao processar navegação",
				Code:       "NAVIGATION_PROCESSING_ERROR",
			}
		}

		var navigation Navigation
		if err := yaml.Unmarshal(navigationBytes, &navigation); err != nil {
			return &ConfigError{
				Field:      "navigation",
				Message:    fmt.Sprintf("Formato inválido na navegação: %v", err),
				Code:       "INVALID_NAVIGATION",
				Suggestion: "Verifique as configurações de navegação e atalhos",
			}
		}

		config.Navigation = &navigation
	}
	return nil
}

// parseOptionalFields faz parsing dos campos opcionais
func (cl *ConfigLoader) parseOptionalFields(rawConfig map[string]interface{}, config *Config) {
	// Layout Templates
	if templatesData, exists := rawConfig["layout_templates"]; exists {
		if templatesBytes, err := yaml.Marshal(templatesData); err == nil {
			var templates map[string]*LayoutTemplate
			if yaml.Unmarshal(templatesBytes, &templates) == nil {
				config.Templates = templates
			}
		}
	}
}

// basicValidation aplica validações básicas na configuração
func (cl *ConfigLoader) basicValidation(config *Config) error {
	// Verificar se há componentes
	if len(config.Components) == 0 {
		return &ConfigError{
			Field:      "components",
			Message:    "Nenhum componente definido na configuração",
			Code:       "NO_COMPONENTS",
			Suggestion: "Adicione pelo menos um componente à configuração",
		}
	}

	// Validar consistência entre componentes
	if err := cl.validateComponentConsistency(config.Components); err != nil {
		return err
	}

	return nil
}

// validateComponentConsistency valida consistência entre componentes
func (cl *ConfigLoader) validateComponentConsistency(components []*Component) error {
	ids := make(map[string]bool)

	for _, component := range components {
		// Verificar IDs únicos
		if ids[component.ID] {
			return &ConfigError{
				Field:      fmt.Sprintf("component.%s.id", component.ID),
				Message:    fmt.Sprintf("ID de componente duplicado: %s", component.ID),
				Code:       "DUPLICATE_COMPONENT_ID",
				Suggestion: "Cada componente deve ter um ID único",
			}
		}
		ids[component.ID] = true
	}

	return nil
}

// LoadConfig é uma função de conveniência para carregar configuração
func LoadConfig(configPath string) (*Config, error) {
	loader, err := NewConfigLoader()
	if err != nil {
		return nil, err
	}
	return loader.LoadConfig(configPath)
}

// ValidateConfig valida uma configuração sem carregá-la completamente
func ValidateConfig(configPath string) (*ValidationResult, error) {
	loader, err := NewConfigLoader()
	if err != nil {
		return &ValidationResult{
			Valid:  false,
			Errors: []*ConfigError{{
				Field:      "loader",
				Message:    fmt.Sprintf("Erro ao criar validador: %v", err),
				Code:       "LOADER_ERROR",
			}},
		}, nil
	}

	_, err = loader.LoadConfig(configPath)
	if err != nil {
		if configErr, ok := err.(*ConfigError); ok {
			return &ValidationResult{
				Valid:  false,
				Errors: []*ConfigError{configErr},
			}, nil
		}

		return &ValidationResult{
			Valid:  false,
			Errors: []*ConfigError{{
				Field:      "validation",
				Message:    err.Error(),
				Code:       "UNKNOWN_ERROR",
			}},
		}, nil
	}

	return &ValidationResult{Valid: true}, nil
}

// GetConfigSummary retorna um resumo da configuração para logging
func (c *Config) GetConfigSummary() map[string]interface{} {
	summary := map[string]interface{}{
		"name":        "Shantilly Layout Manager",
		"version":     "1.0.0",
		"components":  len(c.Components),
		"templates":   len(c.Templates),
	}

	if c.Metadata != nil {
		summary["metadata"] = map[string]interface{}{
			"name":    c.Metadata.Name,
			"version": c.Metadata.Version,
		}
	}

	if c.Globals != nil && c.Globals.Theme != nil {
		summary["theme"] = c.Globals.Theme.Name
	}

	return summary
}