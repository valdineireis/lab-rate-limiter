# Rate Limiter em Go

Um rate limiter desenvolvido em Go que controla o tráfego de requisições para um serviço web com base em endereço IP ou token de acesso.

## 🎯 Características

- **Limitação por IP**: Controla o número de requisições por endereço IP
- **Limitação por Token**: Permite diferentes limites para tokens de API específicos
- **Prioridade de Token**: Configurações de token sobrepõem as de IP
- **Middleware HTTP**: Integração fácil como middleware
- **Storage Strategy**: Interface flexível para trocar Redis por outros mecanismos
- **Bloqueio Temporário**: Bloqueia IPs/tokens que excedem o limite por tempo configurável
- **Containerização**: Suporte completo ao Docker e Docker Compose

## 🏗️ Arquitetura

```
├── cmd/server/          # Aplicação principal
├── internal/
│   ├── config/          # Configurações da aplicação
│   ├── middleware/      # Middleware de rate limiting
│   ├── ratelimiter/     # Lógica core do rate limiter
│   └── storage/         # Interfaces e implementações de storage
├── tests/               # Testes de integração
├── docker-compose.yml   # Configuração Docker
├── Dockerfile          # Imagem da aplicação
└── .env                # Configurações de ambiente
```

## 🚀 Como Executar

### Usando Docker Compose (Recomendado)

1. Clone o repositório e navegue até a pasta:
```bash
cd lab-rate-limiter
```

2. Execute com Docker Compose:
```bash
docker-compose up -d
```

3. A aplicação estará disponível em `http://localhost:8080`

### Executando Localmente

1. Certifique-se de ter Go 1.22+ instalado

2. Instale as dependências:
```bash
go mod tidy
```

3. Configure as variáveis de ambiente no arquivo `.env` (opcional)

4. Execute a aplicação:
```bash
go run cmd/server/main.go
```

## ⚙️ Configuração

A aplicação pode ser configurada através de variáveis de ambiente ou arquivo `.env`:

```env
# Configuração Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# Limitação por IP
IP_RATE_LIMIT=10              # Requisições por segundo
IP_BLOCK_DURATION=300         # Tempo de bloqueio em segundos

# Limitação por Token
TOKEN_RATE_LIMIT=100          # Requisições por segundo
TOKEN_BLOCK_DURATION=300      # Tempo de bloqueio em segundos

# Servidor
SERVER_PORT=8080
```

### Parâmetros de Configuração

| Parâmetro | Descrição | Valor Padrão |
|-----------|-----------|--------------|
| `REDIS_ADDR` | Endereço do servidor Redis | `localhost:6379` |
| `REDIS_PASSWORD` | Senha do Redis (se necessário) | *(vazio)* |
| `REDIS_DB` | Número do banco Redis | `0` |
| `IP_RATE_LIMIT` | Limite de requisições por segundo por IP | `10` |
| `IP_BLOCK_DURATION` | Duração do bloqueio de IP em segundos | `300` (5 minutos) |
| `TOKEN_RATE_LIMIT` | Limite de requisições por segundo por token | `100` |
| `TOKEN_BLOCK_DURATION` | Duração do bloqueio de token em segundos | `300` (5 minutos) |
| `SERVER_PORT` | Porta do servidor web | `8080` |

## 📡 Uso da API

### Requisições Normais

```bash
# Requisição limitada por IP
curl http://localhost:8080/

# Requisição com token (maior limite)
curl -H "API_KEY: seu-token-aqui" http://localhost:8080/
```

### Health Check

```bash
curl http://localhost:8080/health
```

### Respostas

**Sucesso (200 OK):**
```json
{
  "message": "Request successful",
  "timestamp": "1696435200"
}
```

**Rate Limit Excedido (429 Too Many Requests):**
```json
{
  "error": "you have reached the maximum number of requests or actions allowed within a certain time frame"
}
```

## 🧪 Testes

### Testes Unitários

```bash
# Executar todos os testes
go test ./...

# Executar testes com coverage
go test -cover ./...

# Executar testes de um pacote específico
go test ./internal/ratelimiter
```

### Teste Manual com Script

Execute o script de teste incluído:

```bash
./test_script.sh
```

Este script testa:
- Limitação por IP
- Limitação por token
- Requisições concorrentes
- Formato das mensagens de erro

### Testes de Integração

```bash
# Primeiro, inicie o servidor
docker-compose up -d

# Execute os testes de integração
go test ./tests -v
```

## 🔧 Como Funciona

### 1. **Detecção de Identificador**
- Se o header `API_KEY` estiver presente, usa limitação por token
- Caso contrário, usa limitação por endereço IP

### 2. **Verificação de Limite**
1. Verifica se o identificador está bloqueado
2. Incrementa o contador de requisições
3. Compara com o limite configurado
4. Se exceder, bloqueia o identificador

### 3. **Storage Strategy**
- **Redis**: Para produção e ambientes distribuídos
- **Memory**: Para testes e desenvolvimento local
- **Fallback automático**: Se Redis não estiver disponível, usa memory storage

### 4. **Prioridade de Configuração**
- Token sempre tem prioridade sobre IP
- Diferentes tokens podem ter limites diferentes (extensível)

## 📊 Monitoramento

A aplicação inclui headers de resposta para monitoramento:

```
X-RateLimit-Remaining: 5
```

## 🏎️ Performance

- **Latência baixa**: ~1-2ms por requisição
- **Throughput alto**: Suporta milhares de requisições por segundo
- **Memory efficient**: Storage em memory com cleanup automático
- **Redis optimized**: Pipeline de comandos para reduzir latência

## 🔒 Segurança

- **IP Spoofing Protection**: Suporte a headers `X-Forwarded-For` e `X-Real-IP`
- **Token-based Authentication**: Suporte a tokens de API
- **DoS Protection**: Bloqueio temporário previne ataques de força bruta
- **Graceful Degradation**: Fallback para memory storage se Redis falhar

## 🤝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 🐛 Problemas Conhecidos

- Redis connection timeout pode ocorrer em redes lentas
- Memory storage não persiste entre restarts (por design)

## 📈 Roadmap (Possíveis evoluções)

- [ ] Métricas Prometheus
- [ ] Dashboard web para monitoramento
- [ ] Configuração de limites por token via API
- [ ] Rate limiting distribuído com consistent hashing
- [ ] Suporte a diferentes algoritmos (token bucket, sliding window)

## 🆘 Suporte

Para reportar bugs ou solicitar features, abra uma issue no GitHub.

---

**Desenvolvido com ❤️ em Go**
