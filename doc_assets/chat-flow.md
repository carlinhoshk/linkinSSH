# Fluxo do Chat em Tempo Real - LinkinSSH

## Problema Atual

O timer de 3 segundos não está funcionando porque o Bubble Tea com SSH não suporta `bubbletea.Every()` da mesma forma que em aplicações Desktop.

## Solução Proposta: Broadcast + Modelo Unificado

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    SERVIDOR SSH                              │
│                   (Porta 2222)                               │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐    │
│  │            SESSION MANAGER (Global)                  │    │
│  │  - chatHistory: []string (compartilhado)            │    │
│  │  - users: map[string]*UserManager                   │    │
│  │  - AddChatMessage(msg)                               │    │
│  │  - GetChatHistory()                                 │    │
│  │  - Broadcast(msg)                                   │    │
│  └──────────────────────────────────────────────────────┘    │
│             ▲                  ▲                  ▲              │
│             │                  │                  │              │
│   ┌─────────┴─────┐   ┌─────────┴─────┐   ┌─────────┴─────┐│
│   │ Sessão Usuario 1│   │ Sessão Usuario 2│   │ Sessão Usuario 3│
│   │ (Alice)        │   │ (Bob)          │   │ (Carlos)      │
│   │               │   │               │   │               │
│   │ Modelo proprio│   │ Modelo próprio│   │ Modelo próprio│
│   │               │   │               │   │               │
│   │ messages =    │   │ messages =    │   │ messages =    │
│   │ session.     │   │ session.     │   │ session.     │
│   │ GetChatHis() │   │ GetChatHis() │   │ GetChatHis() │
│   └─────────────┘   └─────────────┘   └─────────────┘│
└──────────────────────────────────────────────────────────────┘

FLUXO ATUAL (BROKEN):
1. Usuário digita mensagem → Enter
2. handleChat() → session.AddChatMessage(msg)
3. session.GetManager().Broadcast() → tenta enviar para outros
4. PROBLEMA: SessionManager tentava escrever para cada socket
   mas a função Write não está conectada corretamente!

PROBLEMA IDENTIFICADO:
- Em main.go, RegisterSession usa func(data []byte) int { return 0 }
- Sempre retorna 0, não escreve nada!
- O broadcast não está sendo enviado para os terminais dos outros usuários