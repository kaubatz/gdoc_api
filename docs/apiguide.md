# API Guide

Base URL: `http://localhost:3001` (docker compose) · `http://localhost:3000` (`go run`)

## Endpoints

| Método | Rota | Descrição | Sucesso |
|---|---|---|---|
| `GET` | `/` | Health check | `200` texto |
| `GET` | `/swagger` | Swagger UI | `200` HTML |
| `GET` | `/openapi.yaml` | Contrato OpenAPI | `200` YAML |
| `POST` | `/auth/login` | Login, devolve token JWT | `200` + token |
| `POST` | `/user` | Cadastrar usuário | `201` + objeto |
| `GET` | `/user` | Listar usuários | `200` + array |
| `GET` | `/user/{id}` | Consultar usuário | `200` + objeto |
| `PUT` | `/user/{id}` | Atualizar usuário (objeto completo) | `200` + objeto |
| `DELETE` | `/user/{id}` | Excluir usuário | `204` |
| `POST` | `/company` | Cadastrar empresa | `201` + objeto |
| `GET` | `/company` | Listar empresas | `200` + array |
| `GET` | `/company/{id}` | Consultar empresa | `200` + objeto |
| `PUT` | `/company/{id}` | Atualizar empresa (objeto completo) | `200` + objeto |
| `DELETE` | `/company/{id}` | Excluir empresa | `204` |
| `POST` | `/building` | Cadastrar imóvel | `201` + objeto |
| `GET` | `/building` | Listar imóveis | `200` + array |
| `GET` | `/building/{id}` | Consultar imóvel | `200` + objeto |
| `PUT` | `/building/{id}` | Atualizar imóvel (objeto completo) | `200` + objeto |
| `DELETE` | `/building/{id}` | Excluir imóvel | `204` |
| `POST` | `/document/type` | Cadastrar tipo de documento | `201` + objeto |
| `GET` | `/document/type` | Listar tipos de documento | `200` + array |
| `GET` | `/document/type/{id}` | Consultar tipo de documento | `200` + objeto |
| `PUT` | `/document/type/{id}` | Atualizar tipo de documento (objeto completo) | `200` + objeto |
| `DELETE` | `/document/type/{id}` | Excluir tipo de documento | `204` |
| `POST` | `/document` | Cadastrar documento | `201` + objeto |
| `GET` | `/document` | Listar documentos | `200` + array |
| `GET` | `/document/{id}` | Consultar documento | `200` + objeto |
| `PUT` | `/document/{id}` | Atualizar documento (objeto completo) | `200` + objeto |
| `DELETE` | `/document/{id}` | Excluir documento (e o PDF) | `204` |
| `POST` | `/document/{id}/file` | Enviar/substituir o PDF (multipart, campo `file`) | `200` + objeto |
| `GET` | `/document/{id}/file` | Ver o PDF (`?download=true` baixa) | `200` PDF |

**Convenções**
- JSON com campos em PascalCase. Datas no formato `AAAA-MM-DD`; `CreatedAt` em ISO 8601 UTC.
- `Id` e `CreatedAt` são gerados pelo servidor e ignorados no corpo.
- O `PUT` substitui o registro inteiro: campo omitido vira vazio/`null`.
- Erro: string JSON com a mensagem, ex.: `"CNPJ inválido"`.

| Status | Quando |
|---|---|
| `400` | campo inválido/obrigatório, JSON ou id inválido |
| `401` | e-mail ou senha inválidos |
| `404` | registro não encontrado |
| `409` | duplicado, ou exclusão de registro com vínculos |
| `413` | arquivo maior que o limite (padrão 20 MB) |
| `422` | id relacionado (`IdUser`, `IdCompany`...) não existe |
| `500` | erro interno |

---

## `/auth/login`

| Campo | Tipo | Obrigatório |
|---|---|---|
| `Email` | string | sim |
| `Password` | string | sim |

