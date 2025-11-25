CREATE TABLE hub_access (
                            user_id UUID NOT NULL,
                            hub_id UUID NOT NULL,
                            PRIMARY KEY (user_id, hub_id),
                            FOREIGN KEY (user_id) REFERENCES users_data(id) ON DELETE CASCADE,
                            FOREIGN KEY (hub_id)   REFERENCES hubs(id)  ON DELETE CASCADE
);