CREATE TABLE hubs (
                      id UUID PRIMARY KEY UNIQUE ,
                      name TEXT NOT NULL,
                      is_private BOOLEAN NOT NULL DEFAULT false,
                      password_hash TEXT
);
