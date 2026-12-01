# Especificação Técnica --- API do Gerenciador de Documentos para Legalização de Obras

**Versão:** 1.0\
**Status:** Proposta técnica para implementação\
**Idioma:** Português\
**Base funcional:** apresentação do projeto, Documento de Requisitos e
DER fornecidos.

> **Como interpretar este documento**
>
> - **Requisito de origem:** funcionalidade explicitamente descrita
>     nos materiais fornecidos.
> - **Decisão proposta:** detalhamento técnico necessário para
>     implementar o sistema, mas não definido integralmente nos
>     materiais. Deve ser validado antes da implementação.
> - Esta especificação descreve a API e seus contratos. Não substitui
>     validação jurídica das exigências de legalização aplicáveis a cada
>     município ou tipo de obra.

------------------------------------------------------------------------

## 1. Visão geral

### 1.1 Objetivo

Disponibilizar uma API REST para centralizar o cadastro e o
gerenciamento de empresas, imóveis, tipos de documentos e documentos
relacionados à legalização de obras de engenharia civil. A API deve
permitir armazenar arquivos, controlar datas importantes, consultar
documentos em PDF, aplicar permissões por perfil e enviar alertas de
vencimento por e-mail.

### 1.2 Público-alvo

- Engenheiros e arquitetos;
- Empreiteiras;
- Responsáveis por obras;
- Usuários administrativos responsáveis pela organização e
    regularização documental.

### 1.3 Objetivos de negócio

- Centralizar os documentos em um repositório;
- Padronizar a organização dos arquivos;
- Controlar prazos de entrega, validade e renovação;
- Notificar responsáveis antes do vencimento;
- Reduzir o risco de atrasos e multas decorrentes de documentação
    vencida;
- Controlar o acesso e manter histórico de alterações.

### 1.4 Escopo funcional

1. Autenticação e gestão de usuários;
2. Perfis e permissões;
3. Cadastro e consulta de empresas;
4. Cadastro e consulta de imóveis;
5. Cadastro e consulta de tipos de documentos;
6. Cadastro, atualização, consulta e remoção lógica de documentos;
7. Upload, armazenamento e visualização de arquivos PDF;
8. Controle de datas e situação dos documentos;
9. Configuração de alertas por e-mail;
10. Processamento periódico de vencimentos;
11. Auditoria de alterações;
12. Documentação OpenAPI e testes automatizados.

### 1.5 Fora do escopo inicial

Salvo aprovação explícita, não fazem parte da primeira versão: -
Integração direta com órgãos públicos; - Assinatura digital ou
certificação jurídica dos documentos; - OCR ou extração automática de
conteúdo; - Aplicativo móvel nativo; - Fluxo formal de aprovação por
múltiplos responsáveis; - Consulta automática à legislação
municipal/estadual; - Multi-tenancy empresarial avançado com
faturamento.

------------------------------------------------------------------------

## 2. Requisitos de origem

### 2.1 Requisitos funcionais

  -----------------------------------------------------------------------
  ID                      Requisito               Prioridade
  ----------------------- ----------------------- -----------------------
  RF01                    Permitir cadastro de    Alta
                          empresas

  RF02                    Permitir cadastro de    Alta
                          imóveis

  RF03                    Permitir cadastro de    Alta
                          tipos de documentos

  RF04                    Permitir cadastro de    Alta
                          documentos

  RF05                    Permitir visualização e Alta
                          edição dos cadastros de
                          empresa, imóvel e
                          documento

  RF06                    Criar diretórios com    Média
                          nomes padronizados para
                          armazenamento de
                          arquivos

  RF07                    Enviar alertas de       Alta
                          vencimento via e-mail

  RF08                    Restringir visualizar,  Alta
                          incluir, editar e
                          excluir conforme perfil
                          de acesso

  RF09                    Centralizar documentos  Alta
                          em repositório único e  
                          organizado

  RF10                    Permitir visualização   Média
                          de documentos PDF

  RF11                    Armazenar e controlar   Alta
                          datas de cadastro,
                          regularização e
                          renovação

RF12                    Emitir alertas conforme Alta
                          periodicidade
                          configurada
  -----------------------------------------------------------------------

### 2.2 Requisitos não funcionais

  -----------------------------------------------------------------------
  ID                      Categoria               Critério
  ----------------------- ----------------------- -----------------------
  RNF01                   Segurança               Somente usuários
                                                  autorizados acessam
                                                  recursos, respeitando
                                                  permissões

  RNF02                   Desempenho              Suportar acessos
                                                  simultâneos sem
                                                  degradação
                                                  significativa

  RNF03                   Usabilidade             Contratos previsíveis,
                                                  mensagens claras e
                                                  documentação
                                                  consistente

  RNF04                   Compatibilidade         API consumível pelos
                                                  principais navegadores
                                                  e clientes HTTP

  RNF05                   Confiabilidade          Notificações
                                                  processadas de forma
                                                  confiável e no prazo
                                                  configurado

  RNF06                   Configurabilidade       Periodicidade dos
                                                  alertas configurável
                                                  sem alteração de código

  RNF07                   Auditoria               Registrar alterações
                                                  realizadas nos
                                                  cadastros

RNF08                   Integridade             Garantir consistência
                                                  dos dados e dos
                                                  relacionamentos
  -----------------------------------------------------------------------

### 2.3 Regras de negócio de origem

- **RN01:** todo documento legal relacionado à obra deve ser
    registrado e controlado no sistema.
- **RN02:** documentos com validade devem ter a data de vencimento
    registrada.
- **RN03:** o responsável deve ser notificado antes do vencimento.
- **RN04:** a nomenclatura dos diretórios deve ser padronizada.
- **RN05:** permissões de visualizar, incluir, editar e excluir devem
    respeitar o perfil.
- **RN06:** a regularização depende do cumprimento dos prazos
    documentais.

------------------------------------------------------------------------

## 3. Arquitetura proposta

