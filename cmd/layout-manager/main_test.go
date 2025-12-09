package main

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestLoadConfig(t *testing.T) {
	// Teste com configuração válida
	configYAML := `
name: "Test Layout Manager"
version: "1.0.0"
description: "Teste do gerenciador de layouts"
layouts:
  - id: "test1"
    name: "Test Layout 1"
    description: "Primeiro layout de teste"
    width: 100
    height: 25
  - id: "test2"
    name: "Test Layout 2"
    description: "Segundo layout de teste"
    width: 120
    height: 30
`

	var config Config
	err := yaml.Unmarshal([]byte(configYAML), &config)
	if err != nil {
		t.Fatalf("Erro ao fazer unmarshal da configuração: %v", err)
	}

	if config.Name != "Test Layout Manager" {
		t.Errorf("Nome esperado: Test Layout Manager, obtido: %s", config.Name)
	}

	if len(config.Layouts) != 2 {
		t.Errorf("Número de layouts esperado: 2, obtido: %d", len(config.Layouts))
	}

	// Teste do primeiro layout
	layout1 := config.Layouts[0]
	if layout1.ID != "test1" {
		t.Errorf("ID do primeiro layout esperado: test1, obtido: %s", layout1.ID)
	}

	if layout1.Width != 100 {
		t.Errorf("Largura do primeiro layout esperada: 100, obtida: %d", layout1.Width)
	}
}

func TestModelMethods(t *testing.T) {
	// Criar modelo para teste
	config := &Config{
		Name:    "Test",
		Version: "1.0.0",
		Layouts: []Layout{
			{ID: "test1", Name: "Test 1", Width: 100, Height: 25},
			{ID: "test2", Name: "Test 2", Width: 120, Height: 30},
		},
	}

	model := Model{
		config:  config,
		cursor:  0,
		layouts: config.Layouts,
	}

	// Teste do método Init
	cmd := model.Init()
	if cmd != nil {
		t.Error("Init() deve retornar nil")
	}

	// Teste da navegação (simulação básica)
	// Como não podemos testar interações da UI diretamente,
	// vamos testar a lógica básica do estado

	if model.cursor != 0 {
		t.Errorf("Cursor inicial deve ser 0, obtido: %d", model.cursor)
	}

	if len(model.layouts) != 2 {
		t.Errorf("Número de layouts deve ser 2, obtido: %d", len(model.layouts))
	}

	// Teste da seleção de layout
	if model.layouts[model.cursor].ID != "test1" {
		t.Errorf("Layout selecionado deve ser test1, obtido: %s", model.layouts[model.cursor].ID)
	}
}

func TestConfigStruct(t *testing.T) {
	// Teste básico da estrutura Config
	layouts := []Layout{
		{ID: "test", Name: "Test", Width: 100, Height: 50},
	}

	config := Config{
		Name:        "Test Config",
		Version:     "2.0.0",
		Description: "Configuração de teste",
		Layouts:     layouts,
	}

	if config.Name != "Test Config" {
		t.Errorf("Nome da configuração incorreto: %s", config.Name)
	}

	if len(config.Layouts) != 1 {
		t.Errorf("Número de layouts incorreto: %d", len(config.Layouts))
	}

	layout := config.Layouts[0]
	if layout.ID != "test" {
		t.Errorf("ID do layout incorreto: %s", layout.ID)
	}

	if layout.Width != 100 || layout.Height != 50 {
		t.Errorf("Dimensões do layout incorretas: %dx%d", layout.Width, layout.Height)
	}
}
