CREATE TABLE "messages" (
    "id" BIGSERIAL PRIMARY KEY,
    "sender_id" INTEGER NOT NULL REFERENCES "users"("id"),
    "content" TEXT NOT NULL,
    "sent_at" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index for quickly fetching messages for a specific room, ordered by time
CREATE INDEX "messages_sent_at_idx" ON "messages" ("sent_at" DESC);

-- Index for fetching all messages by a specific sender
CREATE INDEX "messages_sender_id_idx" ON "messages" ("sender_id");
