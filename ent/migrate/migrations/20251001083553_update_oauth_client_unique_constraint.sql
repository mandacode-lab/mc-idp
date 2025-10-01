-- Drop index "oauth_clients_ssam_client_id_key" from table: "oauth_clients"
DROP INDEX "public"."oauth_clients_ssam_client_id_key";
-- Create index "oauthclient_ssam_client_id_provider" to table: "oauth_clients"
CREATE UNIQUE INDEX "oauthclient_ssam_client_id_provider" ON "public"."oauth_clients" ("ssam_client_id", "provider");
