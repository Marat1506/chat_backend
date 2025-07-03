CREATE TABLE IF NOT EXISTS group_messages (
                                              id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_uuid UUID NOT NULL,
    sender_name VARCHAR(255) NOT NULL,
    text TEXT,
    image_url TEXT,
    timestamp BIGINT NOT NULL,
    group_id UUID NOT NULL,
    FOREIGN KEY (sender_uuid) REFERENCES users (id),
    FOREIGN KEY (group_id) REFERENCES groups (id) ON DELETE CASCADE
    );