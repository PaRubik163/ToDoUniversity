ALTER TABLE telegram_task_drafts
    DROP CONSTRAINT telegram_task_drafts_pkey,
    ADD PRIMARY KEY (chat_id, message_id);
