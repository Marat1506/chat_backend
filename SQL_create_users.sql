CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       email TEXT NOT NULL UNIQUE,
                       password TEXT NOT NULL,
                       username TEXT NOT NULL,
                       banned BOOLEAN DEFAULT FALSE,
                       banReason TEXT,
                       createAt TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                       updateAt TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);


