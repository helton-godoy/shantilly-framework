# Modelo de Dados - Shantilly TUI Framework

## Visão Geral

Este documento descreve o modelo de dados do Shantilly, um framework avançado para construção de interfaces de usuário em terminal (TUI). O modelo baseia-se em uma estrutura hierárquica de componentes definida no `config.schema.json`, permitindo a criação declarativa de interfaces interativas complexas através de arquivos de configuração YAML/JSON.

## Arquitetura Hierárquica

O modelo segue uma arquitetura hierárquica composta por três níveis principais:

```
TUI (Raiz)
├── Metadata
├── Globals (Configurações Globais)
├── Components (Componentes da Interface)
│   ├── Layouts (Containers de Layout)
│   ├── Forms (Formulários)
│   ├── Menus (Menus de Navegação)
│   ├── Tabs (Abas)
│   └── Widgets (Componentes Básicos)
├── Navigation (Sistema de Navegação)
├── Data (Variáveis e Bindings)
├── Events (Sistema de Eventos)
├── Validation (Regras de Validação)
├── Output (Configurações de Saída)
├── Remote (Modo Remoto)
├── Monitoring (Monitoramento)
├── Testing (Testes)
└── Extensibility (Extensibilidade)
```

## Entidades Principais

### 1. TUI (Terminal User Interface)

**Descrição**: Entidade raiz que representa a interface completa do terminal.

**Campos Principais**:

- `metadata`: Metadados da aplicação
  - `version` (string): Versão da configuração
  - `name` (string): Nome da aplicação
  - `description` (string): Descrição da aplicação
  - `author` (string): Autor da aplicação
  - `tags` (array[string]): Tags para categorização

- `globals`: Configurações globais aplicáveis a toda a interface
- `components`: Lista hierárquica de componentes
- `navigation`: Configurações de navegação e foco
- `data`: Variáveis e bindings de dados
- `events`: Sistema de eventos e handlers
- `validation`: Regras de validação globais
- `output`: Configurações de saída e exportação
- `remote`: Configurações para modo remoto (SSH)
- `monitoring`: Configurações de logging e métricas
- `testing`: Configurações de teste e cobertura
- `extensibility`: Plugins e componentes customizados

### 2. Component

**Descrição**: Interface base para todos os componentes da TUI.

**Campos Comuns (Component Base)**:

- `id` (string, obrigatório): Identificador único do componente
- `type` (string, obrigatório): Tipo do componente
- `name` (string): Nome programático do componente
- `label` (string): Rótulo exibido ao usuário
- `placeholder` (string): Texto de placeholder
- `help` (string): Texto de ajuda
- `style`: Estilos visuais (cores, formatação)
- `border`: Configurações de borda
- `margin`: Espaçamentos externos
- `padding`: Espaçamentos internos
- `dimensions`: Dimensões (largura, altura, min/max)
- `position`: Posicionamento (x, y)
- `visible` (boolean): Visibilidade do componente
- `disabled` (boolean): Estado desabilitado
- `focusable` (boolean): Capacidade de receber foco
- `validation`: Regras de validação específicas
- `key_bindings`: Atalhos de teclado personalizados

### 3. Layout

**Descrição**: Container responsável pela organização espacial dos componentes.

**Campos Específicos**:

- `direction` (enum): Direção do layout
  - `horizontal`: Componentes lado a lado
  - `vertical`: Componentes empilhados
- `split` (number): Proporção de divisão (0-100)
- `children`: Lista de componentes filhos
- `gap` (integer): Espaçamento entre componentes
- `justify` (enum): Alinhamento horizontal
- `align` (enum): Alinhamento vertical

### 4. Form (Formulário)

**Descrição**: Componente para coleta estruturada de dados.

**Campos Específicos**:

- `title` (string): Título do formulário
- `submit_label` (string): Texto do botão de envio
- `cancel_label` (string): Texto do botão de cancelamento
- `reset_label` (string): Texto do botão de reset
- `submit_on_enter` (boolean): Enviar ao pressionar Enter
- `clear_on_submit` (boolean): Limpar após envio
- `fields`: Lista de campos do formulário

