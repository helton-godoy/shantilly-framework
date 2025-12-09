---
description: "Task list template for Shantilly TUI Framework feature implementation"
---

# Tasks: [FEATURE NAME]

**Framework**: Shantilly TUI Framework | **Architecture**: Hybrid (Local + SSH)
**Input**: Design documents from `/specs/[###-feature-name]/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are MANDATORY - minimum 85% coverage required across all packages (NON-NEGOTIABLE per Shantilly Constitution Principle IV)

**Organization**: Tasks are grouped by Shantilly framework architecture to ensure declarative configuration and hybrid compatibility.

## Shantilly Framework Requirements (NON-NEGOTIABLE)

### Core Principles

- **Configuração Declarativa**: Todas as funcionalidades acessíveis via YAML (Principle I)
- **Arquitetura Híbrida**: Compatível com modo local (CLI) e remoto (SSH) (Principle II)
- **Componentes Reutilizáveis**: Interface Component com métodos padronizados (Principle III)
- **Qualidade de Produção**: 85% cobertura testes, tratamento rigoroso erros (Principle IV)
- **Simplicidade**: Interface intuitiva, navegação clara (Principle V)

## Format: `[ID] [P?] [Component] Description`

- **[P]**: Can run in parallel (different packages, no dependencies)
- **[Component]**: Which framework component (e.g., MODEL, COMP, CONFIG, CMD)
- Include exact file paths in descriptions

## Shantilly Package Structure (NON-NEGOTIABLE)

```
cmd/[feature]/           # Ponto de entrada, comandos CLI
internal/
├── components/          # Widgets de UI reutilizáveis
├── models/             # Orquestração de estado (MVU)
├── styles/             # Estilização declarativa
└── config/             # Parsing de configuração YAML
configs/[feature].yaml   # Configuração declarativa
tests/                   # Cobertura ≥85% obrigatória
```

<!--
  ============================================================================
  IMPORTANT: The tasks below are SAMPLE TASKS for illustration purposes only.

  The /speckit.tasks command MUST replace these with actual tasks based on:
  - User stories from spec.md (with their priorities P1, P2, P3...)
  - Feature requirements from plan.md
  - Entities from data-model.md
  - Endpoints from contracts/

  Tasks MUST be organized by user story so each story can be:
  - Implemented independently
  - Tested independently
  - Delivered as an MVP increment

  DO NOT keep these sample tasks in the generated tasks.md file.
  ============================================================================
-->

## Phase 1: Framework Setup (Shantilly Architecture)

**Purpose**: Initialize Shantilly TUI Framework structure and dependencies

**⚠️ CRITICAL**: Must follow Shantilly package structure (NON-NEGOTIABLE)

- [ ] T001 Create cmd/[feature]/ directory structure for CLI entry point
- [ ] T002 Initialize Go module with Shantilly dependencies (Bubble Tea, Lip Gloss)
- [ ] T003 [P] Configure golangci-lint, gofmt, and goimports (linting obrigatório)
- [ ] T004 [P] Setup test coverage tools (mínimo 85% obrigatório)

---

## Phase 2: Configuration Foundation (YAML Declarative)

**Purpose**: Establish declarative configuration structure (Principle I - NON-NEGOTIABLE)

**⚠️ CRITICAL**: All functionality must be configurable via YAML

- [ ] T005 Create configs/[feature].yaml with complete configuration structure
- [ ] T006 [P] Implement internal/config/[feature].go parser and validator
- [ ] T007 [P] Add rigorous YAML validation with contextual error messages
- [ ] T008 [P] Create configuration documentation for non-programmers

**Quality Gates (Phase 2)**:

- [ ] T009 Validate all configuration accessible declarativamente
- [ ] T010 Ensure zero erros não tratados na validação
- [ ] T011 Test configuração em modos local e SSH

**Checkpoint**: Configuration foundation ready - feature totalmente configurável via YAML

---

## Phase 3: Component Implementation (Reusable TUI Widgets)

**Purpose**: Implement reusable components following Principle III (Componentes Reutilizáveis)

**Component Architecture**: Each component must implement Component interface with standard methods

- [ ] T012 [P] [COMP] Create internal/components/[component].go implementing Component interface
- [ ] T013 [P] [COMP] Implement focus management (Tab/Shift+Tab navigation)
- [ ] T014 [P] [COMP] Add validation and error handling contextual
- [ ] T015 [P] [COMP] Implement declarative configuration support (YAML-driven)
- [ ] T016 [COMP] Create component documentation with usage examples

### Component Tests (MANDATORY - 85% coverage required) ⚠️

**NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T017 [P] [COMP] Unit tests for Component interface in tests/unit/test\_[component].go
- [ ] T018 [P] [COMP] Focus and navigation tests in tests/unit/test\_[component]\_focus.go
- [ ] T019 [P] [COMP] Configuration validation tests in tests/unit/test\_[component]\_config.go
- [ ] T020 [P] [COMP] Integration tests for component composition in tests/integration/

**Quality Gates (Phase 3)**:

- [ ] T021 Validate component independence and reusability
- [ ] T022 Ensure zero erros não tratados em todas as operações
- [ ] T023 Test componente em modos local e SSH

**Checkpoint**: Component implemented and fully testable with ≥85% coverage

---

## Phase 4: Model Integration (MVU Architecture)

**Purpose**: Implement state orchestration following Shantilly MVU pattern (Principle II)

**Architecture**: Models handle state and business logic, agnostic to I/O (local/SSH)

- [ ] T024 [P] [MODEL] Create internal/models/[feature].go with state management
- [ ] T025 [P] [MODEL] Implement update logic for user interactions
- [ ] T026 [P] [MODEL] Add view rendering for current state
- [ ] T027 [MODEL] Integrate with components from Phase 3 (composition principle)
- [ ] T028 [MODEL] Implement hybrid compatibility (local + SSH modes)

### Model Tests (MANDATORY - 85% coverage required) ⚠️

**NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T029 [P] [MODEL] Unit tests for state management in tests/unit/test\_[feature]\_model.go
- [ ] T030 [P] [MODEL] Update logic tests in tests/unit/test\_[feature]\_update.go
- [ ] T031 [P] [MODEL] View rendering tests in tests/unit/test\_[feature]\_view.go
- [ ] T032 [P] [MODEL] Hybrid mode compatibility tests in tests/integration/test_hybrid.go

**Quality Gates (Phase 4)**:

- [ ] T033 Validate MVU pattern implementation
- [ ] T034 Ensure model agnostic to I/O layer
- [ ] T035 Test state consistency between local and SSH modes

**Checkpoint**: Model implemented with full MVU pattern and hybrid compatibility

---

## Phase 5: CLI Integration (Local Mode)

**Purpose**: Implement CLI entry point for local mode (Principle II - Arquitetura Híbrida)

**Architecture**: cmd/[feature]/main.go deve funcionar como CLI independente

- [ ] T034 [P] [CMD] Create cmd/[feature]/main.go with CLI interface
- [ ] T035 [P] [CMD] Integrate with models and components from previous phases
- [ ] T036 [P] [CMD] Add command-line argument parsing and help
- [ ] T037 [CMD] Implement graceful error handling and exit codes
- [ ] T038 [CMD] Add performance monitoring (≤2s startup, ≤100ms response)

### CLI Tests (MANDATORY - 85% coverage required) ⚠️

- [ ] T039 [P] [CMD] CLI interface tests in tests/unit/test\_[feature]\_cli.go
- [ ] T040 [P] [CMD] Integration tests in tests/integration/test\_[feature]\_local.go
- [ ] T041 [P] [CMD] Performance benchmark tests in tests/unit/test\_[feature]\_benchmark.go

**Checkpoint**: Feature fully functional in local CLI mode

---

## Phase 6: SSH Server Mode (Remote Architecture)

**Purpose**: Implement SSH server mode for remote access (Principle II - Arquitetura Híbrida)

**Architecture**: Mesma experiência TUI via conexão SSH

- [ ] T042 [P] [CMD] Create cmd/[feature]/server.go for SSH server functionality
- [ ] T043 [P] [CMD] Implement SSH session management (múltiplas sessões simultâneas)
- [ ] T044 [P] [CMD] Ensure same TUI experience as local mode
- [ ] T045 [CMD] Add secure SSH authentication and connection handling
- [ ] T046 [CMD] Implement session isolation and cleanup

### SSH Server Tests (MANDATORY - 85% coverage required) ⚠️

- [ ] T047 [P] [CMD] SSH server tests in tests/unit/test\_[feature]\_server.go
- [ ] T048 [P] [CMD] Session management tests in tests/integration/test\_[feature]\_ssh.go
- [ ] T049 [P] [CMD] Security and authentication tests in tests/unit/test\_[feature]\_security.go

**Quality Gates (Phase 6)**:

- [ ] T050 Validate same UX between local and SSH modes
- [ ] T051 Ensure secure SSH without shell exposure
- [ ] T052 Test multiple simultaneous sessions

**Checkpoint**: Feature fully functional in both local CLI and SSH server modes

---

## Phase 7: Styling & Theme Integration

**Purpose**: Implement declarative styling following Shantilly design principles (Principle V)

- [ ] T053 [P] [STYLES] Create internal/styles/[theme].go with Lip Gloss definitions
- [ ] T054 [P] [STYLES] Implement dark/light theme auto-detection
- [ ] T055 [P] [STYLES] Add responsive styling for different terminal sizes
- [ ] T056 [STYLES] Integrate theme configuration into YAML structure
- [ ] T057 [STYLES] Document styling options for non-programmers

### Styling Tests (MANDATORY - 85% coverage required) ⚠️

- [ ] T058 [P] [STYLES] Theme system tests in tests/unit/test\_[feature]\_styles.go
- [ ] T059 [P] [STYLES] Responsiveness tests in tests/integration/test\_[feature]\_responsive.go

**Checkpoint**: Feature with full styling support and theme integration

---

## Phase 8: Quality Assurance & Polish

**Purpose**: Final quality validation and performance optimization (Principle IV - NON-NEGOTIABLE)

- [ ] T060 [P] Run full test suite and validate ≥85% coverage across all packages
- [ ] T061 [P] Execute golangci-lint and fix all issues (fatal errcheck)
- [ ] T062 [P] Apply gofmt and goimports formatting
- [ ] T063 Performance validation (≤2s init, ≤100ms response, ≤50MB memory)
- [ ] T064 [P] Documentation updates and examples
- [ ] T065 Create quickstart.md with YAML configuration examples

---

## Shantilly-Specific Dependencies & Execution Order

### Phase Dependencies (NON-NEGOTIABLE)

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Configuration (Phase 2)**: Depends on Setup - BLOCKS component implementation
- **Components (Phase 3)**: Depends on Configuration - enables model development
- **Models (Phase 4)**: Depends on Components - enables CLI implementation
- **CLI (Phase 5)**: Depends on Models - enables SSH implementation
- **SSH Server (Phase 6)**: Depends on CLI - enables styling integration
- **Styling (Phase 7)**: Depends on SSH Server - enables quality assurance
- **Quality (Phase 8)**: Depends on all phases - FINAL VALIDATION

### Component Integration

- **Configuration (Phase 2)**: Must be complete before any component work
- **Components (Phase 3)**: Independent but must implement Component interface
- **Models (Phase 4)**: Integrate with components following MVU pattern
- **CLI/SSH (Phases 5-6)**: Both modes must work identically
- **Styling (Phase 7)**: Must be configurable via YAML (Phase 2)

### Quality Gates Throughout

- **Tests FIRST**: Write tests before implementation, ensure they fail
- **Coverage ≥85%**: Mandatory across all packages (Principle IV)
- **Zero errocheck**: Fatal errors for untreated errors (Principle IV)
- **Linting**: golangci-lint must pass (Principle IV)
- **Declarative Config**: All features via YAML (Principle I)
- **Hybrid Compatibility**: Both local and SSH modes (Principle II)

### Parallel Opportunities

- All [P] marked tasks within same phase can run in parallel
- Different components can be developed in parallel (Phase 3)
- Model development can parallelize with component work (Phase 4)
- CLI and SSH server modes can be developed in parallel (Phases 5-6)
- Styling work can parallelize with other phases (Phase 7)

---

## Shantilly-Specific Parallel Example

```bash
# Launch all component tests together (MANDATORY - 85% coverage):
Task: "Component interface tests in tests/unit/test_[component].go"
Task: "Focus and navigation tests in tests/unit/test_[component]_focus.go"
Task: "Configuration validation tests in tests/unit/test_[component]_config.go"

