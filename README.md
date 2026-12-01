# gdoc-api

# instalar pacote orm

go get gorm.io/gorm

# instalar driver de conexão com o bd

go get gorm.io/driver/postgres

# documentação gorm

<https://gorm.io/docs/query.html>

# exemplo de collection da api

curl --location '<http://localhost:3000/document/type>' \
--header 'Content-Type: application/json' \
--data '{
    "Description": "ART",
    "Type": "IMOVEL",
    "IdUser": 1
}'

# instalar pacote jwt

go get github.com/golang-jwt/jwt

# rodar com docker compose

```bash
cp .env.example .env   # opcional; ajuste POSTGRES_PORT se a 5432 estiver ocupada
docker compose up -d --build
```

Sobe o Postgres e a API em <http://localhost:3000>. As migrations da pasta `migrations/` rodam automaticamente quando a API inicia (`ENABLE_MIGRATIONS=false` desliga).

# migrations

Scripts SQL versionados em `migrations/`, no formato do golang-migrate:

```text
000002_descricao.up.sql
000002_descricao.down.sql
```

Para alterar o banco, crie uma nova migration com o próximo número. Não edite migrations já aplicadas.

# documentação da api (swagger)

Com a API rodando, acesse:

- <http://localhost:3000/swagger> — Swagger UI
- <http://localhost:3000/openapi.yaml> — especificação OpenAPI 3

A especificação é escrita à mão em `api/openapi.yaml` e embutida no binário. Toda mudança de contrato (rota, payload, resposta) deve atualizar esse arquivo junto.

# alertas de prazo por e-mail

A API envia e-mails de aviso do prazo de entrega (`dt_entrega`) de cada documento ao usuário que o cadastrou: um lembrete em cada antecedência de `ALERT_DAYS_BEFORE` (padrão `30,7,1` dias) e um aviso quando o prazo vence. Cada aviso sai uma vez só (tabela `alerta_envio`); prazos vencidos há mais de 7 dias não geram aviso. A verificação roda quando a API sobe e depois a cada hora, no fuso `America/Sao_Paulo`.

O envio usa a [API de e-mail da Hostinger](https://api.mail.hostinger.com) (`POST /api/v1/mailboxes/{id}/send`). Sem `MAIL_TOKEN`, os alertas ficam desligados:

```dotenv
MAIL_TOKEN=...          # token da API de e-mail
MAIL_MAILBOX_ID=...     # id da caixa remetente (mailboxResourceId)
MAIL_DISPLAY_NAME="GDoc App"  # nome do remetente
ALERT_DAYS_BEFORE=30,7,1
```

# arquivos dos documentos

O PDF de cada documento é enviado em `POST /document/{id}/file` (multipart, campo `file`) e lido em `GET /document/{id}/file`. Os arquivos ficam em disco, na pasta `STORAGE_LOCAL_PATH` (padrão `./var/documents` com `go run`). No container a pasta é `/data/documentos`, montada no volume `documentos` (compose) ou `gdoc-documentos` (deploy na VPS), então sobrevivem à recriação do container. `docker compose down -v` apaga esse volume junto com o banco. Faça backup do volume junto com o banco.

```dotenv
STORAGE_LOCAL_PATH=./var/documents
MAX_UPLOAD_SIZE_MB=20   # também é o limite de corpo de qualquer requisição
```
