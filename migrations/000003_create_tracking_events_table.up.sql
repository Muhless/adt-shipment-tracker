CREATE TABLE IF NOT EXISTS tracking_events (
     id BIGSERIAL PRIMARY KEY,
     shipment_id BIGINT NOT NULL REFERENCES shipments(id),
     status VARCHAR(30) NOT NULL,
     note TEXT,
     location VARCHAR(100),
     updated_by BIGINT REFERENCES users(id),
     created_at TIMESTAMP DEFAULT NOW()
)