---
description: "Lista de tarefas para implementação do Gerenciador de Layout TUI no Shantilly Framework"
---

# Tasks: Gerenciador de Layout TUI

**Framework**: Shantilly TUI Framework | **Architecture**: Hybrid (Local + SSH)
**Input**: Documentos de design de `/specs/003-gerenciador-layout-tui/`
**Prerequisites**: plan.md (obrigatório), spec.md (obrigatório para user stories), research.md, data-model.md, contracts/

**Tests**: Testes são OBRIGATÓRIOS - cobertura mínima de 85% em todos os pacotes (NON-NEGOTIABLE per Shantilly Constitution Principle IV)

**Organization**: Tarefas agrupadas por arquitetura do Shantilly framework para garantir configuração declarativa e compatibilidade híbrida.

## Shantilly Framework Requirements (NON-NEGOTIABLE)

### Core Principles

- **Configuração Declarativa**: Todas as funcionalidades acessíveis via YAML (Principle I)
- **Arquitetura Híbrida**: Compatível com modo local (CLI) e remoto (SSH) (Principle II)
- **Componentes Reutilizáveis**: Interface Component com métodos padronizados (Principle III)
- **Qualidade de Produção**: 85% cobertura testes, tratamento rigoroso erros (Principle IV)
- **Simplicidade**: Interface intuitiva, navegação clara (Principle V)

## Format: `[ID] [P?] [Component] Description`

- **[P]**: Pode executar em paralelo (pacotes diferentes, sem dependências)
- **[Component]**: Componente do framework (e.g., MODEL, COMP, CONFIG, CMD)
- Incluir caminhos exatos de arquivos nas descrições

## Shantilly Package Structure (NON-NEGOTIABLE)

```
cmd/layout-manager/           # Ponto de entrada, comandos CLI
internal/
├── components/          # Widgets de UI reutilizáveis
├── models/             # Orquestração de estado (MVU)
├── styles/             # Estilização declarativa
└── config/             # Parsing de configuração YAML
configs/layout-manager.yaml   # Configuração declarativa
tests/                   # Cobertura ≥85% obrigatória
```

---

## Phase 1: Framework Setup (Shantilly Architecture)

**Purpose**: Inicializar estrutura e dependências do Shantilly TUI Framework

**⚠️ CRITICAL**: Deve seguir estrutura de pacotes do Shantilly (NON-NEGOTIABLE)

- [ ] T001 Criar estrutura de diretórios cmd/layout-manager/ para ponto de entrada CLI
- [ ] T002 Inicializar módulo Go com dependências Shantilly (Bubble Tea, Lip Gloss, go-yaml, gojsonschema)
- [ ] T003 [P] Configurar golangci-lint, gofmt, e goimports (linting obrigatório)
- [ ] T004 [P] Configurar ferramentas de cobertura de testes (mínimo 85% obrigatório)

---

## Phase 2: Configuration Foundation (YAML Declarativa)

**Purpose**: Estabelecer estrutura de configuração declarativa (Princípio I - NON-NEGOTIABLE)

**⚠️ CRITICAL**: Toda funcionalidade deve ser configurável via YAML

- [ ] T005 Criar configs/layout-manager.yaml com estrutura completa de configuração
- [ ] T006 [P] Implementar parser e validador em internal/config/layout-manager.go
- [ ] T007 [P] Adicionar validação rigorosa de YAML com mensagens de erro contextuais
- [ ] T008 [P] Criar documentação de configuração para não-programadores

**Quality Gates (Phase 2)**:

- [ ] T009 Validar que toda configuração é acessível declarativamente
- [ ] T010 Garantir zero erros não tratados na validação
- [ ] T011 Testar configuração em modos local e SSH

**Checkpoint**: Fundação de configuração pronta - feature totalmente configurável via YAML

---

## Phase 3: Core Layout Component (Container Aninhável)

**Purpose**: Implementar componente principal de layout seguindo Princípio III (Componentes Reutilizáveis)

**Component Architecture**: Cada componente deve implementar interface Component com métodos padrão

- [ ] T012 [P] [COMP] Criar internal/components/layout-container.go implementando interface Component
- [ ] T013 [P] [COMP] Implementar gerenciamento de containers aninháveis (horizontal/vertical)
- [ ] T014 [P] [COMP] Adicionar suporte a configuração hierárquica YAML para estrutura de containers
- [ ] T015 [P] [COMP] Implementar cálculo dinâmico de proporções e redimensionamento em ≤100ms
- [ ] T016 [P] [COMP] Adicionar gerenciamento de foco com navegação Tab/Shift+Tab
- [ ] T017 [COMP] Implementar integração com componentes filhos através de configuração YAML
- [ ] T018 [COMP] Criar documentação do componente com exemplos de uso

