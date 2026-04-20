# Chat Tempo Real - Preparação para Push

## Estrutura Implementada (Etapa 1)

```
internal/program/manager.go
├── GetManager()              → Obtém gerenciador global
├── Register(sessionID, prog)  → Registra programa por sessão
├── Unregister(sessionID)     → Remove programa
├── Get(sessionID)           → Obtém programa específico
├── GetAll()                 → Lista todos os programas
├── Broadcast(msg)           → Envia msg para TODOS
├── BroadcastExcept(exclude, msg) → Envia para todos MENOS um
└── Count()                  → Quantos programas ativos
```

```
internal/tea/messages.go
├── NewChatMessageMsg        → Estrutura da mensagem de chat
└── NewChatMessage(msg)     → Construtor de mensagem
```

## Pronto para Etapa 2 (main.go)

Para implementar push, o `main.go` precisa:

```go
// Mudar de:
wish.WithMiddleware(bubbletea.Middleware(teaHandler), ...)

// Para:
wish.WithMiddleware(bubbletea.MiddlewareWithProgramHandler(teaHandler), ...)

// E modificar teaHandler para:
func teaHandler(s ssh.Session) *tea.Program {
    username := getUsername(s)
    m := tea.NewMainMenuModelWithAuth(username)
    prog := tea.NewProgram(m, bubbletea.MakeOptions(s)...)

    // REGISTRAR o programa!
    programManager.Register(s.SessionID(), prog)

    return prog
}
```

## Pronto para Etapa 3 (Broadcast)

Quando alguém envia mensagem no chat:

```go
// Em handleChat() após adicionar mensagem:
msg := fmt.Sprintf("[%s] %s", m.username, m.chatInput.Value())
session.GetManager().AddChatMessage(msg)

// Adicionar BROADCAST via programa:
programManager.BroadcastExcept(m.username, tea.NewChatMessage(msg))
```

## Como F funciona

```
┌──────────────────────────────────────────────────────────────────┐
│ USUÁRIO A (Alice)           │ USUÁRIO B (Bob)                   │
│─────────────────────────────│───────────────────────────────            │
│                           │                                 │
│ [Digita "Ola"] ENTER      │                                 │
│        │                 │                                 │
│        ▼                 │                                 │
│ session.AddChatMessage() │                                 │
│        │                 │                                 │
│        ▼                 │                                 │
│ program.BroadcastExcept() │  ◄─── prog.Send(NewChatMessageMsg)  │
│        │                 │                                 │
│        ▼                 │                                 │
│                       │ View atualiza automaticamente!       │
└──────────────────────────────────────────────────────────────────┘
```

## Status

| Etapa | Status | Descrição |
|-------|--------|-----------|
| 1 | ✅ PRONTO | program/manager.go + messages.go |
| 2 | 🔲 main.go | Usar MiddlewareWithProgramHandler |
| 3 | 🔲 handleChat | Broadcast via program.Send() |