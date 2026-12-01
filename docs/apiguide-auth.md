# API Guide — Autenticação

Base URL: `http://localhost:3001` (docker compose) · `http://localhost:3000` (`go run`)

## `POST /auth/login`

**Headers:** `Content-Type: application/json`

**Body**

| Campo | Tipo | Obrigatório |
|---|---|---|
| `Email` | string | sim |
| `Password` | string | sim |

```json
{ "Email": "nathaly@email.com", "Password": "<>" }
```

**Resposta `200`**

```json
{
  "Token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "ExpiresAt": "2026-10-17T20:18:14Z",
  "User": {
    "Id": 1,
    "Name": "Nathaly Kaubatz",
    "PhoneNumber": null,
    "Email": "nathaly@email.com",
    "AccessLevel": "ADMIN",
    "CreatedAt": "2026-10-17T19:39:10Z"
  }
}
```

**Erros** (corpo é uma string JSON)

| Status | Corpo | Quando |
|---|---|---|
| `400` | `"Email e Password são obrigatórios"` | campo vazio |
| `400` | `"Corpo inválido: ..."` | JSON malformado |
| `401` | `"Email ou senha inválidos"` | credenciais erradas |

## Token

- JWT HS256, válido por **30 minutos**. Use `ExpiresAt` para saber quando expira; não há refresh: ao expirar, faça login de novo.
- Payload (claims):

| Claim | Conteúdo |
|---|---|
| `sub` | id do usuário (string) |
| `email` | e-mail do usuário |
| `nivel` | nível de acesso, ex.: `ADMIN` |
| `iss` | `gdoc-api` |
| `iat` / `exp` | emissão / expiração (Unix) |

- Envio nas requisições: `Authorization: Bearer <Token>`.

> Por enquanto **nenhuma rota exige o token**. Já envie o header em todas as chamadas, assim nada muda no front quando as rotas forem protegidas (passarão a responder `401` sem token válido).

## Usuários de teste

| Email | Senha | Nível |
|---|---|---|
| `nathaly@email.com` | `<>` | ADMIN |
  `pedro@email.com` | `<>` | ADMIN |
| 
