# 🚀 Guia de Deploy - Shantilly TUI Framework

Este documento contém as instruções para fazer o deploy do repositório Shantilly TUI Framework no GitHub.

## 📋 Pré-requisitos

- Git instalado e configurado
- Acesso ao repositório GitHub: https://github.com/helton-godoy/shantilly-framework.git
- Permissões de escrita no repositório

## 🔧 Configuração Inicial

### 1. Configurar o remote do repositório

```bash
# Adicionar o remote do GitHub (se ainda não estiver configurado)
git remote add origin https://github.com/helton-godoy/shantilly-framework.git

# Verificar os remotes configurados
git remote -v
```

### 2. Configurar credenciais (opcional)

```bash
# Configurar credenciais HTTPS (recomendado para repositórios públicos)
git config --global credential.helper store

# Ou configurar token de acesso pessoal
git config --global credential.helper 'cache --timeout=3600'
```

## 📤 Fazendo o Deploy

### Método 1: Push inicial (recomendado)

```bash
# 1. Adicionar todos os arquivos
git add .

# 2. Fazer o commit inicial
git commit -m "feat: inicial commit do framework Shantilly TUI

- Estrutura completa do projeto
- Documentação completa e organizada
- Exemplos funcionais
- Configurações de desenvolvimento
- Pronto para colaboração open source"

# 3. Fazer o push para o repositório GitHub
git push -u origin main
```

### Método 2: Push forçado (se necessário)

```bash
# ATENÇÃO: Use apenas se souber o que está fazendo
git push -u origin main --force
```

## ✅ Verificação do Deploy

Após o push, verifique no GitHub:

1. **Repositório criado**: https://github.com/helton-godoy/shantilly-framework.git
2. **Arquivos enviados**: Todos os arquivos devem aparecer
3. **README.md**: Deve ser exibido na página principal
4. **Estrutura de pastas**: Deve estar organizada conforme planejado
5. **Documentação**: Links devem funcionar corretamente

## 🎯 Próximos Passos após o Deploy

### 1. Configurar o repositório no GitHub

- Adicionar descrição do repositório
- Adicionar tópicos/tags relevantes
- Configurar página inicial
- Ativar features (Issues, Projects, Wiki)

### 2. Configurar GitHub Pages (opcional)

```bash
# Se quiser usar GitHub Pages para documentação
git checkout -b gh-pages
git push origin gh-pages
```

### 3. Configurar branch protection

- Proteger a branch `main`
- Requer pull request reviews
- Requer status checks

### 4. Configurar GitHub Actions (opcional)

Criar workflows para:
- Testes automatizados
- Build e deploy
- Linting e formatação
- Release automation

### 5. Configurar integrações

- Codecov para cobertura de testes
- Dependabot para atualizações
- GitHub Security Advisories

## 🔍 Troubleshooting

### Problema: Erro de autenticação

```bash
# Solução 1: Usar token de acesso pessoal
git remote set-url origin https://USERNAME:TOKEN@github.com/helton-godoy/shantilly-framework.git

# Solução 2: Configurar SSH (se preferir)
git remote set-url origin git@github.com:helton-godoy/shantilly-framework.git
```

### Problema: Arquivos muito grandes

```bash
# Verificar arquivos grandes
git log --name-only --pretty=format: | sort -u | head -20

# Remover arquivos do histórico (se necessário)
git filter-branch --force --index-filter 'git rm --cached --ignore-unmatch CAMINHO/ARQUIVO' --prune-empty --tag-name-filter cat -- --all
```

### Problema: Conflitos de merge

```bash
# Resolver conflitos
git pull origin main
# Resolver conflitos manualmente
git add .
git commit -m "resolve: resolver conflitos de merge"
git push origin main
```

## 📊 Estatísticas do Repositório

Após o deploy, monitore:

- ⭐ Stars
- 🍴 Forks  
- 👀 Watchers
- 🐛 Issues abertas
- 🔧 Pull requests
- 📈 Traffic/Analytics

## 🏆 Celebração

Após o deploy bem-sucedido:

1. ✅ Compartilhe o repositório nas redes sociais
2. ✅ Anuncie em comunidades de desenvolvedores
3. ✅ Escreva um post no blog
4. ✅ Convide colaboradores
5. ✅ Configure uma release inicial

---

**Repositório pronto para produção!** 🎉

🔗 **URL**: https://github.com/helton-godoy/shantilly-framework.git