# Launch all model development together (MVU pattern):
Task: "Create internal/models/[feature].go with state management"
Task: "Implement update logic for user interactions"
Task: "Add view rendering for current state"
```

---

## Shantilly Implementation Strategy

### MVP First (Configuration + Single Component)

1. **Phase 1**: Framework Setup (estrutura obrigatória)
2. **Phase 2**: Configuration Foundation (YAML declarativo - CRITICAL)
3. **Phase 3**: Single Component Implementation (Component interface)
4. **Phase 4**: Model Integration (MVU pattern)
5. **Phase 5**: CLI Mode (local functionality)
6. **STOP and VALIDATE**: Full TUI experience in local mode
7. **Phase 6**: SSH Server Mode (remote compatibility)
8. **Phase 7**: Styling & Themes (declarative styling)
9. **Phase 8**: Quality Assurance (85% coverage, linting, performance)

### Incremental TUI Delivery

1. **Config + Component** → YAML-driven component ready
2. **Add Model** → Interactive TUI functionality
3. **Add CLI Mode** → Local TUI application
4. **Add SSH Mode** → Remote accessibility
5. **Add Styling** → Polished user experience
6. **Quality Gates** → Production ready

### Hybrid Architecture Validation

Each phase must validate both modes:

- **Local Mode**: Direct CLI execution
- **SSH Mode**: Remote server access
- **Same Experience**: Identical TUI experience in both modes
- **Performance**: Same performance characteristics

---

## Shantilly Development Notes

### Architecture Constraints (NON-NEGOTIABLE)

- **Package Structure**: Must follow cmd/, internal/, configs/, tests/ layout
- **Configuration**: All features must be YAML-declarative (Principle I)
- **Component Interface**: All components must implement standard interface (Principle III)
- **MVU Pattern**: Models must be agnostic to I/O layer (local/SSH)
- **Quality Gates**: 85% coverage, zero errcheck, mandatory linting (Principle IV)

### Testing Strategy (MANDATORY)

- **Tests FIRST**: Write failing tests before implementation
- **Coverage ≥85%**: Required across all packages
- **Hybrid Testing**: Validate both local and SSH modes
- **Component Testing**: Focus, navigation, and composition
- **Integration Testing**: End-to-end TUI workflows

### Quality Assurance (NON-NEGOTIABLE)

- **Error Handling**: Zero untreated errors, contextual messages
- **Performance**: ≤2s init, ≤100ms response, ≤50MB memory
- **Linting**: golangci-lint fatal, gofmt/goimports mandatory
- **Security**: Safe SSH without shell exposure

### Development Workflow

- **Commit Strategy**: After each task or logical component group
- **Validation**: Stop at each checkpoint for hybrid mode testing
- **Documentation**: Update quickstart.md with YAML examples
- **Parallel Work**: Different components/packages can develop in parallel

**CRITICAL**: All development must maintain compliance with Shantilly Constitution Principles throughout entire implementation
