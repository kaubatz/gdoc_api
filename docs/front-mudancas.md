# gdoc-api — mudanças para o front (documentos e alertas)

## O que quebra

Documentos não têm mais arquivo PDF: o `POST /document` passa a receber **JSON**, e as rotas de arquivo saem. O prazo de entrega (`DeliveryDate`) passa a disparar alertas por e-mail no servidor, sem rota nova para o front.

| Mudança | Antes | Agora |
| --- | --- | --- |
| `POST /document` | `multipart/form-data` com o PDF no campo `file` | `application/json`, igual ao `PUT` |
| Arquivo do documento | `POST`/`GET /document/{id}/file` | removido |
| Campos `FilePath` e `FileLink` | na resposta do documento | removidos |
| Status `413`, `415` e `503` | upload grande, não-PDF, Drive desligado | não existem mais |
| `DeliveryDate` | data de entrega | prazo de entrega, base dos alertas por e-mail |

Os demais recursos (`/user`, `/company`, `/building`, `/document/type`, `/auth/login`) não mudaram.

## Documentos: contrato novo

`POST /document` e `PUT /document/{id}` recebem o mesmo corpo JSON. O `PUT` substitui o registro inteiro: campo omitido vira `null`.

| Campo | Tipo | Obrigatório | Regras |
| --- | --- | --- | --- |
| `Description` | string | sim | |
| `IdCompany` | number \| null | um dos dois | informe **exatamente um** entre `IdCompany` e `IdBuilding` |
| `IdBuilding` | number \| null | um dos dois | |
| `IdDocumentType` | number | sim | `Type` do tipo deve ser `EMPRESA` com `IdCompany` e `IMOVEL` com `IdBuilding` |
| `DeliveryDate` | string \| null | não | `AAAA-MM-DD`; prazo de entrega, base dos alertas |
| `RenewalDate` | string \| null | não | `AAAA-MM-DD`; data de renovação, sem alerta |
| `IdUser` | number | sim | usuário existente; é quem recebe os alertas |

Requisição:

```js
await fetch(`${API_URL}/document`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    Description: "Alvará — sede",
    IdCompany: 1,
    IdBuilding: null,
    IdDocumentType: 1,
    DeliveryDate: "2026-12-15",
    RenewalDate: null,
    IdUser: 1,
  }),
});
```

Resposta `201` (no `PUT`, `200`):

```json
{ "Id": 1, "Description": "Alvará — sede", "IdBuilding": null, "IdCompany": 1, "IdDocumentType": 1, "DeliveryDate": "2026-12-15", "RenewalDate": null, "IdUser": 1, "CreatedAt": "2026-11-25T10:25:35Z" }
```

| Status | Quando |
| --- | --- |
| `400` | campo obrigatório ausente, data fora de `AAAA-MM-DD`, empresa e imóvel juntos ou nenhum, tipo não combina com o alvo |
| `404` | documento não existe (`PUT`, `GET`, `DELETE`) |
| `422` | `IdUser`, `IdCompany` ou `IdBuilding` não existe |

O corpo de erro continua sendo uma string JSON com a mensagem, por exemplo `"Informe IdCompany ou IdBuilding (somente um)"`.

## Rotas, campos e status removidos

Tudo que se referia ao PDF deixou de existir. Chamadas antigas recebem `404` (rotas) ou são ignoradas (campos).

| Item | O que fazer no front |
| --- | --- |
| `POST /document/{id}/file` | remover o envio ou a troca do PDF |
| `GET /document/{id}/file` e `?download=true` | remover a visualização (`<iframe>`, nova aba) e o botão de download |
| `FilePath`, `FileLink` | remover de tipos, tabelas e telas de detalhe |
| Campo `file` e `FormData` no cadastro | trocar por JSON |
| `413` (arquivo grande), `415` (não é PDF), `503` (Drive desligado) | remover o tratamento desses erros |

Os PDFs já enviados continuam no Google Drive da conta dona, mas a API não tem mais o vínculo com eles.

## Alertas de prazo por e-mail

O servidor envia os alertas sozinho; o front não chama nenhuma rota para isso. O que o front controla é o dado que gera o alerta: `DeliveryDate` e `IdUser`.

- **Quem recebe:** o e-mail do usuário em `IdUser`.
- **Quando:** lembretes 30, 7 e 1 dia antes do `DeliveryDate` (configurável no servidor), e um aviso quando o prazo vence. Cada aviso sai uma vez só.
- **Documento cadastrado perto do prazo:** recebe só o lembrete mais próximo. Exemplo: prazo em 5 dias gera só o de 7 dias.
- **Prazo alterado:** os lembretes recomeçam para a nova data.
- **Prazo vencido há mais de 7 dias:** não gera aviso.
- **Sem `DeliveryDate`:** o documento não recebe alerta.
- **Horário:** a verificação roda a cada hora; "hoje" é a data de Brasília.

Não existe rota para listar os alertas enviados nem para mudar a antecedência pelo front. As rotas `/configuracoes/alertas` e `/alertas` da spec ficaram para depois.

## Checklist de ajustes no front

- [ ] Trocar o cadastro de documento de `FormData` para `fetch` com JSON e `Content-Type: application/json`.
- [ ] Tirar o campo de upload de PDF do formulário.
- [ ] Tirar a visualização e o download do PDF da tela de detalhe e da listagem.
- [ ] Remover `FilePath` e `FileLink` dos tipos e das telas.
- [ ] Remover o tratamento dos status `413`, `415` e `503`.
- [ ] Renomear o rótulo de `DeliveryDate` para "Prazo de entrega" e explicar, perto do campo, que o responsável recebe aviso por e-mail.
- [ ] Deixar claro que o usuário em `IdUser` é quem recebe os alertas.

O contrato completo está em `/swagger` e `/openapi.yaml` da API, e em `docs/apiguide.md` no repositório.