### 3.1 Estilo

API REST versionada, JSON como formato padrão, autenticação por token e
armazenamento de arquivos separado do banco relacional.

### 3.2 Componentes lógicos

1. **API HTTP:** autenticação, validação, autorização e regras de
    negócio.
2. **Banco relacional:** usuários, empresas, imóveis, tipos, metadados
    de documentos, configurações e auditoria.
3. **Repositório de arquivos:** armazenamento privado dos PDFs e demais
    formatos explicitamente permitidos.
4. **Processador de alertas:** tarefa agendada que identifica
    documentos próximos do vencimento.
5. **Serviço de e-mail:** entrega de notificações.
6. **Documentação OpenAPI:** descrição dos endpoints e dos modelos.

### 3.3 Stack tecnológica

A stack não foi definida nos documentos de origem. A implementação pode
usar a tecnologia aprovada pelo projeto. **Sugestão, a validar:** Go
para a API, banco relacional compatível com o ambiente acadêmico,
armazenamento local no desenvolvimento e armazenamento de objetos em
produção. Não assumir uma tecnologia específica antes da decisão do
projeto.

### 3.4 Ambientes

- **Local:** configuração por variáveis de ambiente, banco de
    desenvolvimento e armazenamento local isolado.
- **Teste:** dados sintéticos, serviço de e-mail simulado e
    repositório de arquivos de teste.
- **Produção:** segredos externos ao código, TLS, banco persistente,
    armazenamento privado, monitoramento e backups.

### 3.5 Princípios

- Separação entre handlers/controllers, serviços, repositórios e
    integrações;
- Validação de entrada na fronteira HTTP;
- Autorização aplicada no servidor em todas as operações;
- Transações para alterações que envolvam múltiplas tabelas;
- Arquivos nunca expostos por caminho público previsível;
- Logs sem senhas, tokens ou conteúdo sensível;
- Operações de alerta idempotentes;
- Migrações de banco versionadas.

------------------------------------------------------------------------

## 4. Modelo de dados

O DER fornecido contém as entidades `usuario`, `empresa`, `imovel`,
`tipo_documento` e `documento`. A lista abaixo preserva os campos
visíveis no DER e indica complementos recomendados.

### 4.1 `usuario`

  -----------------------------------------------------------------------
  Campo                   Tipo proposto           Regras
  ----------------------- ----------------------- -----------------------
  `id`                    UUID ou BIGINT          PK

  `nome`                  VARCHAR(150)            Obrigatório

  `celular`               VARCHAR(30)             Opcional

  `email`                 VARCHAR(254)            Obrigatório, único e
                                                  normalizado

  `senha_hash`            VARCHAR(255)            Hash seguro; nunca
                                                  armazenar senha em
                                                  texto puro

  `nivel`                 VARCHAR(30) ou FK de    Obrigatório
                          perfil

  `dt_cadastro`           TIMESTAMP               Gerado pelo servidor

`ativo`                 BOOLEAN                 Complemento recomendado
  -----------------------------------------------------------------------

O DER chama o campo de senha de `senha`; a implementação deve armazenar
apenas o hash em `senha_hash` ou nome equivalente.

### 4.2 `empresa`

  -----------------------------------------------------------------------
  Campo                   Tipo proposto           Regras
  ----------------------- ----------------------- -----------------------
  `id`                    UUID ou BIGINT          PK

  `cnpj`                  VARCHAR(14)             Obrigatório; validar e
                                                  normalizar; unicidade
                                                  recomendada

  `razao_social`          VARCHAR(200)            Obrigatório

  `endereco`              VARCHAR(200)            Obrigatório conforme
                                                  formulário

  `numero`                VARCHAR(20)             Opcional

  `complemento`           VARCHAR(100)            Opcional

  `bairro`                VARCHAR(100)            Opcional

  `cidade`                VARCHAR(100)            Obrigatório

  `uf`                    CHAR(2)                 UF válida

  `telefone`              VARCHAR(30)             Opcional

  `id_usuario`            FK para `usuario.id`    Usuário responsável
                                                  pelo cadastro

`dt_cadastro`           TIMESTAMP               Gerado pelo servidor
  -----------------------------------------------------------------------

O formulário da apresentação também mostra e-mail, nome do responsável e
data de abertura. Esses campos não aparecem claramente no DER enviado.
Antes de implementá-los, decidir se serão adicionados ao modelo
(`email_contato`, `nome_responsavel`, `dt_abertura`).

### 4.3 `imovel`

  Campo           Tipo proposto          Regras
  --------------- ---------------------- ---------------------------------
  `id`            UUID ou BIGINT         PK
  `descricao`     VARCHAR(200)           Obrigatório
  `endereco`      VARCHAR(200)           Obrigatório
  `numero`        VARCHAR(20)            Obrigatório conforme formulário
  `complemento`   VARCHAR(100)           Opcional
  `bairro`        VARCHAR(100)           Obrigatório conforme formulário
  `cidade`        VARCHAR(100)           Obrigatório
  `uf`            CHAR(2)                UF válida
  `cep`           VARCHAR(8)             Normalizado para dígitos
  `id_usuario`    FK para `usuario.id`   Responsável pelo cadastro
  `dt_cadastro`   TIMESTAMP              Gerado pelo servidor
  `id_empresa`    FK para `empresa.id`   Empresa relacionada

O formulário visual inclui número de matrícula. Esse campo não aparece
no DER. Recomenda-se validar a necessidade de adicionar `matricula`
antes de fechar a migração.

### 4.4 `tipo_documento`

  Campo           Tipo proposto          Regras
  --------------- ---------------------- -----------------------------------------
  `id`            UUID ou BIGINT         PK
  `descricao`     VARCHAR(150)           Obrigatório
  `tipo`          VARCHAR(20)            Valores iniciais: `EMPRESA` ou `IMOVEL`
  `id_usuario`    FK para `usuario.id`   Responsável pelo cadastro
  `dt_cadastro`   TIMESTAMP              Gerado pelo servidor
  `ativo`         BOOLEAN                Complemento recomendado

