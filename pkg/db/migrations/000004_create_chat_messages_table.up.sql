CREATE TABLE chat_messages (
                               id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                               hub_id UUID NOT NULL,
                               user_id UUID NOT NULL,
                               username TEXT NOT NULL,
                               content TEXT NOT NULL,
                               created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Индекс для быстрого получения последних сообщений по хабу
CREATE INDEX idx_chat_messages_hub_id_created_at ON chat_messages(hub_id, created_at DESC);
