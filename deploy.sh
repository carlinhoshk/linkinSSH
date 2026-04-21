#!/bin/bash
# Script de deploy para Oracle Cloud VM
# Uso: ./deploy.sh

set -e

SERVER="168.75.84.13"
PORT="2222"
USER="opc"

echo "=== Deploying LinkinSSH para Oracle VM ==="
echo "Server: $SERVER:$PORT"
echo ""

# Compactar projeto
echo "Compactando projeto..."
tar -czf linkinSSH.tar.gz \
  main.go \
  go.mod go.sum \
  internal/ \
  keys/ \
  doc_assets/ \
  --exclude='internal/program/.git' \
  --exclude='internal/tea/.git' \
  --exclude='internal/session/.git' \
  --exclude='internal/models/.git' \
  --exclude='internal/game/.git' \
  --exclude='.git' \
  --exclude='linkinSSH' \
  --exclude='*.test'

# Copiar para VM
echo "Enviando para VM..."
scp -P $PORT linkinSSH.tar.gz $USER@$SERVER:~/

# Compilar na VM
echo "Compilando na VM..."
ssh -p $PORT $USER@$SERVER << 'EOF'
    tar -xzf linkinSSH.tar.gz
    cd linkinSSH
    go mod download
    go build -o linkinSSH .
    echo "Build concluido!"
EOF

rm linkinSSH.tar.gz

echo ""
echo "=== Deploy concluido! ==="
echo "Para iniciar:"
echo "  ssh -p 2222 usuario@$SERVER"
echo "  ./linkinSSH"