A categoria deve indicar se o tipo de documento se aplica a uma empresa
ou a um imóvel. Usar enum ou tabela de domínio, de acordo com a
tecnologia escolhida.

### 4.5 `documento`

  -------------------------------------------------------------------------
  Campo                     Tipo proposto           Regras
  ------------------------- ----------------------- -----------------------
  `id`                      UUID ou BIGINT          PK

  `descricao`               VARCHAR(250)            Obrigatório

  `id_imovel`               FK nullable para        Informado quando o
                            `imovel.id`             documento pertence a
                                                    imóvel

  `id_empresa`              FK nullable para        Informado quando
                            `empresa.id`            pertence a empresa

  `id_tipo_documento`       FK para                 Obrigatório
                            `tipo_documento.id`

  `dt_entrega`              DATE                    Data de
                                                    entrega/registro,
                                                    conforme regra validada
                                                    pelo projeto

  `dt_renovacao`            DATE nullable           Data de renovação,
                                                    conforme significado
                                                    confirmado

  `caminho_arquivo`         VARCHAR(500)            Chave
                                                    interna/identificador
                                                    do objeto; não caminho
                                                    público

  `id_usuario`              FK para `usuario.id`    Usuário responsável
                                                    pelo registro

  `dt_cadastro`             TIMESTAMP               Gerado pelo servidor

  `dt_vencimento`           DATE nullable           **Complemento
                                                    recomendado** para
                                                    atender explicitamente
                                                    ao controle de
                                                    vencimento

  `dt_regularizacao`        DATE nullable           **Complemento
                                                    recomendado** caso seja
                                                    diferente da data de
                                                    entrega

  `nome_arquivo_original`   VARCHAR(255)            Complemento recomendado

  `mime_type`               VARCHAR(100)            Complemento recomendado

  `tamanho_bytes`           BIGINT                  Complemento recomendado

  `status`                  VARCHAR(20)             Complemento recomendado

`deleted_at`              TIMESTAMP nullable      Complemento recomendado
                                                    para exclusão lógica
  -------------------------------------------------------------------------

**Regra de integridade do proprietário:** um documento deve pertencer a
exatamente um alvo: empresa ou imóvel. Portanto, `id_empresa` e
`id_imovel` não podem estar ambos preenchidos nem ambos vazios. Essa
regra deve ser validada pela API e, se suportado pelo banco, por uma
constraint.

**Atenção às datas:** o requisito menciona vencimento, regularização e
renovação, mas o DER original contém `dt_entrega` e `dt_renovacao`. Não
tratar automaticamente `dt_renovacao` como vencimento sem validar com a
responsável pelo projeto. A proposta inclui `dt_vencimento` para
representar o prazo de validade sem ambiguidade.

### 4.6 Relacionamentos

- `usuario` 1:N `empresa`;
- `usuario` 1:N `imovel`;
- `usuario` 1:N `tipo_documento`;
- `usuario` 1:N `documento`;
- `empresa` 1:N `imovel`;
- `empresa` 1:N `documento`;
- `imovel` 1:N `documento`;
- `tipo_documento` 1:N `documento`.

O DER visual pode sugerir cardinalidades específicas; confirmar o
diagrama original editável e as regras de negócio antes de criar as
constraints definitivas.

### 4.7 Índices e integridade

Criar índices para: - `usuario.email` (único); - `empresa.cnpj` (único,
se a regra for confirmada); - todas as FKs; -
`documento.dt_vencimento`; - `documento.id_empresa`; -
`documento.id_imovel`; - `documento.id_tipo_documento`; -
`documento.status`; - campos de auditoria por entidade e data.

Não permitir remoção física de empresa ou imóvel que possua documentos
associados sem uma política explícita. Preferir exclusão lógica e
impedir exclusão quando houver dependências ativas.

------------------------------------------------------------------------

## 5. Convenções da API

- Prefixo: `/api/v1`
- Formato: JSON em UTF-8
- Datas de negócio: `YYYY-MM-DD`
- Timestamps: ISO 8601 em UTC
- IDs: manter um único padrão em todos os recursos (UUID ou inteiro)
- Nomes de campos: `snake_case`
- Paginação: `page` e `page_size`
- Ordenação: `sort_by` e `sort_order`
- Busca: parâmetros explícitos, documentados e limitados
- Todas as rotas privadas exigem token válido, exceto cadastro/login e
    documentação pública, caso aprovada.

### 5.1 Envelope de sucesso

Resposta de recurso:

``` json
{
  "data": {
    "id": "id-do-recurso",
    "descricao": "Exemplo"
  }
}
```

Resposta de lista:

``` json
{
  "data": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total_items": 0,
    "total_pages": 0
  }
}
```

### 5.2 Envelope de erro

``` json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Existem campos inválidos.",
    "details": [
      {
        "field": "email",
        "message": "Informe um e-mail válido."
      }
    ],
    "request_id": "identificador-da-requisicao"
  }
}
```

Não retornar stack traces, SQL, caminhos físicos, tokens ou detalhes
internos de infraestrutura.

### 5.3 Códigos HTTP

- `200 OK`: consulta ou atualização concluída;
- `201 Created`: recurso criado;
- `202 Accepted`: operação assíncrona aceita;
- `204 No Content`: exclusão concluída sem corpo;
- `400 Bad Request`: formato/parâmetros inválidos;
- `401 Unauthorized`: ausência ou invalidade da autenticação;
- `403 Forbidden`: autenticado, mas sem permissão;
- `404 Not Found`: recurso inexistente ou inacessível;
- `409 Conflict`: duplicidade ou conflito de estado;
- `413 Payload Too Large`: arquivo maior que o limite;
- `415 Unsupported Media Type`: formato não aceito;
- `422 Unprocessable Entity`: regra de negócio violada;
- `429 Too Many Requests`: limite de requisições;
- `500 Internal Server Error`: erro inesperado;
- `503 Service Unavailable`: dependência indisponível.

