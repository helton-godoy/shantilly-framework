# 🎯 Shantilly TUI Framework

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)]()

**Shantilly** é um framework moderno e poderoso para criação de interfaces de usuário em terminal (TUI) usando configuração declarativa YAML. Construído sobre o [Bubble Tea](https://github.com/charmbracelet/bubbletea), oferece uma abordagem intuitiva para desenvolver aplicações TUI complexas com layouts flexíveis, formulários avançados e validações em tempo real.

## ✨ Características Principais

- 🚀 **Configuração Declarativa**: Crie interfaces usando YAML, sem necessidade de escrever Go complexo
- 🎨 **Layouts Flexíveis**: Suporte a layouts horizontais, verticais, grid e composição hierárquica
- 📝 **Formulários Avançados**: Validações em tempo real, dependências entre campos e suporte a múltiplos tipos de input
- 🎭 **Temas Customizáveis**: Sistema completo de temas com cores, estilos e personalização
- ⌨️ **Navegação Intuitiva**: Suporte a teclado, mouse e atalhos customizáveis
- 🔄 **Eventos Dinâmicos**: Sistema robusto de eventos e ações em tempo real
- 🌍 **Modo Remoto**: Suporte a execução remota via SSH
- 📊 **Monitoramento**: Logging estruturado e métricas de performance

## 🎯 Casos de Uso

- **Assistentas de Configuração**: Wizards multi-etapa para configuração de sistemas
- **Dashboards de Monitoramento**: Interfaces para monitoramento de servidores e aplicações
- **Ferramentas de Administração**: CLIs ricas para gerenciamento de sistemas
- **Interfaces de Deploy**: Ferramentas para deployment e operações DevOps
- **Sistemas de Formulários**: Coleta estruturada de dados com validações

## 🚀 Início Rápido

### Instalação

```bash
# Instalar via Go
go install github.com/shantilly/tui-framework/cmd/shantilly@latest

# Verificar instalação
shantilly --version
```

### Primeiro Exemplo

Crie um arquivo `meu-primeiro.yaml`:

```yaml
metadata:
  version: "1.0.0"
  name: "Meu Primeiro App"
  description: "Exemplo básico do Shantilly"

globals:
  theme:
    name: "moderno"
    primary: "#4A90E2"
    background: "#FFFFFF"
    foreground: "#212529"

components:
  - id: "layout_principal"
    type: "layout"
    direction: "vertical"
    children:
      - id: "titulo"
        type: "text"
        content: "🎯 Olá, Shantilly!"
        style:
          bold: true
          foreground: "#4A90E2"
      
      - id: "formulario"
        type: "form"
        title: "Dados Pessoais"
        fields:
          - id: "nome"
            type: "textinput"
            label: "Seu nome:"
            validation:
              required: true
```

Execute:

```bash
shantilly run --config meu-primeiro.yaml
```

## 📚 Documentação

- **[🚀 Quickstart](docs/quickstart.md)** - Guia de primeiros passos
- **[📖 Guia Prático](docs/guides/practical-guide.md)** - Exemplos avançados e casos de uso
- **[🔧 Documentação Técnica](docs/DOCUMENTACAO_TECNICA.md)** - Especificações detalhadas
- **[📊 Modelo de Dados](docs/api/data-model.md)** - Referência da API
- **[💡 Exemplos](examples/)** - Coleção de exemplos práticos

## 🛠️ Estrutura do Projeto

```
shantilly-framework/
├── cmd/                    # Aplicações principais
│   └── layout-manager/     # CLI principal
├── internal/               # Código interno
│   ├── components/         # Componentes TUI
│   └── config/            # Sistema de configuração
├── configs/               # Arquivos de configuração de exemplo
├── docs/                  # Documentação
│   ├── guides/           # Guias práticos
│   └── api/              # Referência da API
├── examples/             # Exemplos de uso
├── contracts/            # Schemas e contratos
└── specs/               # Especificações funcionais
```

## 🎮 Exemplos Interativos

### Formulário Básico
```bash
shantilly run --config examples/basic/basic-example.yaml
```

### Assistente Multi-Etapa
```bash
shantilly run --config configs/quickstart-config.yaml
```

### Dashboard de Monitoramento
```bash
shantilly run --config configs/layout-manager.yaml
```

## 🧩 Componentes Disponíveis

### Layout e Estrutura
- **Layout**: Container flexível para organização de componentes
- **Tabs**: Sistema de abas para múltiplas visualizações
- **Grid**: Layout em grade para interfaces complexas

### Formulários e Entrada
- **Form**: Container para campos de formulário
- **TextInput**: Campo de texto com validação
- **Number**: Entrada numérica com limites
- **Select**: Lista suspensa de opções
- **MultiSelect**: Seleção múltipla
- **Checkbox**: Caixas de seleção
- **RadioGroup**: Opções mutuamente exclusivas
- **Slider**: Controle deslizante numérico
- **Password**: Campo de senha mascarado
- **TextArea**: Área de texto multilinha

### Exibição e Feedback
- **Text**: Exibição de texto formatado
- **List**: Lista dinâmica de itens
- **Table**: Tabelas de dados
- **Button**: Botões interativos
- **Progress**: Barras de progresso
- **Spinner**: Indicadores de carregamento

### Especializados
- **FilePicker**: Seletor de arquivos
- **ColorPicker**: Seletor de cores
- **Menu**: Menu de navegação hierárquico

## 🎨 Temas e Personalização

### Temas Predefinidos

```yaml
globals:
  theme:
    name: "dark"      # dark, light, corporativo, etc.
    primary: "#4A90E2"
    secondary: "#50C878"
    background: "#1C1C1E"
    foreground: "#FFFFFF"
```

### Customização Avançada

```yaml
components:
  - id: "meu_componente"
    type: "text"
    style:
      foreground: "#FF6B6B"
      background: "#2C3E50"
      bold: true
      border:
        style: "rounded"
        foreground: "#4A90E2"
```

## 🔄 Eventos e Ações

```yaml
events:
  on_load:
    - action: "initialize_data"
  
  on_change:
    campo_email:
      - action: "validate_email"
      - action: "check_availability"
        async: true
  
  on_submit:
    - action: "save_data"
    - action: "show_success"
    - action: "export_json"
```

## 📊 Monitoramento e Debug

```bash
# Executar com logging detalhado
shantilly run --config config.yaml --verbose

# Validar configuração
shantilly validate --config config.yaml

# Perfil de performance
shantilly run --config config.yaml --profile

# Trace detalhado
shantilly run --config config.yaml --trace
```

## 🌍 Modo Remoto

```yaml
remote:
  enabled: true
  host: "servidor.exemplo.com"
  user: "admin"
  key_file: "~/.ssh/id_rsa"
```

```bash
# Executar remotamente
shantilly run --config config.yaml --remote usuario@servidor
```

## 🧪 Desenvolvimento

### Executar Testes

```bash
go test ./...
go test -v ./internal/components/
```

### Build

```bash
# Build local
go build -o shantilly ./cmd/layout-manager

# Build para múltiplas plataformas
GOOS=linux GOARCH=amd64 go build -o shantilly-linux ./cmd/layout-manager
GOOS=windows GOARCH=amd64 go build -o shantilly.exe ./cmd/layout-manager
```

### Lint e Format

```bash
golangci-lint run
go fmt ./...
```

## 🤝 Contribuição

Contribuições são bem-vindas! Por favor:

1. Fork o repositório
2. Crie uma branch para sua feature (`git checkout -b feature/nova-funcionalidade`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova funcionalidade'`)
4. Push para a branch (`git push origin feature/nova-funcionalidade`)
5. Abra um Pull Request

### Diretrizes

- Siga os padrões de código Go
- Adicione testes para novas funcionalidades
- Atualize a documentação conforme necessário
- Use mensagens de commit descritivas

## 📄 Licença

Este projeto está licenciado sob a Licença MIT - veja o arquivo [LICENSE](LICENSE) para detalhes.

## 🙏 Agradecimentos

- [Charmbracelet](https://charmbracelet.github.io/) - Por Bubble Tea e bibliotecas incríveis
- [Comunidade Go](https://golang.org/) - Por criar uma linguagem fantástica
- **Contribuidores** - Por tornar este projeto possível

## 📞 Suporte

- **Issues**: [GitHub Issues](https://github.com/shantilly/tui-framework/issues)
- **Discussions**: [GitHub Discussions](https://github.com/shantilly/tui-framework/discussions)
- **Discord**: [Servidor da Comunidade](https://discord.gg/shantilly)
- **Email**: support@shantilly.dev

---

<div align="center">

**[Website](https://shantilly.dev)** • 
**[Documentação](https://docs.shantilly.dev)** • 
**[Exemplos](examples/)** • 
**[Comunidade](https://discord.gg/shantilly)**

Feito com ❤️ pela equipe Shantilly

</div>