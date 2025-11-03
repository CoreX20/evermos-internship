CREATE TABLE alamat (
    id INT NOT NULL AUTO_INCREMENT,
    id_user INT NOT NULL,
    judul_alamat VARCHAR(255) NOT NULL,
    nama_penerima VARCHAR(255) NOT NULL,
    no_telp VARCHAR(255) NOT NULL,
    detail_alamat VARCHAR(255) NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (id_user) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_id_user (id_user)
) engine = InnoDB;