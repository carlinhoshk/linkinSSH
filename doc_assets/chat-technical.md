# Arquitetura do LinkinSSH - Chat em Tempo Real

## Problema Core

Em SSH + Bubble Tea, **cada sessão é independente**. Não há como o servidor "empurrar" dados para o cliente.

```
┌──────────────────────────────────────────────────────────────────────────┐
│                     ARQUITETURA ATUAL                        │
│                                                          │
│  Sessão SSH 1 (Alice)    Sessão SSH 2 (Bob)               │
│  ┌─────────────────┐    ┌─────────────────┐               │
│  │ tea.Program    │    │ tea.Program    │               │
│  │               │    │               │               │
│  │ Modelo próprio│    │ Modelo próprio│               │
│  │               │    │               │               │
│  │ só Atualiza   │◄───│ Não recebe   │               │
│  │ quando há    │    │ nada do      │               │
│  │输入          │    │ servidor!    │               │
│  └─────────────────┘    └─────────────────┘               │
└──────────────────────────────────────────────────────────────────────────┘

## Soluções Possíveis

### Solução 1: Timer confiável (Implementar)
- Usar tea.Tick() para atualizar a cada 3 segundos
- Recarregar messages = GetChatHistory()
- Isso força refresh periódicos

### Solução 2: Broadcast ativo (Complexo)
- Precisaría conectar Write() em cada sessão
- Wish + SSH Session tem próprio output

### Solução 3: Hybrid (Recomendado)
- Timer para auto-update
- + Manual trigger ao enviar mensagem

## Timer Atual (Problema)

```go
// Em mainmenu.go
func (m *MainMenuModel) Init() bubbletea.Cmd {
    if m.isAuth {
        return nil
    }
    return m.startChatTimer()  // ← Este timer pode não funcionar em SSH!
}

func (m *MainMenuModel) startChatTimer() bubbletea.Cmd {
    return bubbletea.Every(3*time.Second, func(time.Time) bubbletea.Msg {
        return ChatTickMsg{}
    })
}
```

O problema: Em conexões SSH, o programa pode não estar executando o loop de timer.

### Solução: Usar tea.Tick com window resize para forçar update

```go
// Alternativa mais confiável
func (m *MainMenuModel) startChatTimer() bubbletea.Cmd {
    return func() bubbletea.Msg {
        return ChatTickMsg{}
    }
}
```

## Solução Implementada

Vou modificar o código para:
1. Timer mais confiável (usando recur 而不是 Every)
2. Forçar update quando usuário envia mensagem
3. Mostrar mensagem de "atualizado" quando recarregado