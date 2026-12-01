CREATE TABLE usuario (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nome        VARCHAR(150) NOT NULL,
    celular     VARCHAR(30),
    email       VARCHAR(254) NOT NULL,
    senha_hash  VARCHAR(255) NOT NULL,
    nivel       VARCHAR(30)  NOT NULL,
    dt_cadastro TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX ux_usuario_email ON usuario (lower(email));

CREATE TABLE empresa (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    cnpj         VARCHAR(14)  NOT NULL,
    razao_social VARCHAR(200) NOT NULL,
    endereco     VARCHAR(200) NOT NULL,
    numero       VARCHAR(20),
    complemento  VARCHAR(100),
    bairro       VARCHAR(100),
    cidade       VARCHAR(100) NOT NULL,
    uf           CHAR(2)      NOT NULL,
    telefone     VARCHAR(30),
    id_usuario   BIGINT       NOT NULL REFERENCES usuario (id) ON DELETE RESTRICT,
    dt_cadastro  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX ix_empresa_cnpj ON empresa (cnpj);
CREATE INDEX ix_empresa_id_usuario ON empresa (id_usuario);

CREATE TABLE imovel (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    descricao   VARCHAR(200) NOT NULL,
    endereco    VARCHAR(200) NOT NULL,
    numero      VARCHAR(20)  NOT NULL,
    complemento VARCHAR(100),
    bairro      VARCHAR(100) NOT NULL,
    cidade      VARCHAR(100) NOT NULL,
    uf          CHAR(2)      NOT NULL,
    cep         VARCHAR(8),
    id_usuario  BIGINT       NOT NULL REFERENCES usuario (id) ON DELETE RESTRICT,
    dt_cadastro TIMESTAMPTZ  NOT NULL DEFAULT now(),
    id_empresa  BIGINT       NOT NULL REFERENCES empresa (id) ON DELETE RESTRICT
);

CREATE INDEX ix_imovel_id_usuario ON imovel (id_usuario);
CREATE INDEX ix_imovel_id_empresa ON imovel (id_empresa);

CREATE TABLE tipo_documento (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    descricao   VARCHAR(150) NOT NULL,
    tipo        VARCHAR(20)  NOT NULL CHECK (tipo IN ('EMPRESA', 'IMOVEL')),
    id_usuario  BIGINT       NOT NULL REFERENCES usuario (id) ON DELETE RESTRICT,
    dt_cadastro TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX ix_tipo_documento_id_usuario ON tipo_documento (id_usuario);

CREATE TABLE documento (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    descricao         VARCHAR(250) NOT NULL,
    id_imovel         BIGINT       REFERENCES imovel (id) ON DELETE RESTRICT,
    id_empresa        BIGINT       REFERENCES empresa (id) ON DELETE RESTRICT,
    id_tipo_documento BIGINT       NOT NULL REFERENCES tipo_documento (id) ON DELETE RESTRICT,
    dt_entrega        DATE,
    dt_renovacao      DATE,
    caminho_arquivo   VARCHAR(500),
    id_usuario        BIGINT       NOT NULL REFERENCES usuario (id) ON DELETE RESTRICT,
    dt_cadastro       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    -- um documento pertence a exatamente um alvo: empresa ou imóvel
    CONSTRAINT ck_documento_alvo_unico CHECK ((id_empresa IS NULL) <> (id_imovel IS NULL))
);

CREATE INDEX ix_documento_id_imovel ON documento (id_imovel);
CREATE INDEX ix_documento_id_empresa ON documento (id_empresa);
CREATE INDEX ix_documento_id_tipo_documento ON documento (id_tipo_documento);
CREATE INDEX ix_documento_id_usuario ON documento (id_usuario);