### Component Tests (OBRIGATÓRIOS - 85% cobertura requerida) ⚠️

**NOTE: Escrever estes testes PRIMEIRO, garantir que FALHEM antes da implementação**

- [ ] T019 [P] [COMP] Testes unitários para interface Component em tests/unit/test_layout_container.go
- [ ] T020 [P] [COMP] Testes de foco e navegação em tests/unit/test_layout_container_focus.go
- [ ] T021 [P] [COMP] Testes de configuração YAML em tests/unit/test_layout_container_config.go
- [ ] T022 [P] [COMP] Testes de redimensionamento dinâmico em tests/unit/test_layout_container_resize.go
- [ ] T023 [P] [COMP] Testes de containers aninháveis em tests/integration/test_nested_containers.go

**Quality Gates (Phase 3)**:

- [ ] T024 Validar independência e reutilização do componente
- [ ] T025 Garantir zero erros não tratados em todas as operações
- [ ] T026 Testar componente em modos local e SSH

**Checkpoint**: Componente implementado e totalmente testável com ≥85% cobertura

---

## Phase 4: Viewport Manager Integration (Responsividade)

**Purpose**: Implementar gerenciador de viewport para responsividade dinâmica

**Architecture**: Viewport Manager coordena redimensionamento entre todos os containers

- [ ] T027 [P] [MODEL] Criar internal/models/viewport-manager.go para gerenciamento de dimensões
- [ ] T028 [P] [MODEL] Implementar detecção de eventos tea.WindowSizeMsg e recálculo de layout
- [ ] T029 [P] [MODEL] Adicionar propagação de novas dimensões para componentes filhos em ≤100ms
- [ ] T030 [MODEL] Integrar com componente de layout da Phase 3 (padrão de composição)
- [ ] T031 [MODEL] Implementar compatibilidade híbrida (local + SSH modes)

### Viewport Manager Tests (OBRIGATÓRIOS - 85% cobertura requerida) ⚠️

**NOTE: Escrever estes testes PRIMEIRO, garantir que FALHEM antes da implementação**

- [ ] T032 [P] [MODEL] Testes unitários para gerenciamento de estado em tests/unit/test_viewport_manager.go
- [ ] T033 [P] [MODEL] Testes de lógica de update em tests/unit/test_viewport_update.go
- [ ] T034 [P] [MODEL] Testes de renderização de view em tests/unit/test_viewport_view.go
- [ ] T035 [P] [MODEL] Testes de redimensionamento dinâmico em tests/integration/test_dynamic_resize.go
- [ ] T036 [P] [MODEL] Testes de compatibilidade híbrida em tests/integration/test_hybrid_viewport.go

**Quality Gates (Phase 4)**:

- [ ] T037 Validar implementação do padrão MVU
- [ ] T038 Garantir modelo agnóstico à camada I/O
- [ ] T039 Testar consistência de estado entre modos local e SSH

**Checkpoint**: Modelo implementado com padrão MVU completo e compatibilidade híbrida

---

## Phase 5: CLI Integration (Modo Local)

**Purpose**: Implementar ponto de entrada CLI para modo local (Princípio II - Arquitetura Híbrida)

**Architecture**: cmd/layout-manager/main.go deve funcionar como CLI independente

- [ ] T040 [P] [CMD] Criar cmd/layout-manager/main.go com interface CLI
- [ ] T041 [P] [CMD] Integrar com modelos e componentes das phases anteriores
- [ ] T042 [P] [CMD] Adicionar parsing de argumentos de linha de comando e help
- [ ] T043 [CMD] Implementar tratamento gracioso de erros e códigos de saída
- [ ] T044 [CMD] Adicionar monitoramento de performance (≤2s inicialização, ≤100ms resposta)

### CLI Tests (OBRIGATÓRIOS - 85% cobertura requerida) ⚠️

- [ ] T045 [P] [CMD] Testes de interface CLI em tests/unit/test_layout_manager_cli.go
- [ ] T046 [P] [CMD] Testes de integração em tests/integration/test_layout_manager_local.go
- [ ] T047 [P] [CMD] Testes de performance em tests/unit/test_layout_manager_benchmark.go

**Checkpoint**: Feature totalmente funcional em modo CLI local

---

## Phase 6: SSH Server Mode (Arquitetura Remota)

**Purpose**: Implementar modo servidor SSH para acesso remoto (Princípio II - Arquitetura Híbrida)

