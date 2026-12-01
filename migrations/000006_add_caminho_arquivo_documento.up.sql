-- chave interna do PDF no volume de arquivos (não é caminho público); null = sem arquivo
ALTER TABLE documento ADD COLUMN caminho_arquivo VARCHAR(500);
