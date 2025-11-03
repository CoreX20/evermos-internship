CREATE TABLE produk (
    id INT NOT NULL AUTO_INCREMENT,
    nama_produk VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    harga_reseller VARCHAR(255) NOT NULL,
    harga_konsumen VARCHAR(255) NOT NULL,
    stok INT NOT NULL DEFAULT 0,
    deskripsi TEXT,
    id_toko INT NOT NULL,
    id_category INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (id_toko) REFERENCES toko(id) ON DELETE CASCADE,
    FOREIGN KEY (id_category) REFERENCES category(id) ON DELETE RESTRICT,
    INDEX idx_id_toko (id_toko),
    INDEX idx_id_category (id_category),
    INDEX idx_slug (slug)
) engine = InnoDB;