CREATE TABLE users_data (
                            id UUID PRIMARY KEY UNIQUE ,                  -- UUID пользователя
                            username TEXT UNIQUE NOT NULL,        -- имя пользователя
                            hashed_password TEXT NOT NULL         -- хеш пароля (строка в hex/base64)
);