------------------------------------------------------------------------

## 6. Autenticação, usuários e permissões

### 6.1 Endpoints de autenticação

  -------------------------------------------------------------------------
  Método                  Rota                      Objetivo
  ----------------------- ------------------------- -----------------------
  `POST`                  `/api/v1/auth/register`   Criar usuário, se o
                                                    cadastro público for
                                                    permitido

  `POST`                  `/api/v1/auth/login`      Autenticar com e-mail e
                                                    senha

  `POST`                  `/api/v1/auth/refresh`    Renovar sessão, se
                                                    refresh token for
                                                    adotado

  `POST`                  `/api/v1/auth/logout`     Encerrar sessão/revogar
                                                    token, quando suportado

`GET`                   `/api/v1/auth/me`         Retornar usuário
                                                    autenticado
  -------------------------------------------------------------------------

**Decisão de segurança:** o cadastro público de usuário não deve
conceder papel administrativo. A criação do primeiro administrador deve
ser feita por procedimento de inicialização seguro.

### 6.2 Senhas e tokens

- Armazenar senha com algoritmo de hash próprio para senhas, como
    Argon2id ou bcrypt, com parâmetros seguros;
- Nunca registrar senhas em logs;
- Aplicar limite de tentativas de login;
- Usar TLS em ambientes não locais;
- Definir expiração de tokens;
- Se JWT for usado, validar assinatura, emissor, audiência e
    expiração;
- Não armazenar token em local inseguro no cliente;
- Respostas de login não devem revelar se o e-mail existe.

### 6.3 Matriz inicial de permissões

Os materiais definem níveis de acesso, mas não detalham os nomes dos
perfis. Esta matriz é uma **proposta para aprovação**.

  Ação                                         Administrador               Operador   Consulta
  ------------------------------------------ --------------- ---------------------- ----------
  Consultar empresas, imóveis e documentos               Sim                    Sim        Sim
  Criar empresa/imóvel/documento                         Sim                    Sim        Não
  Editar empresa/imóvel/documento                        Sim   Sim, conforme escopo        Não
  Excluir/inativar registros                             Sim         Não por padrão        Não
  Gerenciar usuários e perfis                            Sim                    Não        Não
  Alterar configuração de alertas                        Sim         Não por padrão        Não
  Consultar auditoria                                    Sim         Não por padrão        Não

A autorização deve ser verificada em cada endpoint, não apenas na
interface. Definir também se cada usuário pode acessar todos os
registros ou somente os registros de sua empresa/escopo.

------------------------------------------------------------------------

## 7. Endpoints de empresas

  ------------------------------------------------------------------------------------
  Método                  Rota                                 Descrição
  ----------------------- ------------------------------------ -----------------------
  `POST`                  `/api/v1/empresas`                   Criar empresa

  `GET`                   `/api/v1/empresas`                   Listar com paginação e
                                                               filtros

  `GET`                   `/api/v1/empresas/{id}`              Consultar empresa

  `PATCH`                 `/api/v1/empresas/{id}`              Atualizar parcialmente

  `DELETE`                `/api/v1/empresas/{id}`              Inativar/excluir
                                                               conforme política

  `GET`                   `/api/v1/empresas/{id}/imoveis`      Listar imóveis
                                                               vinculados

`GET`                   `/api/v1/empresas/{id}/documentos`   Listar documentos
                                                               vinculados
  ------------------------------------------------------------------------------------

Filtros recomendados: `cnpj`, `razao_social`, `cidade`, `uf`, `page`,
`page_size`, `sort_by`.

Exemplo de criação:

``` json
{
  "cnpj": "12345678000199",
  "razao_social": "Empresa Exemplo Ltda.",
  "endereco": "Rua das Obras",
  "numero": "100",
  "complemento": null,
  "bairro": "Centro",
  "cidade": "Franca",
  "uf": "SP",
  "telefone": "1633334444"
}
```

Regras: - Normalizar CNPJ para dígitos antes de persistir; - Validar
formato e dígitos verificadores; - Rejeitar duplicidade conforme
política de unicidade; - Não aceitar `id_usuario` definido livremente
pelo cliente: obtê-lo do usuário autenticado, exceto em operação
administrativa explicitamente autorizada.

------------------------------------------------------------------------

## 8. Endpoints de imóveis

  -----------------------------------------------------------------------------------
  Método                  Rota                                Descrição
  ----------------------- ----------------------------------- -----------------------
  `POST`                  `/api/v1/imoveis`                   Criar imóvel

  `GET`                   `/api/v1/imoveis`                   Listar imóveis

  `GET`                   `/api/v1/imoveis/{id}`              Consultar imóvel

  `PATCH`                 `/api/v1/imoveis/{id}`              Atualizar imóvel

  `DELETE`                `/api/v1/imoveis/{id}`              Inativar/excluir
                                                              conforme política

`GET`                   `/api/v1/imoveis/{id}/documentos`   Listar documentos do
                                                              imóvel
  -----------------------------------------------------------------------------------

Filtros recomendados: `id_empresa`, `descricao`, `cidade`, `uf`, `cep`,
`page`, `page_size`.

Exemplo:

``` json
{
  "descricao": "Obra residencial — Rua das Flores",
  "endereco": "Rua das Flores",
  "numero": "250",
  "complemento": "Lote 2",
  "bairro": "Jardim",
  "cidade": "Franca",
  "uf": "SP",
  "cep": "14400000",
  "id_empresa": "id-da-empresa"
}
```

Regras: - Validar existência e permissão de acesso à empresa
vinculada; - Validar UF e CEP; - Validar se o usuário pode associar o
imóvel à empresa informada; - Se matrícula for adotada, definir seu
formato e se deve ser única por município/cartório antes de criar
constraint.

