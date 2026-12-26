DROP INDEX IF EXISTS idx_products_search_vector;


DROP TRIGGER IF EXISTS products_search_vector_trigger on products;


DROP FUNCTION IF EXISTS product_search_vector_update();

ALTER TABLE products DROP COLUMN IF EXISTS search_vector;