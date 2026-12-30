CREATE TABLE calendar_day_order (chat_id BIGINT NOT NULL, day DATE NOT NULL, keys JSONB NOT NULL, PRIMARY KEY (chat_id, day));