------------------------------------------------------------------------

## 9. Endpoints de tipos de documentos

  --------------------------------------------------------------------------------
  Método                  Rota                             Descrição
  ----------------------- -------------------------------- -----------------------
  `POST`                  `/api/v1/tipos-documento`        Criar tipo

  `GET`                   `/api/v1/tipos-documento`        Listar tipos

  `GET`                   `/api/v1/tipos-documento/{id}`   Consultar tipo

  `PATCH`                 `/api/v1/tipos-documento/{id}`   Editar tipo

`DELETE`                `/api/v1/tipos-documento/{id}`   Inativar tipo sem
                                                           apagar histórico
  --------------------------------------------------------------------------------

Exemplo:

``` json
{
  "descricao": "Alvará de Funcionamento",
  "tipo": "EMPRESA"
}
```

Valores permitidos para `tipo`: `EMPRESA` e `IMOVEL`, conforme as telas
de referência.

Regras: - `descricao` obrigatória e sem espaços excedentes; - Não
permitir exclusão física de um tipo associado a documentos; - Validar se
o tipo informado é compatível com o alvo do documento; - Permitir filtro
`tipo` e `ativo`.

------------------------------------------------------------------------

## 10. Endpoints de documentos

  ----------------------------------------------------------------------------------------
  Método                  Rota                                     Descrição
  ----------------------- ---------------------------------------- -----------------------
  `POST`                  `/api/v1/documentos`                     Criar metadados de
                                                                   documento, se o upload
                                                                   for separado

  `GET`                   `/api/v1/documentos`                     Listar documentos com
                                                                   filtros

  `GET`                   `/api/v1/documentos/{id}`                Consultar metadados

  `PATCH`                 `/api/v1/documentos/{id}`                Editar metadados e
                                                                   datas

  `DELETE`                `/api/v1/documentos/{id}`                Inativar/excluir
                                                                   conforme política

  `POST`                  `/api/v1/documentos/{id}/arquivo`        Enviar/substituir
                                                                   arquivo

  `GET`                   `/api/v1/documentos/{id}/arquivo`        Baixar arquivo
                                                                   autorizado

  `GET`                   `/api/v1/documentos/{id}/visualizacao`   Obter conteúdo para
                                                                   visualização PDF

  `GET`                   `/api/v1/documentos/vencimentos`         Consultar vencidos e
                                                                   próximos do vencimento

`GET`                   `/api/v1/documentos/{id}/historico`      Consultar histórico,
                                                                   conforme permissão
  ----------------------------------------------------------------------------------------

Exemplo de metadados:

``` json
{
  "descricao": "Alvará de Funcionamento — sede",
  "id_tipo_documento": "id-do-tipo",
  "id_empresa": "id-da-empresa",
  "id_imovel": null,
  "dt_entrega": "2026-10-01",
  "dt_vencimento": "2027-10-01",
  "dt_renovacao": null
}
```

`id_empresa` e `id_imovel` são mutuamente exclusivos: exatamente um deve
ser informado. A categoria do `tipo_documento` precisa corresponder ao
alvo.

### 10.1 Listagem e filtros

`GET /api/v1/documentos` deve suportar, quando aplicável: -
`id_empresa`; - `id_imovel`; - `id_tipo_documento`; - `status`; -
`vencimento_de`; - `vencimento_ate`; - `somente_vencidos`; - `page`; -
`page_size`; - `sort_by`; - `sort_order`.

Limitar `page_size` a um valor máximo configurado, sugerido inicialmente
em 100.

### 10.2 Estados do documento

Estados propostos: - `PENDENTE`: registro ainda sem arquivo ou
incompleto, se o fluxo permitir; - `VIGENTE`: documento válido e dentro
do prazo; - `A_VENCER`: dentro da janela de alerta configurada; -
`VENCIDO`: data de vencimento anterior à data atual; - `INATIVO`:
removido logicamente.

O estado pode ser calculado a partir das datas e da situação de arquivo,
em vez de persistido. Se for persistido, definir estratégia para
atualizá-lo sem inconsistência. A janela de `A_VENCER` deve respeitar a
configuração de alertas.

------------------------------------------------------------------------

## 11. Upload, armazenamento e visualização de arquivos

### 11.1 Fluxo proposto

1. Cliente envia o arquivo para o endpoint autorizado;
2. API valida tamanho, extensão, MIME type e assinatura do arquivo;
3. API gera um identificador/chave interna não previsível;
4. Arquivo é salvo no repositório privado;
5. Metadados são persistidos no banco;
6. API registra a operação na auditoria;
7. API retorna os metadados do documento, sem expor caminho físico.

### 11.2 Regras de segurança

- Permitir PDF na primeira versão, alinhado ao requisito de
    visualização;
- Lista de formatos adicionais deve ser aprovada explicitamente;
- Definir limite de tamanho via configuração; sugestão inicial: 20 MB,
    sujeito à aprovação;
- Validar MIME type e assinatura do arquivo, sem confiar apenas no
    nome enviado;
- Gerar nome físico interno; preservar nome original somente como
    metadado;
- Bloquear execução de arquivos enviados;
- Armazenar fora da pasta pública da aplicação;
- Aplicar autorização também no download/visualização;
- Não construir caminho físico diretamente com entrada do usuário;
- Considerar varredura antimalware em ambiente de produção;
- Registrar hash criptográfico do arquivo, se desejado para
    verificação de integridade.

### 11.3 Diretórios padronizados

A estrutura lógica proposta é:

``` text
documentos/
  empresas/
    {empresa_id}/
      {documento_id}.pdf
  imoveis/
    {imovel_id}/
      {documento_id}.pdf
```

O caminho acima é uma organização lógica ilustrativa. A API deve
armazenar uma chave interna, não devolver o caminho físico do servidor.
Se for usado armazenamento de objetos, a chave segue a mesma convenção
lógica.

