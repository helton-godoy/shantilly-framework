# 🚀 Quickstart - Shantilly TUI Framework

Este guia prático demonstra como usar o **Shantilly** para criar interfaces interativas avançadas no terminal utilizando configuração declarativa YAML.

## 📋 Sobre o Exemplo

O arquivo [`configs/quickstart-config.yaml`](../configs/quickstart-config.yaml) apresenta um assistente completo para configuração de servidores web, demonstrando:

- ✅ **Layouts aninhados** (horizontal/vertical com proporções)
- ✅ **Sistema de abas** para organização da interface
- ✅ **Formulários avançados** com validações em tempo real
- ✅ **Menus interativos** com navegação por teclado
- ✅ **Componentes diversos** (sliders, checkboxes, selects, etc.)
- ✅ **Temas e estilos** personalizados
- ✅ **Validações complexas** com dependências entre campos
- ✅ **Eventos e ações** dinâmicas
- ✅ **Configuração remota** SSH opcional

## 🎯 Casos de Uso Demonstrados

### 1. **Assistente de Configuração**

- Coleta estruturada de dados do servidor
- Validações automáticas e feedback em tempo real
- Dependências condicionais entre campos

### 2. **Interface Multi-Aba**

- Organização lógica em etapas (Básico → Avançado → Revisão)
- Navegação intuitiva com atalhos de teclado
- Estado persistente entre abas

### 3. **Dashboard de Monitoramento**

- Exibição de dados em tempo real
- Layout responsivo adaptável ao terminal
- Componentes visuais avançados

## 🏗️ Estrutura da Configuração

### Metadados (`metadata`)

```yaml
metadata:
  version: "1.0.0"
  name: "Nome da aplicação"
  description: "Descrição detalhada"
  author: "Seu nome"
  tags:
    - categoria1
    - categoria2
```

### Configurações Globais (`globals`)

Define temas, layout padrão, navegação e internacionalização:

```yaml
globals:
  theme:
    name: "moderno"
    primary: "#4A90E2"
    secondary: "#50C878"
    background: "#1C1C1E"
    foreground: "#FFFFFF"

  navigation:
    tab_navigation: true
    arrow_navigation: true
    mouse_navigation: true
    wrap_around: true
```

## 🧩 Componentes Principais

### 1. **Sistema de Abas (`tabs`)**

Organiza conteúdo em múltiplas seções navegáveis:

```yaml
- id: "minhas_abas"
  type: "tabs"
  tabs:
    - id: "aba1"
      title: "🏠 Básico"
      content:
        # conteúdo da aba
    - id: "aba2"
      title: "⚙️  Avançado"
      content:
        # conteúdo da aba
```

### 2. **Formulários (`form`)**

Coleta estruturada de dados com validações:

```yaml
- id: "meu_formulario"
  type: "form"
  title: "Título do Formulário"
  submit_label: "Enviar"
  cancel_label: "Cancelar"
  fields:
    - id: "campo_texto"
      type: "textinput"
      label: "Nome:"
      validation:
        required: true
        min_length: 3
        pattern: "^[a-zA-Z]+$"
```

### 3. **Layouts (`layout`)**

Estrutura componentes em arranjos horizontais/verticais:

```yaml
- id: "meu_layout"
  type: "layout"
  direction: "horizontal" # ou "vertical"
  split: 70 # proporção em %
  children:
    - id: "painel_esquerdo"
      type: "form"
      # configurações...
    - id: "painel_direito"
      type: "menu"
      # configurações...
```

### 4. **Menus (`menu`)**

Navegação hierárquica com opções interativas:

```yaml
- id: "meu_menu"
  type: "menu"
  title: "Menu Principal"
  items:
    - id: "opcao1"
      label: "Configurações"
      value: "config"
      icon: "⚙️"
      shortcut: "Ctrl+C"
    - id: "opcao2"
      label: "Sair"
      value: "exit"
      icon: "🚪"
```

## 🎨 Componentes de Interface

### Entrada de Dados

- **`textinput`** - Campo de texto simples
- **`password`** - Campo de senha mascarado
- **`textarea`** - Área de texto multilinha
- **`number`** - Campo numérico com validação
- **`datetime`** - Seletor de data/hora

### Seleção

- **`checkbox`** - Caixas de seleção individuais
- **`radiogroup`** - Grupo de opções mutuamente exclusivas
- **`select`** - Lista suspensa de opções
- **`multiselect`** - Seleção múltipla
- **`slider`** - Controle deslizante numérico

### Especializados

- **`filepicker`** - Seletor de arquivos
- **`colorpicker`** - Seletor de cores
- **`button`** - Botões interativos
- **`table`** - Tabelas de dados
- **`list`** - Listas dinâmicas

## 🔍 Validações Avançadas

### Tipos de Validação

```yaml
validation:
  required: true # Campo obrigatório
  min_length: 5 # Comprimento mínimo
  max_length: 50 # Comprimento máximo
  pattern: "^[a-zA-Z]+$" # Expressão regular
  custom: "validateEmail" # Função customizada
  async: true # Validação assíncrona
  depends_on: ["campo1"] # Dependência de outro campo
```

### Validações Condicionais

```yaml
- id: "certificado_ssl"
  type: "filepicker"
  validation:
    required: false
    depends_on: ["habilitar_ssl"]
    message: "Certificado obrigatório quando SSL está habilitado"
```

## ⌨️ Navegação e Atalhos

### Navegação por Teclado

- **Tab/Shift+Tab** - Próximo/anterior campo
- **Setas** - Navegação em listas e menus
- **Enter** - Ativar botões e submeter formulários
- **Esc** - Cancelar/fechar

### Atalhos Customizáveis

