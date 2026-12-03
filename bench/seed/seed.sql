-- The same rows for both apps: 100 users, one recipe each, five reviews per recipe.
-- Every user's password is "password" (bcrypt, 12 rounds, like both apps' default).

INSERT INTO users (id, name, email, password, created_at, updated_at)
WITH RECURSIVE seq (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM seq WHERE n < 100)
SELECT
    n,
    CONCAT('Usuário ', n),
    CONCAT('user', n, '@bench.test'),
    '$2y$12$RMAEpbWTSLFC07CKkUHIsejreVlDwZdw8.d0h558D1WYTkoHwCJkm',
    '2026-01-01 12:00:00',
    '2026-01-01 12:00:00'
FROM seq;

INSERT INTO recipes (id, name, description, ingredients, instructions, user_id, created_at, updated_at)
WITH RECURSIVE seq (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM seq WHERE n < 100)
SELECT
    n,
    CONCAT('Receita ', n),
    REPEAT('Uma descrição da receita. ', 8),
    REPEAT('200g de farinha, 2 ovos, 1 xícara de leite. ', 6),
    REPEAT('Misture os ingredientes e leve ao forno por 30 minutos. ', 10),
    n,
    '2026-01-01 12:00:00',
    '2026-01-01 12:00:00'
FROM seq;

INSERT INTO reviews (recipe_id, name, rating, comment, ip_address, created_at, updated_at)
WITH RECURSIVE seq (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM seq WHERE n < 500)
SELECT
    (n - 1) DIV 5 + 1,
    CONCAT('Avaliador ', n),
    n % 5 + 1,
    'Ficou muito boa, recomendo!',
    CONCAT('10.0.', n DIV 256, '.', n % 256),
    '2026-01-01 12:00:00',
    '2026-01-01 12:00:00'
FROM seq;
