-- registro de cada alerta de prazo (dt_entrega) enviado por e-mail
CREATE TABLE alerta_envio (
    id                         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- o histórico de alertas sai junto com o documento, sem bloquear a exclusão
    id_documento               BIGINT       NOT NULL REFERENCES documento (id) ON DELETE CASCADE,
    destinatario               VARCHAR(254) NOT NULL,
    tipo_alerta                VARCHAR(20)  NOT NULL,
    data_vencimento_referencia DATE         NOT NULL,
    status                     VARCHAR(10)  NOT NULL DEFAULT 'PENDENTE',
    tentativas                 INT          NOT NULL DEFAULT 0,
    dt_envio                   TIMESTAMPTZ,
    erro_resumido              VARCHAR(500),
    dt_cadastro                TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT ck_alerta_envio_status CHECK (status IN ('PENDENTE', 'ENVIADO', 'FALHA')),
    -- o mesmo alerta não sai duas vezes para o mesmo prazo e destinatário
    CONSTRAINT ux_alerta_envio UNIQUE (id_documento, data_vencimento_referencia, tipo_alerta, destinatario)
);
