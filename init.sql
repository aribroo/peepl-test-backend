CREATE TABLE IF NOT EXISTS my_client (
    id INT NOT NULL GENERATED ALWAYS AS IDENTITY,
    name CHAR(250) NOT NULL,
    slug CHAR(100) NOT NULL,
    is_project VARCHAR(30) CHECK (is_project IN ('0','1')) NOT NULL DEFAULT '0',
    self_capture CHAR(1) NOT NULL DEFAULT '1',
    client_prefix CHAR(4) NOT NULL,
    client_logo CHAR(255) NOT NULL DEFAULT 'no-image.jpg',
    address TEXT DEFAULT NULL,
    phone_number CHAR(50) DEFAULT NULL,
    city CHAR(50) DEFAULT NULL,
    created_at TIMESTAMP(0) DEFAULT NULL,
    updated_at TIMESTAMP(0) DEFAULT NULL,
    deleted_at TIMESTAMP(0) DEFAULT NULL,
    PRIMARY KEY (id)
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_my_client_slug ON my_client(slug);
CREATE INDEX IF NOT EXISTS idx_my_client_deleted_at ON my_client(deleted_at);
CREATE INDEX IF NOT EXISTS idx_my_client_is_project ON my_client(is_project);

-- Insert sample data
INSERT INTO my_client (name, slug, is_project, self_capture, client_prefix, client_logo, address, phone_number, city, created_at, updated_at) 
VALUES 
    ('PT Contoh Indonesia', 'pt-contoh-indonesia', '1', '1', 'CONT', 'no-image.jpg', 'Jl. Sudirman No. 123', '081234567890', 'Jakarta', NOW(), NOW()),
    ('CV Maju Jaya', 'cv-maju-jaya', '0', '1', 'MAJU', 'no-image.jpg', 'Jl. Gatot Subroto No. 45', '081987654321', 'Bandung', NOW(), NOW()),
    ('UD Berkah Sentosa', 'ud-berkah-sentosa', '0', '0', 'BERK', 'no-image.jpg', NULL, NULL, 'Surabaya', NOW(), NOW());