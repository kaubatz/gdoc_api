-- upload de arquivos removido: o documento não guarda mais arquivo
ALTER TABLE documento DROP COLUMN IF EXISTS link_arquivo;
ALTER TABLE documento DROP COLUMN IF EXISTS caminho_arquivo;
