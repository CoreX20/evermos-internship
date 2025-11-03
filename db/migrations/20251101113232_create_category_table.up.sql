CREATE TABLE category (
    id INT NOT NULL AUTO_INCREMENT,
    nama_category VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    INDEX idx_nama_category (nama_category)
) engine = InnoDB;