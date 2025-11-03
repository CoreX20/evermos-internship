CREATE TABLE users (
    id INT NOT NULL AUTO_INCREMENT,
    nama VARCHAR(255) NOT NULL,
    kata_sandi VARCHAR(255) NOT NULL,
    no_telp VARCHAR(255) UNIQUE,
    tanggal_lahir DATE,
    jenis_kelamin ENUM('Laki-laki', 'Perempuan') DEFAULT 'Laki-laki',
    tentang TEXT,
    pekerjaan VARCHAR(255),
    email VARCHAR(255) UNIQUE NOT NULL,
    id_provinsi VARCHAR(255),
    id_kota VARCHAR(255),
    isAdmin BOOLEAN DEFAULT FALSE,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
) engine = InnoDB;