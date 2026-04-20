# LinkinSSH

Servidor SSH customizado em Go usando o ecossistema Charm.sh (Wish + Bubble Tea + Lip Gloss + Bubbles).

## Funcionalidades

- **Servidor SSH** escutando na porta 2222
- **Autenticação simplificada** - Apenas pede um nome de usuário (sem senha)
- **Menu principal** com opções:
  - Chat público (sala onde todos os conectados conversam em tempo real)
  - Jogo da velha (contra outro jogador ou contra bot)
  - Sair
- **Geração automática de chaves SSH** no primeiro boot

## Tecnologias

- [charm.land/wish/v2](https://github.com/charmbracelet/wish) - Servidor SSH
- [charm.land/bubbletea/v2](https://github.com/charmbracelet/bubbletea) - Framework TUI
- [charm.land/lipgloss/v2](https://github.com/charmbracelet/lipgloss) - Estilo visual
- [charm.land/bubbles/v2](https://github.com/charmbracelet/bubbles) - Componentes UI

## Instalação

```bash
# Clone o repositório
git clone https://github.com/seu-usuario/linkinSSH.git
cd linkinSSH

# Compile o projeto
go build -o linkinSSH .

# Execute o servidor
./linkinSSH
```

## Uso

```bash
# Conecte-se ao servidor
ssh usuario@localhost -p 2222

# Para usuarios fora do localhost
ssh usuario@<ip-do-servidor> -p 2222
```

## Estrutura do Projeto

```
linkinSSH/
├── main.go              # Ponto de entrada + servidor SSH
├── go.mod              # Módulos Go
├── go.sum              # Checksums das dependências
├── linkinSSH           # Binário compilado
├── keys/               # Armazenamento de chaves SSH
└── internal/
    ├── middleware/    # Middleware de autenticação (integrado no menu)
    ├── models/        # Modelo de usuário conectado
    ├── session/       # Gerenciador de sessões (broadcast de chat)
    ├── tea/           # Componentes Bubble Tea
    │   ├── mainmenu.go    # Menu principal
    │   ├── chat.go       # Chat público
    │   ├── tictactoe.go # Jogo da velha
    │   └── app.go       # Gerenciador de app
    └── game/
        └── tictactoe.go # Lógica do jogo da velha
```

## Controles

### Menu Principal
- **↑/↓** ou **k/j**: Navegar entre opções
- **ENTER**: Selecionar opção
- **Ctrl+C** ou **q**: Sair

### Chat Público
- **ENTER**: Enviar mensagem
- **ESC**: Voltar ao menu
- **Ctrl+C**: Sair

### Jogo da Velha
- **←/→/↑/↓** ou **h/j/k/l**: Mover cursor
- **ENTER**: Selecionar célula
- **ESC**: Voltar ao menu
- **Ctrl+C**: Sair

## Como Funciona

1. **Conexão SSH**: Ao conectar, o usuário recebe uma tela de login solicitando nome de usuário
2. **Menu Principal**: Após autenticação, o usuário vê as opções disponíveis
3. **Chat Público**: Todas as mensagens são broadcast para todos os usuários conectados
4. **Jogo da Velha**: Modo PvP (dois jogadores no mesmo terminal) ou vs Bot (inteligência artificial)

## Licença

MIT License - Veja o arquivo LICENSE para mais detalhes.

## Autor

Desenvolvido com ❤️ usando Charm.sh ecosystem.