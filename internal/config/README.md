# 📚 Guia do Usuário - Configuração do Shantilly Layout Manager

## 🎯 Introdução

Este guia foi criado especialmente para usuários que não têm experiência em programação e desejam configurar o **Shantilly Layout Manager** de forma simples e intuitiva.

O Layout Manager permite criar interfaces visuais bonitas e funcionais para aplicações de terminal, como se fossem janelas em um computador comum, mas tudo acontece no terminal.

## 🚀 Começando

### O que é um arquivo de configuração?

É como uma "receita" que diz ao programa exatamente como deve se comportar e aparecer. Nosso arquivo de configuração está em formato **YAML**, que é uma forma simples de escrever instruções.

### Estrutura básica

Cada configuração precisa ter algumas informações básicas:

```yaml
# Informações sobre sua configuração
metadata:
  version: "1.0.0"
  name: "Minha Primeira Configuração"
  description: "Configuração criada para aprender"
  author: "Meu Nome"
  tags:
    - primeiro-projeto
    - aprendizado

# Configurações gerais
globals:
  theme:
    name: "tema_personalizado"
    colors:
      primary: "#4A90E2"      # Azul principal
      secondary: "#50C878"    # Verde
      background: "#1C1C1E"   # Fundo escuro
      foreground: "#FFFFFF"   # Texto branco

# Componentes da interface
components:
  - id: "titulo_principal"
    type: "text"
    content: "Olá! Bem-vindo ao meu projeto!"
```

## 🎨 Escolhendo Cores

As cores são definidas usando códigos especiais chamados "hexadecimais". Aqui estão algumas cores bonitas que você pode usar:

### Cores básicas

- **Azul**: `#4A90E2` (azul moderno)
- **Verde**: `#50C878` (verde agradável)
- **Vermelho**: `#FF6B6B` (vermelho suave)
- **Amarelo**: `#FFD700` (amarelo ouro)
- **Roxo**: `#9B59B6` (roxo elegante)

### Cores para fundo e texto

- **Fundo principal**: `#1C1C1E` (quase preto)
- **Fundo secundário**: `#2C2C2E` (cinza escuro)
- **Texto principal**: `#FFFFFF` (branco)
- **Texto secundário**: `#8E8E93` (cinza claro)

## 📱 Criando Componentes

Os componentes são como "blocos de construção" da sua interface. Cada um tem um tipo específico:

### 1. Texto simples

```yaml
- id: "mensagem_boas_vindas"
  type: "text"
  content: "Seja bem-vindo!"
  style:
    foreground: "#FFFFFF"
    bold: true
```

### 2. Botão interativo

```yaml
- id: "botao_iniciar"
  type: "button"
  label: "🚀 Iniciar"
  style:
    foreground: "#50C878"
    background: "#2C2C2E"
```

### 3. Campo de entrada de texto

```yaml
- id: "campo_nome"
  type: "textinput"
  label: "Digite seu nome:"
  placeholder: "Seu nome aqui..."
  validation:
    required: true
    min_length: 2
```

### 4. Lista de opções

```yaml
- id: "lista_opcoes"
  type: "select"
  label: "Escolha uma opção:"
  options:
    - label: "Opção 1"
      value: "opcao1"
    - label: "Opção 2"
      value: "opcao2"
```

## 📐 Organizando o Layout

### Layout vertical (um embaixo do outro)

```yaml
- id: "layout_vertical"
  type: "layout"
  direction: "vertical"
  gap: 1  # Espaço entre elementos
  children:
    - id: "titulo"
      type: "text"
      content: "Título Principal"
    - id: "conteudo"
      type: "text"
      content: "Conteúdo abaixo"
```

### Layout horizontal (lado a lado)

```yaml
- id: "layout_horizontal"
  type: "layout"
  direction: "horizontal"
  gap: 2  # Espaço entre elementos
  children:
    - id: "menu"
      type: "menu"
      title: "Menu"
    - id: "conteudo_principal"
      type: "text"
      content: "Conteúdo Principal"
```

## 🗂️ Templates Prontos

Você pode usar templates pré-definidos para começar mais rápido:

### Template de duas colunas

```yaml
layout_templates:
  two_column:
    id: "duas_colunas"
    name: "Duas Colunas"
    description: "Layout com painel lateral e conteúdo"
    direction: "horizontal"
    split: 30  # 30% para o primeiro elemento
    gap: 1
    children:
      - id: "sidebar"
        type: "container"
        direction: "vertical"
        width: 30
        height: "100%"
      - id: "main_content"
        type: "container"
        direction: "vertical"
        width: 70
        height: "100%"
```

## ⚙️ Configurações Especiais

### Navegação com teclado

```yaml
navigation:
  initial_focus: "campo_principal"  # Primeiro campo selecionado
  focus_order:
    - "campo_nome"
    - "campo_email"
    - "botao_enviar"
  shortcuts:
    salvar:
      key: "ctrl+s"
      action: "salvar_formulario"
      global: true
```

### Validações simples

