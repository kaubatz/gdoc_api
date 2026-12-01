# API Guide — Documentos com arquivo (Google Drive)

Base URL: `http://localhost:3001` (docker compose) · `http://localhost:3000` (`go run`)

## O que mudou

| Antes | Agora |
|---|---|
| `POST /document` em JSON, sem arquivo | `POST /document` em `multipart/form-data`, com o PDF obrigatório no campo `file` |
| — | Resposta traz `FilePath` (id no Drive) e `FileLink` (link do Drive) |
| `FilePath` podia ser enviado | `FilePath` e `FileLink` são somente leitura (ignorados no corpo) |

`PUT /document/{id}` continua em JSON e **não** altera o arquivo.

## Endpoints

| Método | Rota | Corpo | Sucesso |
|---|---|---|---|
| `POST` | `/document` | multipart: campos + `file` | `201` + documento |
| `POST` | `/document/{id}/file` | multipart: `file` | `200` + documento |
| `GET` | `/document/{id}/file` | — | `200` PDF |

---

## `POST /document`: cadastrar documento com o PDF

**Body** (`multipart/form-data`)

| Campo | Tipo | Obrigatório | Regras |
|---|---|---|---|
| `Description` | texto | sim | |
| `IdCompany` | número | um dos dois | informe **exatamente um** entre `IdCompany` e `IdBuilding` |
| `IdBuilding` | número | um dos dois | |
| `IdDocumentType` | número | sim | `Type` do tipo: `EMPRESA` com `IdCompany`, `IMOVEL` com `IdBuilding` |
| `IdUser` | número | sim | usuário existente |
| `DeliveryDate` | texto | não | `AAAA-MM-DD` |
| `RenewalDate` | texto | não | `AAAA-MM-DD` |
| `file` | arquivo | sim | PDF, até 20 MB |

```js
const form = new FormData();
form.append("Description", "Alvará de Funcionamento");
form.append("IdCompany", "1");
form.append("IdDocumentType", "1");
form.append("IdUser", "1");
form.append("DeliveryDate", "2026-10-01");
form.append("file", input.files[0]);

const res = await fetch(`${API_URL}/document`, { method: "POST", body: form });
// não defina Content-Type: o navegador monta o boundary do multipart
```

**Resposta `201`**

```json
{
  "Id": 1,
  "Description": "Alvará de Funcionamento",
  "IdBuilding": null,
  "IdCompany": 1,
  "IdDocumentType": 1,
  "DeliveryDate": "2026-10-01",
  "RenewalDate": null,
  "FilePath": "1LOdrfH3ZM5JBvM0FopqlLXli6xQ-V3vq",
  "FileLink": "https://drive.google.com/file/d/1LOdrfH3ZM5JBvM0FopqlLXli6xQ-V3vq/view?usp=drivesdk",
  "IdUser": 1,
  "CreatedAt": "2026-10-18T10:25:35Z"
}
```

## `POST /document/{id}/file`: substituir o PDF

`multipart/form-data` com o novo PDF no campo `file`. Resposta `200`: o documento com o novo `FilePath` e `FileLink`. O arquivo anterior vai para a lixeira do Drive.

```js
const form = new FormData();
form.append("file", input.files[0]);
await fetch(`${API_URL}/document/${id}/file`, { method: "POST", body: form });
```

## `GET /document/{id}/file`: ver o PDF

Devolve o PDF (`Content-Type: application/pdf`), para abrir em `<iframe>` ou nova aba:

```html
<iframe src="http://localhost:3001/document/1/file"></iframe>
```

`?download=true` força o download.

> Use esta rota para exibir o arquivo. O `FileLink` só abre para a conta Google dona do Drive.

## Erros

Corpo é uma string JSON com a mensagem.

| Status | Corpo | Quando |
|---|---|---|
| `400` | `"Envie os dados como multipart/form-data, com o PDF no campo \"file\""` | corpo em JSON |
| `400` | `"Envie o arquivo PDF no campo \"file\""` | sem arquivo |
| `400` | `"Description é obrigatório"`, `"Informe IdCompany ou IdBuilding (somente um)"`, `"Tipo de documento não se aplica a imóvel"`, `"DeliveryDate inválido, use AAAA-MM-DD"`... | campo inválido |
| `404` | `"Registro não encontrado"` / `"Documento sem arquivo"` | documento inexistente / sem PDF |
| `413` | `"Arquivo maior que o limite de 20 MB"` | arquivo grande |
| `415` | `"Somente arquivos PDF são aceitos"` / `"O arquivo enviado não é um PDF válido"` | não é PDF |
| `422` | `"Registro relacionado não encontrado"` | `IdUser` inexistente |
| `503` | `"Armazenamento de arquivos não configurado"` | Drive não configurado na API |
