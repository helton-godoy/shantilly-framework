# 🚀 Guia Prático de Uso - Shantilly Layout Manager

**Versão**: 1.0.0  
**Data**: 2025-12-09  
**Objetivo**: Guias práticos, exemplos e casos de uso para desenvolvedores

---

## 📋 Índice

1. [Exemplos Práticos](#exemplos-práticos)
2. [Casos de Uso Comuns](#casos-de-uso-comuns)
3. [Receitas de Configuração](#receitas-de-configuração)
4. [Padrões de Design](#padrões-de-design)
5. [Integração com Sistemas Existentes](#integração-com-sistemas-existentes)
6. [Personalização e Extensão](#personalização-e-extensão)
7. [Migração e Compatibilidade](#migração-e-compatibilidade)

---

## 💡 Exemplos Práticos

### 1. Dashboard de Monitoramento Simples

```yaml
metadata:
  version: "1.0.0"
  name: "Dashboard de Monitoramento"
  description: "Interface para monitoramento de sistema"

globals:
  theme:
    name: "dark"
    primary: "#00FF00"  # Verde para status OK
    warning: "#FFFF00"  # Amarelo para warning
    error: "#FF0000"    # Vermelho para erro
    background: "#000000"
    foreground: "#FFFFFF"

components:
  - id: "dashboard_principal"
    type: "layout"
    direction: "horizontal"
    split: 30
    children:
      # Painel esquerdo - Métricas
      - id: "painel_metricas"
        type: "layout"
        direction: "vertical"
        children:
          - id: "titulo_metricas"
            type: "text"
            content: "📊 MÉTRICAS DO SISTEMA"
            style:
              bold: true
              foreground: "#00FF00"
          
          - id: "lista_metricas"
            type: "list"
            items:
              - "CPU: 45% (🟢 Normal)"
              - "Memória: 2.1GB / 4GB (🟢 Normal)"
              - "Disco: 120GB / 500GB (🟡 Atenção)"
              - "Rede: 125 KB/s (🟢 Normal)"
            style:
              foreground: "#FFFFFF"
              border:
                style: "rounded"
                foreground: "#00FF00"
          
          - id: "status_geral"
            type: "text"
            content: "🟢 STATUS GERAL: OPERACIONAL"
            style:
              bold: true
              foreground: "#00FF00"
              background: "#001100"

      # Painel direito - Controles
      - id: "painel_controles"
        type: "layout"
        direction: "vertical"
        children:
          - id: "titulo_controles"
            type: "text"
            content: "🎛️ CONTROLES"
            style:
              bold: true
              foreground: "#4A90E2"
          
          - id: "menu_acoes"
            type: "menu"
            title: "Ações Disponíveis"
            items:
              - id: "acao_refresh"
                label: "🔄 Atualizar Dados"
                value: "refresh"
                shortcut: "r"
              - id: "acao_config"
                label: "⚙️ Configurações"
                value: "config"
                shortcut: "c"
              - id: "acao_logs"
                label: "📋 Ver Logs"
                value: "logs"
                shortcut: "l"
              - id: "acao_sair"
                label: "🚪 Sair"
                value: "exit"
                shortcut: "q"

          - id: "info_sistema"
            type: "text"
            content: |
              ℹ️ INFORMAÇÕES DO SISTEMA
              
              Versão: 1.0.0
              Uptime: 2d 14h 32m
              Última Atualização: 15min atrás
            style:
              foreground: "#CCCCCC"
              border:
                style: "normal"
                foreground: "#666666"

navigation:
  initial_focus: "acao_refresh"
  focus_order:
    - "lista_metricas"
    - "acao_refresh"
    - "acao_config"
    - "acao_logs"
    - "acao_sair"
```

### 2. Assistente de Instalação Multi-Etapa

```yaml
metadata:
  version: "1.0.0"
  name: "Assistente de Instalação"
  description: "Wizard para configuração inicial do sistema"

globals:
  theme:
    name: "moderno"
    primary: "#4A90E2"
    success: "#28A745"
    warning: "#FFC107"
    error: "#DC3545"
    background: "#F8F9FA"
    foreground: "#212529"

components:
  - id: "wizard_principal"
    type: "tabs"
    tabs:
      # Etapa 1: Informações Básicas
      - id: "etapa1"
        title: "1️⃣ Básico"
        content:
          id: "form_basico"
          type: "form"
          title: "Configurações Básicas"
          submit_label: "Próximo ➡️"
          fields:
            - id: "nome_sistema"
              type: "textinput"
              label: "Nome do Sistema:"
              placeholder: "meu-servidor"
              validation:
                required: true
                min_length: 3
                pattern: "^[a-zA-Z0-9_-]+$"
              help: "Nome identificador único para o sistema"
            
            - id: "dominio"
              type: "textinput"
              label: "Domínio:"
              placeholder: "exemplo.com"
              validation:
                required: true
                pattern: "^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?([.][a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$"
              help: "Domínio principal do sistema"
            
            - id: "email_admin"
              type: "textinput"
              label: "E-mail do Administrador:"
              placeholder: "admin@exemplo.com"
              validation:
                required: true
                pattern: "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"
              help: "E-mail para notificações importantes"

      # Etapa 2: Configurações de Rede
      - id: "etapa2"
        title: "2️⃣ Rede"
        content:
          id: "form_rede"
          type: "form"
          title: "Configurações de Rede"
          cancel_label: "⬅️ Voltar"
          submit_label: "Próximo ➡️"
          fields:
            - id: "tipo_rede"
              type: "select"
              label: "Tipo de Configuração:"
              validation:
                required: true
              options:
                - label: "🌐 DHCP (Automático)"
                  value: "dhcp"
                - label: "📍 IP Fixo"
                  value: "static"
            
            - id: "endereco_ip"
              type: "textinput"
              label: "Endereço IP:"
              placeholder: "192.168.1.100"
              validation:
                required: true
                pattern: "^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$"
              depends_on: ["tipo_rede"]
              help: "Endereço IP fixo (obrigatório se IP Fixo)"
            
            - id: "gateway"
              type: "textinput"
              label: "Gateway:"
              placeholder: "192.168.1.1"
              validation:
                pattern: "^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$"
              depends_on: ["tipo_rede"]
              help: "Gateway padrão da rede"

      # Etapa 3: Serviços
      - id: "etapa3"
        title: "3️⃣ Serviços"
        content:
          id: "form_servicos"
          type: "form"
          title: "Serviços para Instalar"
          cancel_label: "⬅️ Voltar"
          submit_label: "Próximo ➡️"
          fields:
            - id: "servico_web"
              type: "checkbox"
              label: "🌐 Servidor Web (Apache/Nginx)"
              help: "Servidor para hospedar aplicações web"
            
            - id: "servico_bd"
              type: "checkbox"
              label: "🗄️ Banco de Dados (MySQL/PostgreSQL)"
              help: "Sistema de gerenciamento de banco de dados"
            
            - id: "servico_mail"
              type: "checkbox"
              label: "📧 Servidor de E-mail"
              help: "Servidor para envio e recebimento de e-mails"
            
            - id: "servico_firewall"
              type: "checkbox"
              label: "🛡️ Firewall (iptables/ufw)"
              help: "Sistema de segurança e controle de acesso"

      # Etapa 4: Revisão e Confirmação
      - id: "etapa4"
        title: "4️⃣ Revisão"
        content:
          id: "layout_revisao"
          type: "layout"
          direction: "vertical"
          children:
            - id: "resumo_config"
              type: "text"
              content: |
                📋 RESUMO DA CONFIGURAÇÃO
                
                Por favor, revise todas as configurações antes de continuar:
              style:
                bold: true
                foreground: "#4A90E2"
            
            - id: "lista_resumo"
              type: "list"
              items:
                - "Nome: {{nome_sistema}}"
                - "Domínio: {{dominio}}"
                - "E-mail: {{email_admin}}"
                - "Rede: {{tipo_rede}}"
                - "Serviços: {{servicos_selecionados}}"
              style:
                foreground: "#212529"
                border:
                  style: "rounded"
                  foreground: "#4A90E2"
            
            - id: "confirmacao"
              type: "checkbox"
              label: "✅ Confirmo que as informações estão corretas"
              validation:
                required: true
              help: "Confirmação obrigatória para prosseguir"

events:
  on_change:
    tipo_rede:
      - action: "toggle_visibility"
        target: "endereco_ip"
      - action: "toggle_visibility"
        target: "gateway"
  
  on_submit:
    - action: "generate_config"
    - action: "install_services"
    - action: "show_success"

navigation:
  focus_cycle: "wrap"
  shortcuts:
    proxima_etapa:
      key: "ctrl+n"
      action: "next_tab"
    etapa_anterior:
      key: "ctrl+p"
      action: "prev_tab"
    ajuda:
      key: "f1"
      action: "show_help"
```

---

## 🎯 Casos de Uso Comuns

### 1. Sistema de Configuração de Servidor

**Cenário**: Interface para configurar múltiplos servidores com diferentes perfis.

```yaml
# Configuração de múltiplos servidores
components:
  - id: "seletor_servidor"
    type: "select"
    label: "Servidor:"
    options:
      - label: "🌐 Web Server (web-01)"
        value: "web-01"
      - label: "🗄️ Database (db-01)"
        value: "db-01"
      - label: "📧 Mail Server (mail-01)"
        value: "mail-01"
      - label: "📁 File Server (file-01)"
        value: "file-01"
  
  - id: "config_servidor"
    type: "layout"
    direction: "vertical"
    children:
      # Configurações específicas por tipo
      - id: "config_web"
        type: "form"
        visible: false  # Visível apenas para web servers
        fields:
          - id: "nginx_enabled"
            type: "checkbox"
            label: "Habilitar Nginx"
          - id: "php_version"
            type: "select"
            label: "Versão PHP:"
            options:
              - label: "PHP 7.4"
                value: "7.4"
              - label: "PHP 8.0"
                value: "8.0"
              - label: "PHP 8.1"
                value: "8.1"
      
      - id: "config_database"
        type: "form"
        visible: false  # Visível apenas para database servers
        fields:
          - id: "mysql_version"
            type: "select"
            label: "Versão MySQL:"
            options:
              - label: "MySQL 5.7"
                value: "5.7"
              - label: "MySQL 8.0"
                value: "8.0"
          - id: "max_connections"
            type: "number"
            label: "Máximo de Conexões:"
            validation:
              min: 100
              max: 1000

events:
  on_change:
    seletor_servidor:
      - action: "toggle_config_visibility"
        target: "config_{{value}}"
      - action: "load_server_config"
        data:
          server: "{{value}}"
```

### 2. Monitoramento de Aplicações

**Cenário**: Dashboard para monitorar múltiplas aplicações em tempo real.

```yaml
components:
  - id: "grid_apps"
    type: "layout"
    direction: "grid"
    children:
      # Card de aplicativo
      - id: "app_web_card"
        type: "layout"
        style:
          border:
            style: "rounded"
            foreground: "#28B463"  # Verde se OK
        children:
          - id: "app_web_title"
            type: "text"
            content: "🌐 Aplicação Web"
            style:
              bold: true
          - id: "app_web_status"
            type: "text"
            content: "🟢 Online (99.9%)"
          - id: "app_web_response"
            type: "text"
            content: "⏱️ 120ms"
          - id: "app_web_requests"
            type: "text"
            content: "📊 1.2k req/min"

  - id: "app_api_card"
    type: "layout"
    style:
      border:
        style: "rounded"
        foreground: "#F39C12"  # Amelho se warning
    children:
      - id: "app_api_title"
        type: "text"
        content: "🔌 API Gateway"
        style:
          bold: true
      - id: "app_api_status"
        type: "text"
        content: "🟡 Degradado (98.5%)"
      - id: "app_api_response"
        type: "text"
        content: "⏱️ 350ms"
      - id: "app_api_errors"
        type: "text"
        content: "⚠️ 2.1% erro"

events:
  on_load:
    - action: "start_monitoring"
    - action: "refresh_metrics"
      interval: 5s
  
  on_change:
    refresh_metrics:
      - action: "update_all_cards"
```

---

## 🍳 Receitas de Configuração

### 1. Layout Responsivo com Proporções

```yaml
# Layout que se adapta ao tamanho da tela
- id: "dashboard_responsivo"
  type: "layout"
  direction: "horizontal"
  responsive: true
  proportions: [0.3, 0.7]  # 30% / 70%
  min_dimensions:
    sidebar: 200
    content: 400
  children:
    - id: "sidebar"
      type: "menu"
      min_width: 200
      # Conteúdo do menu...
    
    - id: "main_content"
      type: "layout"
      direction: "vertical"
      # Conteúdo principal...
```

### 2. Formulário com Validação Complexa

```yaml
- id: "form_avancado"
  type: "form"
  title: "Configuração Avançada"
  fields:
    # Campo com validação personalizada
    - id: "campo_personalizado"
      type: "textinput"
      label: "Código Promocional:"
      validation:
        custom: "validatePromoCode"
        message: "Código promocional inválido"
      help: "Digite um código promocional válido"
    
    # Campo com validação assíncrona
    - id: "verificar_email"
      type: "textinput"
      label: "E-mail para Verificação:"
      validation:
        async: true
        custom: "checkEmailAvailability"
        message: "E-mail já está em uso"
      help: "Verificaremos se o e-mail está disponível"
    
    # Campo dependente
    - id: "cep"
      type: "textinput"
      label: "CEP:"
      validation:
        pattern: "^[0-9]{5}-?[0-9]{3}$"
        depends_on: ["pais"]
        message: "CEP obrigatório apenas para Brasil"
    
    - id: "endereco"
      type: "textinput"
      label: "Endereço:"
      depends_on: ["cep"]
      validation:
        required: true
        min_length: 10
```

---

## 🎨 Padrões de Design

### 1. Padrão Master-Detail

```yaml
# Estrutura padrão para listas com detalhes
components:
  - id: "master_detail_layout"
    type: "layout"
    direction: "horizontal"
    split: 40  # 40% para lista, 60% para detalhes
    
    # Painel da lista (Master)
    - id: "lista_painel"
      type: "layout"
      direction: "vertical"
      children:
        - id: "filtro_lista"
          type: "textinput"
          placeholder: "Filtrar itens..."
        - id: "tabela_lista"
          type: "table"
          # Colunas e dados...
    
    # Painel de detalhes (Detail)
    - id: "detalhes_painel"
      type: "layout"
      direction: "vertical"
      children:
        - id: "titulo_item"
          type: "text"
          content: "Detalhes do Item Selecionado"
        - id: "form_detalhes"
          type: "form"
          # Campos de edição...
```

### 2. Padrão Wizard Multi-Etapa

```yaml
# Estrutura para assistentes passo-a-passo
components:
  - id: "wizard_assistente"
    type: "tabs"
    tabs:
      - id: "etapa_1"
        title: "1. Informações Básicas"
        content: # Formulário básico
      - id: "etapa_2"
        title: "2. Configurações"
        content: # Configurações específicas
      - id: "etapa_3"
        title: "3. Revisão"
        content: # Revisão final

# Navegação controlada
navigation:
  shortcuts:
    proxima_etapa:
      key: "ctrl+right"
      action: "next_step"
    etapa_anterior:
      key: "ctrl+left"
      action: "prev_step"
```

---

## 🔗 Integração com Sistemas Existentes

### 1. Integração com APIs REST

```yaml
# Configuração para integração com API externa
globals:
  api:
    base_url: "https://api.exemplo.com"
    timeout: 30s
    authentication:
      type: "bearer"
      token: "{{API_TOKEN}}"

events:
  on_load:
    - action: "fetch_data_from_api"
      endpoint: "/dashboard/data"
      method: "GET"
  
  on_change:
    filtro_dados:
      - action: "debounce"
        timeout: 500ms
      - action: "fetch_filtered_data"
        endpoint: "/dashboard/filtered"
        method: "POST"
        data:
          filter: "{{filtro_dados}}"

output:
  destination: "http"
  format: "json"
  endpoint: "https://api.exemplo.com/webhook"
  method: "POST"
```

### 2. Integração com Banco de Dados

```yaml
# Configuração para conexão com banco
globals:
  database:
    type: "postgresql"
    host: "localhost"
    port: 5432
    database: "shantilly_db"
    username: "{{DB_USER}}"
    password: "{{DB_PASSWORD}}"
    ssl_mode: "require"

events:
  on_submit:
    - action: "save_to_database"
      table: "user_configs"
      operation: "INSERT"
    - action: "log_activity"
      table: "activity_log"
      operation: "INSERT"
```

---

## 🔧 Personalização e Extensão

### 1. Criando Componente Customizado

```go
// internal/components/custom-widget.go
package components

import (
    "fmt"
    "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
)

type CustomWidget struct {
    *BaseComponent
    data    []string
    style   lipgloss.Style
}

func NewCustomWidget(id string, data []string) *CustomWidget {
    return &CustomWidget{
        BaseComponent: NewBaseComponent(id, "custom"),
        data:         data,
        style:        lipgloss.NewStyle(),
    }
}

func (c *CustomWidget) View() string {
    var content strings.Builder
    for _, item := range c.data {
        content.WriteString(c.style.Render(item))
        content.WriteString("\n")
    }
    return content.String()
}

func (c *CustomWidget) SetData(data []string) {
    c.data = data
}
```

### 2. Tema Customizado

```yaml
# themes/corporate-blue.yaml
globals:
  theme:
    name: "corporate_blue"
    primary: "#1E3A8A"      # Azul corporativo
    secondary: "#3B82F6"    # Azul claro
    success: "#10B981"      # Verde
    warning: "#F59E0B"      # Âmbar
    error: "#EF4444"        # Vermelho
    info: "#06B6D4"         # Cyan
    background: "#F8FAFC"   # Cinza muito claro
    foreground: "#1E293B"   # Cinza escuro
    border: "#CBD5E1"       # Cinza médio
    
    # Estilos específicos
    title:
      bold: true
      foreground: "#1E3A8A"
    
    button:
      primary:
        background: "#1E3A8A"
        foreground: "#FFFFFF"
      secondary:
        background: "#3B82F6"
        foreground: "#FFFFFF"
    
    input:
      border: "#CBD5E1"
      focus_border: "#1E3A8A"
      foreground: "#1E293B"
      background: "#FFFFFF"
```

---

## 🔄 Migração e Compatibilidade

### 1. Migração de Versão 0.x para 1.0

```yaml
# Configuração v0.x (legado)
components:
  - id: "main_layout"
    type: "hbox"  # Sintaxe antiga
    children: []  # Campos antigos

# Migração para v1.0
components:
  - id: "main_layout"
    type: "layout"
    direction: "horizontal"  # Novo campo obrigatório
    children: []  # Mantém compatibilidade
```

### 2. Script de Migração Automática

```bash
#!/bin/bash
# scripts/migrate-to-v1.sh

echo "🔄 Iniciando migração para Shantilly v1.0..."

# Backup da configuração atual
cp config.yaml config.yaml.backup

# Aplicar transformações de migração
sed -i 's/type: "hbox"/type: "layout"\n    direction: "horizontal"/g' config.yaml
sed -i 's/type: "vbox"/type: "layout"\n    direction: "vertical"/g' config.yaml
sed -i 's/visible: yes/visible: true/g' config.yaml
sed -i 's/visible: no/visible: false/g' config.yaml

# Verificar configuração migrada
if shantilly validate --config config.yaml; then
    echo "✅ Migração concluída com sucesso!"
    echo "📋 Backup salvo em: config.yaml.backup"
else
    echo "❌ Erro na migração. Restaurando backup..."
    mv config.yaml.backup config.yaml
    exit 1
fi
```

---

**Última Atualização**: 2025-12-09  
**Versão do Documento**: 1.0.0

---

*Este guia prático complementa a documentação técnica principal e fornece exemplos concretos para facilitar a implementação e uso do Shantilly Layout Manager.*