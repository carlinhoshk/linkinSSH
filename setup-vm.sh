#!/bin/bash
# Setup inicial para Oracle Cloud VM
# Execute este script na VM uma vez

set -e

echo "=== Setup Inicial LinkinSSH ==="

# Instalar Go
echo "Instalando Go..."
if ! command -v go &> /dev/null; then
    wget https://go.dev/dl/go1.25.linux-amd64.tar.gz
    sudo tar -C /usr/local -xzf go1.25.linux-amd64.tar.gz
    rm go1.25.linux-amd64.tar.gz
    echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
    export PATH=$PATH:/usr/local/go/bin
fi

# Criar usuario para o servidor (opcional)
echo "Criando usuario linkin..."
sudo useradd -m -s /bin/false linkin 2>/dev/null || true

# Criar diretório do app
echo "Preparando diretório..."
mkdir -p ~/linkinSSH
cd ~/linkinSSH

# Variáveis de ambiente
echo ""
echo "=== Variáveis de Ambiente ==="
echo "LINKIN_ADDR=0.0.0.0:2222"
echo "LINKIN_PUBLIC_IP=<IP-PUBLICO-DA-VM>"
echo "LINKIN_LOG_FILE=/var/log/linkinSSH.log"
echo ""
echo "Para iniciar:"
echo "  LINKIN_ADDR=0.0.0.0:2222 ./linkinSSH"