Corpo:

```json
{ "Email": "nathaly@email.com", "Password": "admin123" }
```

Resposta:

```json
{ "Token": "eyJhbGciOiJIUzI1NiIs...", "ExpiresAt": "2026-10-17T20:18:14Z", "User": { "Id": 1, "Name": "Nathaly Kaubatz", "PhoneNumber": null, "Email": "nathaly@email.com", "AccessLevel": "ADMIN", "CreatedAt": "2026-10-17T19:39:10Z" } }
```

- Token JWT (HS256) com validade de 30 min (`AUTH_TOKEN_TTL_MINUTES`). Claims: `sub` (id do usuário), `email`, `nivel`, `iss`, `iat`, `exp`.
- Erro `401` `"Email ou senha inválidos"`, sem indicar qual dos dois está errado.
- Os demais endpoints ainda **não** exigem o token.

Usuários iniciais (migration `000002`): `nathaly@email.com` e `pedro@email.com`, senha `<>`.

## `/user`

| Campo | Tipo | Obrigatório | Regras |
|---|---|---|---|
| `Name` | string | sim | |
| `Email` | string | sim | e-mail válido, único (salvo em minúsculas) |
| `Password` | string | no `POST` | até 72 bytes; só entrada, nunca retornado. No `PUT`, vazio mantém a senha atual |
| `AccessLevel` | string | sim | ex.: `ADMIN` |
| `PhoneNumber` | string \| null | não | |

Corpo:

```json
{ "Name": "Ana", "Email": "ana@exemplo.com", "Password": "segredo123", "AccessLevel": "ADMIN", "PhoneNumber": null }
```

Resposta:

```json
{ "Id": 1, "Name": "Ana", "PhoneNumber": null, "Email": "ana@exemplo.com", "AccessLevel": "ADMIN", "CreatedAt": "2026-10-17T19:22:06.2Z" }
```

## `/company`

| Campo | Tipo | Obrigatório | Regras |
|---|---|---|---|
| `CNPJ` | string | sim | aceita máscara; salvo só com dígitos; dígitos verificadores validados |
| `LegalName` | string | sim | razão social |
| `Address` | string | sim | |
| `Number` | string \| null | não | |
| `Complement` | string \| null | não | |
| `Neighborhood` | string \| null | não | |
| `City` | string | sim | |
| `State` | string | sim | UF, ex.: `SP` |
| `PhoneNumber` | string \| null | não | |
| `IdUser` | number | sim | usuário existente |

Corpo:

```json
{ "CNPJ": "12.345.678/0001-95", "LegalName": "Empresa Exemplo Ltda.", "Address": "Rua das Obras", "Number": "100", "Complement": null, "Neighborhood": "Centro", "City": "Franca", "State": "SP", "PhoneNumber": "1633334444", "IdUser": 1 }
```

Resposta:

```json
{ "Id": 1, "CNPJ": "12345678000195", "LegalName": "Empresa Exemplo Ltda.", "Address": "Rua das Obras", "Number": "100", "Complement": null, "Neighborhood": "Centro", "City": "Franca", "State": "SP", "PhoneNumber": "1633334444", "IdUser": 1, "CreatedAt": "2026-10-17T19:22:06.41Z" }
```

## `/building` (imóvel)

| Campo | Tipo | Obrigatório | Regras |
|---|---|---|---|
| `Description` | string | sim | |
| `Address` | string | sim | |
| `Number` | string | sim | |
| `Complement` | string \| null | não | |
| `Neighborhood` | string | sim | |
| `City` | string | sim | |
| `State` | string | sim | UF |
| `ZipCode` | string \| null | não | CEP; aceita máscara; 8 dígitos |
| `IdCompany` | number | sim | empresa existente |
| `IdUser` | number | sim | usuário existente |

Corpo:

