-- usuários iniciais; senha: admin123 (hash bcrypt)
INSERT INTO usuario (nome, email, senha_hash, nivel) VALUES
    ('Nathaly Kaubatz', 'nathaly@email.com', '<>', 'ADMIN'),
    ('Pedro Figueredo', 'pedro@email.com', '<>', 'ADMIN')
    
ON CONFLICT ((lower(email))) DO NOTHING;
