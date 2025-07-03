CREATE TABLE IF NOT EXISTS groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    owner_id UUID NOT NULL,
    users UUID[] DEFAULT '{}',
    admins UUID[] DEFAULT '{}',
    banned UUID[] DEFAULT '{}',
    created_at BIGINT NOT NULL,
    FOREIGN KEY (owner_id) REFERENCES users (id)
);