```json
{ "Description": "Obra residencial", "Address": "Rua das Flores", "Number": "250", "Complement": "Lote 2", "Neighborhood": "Jardim", "City": "Franca", "State": "SP", "ZipCode": "14400-000", "IdCompany": 1, "IdUser": 1 }
```

Resposta:

```json
{ "Id": 1, "Description": "Obra residencial", "Address": "Rua das Flores", "Number": "250", "Complement": "Lote 2", "Neighborhood": "Jardim", "City": "Franca", "State": "SP", "ZipCode": "14400000", "IdUser": 1, "CreatedAt": "2026-10-17T19:22:06.44Z", "IdCompany": 1 }
```

## `/document/type`

| Campo | Tipo | Obrigatório | Regras |
|---|---|---|---|
| `Description` | string | sim | única |
| `Type` | string | sim | `EMPRESA` \| `IMOVEL` |
| `IdUser` | number | sim | usuário existente |

Corpo:

```json
{ "Description": "Alvará de Funcionamento", "Type": "EMPRESA", "IdUser": 1 }
```

Resposta:

```json
{ "Id": 1, "Description": "Alvará de Funcionamento", "Type": "EMPRESA", "IdUser": 1, "CreatedAt": "2026-10-17T19:22:06.46Z" }
```

## `/document`

O `POST` e o `PUT` recebem JSON **ou** `multipart/form-data` com os mesmos campos e o PDF opcional no campo `file`. No multipart, campo vazio ou `"null"` vira `null`, e datas vão como `AAAA-MM-DD`. Sem `file`, o arquivo atual é mantido; um `file` recusado no `POST` desfaz o cadastro. A resposta traz `HasFile` (`true` se já tem PDF). O PDF também pode ser enviado sozinho em `POST /document/{id}/file` (abaixo).

`DeliveryDate` é o prazo de entrega. O usuário dono do documento (`IdUser`) recebe e-mails de aviso antes do prazo (padrão: 30, 7 e 1 dia antes) e quando ele vence, se o envio de e-mail estiver configurado no servidor.

| Campo | Tipo | Obrigatório | Regras |
|---|---|---|---|
| `Description` | string | sim | |
| `IdCompany` | number \| null | um dos dois | informe **exatamente um** entre `IdCompany` e `IdBuilding` |
| `IdBuilding` | number \| null | um dos dois | |
| `IdDocumentType` | number | sim | `Type` do tipo deve ser `EMPRESA` com `IdCompany`, `IMOVEL` com `IdBuilding` |
| `DeliveryDate` | string \| null | não | `AAAA-MM-DD` (prazo de entrega; base dos alertas por e-mail) |
| `RenewalDate` | string \| null | não | `AAAA-MM-DD` (data de renovação) |
| `IdUser` | number | sim | usuário existente; recebe os alertas |

Corpo do `POST` e do `PUT`:

```json
{ "Description": "Alvará — sede", "IdCompany": 1, "IdBuilding": null, "IdDocumentType": 1, "DeliveryDate": "2026-10-01", "RenewalDate": null, "IdUser": 1 }
```

Resposta:

```json
{ "Id": 1, "Description": "Alvará — sede", "IdBuilding": null, "IdCompany": 1, "IdDocumentType": 1, "DeliveryDate": "2026-10-01", "RenewalDate": null, "IdUser": 1, "CreatedAt": "2026-10-18T10:25:35Z" }
```

### Arquivo do documento

Envio (só PDF, conferido pelo conteúdo; limite padrão 20 MB). Um novo envio substitui o anterior. Responde `200` com o documento (`HasFile: true`):

```bash
curl -X POST http://localhost:3001/document/1/file -F file=@alvara.pdf
```

Visualização: `GET /document/1/file` devolve `application/pdf` com `Content-Disposition: inline` (abre no `<iframe>`/aba); `?download=true` usa `attachment`. Sem arquivo: `404 "Documento sem arquivo"`. Excluir o documento apaga o PDF.
