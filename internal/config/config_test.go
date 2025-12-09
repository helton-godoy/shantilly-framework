package config

import (
	"os"
	"testing"
)

// TestLoadConfigExample testa o carregamento do arquivo de exemplo
func TestLoadConfigExample(t *testing.T) {
	// Verificar se o arquivo de exemplo existe
	examplePath := "example-config.yaml"
	if _, err := os.Stat(examplePath); os.IsNotExist(err) {
		t.Skip("Arquivo de exemplo não encontrado, pulando teste")
		return
	}

	// Tentar carregar a configuração
	config, err := LoadConfig(examplePath)
	if err != nil {
		t.Fatalf("Erro ao carregar configuração de exemplo: %v", err)
	}

	// Verificar se os dados foram carregados corretamente
	if config == nil {
		t.Fatal("Configuração não foi carregada")
	}

	// Verificar metadados
	if config.Metadata == nil {
		t.Fatal("Metadados não foram carregados")
	}

	if config.Metadata.Name != "Exemplo Simples - Iniciante" {
		t.Errorf("Nome esperado: 'Exemplo Simples - Iniciante', obtido: '%s'", config.Metadata.Name)
	}

	// Verificar componentes
	if len(config.Components) == 0 {
		t.Fatal("Nenhum componente foi carregado")
	}

	// Verificar se o componente de título existe
	found := false
	for _, component := range config.Components {
		if component.ID == "titulo_principal" {
			found = true
			if component.Content != "🎨 Bem-vindo ao Shantilly Layout Manager!" {
				t.Errorf("Conteúdo do título incorreto: %s", component.Content)
			}
			break
		}
	}

	if !found {
		t.Error("Componente titulo_principal não encontrado")
	}

	t.Logf("✅ Configuração carregada com sucesso! Componentes: %d", len(config.Components))
}

// TestValidateConfigExample testa a validação da configuração de exemplo
func TestValidateConfigExample(t *testing.T) {
	examplePath := "example-config.yaml"
	if _, err := os.Stat(examplePath); os.IsNotExist(err) {
		t.Skip("Arquivo de exemplo não encontrado, pulando teste")
		return
	}

	result, err := ValidateConfig(examplePath)
	if err != nil {
		t.Fatalf("Erro ao validar configuração: %v", err)
	}

	if !result.Valid {
		t.Errorf("Configuração inválida. Erros encontrados:")
		for _, configErr := range result.Errors {
			t.Errorf("  - %s: %s", configErr.Field, configErr.Message)
		}
	}

	t.Log("✅ Configuração validada com sucesso!")
}

// TestConfigSummary testa o resumo da configuração
func TestConfigSummary(t *testing.T) {
	examplePath := "example-config.yaml"
	if _, err := os.Stat(examplePath); os.IsNotExist(err) {
		t.Skip("Arquivo de exemplo não encontrado, pulando teste")
		return
	}

	config, err := LoadConfig(examplePath)
	if err != nil {
		t.Fatalf("Erro ao carregar configuração: %v", err)
	}

	summary := config.GetConfigSummary()

	// Verificar se o resumo contém informações básicas
	if name, exists := summary["name"]; exists {
		if name != "Shantilly Layout Manager" {
			t.Errorf("Nome incorreto no resumo: %v", name)
		}
	}

	if components, exists := summary["components"]; exists {
		if count, ok := components.(int); ok {
			if count <= 0 {
				t.Error("Número de componentes deve ser maior que zero")
			}
		}
	}

	t.Logf("✅ Resumo gerado: %+v", summary)
}

// TestLoadNonExistentFile testa comportamento com arquivo inexistente
func TestLoadNonExistentFile(t *testing.T) {
	_, err := LoadConfig("arquivo-inexistente.yaml")

	if err == nil {
		t.Error("Deveria retornar erro para arquivo inexistente")
	}

	// Verificar se é um ConfigError
	if configErr, ok := err.(*ConfigError); ok {
		if configErr.Code != "FILE_NOT_FOUND" {
			t.Errorf("Código de erro incorreto: %s", configErr.Code)
		}
		t.Logf("✅ Erro correto para arquivo inexistente: %s", configErr.Message)
	} else {
		t.Error("Erro deveria ser do tipo ConfigError")
	}
}

// TestValidateInvalidYAML testa comportamento com YAML inválido
func TestValidateInvalidYAML(t *testing.T) {
	// Criar arquivo YAML inválido temporário
	invalidYAML := `
metadata:
  name: "Teste"
  version: "1.0.0"
globals:
  theme:
    name: "teste"
components:
  - id: "teste"
    type: "text"
    # Esta linha está mal indentada e quebra o YAML
  content: "texto com indentação errada"
`

	tempFile, err := os.CreateTemp("", "invalid-yaml-*.yaml")
	if err != nil {
		t.Fatalf("Erro ao criar arquivo temporário: %v", err)
	}
	defer os.Remove(tempFile.Name())

	if _, err := tempFile.WriteString(invalidYAML); err != nil {
		t.Fatalf("Erro ao escrever arquivo temporário: %v", err)
	}
	tempFile.Close()

	// Tentar validar
	result, err := ValidateConfig(tempFile.Name())
	if err != nil {
		t.Fatalf("Erro inesperado na validação: %v", err)
	}

	if result.Valid {
		t.Error("YAML inválido foi considerado válido")
	}

	if len(result.Errors) == 0 {
		t.Error("Nenhum erro foi reportado para YAML inválido")
	}

	t.Logf("✅ YAML inválido corretamente identificado com %d erro(s)", len(result.Errors))
}