```yaml
validation:
  strict: true
  show_errors: true
  real_time: true
  rules:
    nome_usuario:
      type: "pattern"
      value: "^[a-zA-Z]+$"
      message: "Nome deve conter apenas letras"
```

## 🔧 Exemplos Práticos

### Exemplo 1: Formulário de contato simples

```yaml
metadata:
  version: "1.0.0"
  name: "Formulário de Contato"
  description: "Formulário simples para contato"

globals:
  theme:
    name: "tema_azul"
    colors:
      primary: "#4A90E2"
      background: "#1C1C1E"
      foreground: "#FFFFFF"

components:
  - id: "titulo_formulario"
    type: "text"
    content: "📞 Entre em Contato"
    style:
      bold: true
      foreground: "#4A90E2"

  - id: "campo_nome"
    type: "textinput"
    label: "Nome:"
    placeholder: "Digite seu nome completo"
    validation:
      required: true
      min_length: 3

  - id: "campo_email"
    type: "textinput"
    label: "E-mail:"
    placeholder: "seu.email@exemplo.com"
    validation:
      required: true

  - id: "campo_mensagem"
    type: "textarea"
    label: "Mensagem:"
    placeholder: "Digite sua mensagem aqui..."
    dimensions:
      width: 50
      height: 5

  - id: "botao_enviar"
    type: "button"
    label: "📤 Enviar Mensagem"
    style:
      foreground: "#50C878"
      bold: true
```

### Exemplo 2: Dashboard com abas

```yaml
components:
  - id: "dashboard_principal"
    type: "tabs"
    tabs:
      - id: "aba_home"
        title: "🏠 Início"
        content:
          id: "conteudo_home"
          type: "text"
          content: "Bem-vindo ao seu dashboard!"

      - id: "aba_configuracoes"
        title: "⚙️ Configurações"
        content:
          id: "form_config"
          type: "form"
          title: "Configurações Gerais"
          fields:
            - id: "tema_preferido"
              type: "select"
              name: "tema"
              label: "Tema:"
              options:
                - label: "Claro"
                  value: "light"
                - label: "Escuro"
                  value: "dark"

      - id: "aba_sobre"
        title: "ℹ️ Sobre"
        content:
          id: "texto_sobre"
          type: "text"
          content: "Este é um exemplo de dashboard com abas."
```

## 🎯 Dicas Importantes

### 1. **Indentação é importante**

No YAML, a indentação (espaços no início da linha) define a hierarquia:

```yaml
# Correto ✅
pai:
  filho:
    neto: "valor"

# Incorreto ❌
pai:
filho:
neto: "valor"
```

### 2. **Use aspas para textos especiais**

```yaml
# Simples
nome: "João Silva"

# Com caracteres especiais
mensagem: "Olá! Como você está?"

# Com emojis
titulo: "🚀 Meu Projeto Incrível"
```

### 3. **Números não precisam de aspas**

```yaml
largura: 120    # Correto
altura: "30"    # Funciona, mas não é necessário

gap: 1          # Espaçamento
split: 50       # Divisão em percentual
```

### 4. **Cores hexadecimais**

- Sempre começam com `#`
- 3 dígitos: `#RGB` (ex: `#F00` = vermelho)
- 6 dígitos: `#RRGGBB` (ex: `#FF0000` = vermelho)

## 🛠️ Solução de Problemas

### Erros comuns e soluções

#### "Campo obrigatório ausente"

**Problema**: Você esqueceu de colocar um campo necessário.
**Solução**: Verifique se todos os campos marcados como obrigatórios estão presentes.

#### "Formato de cor inválido"

**Problema**: O código da cor está errado.
**Solução**: Use formato como `#RRGGBB` (ex: `#4A90E2`)

#### "ID de componente duplicado"

**Problema**: Dois componentes têm o mesmo `id`.
**Solução**: Cada componente precisa de um `id` único.

#### "Erro de sintaxe no arquivo YAML"

**Problema**: Problema na estrutura do arquivo.
**Solução**: Verifique se:

- A indentação está correta
- Todas as aspas estão fechadas
- Não há vírgulas no final das linhas

## 📚 Recursos Adicionais

### Sites úteis para cores

- **Coolors.co**: Paletas de cores prontas
- **Color Hunt**: Combinações de cores bonitas
- **Adobe Color**: Criador de paletas profissionais

### Ferramentas online

- **YAML Validator**: Para verificar se seu arquivo está correto
- **JSON to YAML**: Converter entre formatos
- **Emoji Picker**: Escolher emojis para usar

## 🎉 Próximos Passos

Agora que você conhece os conceitos básicos:

1. **Experimente** criar sua própria configuração
2. **Teste** diferentes combinações de cores
3. **Explore** novos tipos de componentes
4. **Personalize** conforme suas necessidades

Lembre-se: não existe configuração "errada"! Cada projeto é único e reflete sua personalidade e necessidades.

---

**Dúvidas?** Consulte este guia sempre que precisar de ajuda. Com o tempo, você se tornará um expert em criar configurações incríveis! 🚀
