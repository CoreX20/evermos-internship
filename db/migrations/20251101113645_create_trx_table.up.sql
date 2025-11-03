CREATE TABLE trx (
    id INT NOT NULL AUTO_INCREMENT,
    id_user INT NOT NULL,
    alamat_pengiriman INT NOT NULL,
    harga_total INT NOT NULL,
    kode_invoice VARCHAR(255) NOT NULL UNIQUE,
    method_bayar VARCHAR(255) NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (id_user) REFERENCES users(id) ON DELETE RESTRICT,
    FOREIGN KEY (alamat_pengiriman) REFERENCES alamat(id) ON DELETE RESTRICT,
    INDEX idx_id_user (id_user),
    INDEX idx_alamat_pengiriman (alamat_pengiriman),
    INDEX idx_kode_invoice (kode_invoice)
) engine = InnoDB;