### 5. Menu

**Descrição**: Componente para seleção de opções.

**Campos Específicos**:

- `title` (string): Título do menu
- `items`: Lista de opções do menu
  - `id` (string): Identificador da opção
  - `label` (string): Texto exibido
  - `value` (string): Valor retornado
  - `description` (string): Descrição da opção
  - `disabled` (boolean): Estado desabilitado
  - `icon` (string): Ícone representativo
  - `shortcut` (string): Atalho de teclado
  - `submenu` (string): Referência para submenu
- `multiselect` (boolean): Permite múltiplas seleções
- `searchable` (boolean): Permite busca
- `filterable` (boolean): Permite filtragem

### 6. Tabs (Abas)

**Descrição**: Componente para organização em múltiplas visualizações.

**Campos Específicos**:

- `tabs`: Lista de abas
  - `id` (string): Identificador da aba
  - `title` (string): Título da aba
  - `content`: Componente de conteúdo da aba
  - `closable` (boolean): Permite fechamento
  - `disabled` (boolean): Estado desabilitado

### 7. Widgets (Componentes Básicos)

**Tipos Disponíveis**:

- **Entrada de Texto**: `textinput`, `password`, `textarea`
- **Entrada Numérica**: `number`, `range`, `slider`
- **Entrada de Data/Hora**: `datetime`, `datepicker`
- **Seleção**: `checkbox`, `radiogroup`, `select`, `multiselect`
- **Arquivos**: `filepicker`, `colorpicker`
- **Ação**: `button`
- **Exibição**: `table`, `list`, `chart`, `progress`, `spinner`

## Relacionamentos Hierárquicos

### Herança e Composição

```
TUI (1) ─── CONTAINS ────> Component (*)
  │
  ├── Form (1) ─── CONTAINS ────> Field (*) ─── EXTENDS ────> Component Base
  │
  ├── Layout (1) ─── CONTAINS ────> Children (*) ─── EXTENDS ────> Component Base
  │     │
  │     └── (recursivo: Layout pode conter outros Layouts)
  │
  ├── Menu (1) ─── CONTAINS ────> Item (*) ─── EXTENDS ────> Component Base
  │
  ├── Tabs (1) ─── CONTAINS ────> Tab (*) ─── CONTAINS ────> Content (1)
  │
  └── Widget (*) ─── EXTENDS ────> Component Base
```

### Relacionamentos de Dependência

- **Validação Condicional**: Campos podem depender de outros campos
- **Navegação Sequencial**: Ordem de foco entre componentes
- **Binding de Dados**: Variáveis ligadas a componentes
- **Eventos Acionados**: Ações baseadas em mudanças de estado

## Campos e Tipos de Dados

### Tipos Primitivos

| Tipo      | Descrição          | Exemplo                |
| --------- | ------------------ | ---------------------- |
| `string`  | Texto              | `"Olá Mundo"`          |
| `integer` | Número inteiro     | `42`                   |
| `number`  | Número decimal     | `3.14`                 |
| `boolean` | Verdadeiro/falso   | `true`                 |
| `array`   | Lista de valores   | `["opção1", "opção2"]` |
| `object`  | Objeto estruturado | `{"key": "value"}`     |

### Tipos Complexos

#### Color (Cor)

```typescript
{
  "foreground"?: string,    // Cor do texto
  "background"?: string,    // Cor de fundo
  "bold"?: boolean,         // Negrito
  "italic"?: boolean,       // Itálico
  "underline"?: boolean,    // Sublinhado
  "strikethrough"?: boolean // Tachado
}
```

#### Border (Borda)

```typescript
{
  "style"?: "none" | "normal" | "rounded" | "thick" | "double" | "hidden",
  "foreground"?: string,    // Cor da borda
  "background"?: string,    // Cor de fundo da borda
  "top"?: boolean,          // Mostrar borda superior
  "bottom"?: boolean,       // Mostrar borda inferior
  "left"?: boolean,         // Mostrar borda esquerda
  "right"?: boolean         // Mostrar borda direita
}
```

