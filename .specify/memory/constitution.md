# Shantilly Constitution

<!-- SHantilly Project Constitution - TUI Framework for Declarative Interfaces -->

## Core Principles

### I. Configuração Declarativa (NON-NEGOTIABLE)

Todas as funcionalidades do Shantilly devem ser acessíveis através de configuração YAML declarativa. Cada componente, layout e comportamento deve ser definido em arquivos de configuração claros e legíveis. Esta abordagem permite que usuários sem conhecimento avançado de programação Go possam criar interfaces TUI sofisticadas através de configuração simples, seguindo a filosofia de que a complexidade deve estar na ferramenta, não no uso.

### II. Arquitetura Híbrida

O Shantilly deve suportar execução tanto local (CLI direta) quanto remota (modo servidor SSH). A arquitetura híbrida permite máxima flexibilidade de uso - desde scripts simples de automação até dashboards interativos acessíveis remotamente. Ambos os modos devem oferecer a mesma experiência rica de TUI, com o modo servidor permitindo múltiplas sessões simultâneas sem degradação de performance.

### III. Componentes Reutilizáveis

Cada componente do Shantilly deve ser desenvolvido como uma unidade independente e reutilizável. A biblioteca de componentes (TextInput, TextArea, Checkbox, RadioGroup, Slider, TextLabel, etc.) deve seguir o princípio da composição, permitindo combinações flexíveis para criar interfaces complexas. Todos os componentes devem implementar a interface Component com métodos padronizados para foco, validação e integração.

### IV. Qualidade de Produção (NON-NEGOTIABLE)

Manutenção rigorosa de padrões de qualidade com cobertura mínima de testes de 85% em todos os pacotes. Zero tolerância a erros não tratados (`errcheck` fatal). Todas as operações críticas devem ter tratamento de erro explícito com mensagens contextuais significativas. Linting automático obrigatório com golangci-lint e formatação obrigatória com `gofmt` e `goimports`.

### V. Simplicidade e Usabilidade

O Shantilly deve transformar a complexidade do desenvolvimento de TUIs em uma experiência simples e agradável. Interface preparada para internacionalização com mensagens padronizadas. Suporte automático a temas dark/light mode detectados pelo terminal. Navegação consistente via Tab/Shift+Tab com indicadores visuais claros de foco e validação.

## Padrões de Qualidade

### Cobertura de Testes Obrigatória

- Cobertura mínima: 85% em todos os pacotes
- Testes unitários obrigatórios para lógica crítica em `internal/components/`, `internal/models/` e `internal/config/`
- Testes de integração para fluxos end-to-end no pacote `cmd/`
- Estratégia de testes em camadas conforme especificado na documentação técnica

### Tratamento de Erros Estruturado

- Tratamento seguro de SSH sem exposição do shell subjacente
- Validação e sanitização rigorosa de entradas de configuração YAML
- Zero tolerância a pânicos não recuperados em produção
- Mensagens de erro contextuais em cada camada da aplicação

### Performance e Responsividade

- Tempo máximo de inicialização: 2 segundos
- Latência máxima para resposta a eventos: 100ms
- Consumo de memória limitado: 50MB por sessão TUI
- Renderização responsiva adaptada ao tamanho do terminal

## Processo de Desenvolvimento

### Separação de Responsabilidades (NON-NEGOTIABLE)

Estrutura rigorosa de pacotes conforme arquitetura documentada:

| Diretório              | Responsabilidade               | Restrições                               |
| ---------------------- | ------------------------------ | ---------------------------------------- |
| `cmd/`                 | Ponto de entrada, comandos CLI | Apenas lógica de CLI e inicialização     |
| `internal/models/`     | Orquestração de estado         | Agnóstico ao I/O (local/SSH), padrão MVU |
| `internal/components/` | Widgets de UI                  | Interface Component, reutiliza Bubbles   |
| `internal/styles/`     | Estilização declarativa        | Apenas definições Lip Gloss              |
| `internal/config/`     | Parsing de configuração        | Validação YAML/JSON estruturada          |

### Validação Contínua

- Todas as modificações devem passar por validação automatizada
- Pull requests devem incluir testes correspondentes às mudanças
- Revisões de código obrigatórias para validação de conformidade constitucional
- Build pipeline com validação completa de qualidade

### Versionamento e Breaking Changes

- Controle rigoroso de mudanças que afetam compatibilidade
- Documentação obrigatória de mudanças em contratos públicos
- Processo estruturado para introdução de breaking changes
- Comunicação clara com usuários sobre impactos de versões

## Governance

Esta constituição é o documento supremo que rege o desenvolvimento do Shantilly e prevalece sobre todas as outras práticas e decisões técnicas. Todas as modificações à constituição requerem:

1. Documentação clara da mudança proposta e sua justificativa
2. Aprovação por consenso da equipe de desenvolvimento
3. Plano detalhado de migração para usuários existentes
4. Atualização da documentação técnica correspondente
5. Comunicação transparente com a comunidade

Todas as contribuições, revisões de código e decisões arquiteturais devem verificar a conformidade com esta constituição. A complexidade deve ser sempre justificada e a simplicidade priorizada sempre que possível.

**Version**: 1.0.0 | **Ratified**: 2025-10-14 | **Last Amended**: 2025-10-14

<!-- Sync Impact Report:
- Mapped 3 core principles to 5 principle slots successfully
- Added quality standards as additional constraints section
- Established development workflow governance rules
- Set initial version and ratification metadata
- All 19 placeholders filled with Shantilly-specific content
-->
