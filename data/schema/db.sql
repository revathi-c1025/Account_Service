
CREATE TABLE accounts (
    id SERIAL PRIMARY KEY,
    customer_id INT NOT NULL,
    name VARCHAR(100),
    balance DECIMAL(12,2),
    status VARCHAR(20),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