```yaml
navigation:
  shortcuts:
    ajuda:
      key: "f1"
      action: "show_help"
      global: true
    salvar:
      key: "ctrl+s"
      action: "save_config"
```

## 🎭 Eventos e Ações

### Eventos Disponíveis

```yaml
events:
  on_load: # Quando a interface carrega
    - action: "set_theme"
      component: "globals"

  on_change: # Quando valores mudam
    campo_ssl:
      - action: "toggle_visibility"
        target: "campo_certificado"

  on_submit: # Quando formulário é submetido
    - action: "validate_all"
    - action: "generate_config"
```

## 📤 Saída de Dados

### Formatos de Saída

```yaml
output:
  destination: "stdout" # stdout, stderr, file
  format: "json" # json, yaml, csv, xml, table
  options:
    pretty: true # Formatação legível
    include_metadata: true
    include_timestamps: true
```

### Exemplo de Saída JSON

```json
{
  "metadata": {
    "version": "1.0.0",
    "timestamp": "2024-01-15T10:30:00Z"
  },
  "data": {
    "server_name": "web-server-01",
    "environment": "production",
    "port": 443,
    "ssl_enabled": true,
    "worker_processes": 8,
    "max_memory": 1024
  }
}
```

## 🚀 Como Usar

### 1. **Pré-requisitos**

```bash
# Certifique-se de ter o Shantilly instalado
go install github.com/shantilly/tui-framework/cmd/shantilly@latest

# Clone ou baixe o arquivo de exemplo
curl -O https://exemplo.com/quickstart-config.yaml
```

### 2. **Execução Básica**

```bash
# Executar interface interativa
shantilly run --config quickstart-config.yaml

# Executar em modo remoto (SSH)
shantilly run --config quickstart-config.yaml --remote servidor.example.com

# Executar com logging detalhado
shantilly run --config quickstart-config.yaml --verbose
```

### 3. **Flags Úteis**

```bash
# Ajuda geral
shantilly --help

# Validar configuração sem executar
shantilly validate --config quickstart-config.yaml

# Listar componentes disponíveis
shantilly list-components

# Gerar template básico
shantilly init --template wizard
```

## 🔧 Personalização

### Criando Seu Próprio Tema

```yaml
globals:
  theme:
    name: "meu_tema"
    primary: "#FF6B6B" # Vermelho
    secondary: "#4ECDC4" # Verde-água
    success: "#45B7D1" # Azul
    warning: "#FFA07A" # Salmão
    error: "#FF6B6B" # Vermelho
    background: "#2C3E50" # Azul escuro
    foreground: "#ECF0F1" # Cinza claro
    border: "#34495E" # Cinza escuro
```

### Adicionando Componentes Customizados

```yaml
components:
  - id: "meu_componente"
    type: "custom"
    component_path: "/caminho/para/MeuComponente.so"
    config:
      propriedade1: "valor1"
      propriedade2: "valor2"
```

## 🛠️ Desenvolvimento

### Estrutura Recomendada de Projeto

```
meu-projeto/
├── configs/
│   ├── assistente-servidor.yaml
│   ├── dashboard-monitor.yaml
│   └── wizard-instalacao.yaml
├── themes/
│   ├── moderno.yaml
│   ├── classico.yaml
│   └── minimalista.yaml
├── i18n/
│   ├── pt-BR.yaml
│   ├── en-US.yaml
│   └── es-ES.yaml
└── custom-components/
    ├── MeuComponente.go
    └── OutroComponente.go
```

### Boas Práticas

1. **Organize por funcionalidade** - Separe configurações em arquivos temáticos
2. **Use metadados descritivos** - Facilite manutenção e versionamento
3. **Aproveite herança de temas** - Crie temas base e variações
4. **Documente componentes complexos** - Use comentários explicativos
5. **Teste em diferentes terminais** - Garanta responsividade

## 🔍 Debugging e Troubleshooting

### Comandos de Debug

```bash
# Executar com tracing detalhado
shantilly run --config config.yaml --trace

# Verificar sintaxe da configuração
shantilly validate --config config.yaml

# Monitorar performance
shantilly run --config config.yaml --profile
```

### Problemas Comuns

1. **Configuração não carrega** - Verifique sintaxe YAML e esquema
2. **Componentes não aparecem** - Confirme IDs únicos e hierarquia
3. **Validações não funcionam** - Revise expressões regulares e dependências
4. **Navegação quebrada** - Verifique focus_order e componentes focáveis

## 📚 Recursos Adicionais

### Documentação Oficial

- [Guia do Desenvolvedor](https://docs.shantilly.dev)
- [Referência de API](https://api.shantilly.dev)
- [Exemplos Avançados](https://examples.shantilly.dev)

### Comunidade

- [Discord](https://discord.gg/shantilly)
- [GitHub Issues](https://github.com/shantilly/tui-framework/issues)
- [Stack Overflow](https://stackoverflow.com/questions/tagged/shantilly)

### Tutoriais em Vídeo

- [Criando seu primeiro assistente](https://youtube.com/shantilly-tutorial-1)
- [Layouts avançados e responsividade](https://youtube.com/shantilly-tutorial-2)
- [Validações e eventos customizados](https://youtube.com/shantilly-tutorial-3)

## 🎉 Próximos Passos

Agora que você conhece os conceitos básicos:

1. **Experimente o exemplo** - Execute o arquivo de configuração fornecido
2. **Modifique valores** - Teste diferentes configurações e veja os resultados
3. **Crie seu projeto** - Use o exemplo como base para suas próprias interfaces
4. **Explore recursos avançados** - Estude temas, eventos e componentes customizados
5. **Contribua** - Compartilhe seus projetos e melhorias com a comunidade

---

**Happy coding!** 🎯

_Shantilly - Interfaces de terminal modernas e elegantes para desenvolvedores exigentes._