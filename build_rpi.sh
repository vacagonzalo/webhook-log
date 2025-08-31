#!/bin/bash
# Script para compilar el proyecto Go para Raspberry Pi 4B (ARMv8, 64 bits)
set -e
GOOS=linux GOARCH=arm64 go build -o webhook-log-arm64 main.go
echo "Compilación exitosa: webhook-log-arm64"
