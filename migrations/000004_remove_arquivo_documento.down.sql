-- recria as colunas vazias; os valores removidos não voltam
ALTER TABLE documento ADD COLUMN caminho_arquivo VARCHAR(500);
ALTER TABLE documento ADD COLUMN link_arquivo VARCHAR(500);
