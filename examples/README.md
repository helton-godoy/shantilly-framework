# Exemplos - Shantilly TUI Framework

Esta pasta contém exemplos práticos e tutoriais para demonstrar as capacidades do Shantilly TUI Framework.

## 📁 Estrutura dos Exemplos

### 🎯 [basic/](basic/)
**Exemplo Básico** - Demonstração fundamental dos recursos principais

- **Arquivo**: `basic-example.yaml`
- **Objetivo**: Introduzir conceitos básicos do framework
- **Recursos Demonstrados**:
  - Layouts horizontais e verticais
  - Formulários com validações
  - Componentes de entrada (text, number, select, multiselect, checkbox)
  - Sistema de navegação e atalhos
  - Eventos e ações básicas
  - Temas e estilos

### 🚀 [configs/](../configs/)
**Configurações de Exemplo** - Arquivos de configuração prontos para uso

- `layout-manager.yaml` - Configuração completa do gerenciador de layout
- `quickstart-config.yaml` - Configuração do guia quickstart

## 🎮 Como Executar os Exemplos

### Pré-requisitos

```bash
# Instalar o Shantilly CLI
go install github.com/shantilly/tui-framework/cmd/shantilly@latest

# Verificar instalação
shantilly --version
```

### Executando Exemplos

```bash
# Exemplo básico
shantilly run --config examples/basic/basic-example.yaml

# Configuração quickstart
shantilly run --config configs/quickstart-config.yaml

# Layout manager completo
shantilly run --config configs/layout-manager.yaml
```

### Comandos Úteis

```bash
# Validar configuração sem executar
shantilly validate --config examples/basic/basic-example.yaml

# Executar com logging detalhado
shantilly run --config examples/basic/basic-example.yaml --verbose

# Gerar template baseado em exemplo
shantilly init --template examples/basic/basic-example.yaml
```

## 📚 Exemplos por Categoria

### Formulários Básicos
- `basic/basic-example.yaml` - Formulário pessoal simples

### Interfaces Complexas
- `configs/quickstart-config.yaml` - Assistente multi-etapa
- `configs/layout-manager.yaml` - Gerenciador completo

### Layouts Avançados
- Layouts responsivos
- Composição hierárquica
- Divisão de painéis

### Validações
- Validação em tempo real
- Dependências entre campos
- Validação assíncrona

### Temas e Estilos
- Temas predefinidos
- Customização de cores
- Estilos de borda e espaçamento

## 🔧 Personalização dos Exemplos

### Modificando Temas

```yaml
globals:
  theme:
    name: "meu_tema_personalizado"
    primary: "#FF6B6B"        # Sua cor principal
    secondary: "#4ECDC4"      # Sua cor secundária
    background: "#2C3E50"     # Cor de fundo
    foreground: "#ECF0F1"     # Cor do texto
```

### Adicionando Campos

```yaml
fields:
  - id: "novo_campo"
    type: "textinput"
    label: "Meu Novo Campo:"
    validation:
      required: true
      min_length: 3
```

### Modificando Navegação

```yaml
navigation:
  shortcuts:
    meu_atalho:
      key: "ctrl+m"
      action: "minha_acao_personalizada"
```

## 🎯 Próximos Passos

1. **Execute os exemplos** - Teste cada exemplo para entender os recursos
2. **Modifique valores** - Altere configurações para ver o impacto
3. **Combine recursos** - Misture componentes de diferentes exemplos
4. **Crie seus próprios** - Use os exemplos como base para seus projetos
5. **Compartilhe** - Contribua com novos exemplos para a comunidade

## 📖 Documentação Relacionada

- [Quickstart](../docs/quickstart.md) - Guia de primeiros passos
- [Guia Prático](../docs/guides/practical-guide.md) - Exemplos avançados
- [Modelo de Dados](../docs/api/data-model.md) - Referência completa da API
- [Documentação Técnica](../docs/DOCUMENTACAO_TECNICA.md) - Especificações detalhadas

## 🤝 Contribuindo

Quer contribuir com novos exemplos?

1. Crie uma nova pasta para sua categoria de exemplo
2. Documente claramente o propósito e recursos
3. Inclua comentários explicativos no YAML
4. Teste em diferentes terminais
5. Submeta um pull request

## 🐛 Relatando Problemas

Encontrou um problema em algum exemplo?

1. Verifique se é um problema do framework ou do exemplo específico
2. Teste com a versão mais recente
3. Abra uma issue no GitHub com:
   - Arquivo de exemplo utilizado
   - Versão do Shantilly
   - Sistema operacional
   - Terminal utilizado
   - Descrição do problema
   - Passos para reproduzir

---

**Happy coding!** 🎯

*Estes exemplos são projetados para acelerar seu aprendizado e desenvolvimento com o Shantilly TUI Framework.*