**Architecture**: Mesma experiência TUI via conexão SSH

- [ ] T048 [P] [CMD] Criar cmd/layout-manager/server.go para funcionalidade de servidor SSH
- [ ] T049 [P] [CMD] Implementar gerenciamento de sessões SSH (múltiplas sessões simultâneas)
- [ ] T050 [P] [CMD] Garantir mesma experiência TUI do modo local
- [ ] T051 [CMD] Adicionar autenticação SSH segura e tratamento de conexão
- [ ] T052 [CMD] Implementar isolamento e limpeza de sessão

### SSH Server Tests (OBRIGATÓRIOS - 85% cobertura requerida) ⚠️

- [ ] T053 [P] [CMD] Testes de servidor SSH em tests/unit/test_layout_manager_server.go
- [ ] T054 [P] [CMD] Testes de gerenciamento de sessão em tests/integration/test_layout_manager_ssh.go
- [ ] T055 [P] [CMD] Testes de segurança e autenticação em tests/unit/test_layout_manager_security.go

**Quality Gates (Phase 6)**:

- [ ] T056 Validar mesma UX entre modos local e SSH
- [ ] T057 Garantir SSH seguro sem exposição de shell
- [ ] T058 Testar múltiplas sessões simultâneas

**Checkpoint**: Feature totalmente funcional em modos CLI local e servidor SSH

---

## Phase 7: Styling & Theme Integration

**Purpose**: Implementar estilização declarativa seguindo princípios de design do Shantilly (Princípio V)

- [ ] T059 [P] [STYLES] Criar internal/styles/layout-theme.go com definições Lip Gloss
- [ ] T060 [P] [STYLES] Implementar detecção automática de tema dark/light
- [ ] T061 [P] [STYLES] Adicionar estilização responsiva para diferentes tamanhos de terminal
- [ ] T062 [STYLES] Integrar configuração de tema na estrutura YAML
- [ ] T063 [STYLES] Documentar opções de estilo para não-programadores

### Styling Tests (OBRIGATÓRIOS - 85% cobertura requerida) ⚠️

- [ ] T064 [P] [STYLES] Testes de sistema de tema em tests/unit/test_layout_styles.go
- [ ] T065 [P] [STYLES] Testes de responsividade em tests/integration/test_layout_responsive.go

**Checkpoint**: Feature com suporte completo a estilo e integração de tema

---

## Phase 8: Quality Assurance & Polish

**Purpose**: Validação final de qualidade e otimização de performance (Princípio IV - NON-NEGOTIABLE)

- [ ] T066 [P] Executar suíte completa de testes e validar ≥85% cobertura em todos os pacotes
- [ ] T067 [P] Executar golangci-lint e corrigir todos os problemas (errcheck fatal)
- [ ] T068 [P] Aplicar formatação gofmt e goimports
- [ ] T069 Validar performance (≤2s inicialização, ≤100ms resposta, ≤50MB memória)
- [ ] T070 [P] Atualizar documentação e exemplos
- [ ] T071 Criar quickstart.md com exemplos de configuração YAML

---

## Shantilly-Specific Dependencies & Execution Order

### Phase Dependencies (NON-NEGOTIABLE)

- **Setup (Phase 1)**: Sem dependências - pode iniciar imediatamente
- **Configuration (Phase 2)**: Depende de Setup - BLOQUEIA implementação de componentes
- **Components (Phase 3)**: Depende de Configuration - habilita desenvolvimento de modelos
- **Models (Phase 4)**: Depende de Components - habilita implementação CLI
- **CLI (Phase 5)**: Depende de Models - habilita implementação SSH
- **SSH Server (Phase 6)**: Depende de CLI - habilita integração de estilo
- **Styling (Phase 7)**: Depende de SSH Server - habilita garantia de qualidade
- **Quality (Phase 8)**: Depende de todas as phases - VALIDAÇÃO FINAL

### Component Integration

- **Configuration (Phase 2)**: Deve estar completa antes de qualquer trabalho de componente
- **Components (Phase 3)**: Independentes mas devem implementar interface Component
- **Models (Phase 4)**: Integram com componentes seguindo padrão MVU
- **CLI/SSH (Phases 5-6)**: Ambos os modos devem funcionar identicamente
- **Styling (Phase 7)**: Deve ser configurável via YAML (Phase 2)

### Quality Gates Throughout

