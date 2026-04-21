package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"charm.land/log/v2"
	"charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/logging"
	bubbleteav2 "charm.land/bubbletea/v2"
	"linkinSSH/internal/program"
	"linkinSSH/internal/tea"

	"github.com/charmbracelet/ssh"
)

var debugLog = log.WithPrefix("debug")

const (
	addr = ":2222"
)

func main() {
	if err := generateSSHKeys(); err != nil {
		log.Error("Falha ao gerar chaves SSH", "error", err)
		os.Exit(1)
	}

	s, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath("keys/ssh_ed25519"),
		wish.WithMiddleware(
			bubbletea.MiddlewareWithProgramHandler(teaHandler),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)

	if err != nil {
		log.Error("Falha ao criar servidor", "error", err)
		os.Exit(1)
	}

	log.Info("Servidor SSH iniciado", "addr", addr)
	log.Info("Conecte-se usando: ssh usuario@localhost -p 2222")

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err = s.ListenAndServe(); err != nil {
			log.Error("Erro ao iniciar servidor", "error", err)
			done <- nil
		}
	}()

	<-done
	log.Info("Servidor parado")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		log.Error("Erro ao encerrar servidor", "error", err)
	}
}

func generateSSHKeys() error {
	keysDir := "keys"
	keyFile := filepath.Join(keysDir, "ssh_ed25519")

	if _, err := os.Stat(keyFile); err == nil {
		log.Info("Chaves SSH ja existem", "keyFile", keyFile)
		return nil
	}

	if err := os.MkdirAll(keysDir, 0700); err != nil {
		return fmt.Errorf("falha ao criar diretorio de chaves: %w", err)
	}

	cmd := exec.Command("ssh-keygen", "-t", "ed25519", "-f", keyFile, "-N", "", "-C", "linkinSSH")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("falha ao gerar chaves SSH: %w - output: %s", err, string(output))
	}

	log.Info("Chaves SSH geradas com sucesso", "keyFile", keyFile)
	return nil
}

func teaHandler(s ssh.Session) *bubbleteav2.Program {
	username := getUsername(s)
	sessionID := s.RemoteAddr().String()
	m := tea.NewMainMenuModelWithAuthAndSession(username, sessionID)
	prog := bubbleteav2.NewProgram(m, bubbletea.MakeOptions(s)...)

	program.GetManager().Register(sessionID, prog)
	debugLog.Info("Programa registrado", "sessionID", sessionID, "username", username, "total", program.GetManager().Count())

	return prog
}

func getUsername(s ssh.Session) string {
	for _, env := range s.Environ() {
		if len(env) > 5 && env[:5] == "USER=" {
			return env[5:]
		}
	}
	return "convidado"
}