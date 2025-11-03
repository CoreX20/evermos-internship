CREATE TABLE detail_trx (
    id INT NOT NULL AUTO_INCREMENT,
    id_trx INT NOT NULL,
    id_log_produk INT NOT NULL,
    id_toko INT NOT NULL,
    kuantitas INT NOT NULL,
    harga_total INT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (id_trx) REFERENCES trx(id) ON DELETE CASCADE,
    FOREIGN KEY (id_log_produk) REFERENCES log_produk(id) ON DELETE RESTRICT,
    FOREIGN KEY (id_toko) REFERENCES toko(id) ON DELETE RESTRICT,
    INDEX idx_id_trx (id_trx),
    INDEX idx_id_log_produk (id_log_produk),
    INDEX idx_id_toko (id_toko)
) engine = InnoDB;