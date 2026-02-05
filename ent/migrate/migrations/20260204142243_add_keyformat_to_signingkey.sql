-- Modify "signing_keys" table
ALTER TABLE "public"."signing_keys" ADD COLUMN "key_format" character varying NOT NULL DEFAULT 'PEM';
