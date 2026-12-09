
CREATE TABLE product_images(
  id SERIAL PRIMARY KEY ,
  product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE ,
    url VARCHAR(255) NOT NULL ,
    is_primary BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    alt_text VARCHAR(255) NOT NULL,
  deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_product_images_product_id on product_images(product_id);
CREATE INDEX idx_product_images_is_primary on product_images(is_primary);
CREATE INDEX idx_product_images_deleted_at on product_images(deleted_at);