### 11.4 Visualização de PDF

- A API deve responder com `Content-Type: application/pdf`;
- Aplicar `Content-Disposition: inline` para visualização quando
    seguro e suportado;
- Usar `attachment` para download forçado;
- Definir `X-Content-Type-Options: nosniff`;
- Não permitir acesso anônimo a arquivos privados;
- Responder `404` quando o documento não existir ou não estiver
    acessível, conforme política para evitar enumeração.

### 11.5 Consistência entre banco e arquivo

O banco e o repositório de arquivos não compartilham necessariamente uma
transação. Definir compensação: - Se o upload falhar, não registrar
documento como arquivo disponível; - Se a gravação do arquivo funcionar
e a transação do banco falhar, remover o objeto criado ou colocá-lo em
rotina de reconciliação; - Ao substituir arquivo, manter política de
versionamento ou remover a versão anterior após sucesso confirmado; -
Nunca remover um arquivo antes de confirmar que a nova versão foi
armazenada.

------------------------------------------------------------------------

## 12. Alertas de vencimento por e-mail

### 12.1 Configuração

A apresentação mostra configuração de quantidade de dias de aviso e
e-mail. Recomenda-se expor:

  ---------------------------------------------------------------------------------
  Método                  Rota                              Objetivo
  ----------------------- --------------------------------- -----------------------
  `GET`                   `/api/v1/configuracoes/alertas`   Consultar configuração

  `PUT`                   `/api/v1/configuracoes/alertas`   Atualizar configuração
                                                            autorizada

  `GET`                   `/api/v1/alertas`                 Consultar alertas e
                                                            resultados

`POST`                  `/api/v1/alertas/{id}/reenviar`   Reenviar notificação,
                                                            se autorizado
  ---------------------------------------------------------------------------------

Modelo sugerido:

``` json
{
  "dias_antecedencia": 30,
  "email_destino": "responsavel@exemplo.com",
  "ativo": true
}
```

O destinatário pode ser global, por empresa, por imóvel ou por
documento. Os materiais não definem esse escopo; ele deve ser decidido.
Para a primeira versão, uma configuração global é a opção mais simples,
desde que aprovada.

### 12.2 Processamento

Uma tarefa agendada deve: 1. Buscar documentos ativos com vencimento
definido; 2. Identificar documentos dentro da janela configurada e
documentos vencidos, conforme política aprovada; 3. Resolver
destinatário(s); 4. Criar registro de tentativa de envio; 5. Enviar
e-mail; 6. Registrar sucesso ou falha; 7. Repetir falhas transitórias
com limite e intervalo configuráveis; 8. Evitar notificações duplicadas
para a mesma combinação de documento, vencimento, destinatário e tipo de
alerta.

### 12.3 Idempotência e confiabilidade

Criar uma tabela de notificações, por exemplo `alerta_envio`, com: -
`id`; - `id_documento`; - `destinatario`; - `tipo_alerta`; -
`data_vencimento_referencia`; - `status` (`PENDENTE`, `ENVIADO`,
`FALHA`); - `tentativas`; - `dt_proxima_tentativa`; - `dt_envio`; -
`erro_resumido`; - `dt_cadastro`.

Criar chave única adequada para impedir duplicidade. Não considerar um
e-mail enviado apenas porque a chamada ao provedor foi iniciada:
registrar o resultado efetivamente retornado.

### 12.4 Conteúdo mínimo do e-mail

- Identificação do documento;
- Empresa ou imóvel relacionado;
- Data de vencimento;
- Quantidade de dias restantes ou indicação de vencido;
- Orientação para acessar o sistema;
- Link autenticado ou rota da aplicação, sem anexar documentos
    confidenciais por padrão.

Não incluir anexos sensíveis sem necessidade aprovada.

------------------------------------------------------------------------

## 13. Auditoria

A auditoria é requisito não funcional explícito. Proposta de tabela
`auditoria`:

  Campo                  Finalidade
  ---------------------- ---------------------------------------------------------
  `id`                   Identificador
  `id_usuario`           Usuário que realizou a ação
  `entidade`             Tipo de entidade alterada
  `id_entidade`          Identificador do registro
  `acao`                 `CREATE`, `UPDATE`, `DELETE`, `LOGIN` ou ação relevante
  `valores_anteriores`   Snapshot seletivo, quando permitido
  `valores_novos`        Snapshot seletivo, quando permitido
  `ip_origem`            IP, se disponível e permitido
  `request_id`           Correlação com logs
  `dt_evento`            Data/hora do evento

Regras: - Registrar ator, ação, entidade, identificador e horário; - Não
armazenar senha, hash de senha, token ou conteúdo integral de arquivo; -
Proteger os registros contra alteração por usuários comuns; - Definir
retenção e acesso à auditoria; - Não registrar dados pessoais
desnecessários.

------------------------------------------------------------------------

## 14. Validações e regras de negócio

1. Campos obrigatórios devem ser validados no servidor.
2. E-mail deve ser normalizado e ter unicidade na tabela de usuários.
3. CNPJ e CEP devem ser normalizados para dígitos antes de
    persistência.
4. UF deve ser válida.
5. FKs devem apontar para registros existentes e acessíveis ao usuário.
6. O tipo do documento deve corresponder à categoria empresa/imóvel.
7. Documento deve referenciar exatamente uma empresa ou um imóvel.
8. Quando o documento tiver validade, `dt_vencimento` é obrigatório
    (RN02).
9. Datas devem ser datas reais e respeitar regras cronológicas
    aprovadas.
10. Não assumir que `dt_entrega`, `dt_regularizacao`, `dt_renovacao` e
    `dt_vencimento` significam a mesma coisa.
11. O servidor deve definir `dt_cadastro`; o cliente não pode
    sobrescrevê-la.
12. O usuário autenticado deve ser a fonte de `id_usuario` para os
    cadastros comuns.