#### Dimensions (Dimensões)

```typescript
{
  "width"?: integer,        // Largura fixa
  "height"?: integer,       // Altura fixa
  "min_width"?: integer,    // Largura mínima
  "min_height"?: integer,   // Altura mínima
  "max_width"?: integer,    // Largura máxima
  "max_height"?: integer    // Altura máxima
}
```

## Regras de Validação

### Validação Base (Aplicável a Todos os Componentes)

```typescript
{
  "validation": {
    "required"?: boolean,           // Campo obrigatório
    "min_length"?: integer,        // Comprimento mínimo
    "max_length"?: integer,        // Comprimento máximo
    "pattern"?: string,            // Expressão regular
    "custom"?: string,             // Função de validação customizada
    "async"?: boolean,             // Validação assíncrona
    "message"?: string,            // Mensagem de erro personalizada
    "depends_on"?: string[]        // Dependências com outros campos
  }
}
```

### Tipos de Validação por Componente

#### TextInput / Textarea

- `pattern`: Regex para validação de formato
- `min_length` / `max_length`: Controle de comprimento
- `custom`: Funções personalizadas de validação

#### Number / Range

- `minimum` / `maximum`: Faixa numérica permitida
- `multipleOf`: Múltiplos permitidos

#### Select / Multiselect

- `options`: Lista restrita de valores válidos
- `min_selected` / `max_selected`: Controle de seleção

#### File / Color Picker

- `allowed_types`: Tipos/extensões permitidos
- `max_size`: Tamanho máximo do arquivo

### Validação Global

```typescript
{
  "validation": {
    "strict": boolean,           // Modo estrito de validação
    "show_errors": boolean,      // Exibir erros em tempo real
    "real_time": boolean,        // Validação contínua
    "rules": {
      "[field_id]": {
        "type": "required" | "min" | "max" | "pattern" | "custom" | "async",
        "value": any,            // Valor de referência
        "message": string        // Mensagem personalizada
      }
    }
  }
}
```

## Transições de Estado

### Estados dos Componentes

```mermaid
graph TD
    A[Inicial] --> B[Habilitado]
    A --> C[Desabilitado]
    B --> D[Focado]
    D --> E[Ativo]
    E --> F[Validando]
    F --> G[Válido]
    F --> H[Inválido]
    G --> I[Sucesso]
    H --> J[Erro]
    I --> K[Enviado]
    J --> L[Correção]
    L --> D
    C --> B
```

### Estados de Navegação

1. **Focus Management**:
   - `focusable`: Define se o componente pode receber foco
   - `focus_order`: Ordem sequencial de navegação
   - `focus_cycle`: Comportamento de ciclo (wrap/stop/global)

2. **Estados de Interação**:
   - `hover`: Estado quando mouse sobre componente
   - `active`: Estado quando componente está ativo
   - `loading`: Estado de carregamento assíncrono

3. **Estados de Validação**:
   - `pristine`: Estado inicial, sem interação
   - `dirty`: Campo foi modificado
   - `touched`: Campo recebeu foco
   - `untouched`: Campo ainda não recebeu foco
   - `valid`: Passou em todas as validações
   - `invalid`: Falhou em alguma validação
   - `pending`: Aguardando validação assíncrona

### Eventos e Transições

#### Eventos de Componente

- `on_focus`: Componente recebeu foco
- `on_blur`: Componente perdeu foco
- `on_change`: Valor foi alterado
- `on_submit`: Formulário foi enviado
- `on_cancel`: Operação foi cancelada
- `on_error`: Ocorreu um erro
- `on_load`: Componente foi carregado

#### Eventos Globais

- `on_ready`: TUI totalmente carregada
- `on_exit`: TUI sendo fechada
- `on_resize`: Terminal foi redimensionado
- `on_keypress`: Tecla pressionada
- `on_error`: Erro global na aplicação

## Configurações Avançadas

### Tema e Aparência

