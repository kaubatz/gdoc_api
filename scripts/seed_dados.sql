-- Popula o banco com dados de exemplo (empresas, imóveis, tipos de documento e documentos).
-- Não cria usuários: usa o primeiro usuário existente como id_usuario.
-- Rodar manualmente: psql "$POSTGRES_CONNECTION_STRING" -f scripts/seed_dados.sql

BEGIN;

DO $$
DECLARE
    qtd_empresas  CONSTANT INT := 20;
    imoveis_por_empresa CONSTANT INT := 3;

    v_usuario BIGINT;
    v_empresa BIGINT;
    v_imovel  BIGINT;
    v_tipo    RECORD;
    base      TEXT;
    soma      INT;
    dv1       INT;
    dv2       INT;
    pesos1    INT[] := ARRAY[5,4,3,2,9,8,7,6,5,4,3,2];
    pesos2    INT[] := ARRAY[6,5,4,3,2,9,8,7,6,5,4,3,2];
    ufs       TEXT[] := ARRAY['SP','MG','RJ','PR','SC','RS','GO','BA'];
    cidades   TEXT[] := ARRAY['Franca','Uberaba','Rio de Janeiro','Curitiba','Florianópolis','Porto Alegre','Goiânia','Salvador'];
    bairros   TEXT[] := ARRAY['Centro','Jardim Paulista','Vila Nova','Industrial','São José','Santa Cruz'];
    entrega   DATE;
    e INT; i INT; k INT;
BEGIN
    SELECT min(id) INTO v_usuario FROM usuario;
    IF v_usuario IS NULL THEN
        RAISE EXCEPTION 'nenhum usuário cadastrado; crie um antes de rodar o seed';
    END IF;

    -- tipos de documento
    INSERT INTO tipo_documento (descricao, tipo, id_usuario) VALUES
        ('Contrato Social',            'EMPRESA', v_usuario),
        ('Alvará de Funcionamento',    'EMPRESA', v_usuario),
        ('Certidão Negativa de Débitos','EMPRESA', v_usuario),
        ('Licença Ambiental',          'EMPRESA', v_usuario),
        ('AVCB',                       'IMOVEL',  v_usuario),
        ('ART',                        'IMOVEL',  v_usuario),
        ('Habite-se',                  'IMOVEL',  v_usuario),
        ('IPTU',                       'IMOVEL',  v_usuario),
        ('Laudo de SPDA',              'IMOVEL',  v_usuario);

    FOR e IN 1..qtd_empresas LOOP
        -- CNPJ válido: 8 dígitos de raiz + 0001 + 2 dígitos verificadores
        base := lpad((10000000 + e * 7919)::TEXT, 8, '0') || '0001';
        soma := 0;
        FOR k IN 1..12 LOOP soma := soma + substr(base, k, 1)::INT * pesos1[k]; END LOOP;
        dv1 := CASE WHEN soma % 11 < 2 THEN 0 ELSE 11 - soma % 11 END;
        base := base || dv1;
        soma := 0;
        FOR k IN 1..13 LOOP soma := soma + substr(base, k, 1)::INT * pesos2[k]; END LOOP;
        dv2 := CASE WHEN soma % 11 < 2 THEN 0 ELSE 11 - soma % 11 END;

        INSERT INTO empresa (cnpj, razao_social, endereco, numero, complemento, bairro, cidade, uf, telefone, id_usuario)
        VALUES (
            base || dv2,
            format('Empresa Exemplo %s Ltda', lpad(e::TEXT, 2, '0')),
            format('Rua Comercial %s', e),
            (100 + e)::TEXT,
            CASE WHEN e % 3 = 0 THEN 'Sala ' || e END,
            bairros[1 + e % array_length(bairros, 1)],
            cidades[1 + e % array_length(cidades, 1)],
            ufs[1 + e % array_length(ufs, 1)],
            format('(16) 3%s-%s', lpad((700 + e)::TEXT, 3, '0'), lpad((1000 + e)::TEXT, 4, '0')),
            v_usuario
        )
        RETURNING id INTO v_empresa;

        -- documentos da empresa: um por tipo EMPRESA
        FOR v_tipo IN SELECT id, descricao FROM tipo_documento WHERE tipo = 'EMPRESA' LOOP
            entrega := current_date - (random() * 700)::INT;
            INSERT INTO documento (descricao, id_empresa, id_tipo_documento, dt_entrega, dt_renovacao, id_usuario)
            VALUES (v_tipo.descricao || ' - Empresa ' || e, v_empresa, v_tipo.id,
                    entrega, entrega + 365, v_usuario);
        END LOOP;

        FOR i IN 1..imoveis_por_empresa LOOP
            INSERT INTO imovel (descricao, endereco, numero, complemento, bairro, cidade, uf, cep, id_usuario, id_empresa)
            VALUES (
                format('Imóvel %s da Empresa %s', i, e),
                format('Avenida das Unidades %s', e * 10 + i),
                (10 * i + e)::TEXT,
                CASE WHEN i = 2 THEN 'Galpão ' || i END,
                bairros[1 + (e + i) % array_length(bairros, 1)],
                cidades[1 + e % array_length(cidades, 1)],
                ufs[1 + e % array_length(ufs, 1)],
                lpad((14400000 + e * 100 + i)::TEXT, 8, '0'),
                v_usuario,
                v_empresa
            )
            RETURNING id INTO v_imovel;

            -- documentos do imóvel: um por tipo IMOVEL
            FOR v_tipo IN SELECT id, descricao FROM tipo_documento WHERE tipo = 'IMOVEL' LOOP
                entrega := current_date - (random() * 700)::INT;
                INSERT INTO documento (descricao, id_imovel, id_tipo_documento, dt_entrega, dt_renovacao, id_usuario)
                VALUES (format('%s - Imóvel %s/%s', v_tipo.descricao, e, i), v_imovel, v_tipo.id,
                        entrega, entrega + 365, v_usuario);
            END LOOP;
        END LOOP;
    END LOOP;
END $$;

COMMIT;
