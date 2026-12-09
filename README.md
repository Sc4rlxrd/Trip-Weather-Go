# 🌤️ Trip Weather Go

Aplicação pessoal para cadastrar viagens e acompanhar a previsão do tempo dos destinos, com atualização automática e notificações via Telegram.

É a versão em **Go** do [Trip Weather](https://github.com/Sc4rlxrd/Trip-Weather) (Java + Quarkus), refeita com contas de usuário, autenticação por JWT, um gateway próprio na frente da API e o mínimo possível de dependências externas.

---

## 📌 Sobre o projeto

O usuário cria uma conta e informa, para cada viagem:

- destino;
- data de ida;
- data de volta;
- horário de saída.

A aplicação localiza o destino, consulta a previsão disponível, guarda tudo e continua acompanhando a viagem sozinha: quando a previsão muda de forma relevante, envia uma mensagem no Telegram.

Cada usuário enxerga e altera somente as próprias viagens. Existe também um usuário **admin**, criado na inicialização, que pode apagar todas as viagens de um usuário (por exemplo, quando alguém cadastra viagens em excesso).

O projeto serve a duas interfaces sobre as mesmas regras de negócio:

- uma **página web** simples e responsiva (HTML renderizado no servidor);
- uma **API REST** em JSON.

---

## ✨ Funcionalidades

- Cadastro e login de usuários (senha com bcrypt, sessão por JWT)
- Papéis `USER` e `ADMIN`
- Admin criado automaticamente a partir de variáveis de ambiente
- Cadastro, listagem e exclusão de viagens, isoladas por usuário
- Limite de viagens por usuário (20) e validação de destino, datas e horário
- Geocodificação automática do destino
- Previsão diária (temperatura, chuva, precipitação, vento e rajadas)
- Status da previsão: disponível, parcial ou indisponível
- Atualização automática periódica das viagens que ainda não terminaram
- Notificações no Telegram, somente quando a mudança é relevante
- Gateway com política de acesso por rota, rate limit e proteção CSRF
- Página web com login por cookie de sessão
- Configuração 100% por variáveis de ambiente
- Imagens Docker mínimas (distroless, usuário não root) e Docker Compose
- Testes automatizados sem dependência de rede

---

## 🧰 Tecnologias

| Área | Tecnologia |
|---|---|
| Linguagem | Go 1.26 |
| HTTP (API e páginas) | [Gin](https://github.com/gin-gonic/gin) |
| Gateway | `net/http`, `httputil.ReverseProxy`, `http.CrossOriginProtection` |
| Banco de dados | SQLite via [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (Go puro, sem CGO) |
| Autenticação | [`golang-jwt/jwt/v5`](https://github.com/golang-jwt/jwt) (HS256) e `bcrypt` (`golang.org/x/crypto`) |
| Páginas | `html/template` + `embed` |
| Logs | `log/slog` (JSON) |
| Concorrência | goroutines, channels, `context`, worker pool |
| Integrações | Open-Meteo (geocoding e forecast) e Telegram Bot API |
| Build e execução | Docker (multi-stage, distroless), Docker Compose |

Dependências diretas de terceiros: **Gin, golang-jwt, x/crypto e o driver SQLite**. Todo o resto é biblioteca padrão, inclusive o runner de migrations, o rate limit e o gateway.

---

## 🏗️ Arquitetura

```text
Navegador / cliente HTTP
          │
          ▼
┌───────────────────────────────┐
│ Gateway  (cmd/gateway)  :8080 │
│  • rate limit por IP          │
│  • política por rota          │
│  • valida JWT ou cookie       │
│  • proteção CSRF              │
│  • repassa X-User-Id/Role     │
└───────────────┬───────────────┘
                │ rede interna
                ▼
┌───────────────────────────────┐
│ API  (cmd/tripweather)        │
│  handler  → REST e páginas    │
│  service  → regras de negócio │
│  repository → SQLite          │
│  client   → Open-Meteo / Telegram │
│  scheduler + worker pool      │
└───────┬───────────────┬───────┘
        │               │
        ▼               ▼
     SQLite      Open-Meteo / Telegram
```

O gateway é a única peça publicada para fora. A API escuta apenas na rede interna e **continua validando o token por conta própria**: se alguém contornar o gateway, as rotas seguem protegidas.

### Criando uma viagem

```text
Cliente
  │ POST /api/trips  (ou formulário da página)
  ▼
Gateway ── valida token e aplica rate limit
  ▼
Handler ── valida o corpo
  ▼
TripService
  ├── regras: destino, datas, horário e limite por usuário
  ├── Open-Meteo Geocoding ── coordenadas
  ├── Open-Meteo Forecast ─── previsão (até hoje + 15 dias)
  ├── status: disponível, parcial ou indisponível
  ├── TripRepo ── grava a viagem e as previsões
  └── Notifier ── mensagem de nova viagem (Telegram)
```

### Atualização automática

```text
scheduler (a cada FORECAST_INTERVAL)
  ▼
ForecastUpdater
  ├── lista as viagens que ainda não terminaram
  ├── distribui entre 3 workers (channel + context com timeout)
  │     └── busca a previsão nova
  ├── compara com a previsão guardada
  ├── grava o que mudou (nunca apaga o dado antigo em caso de falha)
  └── se a mudança for relevante ──▶ fila de notificações ──▶ Telegram
```

### Do Java para o Go

| Java / Quarkus | Go |
|---|---|
| Resources (RESTEasy Reactive) | handlers Gin (`internal/handler`) |
| CDI | composição manual no `main` |
| Hibernate ORM + Panache | `database/sql` + repositories |
| H2 | SQLite |
| Hibernate Validator | `binding` do Gin + regras no service |
| Quarkus Scheduler | `scheduler.Run` + worker pool |
| Qute | `html/template` com `go:embed` |
| `application.properties` | variáveis de ambiente (`internal/config`) |
| Basic Auth no Nginx | contas de usuário, JWT e papéis |
| Mapper e DTOs | `internal/mapper` e `internal/dto` |

---

## 📁 Estrutura do projeto

```text
.
├── cmd/
│   ├── tripweather/        # API, páginas, scheduler e notificações
│   └── gateway/            # gateway na frente da API
│
├── internal/
│   ├── auth/               # JWT e bcrypt
│   ├── client/
│   │   ├── openmeteo/      # geocoding e previsão
│   │   └── telegram/       # envio de mensagens
│   ├── config/             # leitura e validação das variáveis de ambiente
│   ├── dto/                # corpos de requisição e resposta
│   ├── gateway/            # proxy, política de rotas, rate limit
│   ├── handler/            # REST e páginas HTML
│   ├── healthcheck/        # sonda usada pelos containers
│   ├── mapper/             # model → DTO
│   ├── middleware/         # JWT, papéis, logs, limite de corpo, cabeçalhos
│   ├── model/              # entidades e regras puras (status, mudança relevante)
│   ├── repository/         # SQLite e migrations embutidas
│   ├── scheduler/          # execução periódica
│   └── service/            # auth, viagens, atualização e notificações
│
├── web/
│   ├── templates/          # layout, login e viagens
│   └── static/             # CSS e favicon
│
├── Dockerfile              # alvos: api (padrão) e gateway
├── compose.yaml
├── .env.example
├── .dockerignore
└── .gitignore
```

---

## ⚙️ Configuração

Toda a configuração vem de variáveis de ambiente. Copie o exemplo e ajuste:

```bash
cp .env.example .env
```

O `.env` **não é versionado**.

### API (`cmd/tripweather`)

| Variável | Padrão | Descrição |
|---|---|---|
| `JWT_SECRET` | *(obrigatória)* | Segredo de assinatura, mínimo de 32 caracteres. O gateway usa o **mesmo valor** |
| `JWT_TTL` | `1h` | Validade do token e do cookie de sessão |
| `HOST` | *(vazio)* | Interface de escuta. Vazio = todas; `127.0.0.1` = só local |
| `PORT` | `8080` | Porta da API |
| `DB_PATH` | `data/trip-weather.db` | Arquivo do SQLite |
| `ADMIN_EMAIL` | *(vazio)* | E-mail do admin criado na inicialização |
| `ADMIN_PASSWORD` | *(vazio)* | Senha do admin (12+ caracteres). `ADMIN_EMAIL` e `ADMIN_PASSWORD` devem ser definidos juntos |
| `COOKIE_SECURE` | `false` | `true` quando a aplicação é servida por HTTPS |
| `FORECAST_INTERVAL` | `30m` | Intervalo da atualização automática |
| `TELEGRAM_ENABLED` | `false` | Liga as notificações |
| `TELEGRAM_BOT_TOKEN` | *(vazio)* | Token do bot (obrigatório se o Telegram estiver ligado) |
| `TELEGRAM_CHAT_ID` | *(vazio)* | Chat que recebe as mensagens (obrigatório se o Telegram estiver ligado) |

### Gateway (`cmd/gateway`)

| Variável | Padrão | Descrição |
|---|---|---|
| `JWT_SECRET` | *(obrigatória)* | O mesmo segredo da API |
| `GATEWAY_PORT` | `8080` | Porta pública do gateway |
| `UPSTREAM_URL` | `http://127.0.0.1:8081` | Endereço da API |

### Valores fixos no código

| Regra | Valor |
|---|---|
| Viagens por usuário | 20 |
| Duração máxima de uma viagem | 30 dias |
| Horizonte da previsão | hoje + 15 dias |
| Workers de atualização | 3 |
| Fila de notificações | 64 mensagens |
| Login e cadastro (gateway) | 5 tentativas por minuto, por IP |
| Demais rotas (gateway) | 10 requisições por segundo, rajada de 30 |
| Corpo máximo da requisição | 1 MiB |

---

## 🚀 Como executar

### Com Docker Compose

Requisitos: Docker com o plugin Compose.

```bash
cp .env.example .env        # preencha pelo menos JWT_SECRET
docker compose up -d --build
docker compose ps           # api e gateway devem ficar "healthy"
docker compose logs -f gateway api
```

Gere o segredo com:

```bash
openssl rand -base64 48
```

Em seguida acesse **http://localhost:8080**.

Como funciona:

- só o gateway publica porta (`8080`); a API fica na rede interna do Compose;
- o SQLite fica no volume `tripweather-data`;
- limites de memória: 256 MB para a API e 128 MB para o gateway;
- containers com sistema de arquivos somente leitura, sem capabilities e sem escalada de privilégio;
- `HOST` e `PORT` do `.env` são sobrescritos pelo Compose para o ambiente do container.

Para parar:

```bash
docker compose down        # mantém o banco
docker compose down -v     # APAGA o volume e o banco
```

### Localmente (sem Docker)

Requisitos: Go 1.26.

No `.env`, a API escuta em loopback e o gateway aponta para ela:

```dotenv
HOST=127.0.0.1
PORT=8081
GATEWAY_PORT=8080
UPSTREAM_URL=http://127.0.0.1:8081
```

Cada processo em um terminal (o subshell carrega o `.env` só para aquele comando):

```bash
(set -a; source .env; set +a; go run ./cmd/tripweather)
```

```bash
(set -a; source .env; set +a; go run ./cmd/gateway)
```

Verifique:

```bash
curl -s localhost:8080/api/health
```

Resposta esperada:

```json
{"status":"UP"}
```

> Também é possível acessar a API diretamente (`http://127.0.0.1:8081`), mas sem rate limit nem política do gateway. Use o gateway como porta de entrada.

---

## 🖥️ Como usar

### Pela página web

1. Abra `http://localhost:8080` (você será levado ao login).
2. Crie uma conta; você já entra logado.
3. Em **Nova viagem**, informe destino, ida, volta e horário de saída.
4. Para ver previsão, as datas precisam estar nos próximos 16 dias. Depois disso o card passa a mostrar os dias sozinho, quando o horizonte alcança a viagem.
5. **Excluir** remove a viagem; **Sair** encerra a sessão.

### Pela API

```bash
# criar conta
curl -s -X POST localhost:8080/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"ana@teste.com","password":"senha-forte-1"}'

# entrar e guardar o token
TOKEN=$(curl -s -X POST localhost:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ana@teste.com","password":"senha-forte-1"}' | jq -r .token)

# criar uma viagem (use datas futuras)
curl -s -X POST localhost:8080/api/trips \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"destination":"Angra dos Reis, RJ","startDate":"2026-12-20","endDate":"2026-12-22","departureTime":"22:00"}' | jq

# listar e excluir
curl -s localhost:8080/api/trips -H "Authorization: Bearer $TOKEN" | jq
curl -s -X DELETE localhost:8080/api/trips/1 -H "Authorization: Bearer $TOKEN"
```

Exemplo de resposta de uma viagem:

```json
{
  "id": 1,
  "destination": "Angra dos Reis, RJ",
  "city": "Angra dos Reis",
  "state": "Rio de Janeiro",
  "country": "Brasil",
  "startDate": "2026-12-20",
  "endDate": "2026-12-22",
  "departureTime": "22:00",
  "forecastStatus": "AVAILABLE",
  "forecasts": [
    {
      "date": "2026-12-20",
      "weatherCode": 80,
      "tempMax": 23.8,
      "tempMin": 20.9,
      "precipProbMax": 92,
      "precipSum": 20.4,
      "windSpeedMax": 8.3,
      "windGustsMax": 25.9
    }
  ]
}
```

### Como admin

Defina `ADMIN_EMAIL` e `ADMIN_PASSWORD` no `.env`. O admin é criado na primeira inicialização (e **não é alterado** nas seguintes). Para apagar todas as viagens de um usuário:

```bash
ADMIN=$(curl -s -X POST localhost:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}" | jq -r .token)

curl -s -X DELETE localhost:8080/api/admin/users/2/trips -H "Authorization: Bearer $ADMIN"
```

Resposta:

```json
{"deleted":3}
```

A operação é idempotente e fica registrada no log com o admin e o usuário afetado.

---

## 🔗 Referência da API

Todas as respostas de erro têm o formato `{"error":"mensagem"}`.

| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/health` | público | Estado da API |
| `POST` | `/api/auth/register` | público | Cria conta `USER`. Corpo: `email`, `password` (8 a 72 caracteres) |
| `POST` | `/api/auth/login` | público | Devolve `{"token":"...","tokenType":"Bearer"}` |
| `POST` | `/api/trips` | Bearer | Cria viagem. Corpo: `destination`, `startDate`, `endDate`, `departureTime` |
| `GET` | `/api/trips` | Bearer | Lista as viagens do usuário |
| `DELETE` | `/api/trips/{id}` | Bearer | Exclui uma viagem do usuário |
| `DELETE` | `/api/admin/users/{id}/trips` | Bearer `ADMIN` | Exclui todas as viagens de um usuário |

Formato dos campos: datas `YYYY-MM-DD`, horário `HH:MM`.

Códigos de status:

| Código | Quando |
|---|---|
| `200`, `201`, `204` | Sucesso |
| `400` | Corpo ou campos inválidos (destino, datas, horário, e-mail, senha) |
| `401` | Token ausente, inválido ou expirado; credenciais erradas no login |
| `403` | Papel insuficiente |
| `404` | Viagem inexistente **ou de outro usuário** |
| `409` | E-mail já cadastrado ou limite de viagens atingido |
| `422` | Destino não encontrado |
| `429` | Rate limit do gateway (com `Retry-After`) |
| `502` | Provedor de previsão ou API indisponível |

### Páginas

| Rota | Descrição |
|---|---|
| `GET /login` | Login e cadastro |
| `POST /login`, `POST /register`, `POST /logout` | Formulários de sessão |
| `GET /` | Lista de viagens (exige sessão) |
| `POST /trips`, `POST /trips/{id}/delete` | Criar e excluir viagens |
| `GET /static/*` | CSS e favicon |

As páginas usam o **cookie de sessão** `tw_session`; a API JSON usa **somente o Bearer**. Um não vale para o outro.

---

## 🌦️ Previsão e notificações

### Status da previsão

| Status | Significado |
|---|---|
| `AVAILABLE` | Todos os dias da viagem têm previsão |
| `PARTIAL` | Só parte do período está dentro do horizonte |
| `UNAVAILABLE` | A viagem ainda está além do horizonte (ou o provedor falhou) |

O horizonte do Open-Meteo é de cerca de 16 dias. Se a busca da previsão falhar na criação, a viagem é salva como `UNAVAILABLE` e o scheduler tenta de novo no próximo ciclo. Já uma falha de geocoding impede o cadastro, porque sem coordenadas não há o que salvar.

### Quando o Telegram avisa

- ao cadastrar uma viagem;
- quando a atualização automática traz uma **mudança relevante**: primeira previsão disponível, dia novo dentro do horizonte, probabilidade de chuva variando 30 pontos ou mais, temperatura máxima 4 °C ou mais, ou rajadas de vento 20 km/h ou mais.

Variações pequenas atualizam o banco, mas **não** geram mensagem. Se uma atualização falhar, a previsão guardada permanece intacta.

### Configurando o bot

1. Crie o bot com o `@BotFather` e guarde o token.
2. Envie qualquer mensagem (por exemplo `/start`) ao bot.
3. Descubra o chat:

```bash
curl -s "https://api.telegram.org/bot$TELEGRAM_BOT_TOKEN/getUpdates" | jq '.result[0].message.chat.id'
```

4. No `.env`:

```dotenv
TELEGRAM_ENABLED=true
TELEGRAM_BOT_TOKEN=...
TELEGRAM_CHAT_ID=...
```

As mensagens vão para **um único chat** (o do dono do sistema), não para cada usuário. O token nunca aparece nos logs: os erros de rede têm a URL removida antes de serem registrados.

---

## 🔐 Segurança

**Autenticação**
- Senhas com bcrypt (limite de 72 bytes validado).
- JWT HS256 com algoritmo fixo no parser, expiração obrigatória, emissor e papel validados.
- Login devolve o mesmo erro para e-mail inexistente e senha errada, com tempo de resposta equivalente.
- O cadastro público sempre cria `USER`; o papel nunca vem da requisição.
- O admin é criado só a partir de variáveis de ambiente, e a inicialização não sobrescreve um usuário existente.

**Isolamento de dados**
- Toda consulta de viagens é filtrada pelo dono; viagens alheias respondem `404`, sem revelar que existem.

**Gateway**
- Política por prefixo com **negação por padrão**: público só `health`, `login` e `register`; `/api/admin` exige `ADMIN`; o restante de `/api` exige token; qualquer outra rota é `404` e nem chega à API.
- Cabeçalhos `X-User-Id` e `X-User-Role` enviados pelo cliente são descartados e recriados a partir do token.
- Caminhos com codificação não canônica (`%2F`, `%41`...) são recusados, evitando divergência entre o que o gateway autoriza e o que a API roteia.
- Rate limit por IP em memória (IPv6 agrupado por /64).
- Proteção CSRF para requisições não seguras vindas de outro site (`http.CrossOriginProtection`).
- Timeouts de conexão e de resposta, e erro `502` sem expor o endereço da API.

**Páginas**
- Cookie `HttpOnly`, `SameSite=Lax` e `Secure` quando `COOKIE_SECURE=true`.
- CSP restritiva sem JavaScript inline, `X-Frame-Options: DENY`, `nosniff` e `Referrer-Policy`.
- `html/template` escapa todo conteúdo (testado contra XSS no destino).
- Páginas autenticadas com `Cache-Control: no-store`.
- Sem listagem de diretório em `/static`.

**Operação**
- Segredos apenas por variável de ambiente; `.env` fora do Git e fora da imagem.
- Logs registram o padrão da rota, nunca a URL crua, o corpo ou cabeçalhos.
- Imagens distroless com usuário não root, sistema de arquivos somente leitura e sem capabilities.
- Limite de corpo de 1 MiB e timeouts de leitura e escrita nos servidores.

---

## 🧪 Testes

```bash
gofmt -l cmd internal web     # não deve listar nada
go vet ./...
go test ./... -race
```

Os testes não usam a rede: Open-Meteo e Telegram são simulados com `httptest`, e o SQLite roda em arquivo temporário.

| Camada | O que cobre |
|---|---|
| `model` | Status da previsão, detecção de mudança e mudança relevante |
| `config` | Padrões, valores inválidos e combinações obrigatórias |
| `repository` | Migrations idempotentes, isolamento por usuário, exclusão em cascata |
| `auth` | Tokens forjados (`alg: none`, algoritmo trocado), expirados e sem `exp` |
| `service` | Regras de viagem, horizonte, limite, atualização com falhas e concorrência limitada |
| `client` | Respostas do Open-Meteo e do Telegram, erros e vazamento do token |
| `scheduler` | Execução repetida, cancelamento e recuperação de panic |
| `handler` | Fluxo completo da API e das páginas, validações e rotas de admin |
| `gateway` | Política de rotas, propagação de identidade, rate limit e falha da API |

---

## 🧠 Decisões de projeto

- **Interfaces no consumidor.** O `service` declara o que precisa (`WeatherProvider`, `TripStore`...); `client` e `repository` apenas implementam. Isso evita ciclos de import e facilita os testes.
- **SQLite em Go puro.** Compila com `CGO_ENABLED=0` e gera imagem mínima. Usa WAL, `busy_timeout` e uma única conexão, o que combina com uma VM pequena.
- **Migrations próprias.** Arquivos `.sql` embutidos, aplicados em ordem e registrados em `schema_migrations`. Só avançam; para mudar o schema, crie uma nova migration.
- **A criação de viagem não depende da previsão.** Se o provedor estiver fora do ar, a viagem é salva e o scheduler completa depois.
- **Notificação nunca bloqueia.** Um canal com buffer alimenta uma goroutine própria; se a fila encher, a mensagem é descartada e registrada.
- **Atualização com concorrência limitada.** Três workers respeitam o rate limit do provedor e poupam memória.
- **API e gateway como binários separados.** O gateway concentra autorização e rate limit; a API segue com sua própria validação (defesa em profundidade).
- **JWT sem estado.** Sem Redis nem lista de revogação; a expiração curta limita a janela de um token vazado.

---

## ⚠️ Limitações conhecidas

- O JWT não é revogável: rebaixar ou apagar um usuário só passa a valer quando o token expira (`JWT_TTL`).
- O rate limit fica em memória: zera ao reiniciar e não é compartilhado entre instâncias.
- As notificações vão para um único chat do Telegram.
- Não há retry nem fila persistente para o Telegram.
- Mudanças lentas, cada uma abaixo do limite relevante, nunca notificam, porque a comparação é com o último valor guardado.
- O geocoding usa só o nome da cidade (o texto depois da vírgula é ignorado) e o primeiro resultado.
- A regra de data usa UTC: no Brasil, à noite, "hoje" para o serviço já pode ser "amanhã".
- A exclusão pela página não pede confirmação (a CSP bloqueia JavaScript inline).
- O limite de requisições nas páginas responde com JSON, não com uma página amigável.
- Apenas uma instância da API pode usar o mesmo arquivo SQLite.

---

## 🛠️ Solução de problemas

| Sintoma | Causa provável |
|---|---|
| `502 upstream unavailable` | O `UPSTREAM_URL` do gateway não aponta para a porta real da API, ou a API não está de pé |
| Erro de `JWT_SECRET` ao iniciar | O `.env` não foi carregado naquele terminal, ou o segredo tem menos de 32 caracteres |
| `401` em `/api/*` com o navegador logado | A API aceita só `Authorization: Bearer`; o cookie vale apenas para as páginas |
| `429` no login | Limite de 5 tentativas por minuto por IP; aguarde ou reinicie o gateway |
| Mudei o `.env` e nada mudou | Reinicie o processo; no Docker, `docker compose up -d` recria o container |
| `permission denied` no banco, no Docker | Diretório de dados com dono diferente de UID 65532 (use o volume nomeado do Compose) |
| `getUpdates` devolve `null` | Nenhuma mensagem foi enviada ao bot ainda; mande `/start` e repita |
| `database is locked` | Mais de um processo usando o mesmo arquivo SQLite |
| Notificação não chega | `TELEGRAM_ENABLED=true`? Token e chat corretos? A mudança precisa ser relevante |

---

## 🗺️ Próximos passos

- Deploy em uma VM na nuvem, com HTTPS na frente do gateway
- Pipeline de CI para testes e publicação das imagens
- Opção de fechar o cadastro público
- Confirmação ao excluir viagens e página amigável para o rate limit
- Área do admin na interface
- Notificações por usuário
- Revogação de tokens
- Seleção de destino mais precisa (cidades homônimas)

---

## 📝 Convenções

- Mensagens de commit em inglês, no padrão Conventional Commits (`feat(scope): ...`, `fix`, `test`, `docs`, `chore`...), com corpo em tópicos.
- Código formatado com `gofmt`; `go vet` e `go test -race` devem passar antes de cada commit.

---

## 👨‍💻 Autor

Desenvolvido por **Scarlxrd**.

GitHub: https://github.com/Sc4rlxrd

Projeto pessoal para estudo e prática de Go: APIs REST, concorrência, autenticação, SQLite, templates, Docker e arquitetura em camadas.

---

## 📄 Licença

Projeto desenvolvido para fins pessoais e educacionais.