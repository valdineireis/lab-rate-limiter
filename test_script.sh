#!/bin/bash

# Script para testar o rate limiter manualmente

BASE_URL="http://localhost:8080"
TOKEN="test-token-123"

echo "=== Rate Limiter Test Script ==="
echo "Base URL: $BASE_URL"
echo

# Função para fazer requisições e mostrar resultados
test_requests() {
    local description="$1"
    local count="$2"
    local headers="$3"
    
    echo "Testing: $description"
    echo "Making $count requests..."
    
    success=0
    blocked=0
    
    for i in $(seq 1 $count); do
        if [ -n "$headers" ]; then
            response=$(curl -s -w "%{http_code}" -H "$headers" "$BASE_URL" -o /dev/null)
        else
            response=$(curl -s -w "%{http_code}" "$BASE_URL" -o /dev/null)
        fi
        
        if [ "$response" = "200" ]; then
            success=$((success + 1))
            echo -n "✓"
        elif [ "$response" = "429" ]; then
            blocked=$((blocked + 1))
            echo -n "✗"
        else
            echo -n "?"
        fi
        
        sleep 0.1
    done
    
    echo
    echo "Results: $success successful, $blocked blocked"
    echo "---"
    echo
}

# Testar se o servidor está rodando
echo "Checking if server is running..."
if ! curl -s "$BASE_URL/health" > /dev/null; then
    echo "❌ Server is not running on $BASE_URL"
    echo "Please start the server first with: docker-compose up -d"
    exit 1
fi

echo "✅ Server is running"
echo

# Teste 1: Limitação por IP (sem token)
test_requests "IP-based rate limiting (no token)" 15 ""

# Aguardar um pouco para evitar interferência
sleep 2

# Teste 2: Limitação por Token
test_requests "Token-based rate limiting" 25 "API_KEY: $TOKEN"

# Aguardar um pouco para evitar interferência
sleep 2

# Teste 3: Misturado - algumas com token, outras sem
echo "Testing: Mixed requests (with and without token)"
echo "Making 10 requests without token, then 10 with token..."

for i in $(seq 1 10); do
    response=$(curl -s -w "%{http_code}" "$BASE_URL" -o /dev/null)
    if [ "$response" = "200" ]; then
        echo -n "✓"
    else
        echo -n "✗"
    fi
    sleep 0.1
done

echo -n " | "

for i in $(seq 1 10); do
    response=$(curl -s -w "%{http_code}" -H "API_KEY: $TOKEN" "$BASE_URL" -o /dev/null)
    if [ "$response" = "200" ]; then
        echo -n "✓"
    else
        echo -n "✗"
    fi
    sleep 0.1
done

echo
echo "---"
echo

# Teste 4: Verificar mensagem de erro
echo "Testing: Error message format"
error_response=$(curl -s -H "API_KEY: another-token" "$BASE_URL")
echo "First request (should succeed): $error_response"

# Fazer várias requisições para exceder o limite
for i in $(seq 1 10); do
    curl -s -H "API_KEY: another-token" "$BASE_URL" > /dev/null
    sleep 0.05
done

# Agora deve retornar erro
error_response=$(curl -s -H "API_KEY: another-token" "$BASE_URL")
echo "After exceeding limit: $error_response"
echo

echo "=== Test completed ==="
echo "Note: ✓ = successful request, ✗ = blocked request"
