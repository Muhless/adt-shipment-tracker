CREATE TABLE IF NOT EXISTS shipments (
     id BIGSERIAL PRIMARY KEY,
     tracking_number VARCHAR(20) UNIQUE NOT NULL,
     sender_name VARCHAR(50) NOT NULL,
     sender_phone VARCHAR(15) NOT NULL,
     receiver_name VARCHAR(100) NOT NULL,
     receiver_phone VARCHAR(20) NOT NULL,
     origin VARCHAR(100) NOT NULL,
     destination VARCHAR(100) NOT NULL,
     description TEXT,
     weight_kg DECIMAL(8, 2),
     driver_id INT REFERENCES users(id),
     status VARCHAR(30) NOT NULL DEFAULT 'pending',
     created_at TIMESTAMP DEFAULT NOW(),
     updated_at TIMESTAMP DEFAULT NOW(),
     deleted_at TIMESTAMP
)