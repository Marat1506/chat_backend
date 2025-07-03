CREATE TABLE  messages (
                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                     sender_uuid UUID NOT NULL,
                     sender_name TEXT NOT NULL ,
                     receiver_uuid UUID NOT NULL,
                     receiver_name TEXT NOT NULL,
                     text TEXT,
                     image_url TEXT,
                     timestamp BIGINT NOT NULL,
                     FOREIGN KEY (sender_uuid) REFERENCES users (id)
    );