- **Tests FIRST**: Escrever testes antes da implementação, garantir que falhem
- **Coverage ≥85%**: Obrigatório em todos os pacotes (Princípio IV)
- **Zero errcheck**: Erros fatais para erros não tratados (Princípio IV)
- **Linting**: golangci-lint deve passar (Princípio IV)
- **Declarative Config**: Todas as funcionalidades via YAML (Princípio I)
- **Hybrid Compatibility**: Ambos os modos local e SSH (Princípio II)

### Parallel Opportunities

- Todas as tarefas marcadas com [P] dentro da mesma phase podem executar em paralelo
- Diferentes componentes podem ser desenvolvidos em paralelo (Phase 3)
- Desenvolvimento de modelos pode paralelizar com trabalho de componentes (Phase 4)
- Modos CLI e servidor SSH podem ser desenvolvidos em paralelo (Phases 5-6)
- Trabalho de estilo pode paralelizar com outras phases (Phase 7)

---

## Shantilly-Specific Parallel Example

```bash
# Executar todos os testes de componente juntos (OBRIGATÓRIOS - 85% cobertura):
Task: "Testes de interface Component em tests/unit/test_layout_container.go"
Task: "Testes de foco e navegação em tests/unit/test_layout_container_focus.go"
Task: "Testes de configuração YAML em tests/unit/test_layout_container_config.go"

# Executar todo desenvolvimento de modelo juntos (padrão MVU):
Task: "Criar internal/models/viewport-manager.go com gerenciamento de estado"
Task: "Implementar lógica de update para interações do usuário"
Task: "Adicionar renderização de view para estado atual"
```

---

## Shantilly Implementation Strategy

### MVP First (Configuration + Single Component)

1. **Phase 1**: Framework Setup (estrutura obrigatória)
2. **Phase 2**: Configuration Foundation (YAML declarativo - CRÍTICO)
3. **Phase 3**: Componente Layout Container (interface Component)
4. **Phase 4**: Integração Viewport Manager (padrão MVU)
5. **Phase 5**: Modo CLI (funcionalidade local)
6. **STOP and VALIDATE**: Experiência TUI completa em modo local
7. **Phase 6**: Modo Servidor SSH (compatibilidade remota)
8. **Phase 7**: Estilo & Temas (estilização declarativa)
9. **Phase 8**: Garantia de Qualidade (85% cobertura, linting, performance)

### Incremental TUI Delivery

1. **Config + Component** → Componente YAML-driven pronto
2. **Add Model** → Funcionalidade TUI interativa
3. **Add CLI Mode** → Aplicação TUI local
4. **Add SSH Mode** → Acessibilidade remota
5. **Add Styling** → Experiência de usuário polida
6. **Quality Gates** → Pronto para produção

### Hybrid Architecture Validation

Cada phase deve validar ambos os modos:

- **Local Mode**: Execução direta via CLI
- **SSH Mode**: Acesso remoto via servidor
- **Same Experience**: Experiência TUI idêntica em ambos os modos
- **Performance**: Características de performance consistentes

---

## Shantilly Development Notes

### Architecture Constraints (NON-NEGOTIABLE)

- **Package Structure**: Deve seguir layout cmd/, internal/, configs/, tests/
- **Configuration**: Todas as funcionalidades devem ser YAML-declarativas (Princípio I)
- **Component Interface**: Todos os componentes devem implementar interface padrão (Princípio III)
- **MVU Pattern**: Modelos devem ser agnósticos à camada I/O (local/SSH)
- **Quality Gates**: 85% cobertura, zero errcheck, linting obrigatório (Princípio IV)

### Testing Strategy (OBRIGATÓRIO)

- **Tests FIRST**: Escrever testes com falha antes da implementação
- **Coverage ≥85%**: Requerido em todos os pacotes
- **Hybrid Testing**: Validar ambos os modos local e SSH
- **Component Testing**: Foco, navegação e composição
- **Integration Testing**: Workflows TUI end-to-end

### Quality Assurance (NON-NEGOTIABLE)

- **Error Handling**: Zero erros não tratados, mensagens contextuais
- **Performance**: ≤2s inicialização, ≤100ms resposta, ≤50MB memória
- **Linting**: golangci-lint fatal, gofmt/goimports obrigatório
- **Security**: SSH seguro sem exposição de shell

### Development Workflow

- **Commit Strategy**: Após cada tarefa ou grupo lógico de componentes
- **Validation**: Parar em cada checkpoint para teste de modo híbrido
- **Documentation**: Atualizar quickstart.md com exemplos YAML
- **Parallel Work**: Diferentes componentes/pacotes podem desenvolver em paralelo

**CRITICAL**: Todo desenvolvimento deve manter conformidade com Shantilly Constitution Principles durante toda implementação