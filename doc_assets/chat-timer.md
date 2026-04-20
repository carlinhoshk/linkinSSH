# Chat Temporização - LinkinSSH

## Status Atual

### O Problema

Em SSH + Bubble Tea não há "push" - as sessões são independentes:

```
Sessão Alice:  tea.Program (proprio)
Sessão Bob:   tea.Program (proprio)
Sessão Carlo: tea.Program (proprio)

O servidor NÃO pode enviar mensagens para os clientes主动性!
```

### Soluções Implementadas

| Método | Status | Como usar |
|--------|--------|---------|
| Timer 3s (bubbletea.Tick) | ⚠️ Pode não funcionar em SSH | Automático |
| Tecla R | ✅ Garantido | Pressione R |
| Ao enviar | ✅ Garantido | ENTER após digitar |

### Melhor Abordagem

Para chat em tempo real funcionar, o ideal seria:

1. Usuário envia → mostra para todos
2. Todos veem quando dão refresh (R) ou enviam mensagem
3. Timer ajuda (se funcionar)

### Código Relevant

```go
// mainmenu.go linhas 93-97
func (m *MainMenuModel) startChatTimer() bubbletea.Cmd {
    return bubbletea.Tick(3*time.Second, func(time.Time) bubbletea.Msg {
        return ChatTickMsg{}
    })
}
```

Se o timer não funcionar em produção, a solução é a tecla R.