13. Exclusão deve respeitar vínculos, histórico e política de retenção.
14. A alteração de datas deve recalcular a elegibilidade para alertas.
15. A execução do processo de alertas deve ser idempotente.
16. Listagens devem ser paginadas e protegidas contra consultas
    excessivamente custosas.

------------------------------------------------------------------------

## 15. Segurança e privacidade

- Aplicar autenticação e autorização em todas as rotas privadas;
- Aplicar controle de acesso por objeto para impedir acesso a
    documentos de outro escopo;
- Usar TLS fora do ambiente local;
- Armazenar segredos fora do repositório;
- Aplicar proteção contra SQL injection com consultas
    parametrizadas/ORM seguro;
- Validar e limitar payloads;
- Limitar taxa de login, upload e endpoints sensíveis;
- Configurar CORS apenas para origens necessárias;
- Definir política de retenção e exclusão de dados;
- Fazer backup do banco e dos arquivos, com testes de restauração;
- Não registrar conteúdo de documentos, senhas ou tokens nos logs;
- Avaliar requisitos da LGPD para dados pessoais tratados pelo
    sistema;
- Criar política de resposta a incidentes e rotação de credenciais.

------------------------------------------------------------------------

## 16. Observabilidade e operação

### 16.1 Logs

Logs estruturados devem conter: - timestamp; - nível; - ambiente; -
request_id; - método e rota; - status HTTP; - duração; - identificador
do usuário, quando seguro; - erro categorizado.

### 16.2 Métricas recomendadas

- Requisições por rota e status;
- Latência p50/p95/p99;
- Taxa de erros;
- Falhas de acesso/autenticação;
- Uploads concluídos e rejeitados;
- Alertas processados, enviados e falhos;
- Tamanho e crescimento do banco/repositório;
- Duração do job de vencimentos.

### 16.3 Saúde

- `GET /health/live`: indica se o processo está ativo;
- `GET /health/ready`: indica se as dependências necessárias estão
    prontas.

Não expor detalhes internos de infraestrutura nesses endpoints
publicamente.

------------------------------------------------------------------------

## 17. Estratégia de testes

### 17.1 Testes unitários

- Validação de CNPJ, e-mail, CEP e UF;
- Regras de datas;
- Regra de proprietário único do documento;
- Compatibilidade entre tipo de documento e alvo;
- Cálculo de vencimentos;
- Autorização por perfil;
- Idempotência do alerta;
- Regras de exclusão/inativação.

### 17.2 Testes de integração

- Persistência de cada entidade;
- Integridade das FKs;
- Login e expiração de token;
- Upload e download de PDF;
- Falha do repositório de arquivos;
- Envio de e-mail simulado;
- Execução do job com documentos vencendo;
- Auditoria de criação, atualização e exclusão;
- Paginação e filtros.

### 17.3 Testes de segurança

- Usuário sem token;
- Token inválido/expirado;
- Usuário com perfil insuficiente;
- Tentativa de acessar documento de outro escopo;
- Upload de arquivo não permitido;
- Arquivo com extensão e MIME divergentes;
- Tentativa de path traversal;
- Injeção em filtros;
- Enumeração de IDs;
- Brute force no login;
- Exposição de informações sensíveis em erros e logs.

### 17.4 Testes de carga

Definir meta de concorrência e latência com a equipe. Como os documentos
de origem não estabelecem números, os limites de desempenho devem ser
acordados antes da homologação. Testar listagens, autenticação, upload e
consulta de documentos separadamente.

------------------------------------------------------------------------

## 18. Critérios de aceite

A API será considerada funcionalmente aceita quando:

1. Usuários autorizados conseguirem autenticar e consultar seu perfil;
2. As permissões forem aplicadas no servidor para todas as operações;
3. Empresas puderem ser criadas, consultadas, atualizadas e inativadas
    conforme a política;
4. Imóveis puderem ser vinculados a empresas válidas;
5. Tipos de documentos puderem ser cadastrados e classificados como
    empresa ou imóvel;
6. Documentos puderem ser cadastrados com o alvo correto e datas
    válidas;
7. A API rejeitar documento sem alvo ou com empresa e imóvel
    simultaneamente;
8. Arquivos PDF puderem ser enviados, armazenados e visualizados
    somente por usuários autorizados;
9. O sistema controlar documentos com data de vencimento e permitir
    consultar vencidos/próximos do vencimento;
10. A configuração de antecedência de alerta puder ser alterada por
    usuário autorizado;
11. O job de alertas enviar notificações e impedir duplicidades conforme
    a política;
12. Alterações relevantes gerarem registros de auditoria;
13. Listagens tiverem paginação, filtros e limites;
14. Erros seguirem o contrato padronizado;
15. OpenAPI documentar rotas, autenticação, payloads, respostas e erros;
16. Testes automatizados cobrirem os fluxos principais e regras
    críticas;
17. Instruções de execução local, migrações e configuração estiverem
    documentadas.

------------------------------------------------------------------------

## 19. Estrutura sugerida do projeto

Exemplo agnóstico de linguagem, adaptável à stack aprovada:

``` text
/
├── cmd/
│   └── api/
├── internal/
│   ├── auth/
│   ├── users/
│   ├── companies/
│   ├── properties/
│   ├── document_types/
│   ├── documents/
│   ├── alerts/
│   ├── audit/
│   ├── storage/
│   ├── mailer/
│   ├── http/
│   └── config/
├── migrations/
├── api/
│   └── openapi.yaml
├── tests/
├── scripts/
├── .env.example
├── Dockerfile
├── compose.yaml
└── README.md
```

Essa estrutura é uma sugestão, não um requisito original. Ajustar aos
padrões da linguagem e do repositório escolhido.

------------------------------------------------------------------------

## 20. Variáveis de ambiente

Criar `.env.example` sem segredos reais. Nomes sugeridos:

``` dotenv
APP_ENV=local
APP_PORT=8080
APP_BASE_URL=http://localhost:8080

DATABASE_URL=
AUTH_TOKEN_SECRET=
AUTH_TOKEN_TTL_MINUTES=30

STORAGE_DRIVER=local
STORAGE_LOCAL_PATH=./var/documents
MAX_UPLOAD_SIZE_MB=20
ALLOWED_MIME_TYPES=application/pdf

MAIL_DRIVER=console
MAIL_HOST=
MAIL_PORT=
MAIL_USERNAME=
MAIL_PASSWORD=
MAIL_FROM=

ALERT_JOB_ENABLED=true
ALERT_JOB_INTERVAL_MINUTES=60
ALERT_DEFAULT_DAYS_BEFORE=30

LOG_LEVEL=info
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

Os nomes e valores são propostas. Não colocar credenciais reais em
`.env.example` nem versionar arquivos `.env` com segredos.

------------------------------------------------------------------------

## 21. Entregáveis técnicos

1. Código-fonte da API;
2. Migrações de banco de dados;
3. Modelo relacional atualizado;
4. Arquivo OpenAPI/Swagger;
5. Testes unitários e de integração;
6. Dockerfile e configuração de desenvolvimento local, se aprovados;
7. `.env.example`;
8. README com instalação, execução, migrações, testes e
    troubleshooting;
9. Configuração do job de alertas;
10. Serviço de armazenamento de arquivos;
11. Templates de e-mail;
12. Documentação das permissões;
13. Registro das decisões técnicas ainda pendentes.

------------------------------------------------------------------------

## 22. Plano de implementação sugerido

### Fase 1 --- Fundação

- Confirmar stack e banco;
- Definir IDs, convenções e estratégia de migrações;
- Implementar configuração, logs, health checks e erros padronizados;
- Criar tabelas e constraints.

### Fase 2 --- Identidade e acesso

- Cadastro controlado de usuários;
- Login e autenticação;
- Perfis e autorização;
- Testes de acesso indevido.

### Fase 3 --- Cadastros-base

- Empresas;
- Imóveis;
- Tipos de documentos;
- Paginação, filtros e validações.

### Fase 4 --- Documentos e arquivos

- Metadados;
- Upload e armazenamento;
- Visualização/download de PDF;
- Datas, estados e filtros de vencimento.

### Fase 5 --- Alertas e auditoria

- Configuração de periodicidade;
- Job agendado;
- Registro de tentativas;
- Proteção contra duplicidade;
- Auditoria de alterações.

### Fase 6 --- Qualidade e entrega

- Testes de integração e segurança;
- OpenAPI;
- Testes de carga acordados;
- Documentação de execução e homologação.

------------------------------------------------------------------------

## 23. Decisões que precisam ser confirmadas antes de codificar

1. **Linguagem e framework:** Go, Node.js, .NET ou outra tecnologia?
2. **Banco de dados:** PostgreSQL, MySQL, SQL Server ou outro?
3. **Identificador:** UUID ou ID numérico?
4. **Perfis definitivos:** quais níveis existem e quais ações cada um
    pode executar?
5. **Escopo de acesso:** todos os usuários veem todos os registros ou
    há isolamento por empresa?
6. **Cadastro público:** o usuário pode se registrar livremente ou
    precisa de convite/aprovação?
7. **Datas:** qual a diferença exata entre entrega, regularização,
    renovação e vencimento?
8. **Vínculo do documento:** documento pode pertencer a empresa ou
    imóvel, ou ambos em algum cenário?
9. **Arquivos:** somente PDF? Qual limite máximo? É necessário
    versionar documentos?
10. **Armazenamento:** diretório local, volume persistente ou
    armazenamento de objetos?
11. **Alertas:** antecedência única ou múltiplos intervalos (por
    exemplo, 30, 15 e 7 dias)?
12. **Destinatários:** e-mail global, por empresa, por imóvel ou por
    documento?
13. **Exclusão:** exclusão lógica ou física? Qual a política para
    arquivos e auditoria?
14. **Matrícula do imóvel:** será um campo obrigatório?
15. **Campos adicionais de empresa:** e-mail, responsável e data de
    abertura devem ser armazenados?
16. **Meta de desempenho:** volume estimado de usuários, documentos,
    tamanho dos arquivos e concorrência.

------------------------------------------------------------------------

## 24. Orientação para implementação assistida por IA

Ao usar esta especificação em uma ferramenta de programação assistida
por IA:

- Ler primeiro o repositório existente e respeitar suas convenções;
- Não presumir que decisões propostas já foram aprovadas;
- Identificar divergências entre o DER, os formulários e esta
    especificação antes de gerar migrações;
- Implementar em fases pequenas e testáveis;
- Não criar endpoints ou campos fora do escopo sem justificar a
    necessidade;
- Nunca armazenar senha em texto puro;
- Nunca expor arquivos sem autorização;
- Não declarar uma funcionalidade concluída sem testes
    correspondentes;
- Atualizar OpenAPI e README junto com cada mudança de contrato;
- Executar testes e apresentar o resultado real, sem inventar sucesso;
- Manter as decisões pendentes documentadas para aprovação.

## 25. Referências de origem

- **Apresentação do projeto:** "Gerenciador de Documentos para
    Legalização de Obras de Engenharia Civil", incluindo objetivo, telas
    de login, configuração, empresas, imóveis, tipos de documentos e
    documentos.
- **Documento de Requisitos:** requisitos funcionais RF01--RF12,
    requisitos não funcionais RNF01--RNF08, regras de negócio RN01--RN06
    e glossário.
- **DER enviado:** entidades `usuario`, `empresa`, `imovel`,
    `tipo_documento` e `documento`, com os campos e relacionamentos
    representados no diagrama.

**Nota final:** a arquitetura, os endpoints, os envelopes HTTP, os
campos complementares, a matriz de permissões, os estados do documento e
a estratégia de armazenamento descritos como propostas devem ser
validados antes da implementação definitiva.