```typescript
{
  "globals": {
    "theme": {
      "name": "default",
      "primary": "#FF6B6B",      // Cor principal
      "secondary": "#4ECDC4",    // Cor secundária
      "success": "#45B7D1",      // Cor de sucesso
      "warning": "#FFA07A",      // Cor de aviso
      "error": "#F7931E",        // Cor de erro
      "info": "#68A3F7",         // Cor de informação
      "background": "#2C3E50",   // Fundo principal
      "foreground": "#ECF0F1",   // Texto principal
      "border": "#34495E"        // Cor da borda
    }
  }
}
```

### Internacionalização (i18n)

```typescript
{
  "globals": {
    "i18n": {
      "locale": "pt-BR",
      "fallback_locale": "en-US",
      "messages": {
        "pt-BR": {
          "button.submit": "Enviar",
          "button.cancel": "Cancelar",
          "error.required": "Campo obrigatório"
        }
      }
    }
  }
}
```

### Acessibilidade

```typescript
{
  "globals": {
    "accessibility": {
      "screen_reader": true,     // Suporte a leitor de tela
      "high_contrast": false,   // Alto contraste
      "large_text": false,      // Texto grande
      "reduce_motion": false,   // Reduzir animações
      "keyboard_only": false    // Apenas teclado
    }
  }
}
```

## Modo Remoto (SSH)

### Configuração de Conexão

```typescript
{
  "remote": {
    "enabled": true,
    "host": "servidor.exemplo.com",
    "port": 2222,
    "user": "admin",
    "key_file": "/caminho/para/chave",
    "timeout": 30,
    "retry_attempts": 3,
    "sessions": {
      "max_concurrent": 10,
      "timeout": 3600,
      "cleanup_interval": 300
    }
  }
}
```

## Monitoramento e Qualidade

### Logging Estruturado

```typescript
{
  "monitoring": {
    "logging": {
      "enabled": true,
      "level": "info",
      "output": "file",
      "format": "json"
    }
  }
}
```

### Métricas e Profiling

```typescript
{
  "monitoring": {
    "metrics": {
      "enabled": true,
      "endpoint": "/metrics",
      "interval": 30,
      "collectors": ["memory", "cpu", "navigation"]
    },
    "profiling": {
      "enabled": true,
      "cpu": true,
      "memory": true,
      "block": false,
      "mutex": false
    }
  }
}
```

## Exemplo de Configuração Completa

```json
{
  "metadata": {
    "version": "1.0.0",
    "name": "Exemplo TUI",
    "description": "Interface de exemplo do Shantilly"
  },
  "globals": {
    "theme": {
      "name": "dark",
      "primary": "#FF6B6B",
      "background": "#2C3E50",
      "foreground": "#ECF0F1"
    },
    "navigation": {
      "tab_navigation": true,
      "arrow_navigation": true,
      "mouse_navigation": true,
      "wrap_around": true
    }
  },
  "components": [
    {
      "id": "main_layout",
      "type": "layout",
      "direction": "vertical",
      "children": [
        {
          "id": "form_principal",
          "type": "form",
          "title": "Dados Pessoais",
          "fields": [
            {
              "id": "nome",
              "type": "textinput",
              "label": "Nome Completo",
              "placeholder": "Digite seu nome",
              "validation": {
                "required": true,
                "min_length": 2,
                "max_length": 100
              }
            },
            {
              "id": "email",
              "type": "textinput",
              "label": "E-mail",
              "placeholder": "seu@email.com",
              "validation": {
                "required": true,
                "pattern": "^[^@]+@[^@]+\\.[^@]+$",
                "message": "E-mail inválido"
              }
            }
          ]
        }
      ]
    }
  ],
  "output": {
    "format": "json",
    "pretty_print": true,
    "include_metadata": true
  }
}
```

## Conclusão

Este modelo de dados fornece uma base sólida e extensível para a construção de interfaces de usuário em terminal através do Shantilly. A estrutura hierárquica permite composições complexas, enquanto as regras de validação e o sistema de eventos garantem interatividade robusta e experiência do usuário consistente.

A arquitetura baseada em componentes com herança bem definida permite reutilização eficiente e manutenção simplificada, atendendo tanto a casos de uso simples quanto a aplicações complexas em ambientes locais e remotos.