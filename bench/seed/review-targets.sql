-- Recipes with no reviews for the review scenario. The client always has the same IP,
-- which can review each recipe only once, so every request needs a recipe of its own.

SET SESSION cte_max_recursion_depth = 300000;

INSERT INTO recipes (id, name, ingredients, instructions, user_id, created_at, updated_at)
WITH RECURSIVE seq (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM seq WHERE n < 300000)
SELECT
    1000 + n,
    CONCAT('Receita para avaliar ', n),
    'Ingredientes',
    'Instruções',
    n % 100 + 1,
    '2026-01-01 12:00:00',
    '2026-01-01 12:00:00'
FROM seq;
