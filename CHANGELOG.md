# 📝 Changelog

Todas as mudançasnotáveis neste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Adicionado
- Documentação completa reorganizada e estruturada
- Guia prático com exemplos avançados
- Modelo de dados detalhado na documentação da API
- Exemplos básicos funcionais
- Guia de contribuição para desenvolvedores
- README.md principal completo e informativo

### Modificado
- Reorganização completa da estrutura de documentação
- Arquivos de configuração .gitignore e .dockerignore atualizados
- Estrutura de pastas otimizada para melhor organização

### Removido
- Pastas vazias desnecessárias (docs/api, docs/guides)
- Arquivos duplicados e redundantes
- Documentação desorganizada da raiz do projeto

## [1.0.0] - 2025-12-09

### Adicionado
- Primeira versão do framework Shantilly TUI
- Sistema de componentes TUI baseado em Bubble Tea
- Suporte a configuração declarativa YAML
- Layouts flexíveis (horizontal, vertical, grid)
- Formulários avançados com validação
- Sistema de temas e personalização
- Navegação por teclado e mouse
- Eventos e ações dinâmicas
- Modo remoto via SSH
- Monitoramento e logging

### Funcionalidades
- **Componentes**: Layout, Form, TextInput, Select, MultiSelect, Checkbox, RadioGroup, Slider, Text, List, Table, Button, Progress, Spinner, FilePicker, ColorPicker, Menu
- **Validações**: Required, pattern, min/max length, custom, async, dependências entre campos
- **Temas**: Dark, light, corporativo, personalização completa
- **Navegação**: Tab navigation, arrow keys, mouse support, shortcuts customizáveis
- **Eventos**: on_load, on_change, on_submit, on_cancel, handlers customizados

### Exemplos
- Exemplo básico com formulário pessoal
- Assistente multi-etapa de configuração
- Dashboard de monitoramento
- Sistema de configuração de servidores

### Documentação
- Guia de início rápido (Quickstart)
- Documentação técnica completa
- Guia prático com casos de uso
- Referência da API e modelo de dados
- Exemplos práticos organizados

### Ferramentas de Desenvolvimento
- CLI para execução e validação
- Sistema de build multiplataforma
- Testes unitários e de integração
- Linting e formatação de código
- Documentação automática

---

## Formato das Entradas

- `Adicionado` para novas funcionalidades
- `Modificado` para mudanças em funcionalidades existentes  
- `Depreciado` para funcionalidades que serão removidas em breve
- `Removido` para funcionalidades removidas nesta versão
- `Corrigido` para qualquer correção de bug
- `Segurança` para correções de vulnerabilidades