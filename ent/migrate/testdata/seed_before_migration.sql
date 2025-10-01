-- Seed data representing existing production data before migration
-- Tests that migration preserves data integrity
INSERT INTO oauth_clients (
    id,
    public_id,
    ssam_client_id,
    provider,
    oauth_client_id,
    oauth_secret_encrypted,
    oauth_secret_nonce,
    encryption_key_version,
    redirect_uri,
    scopes,
    created_at,
    updated_at
) VALUES
(1, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'client-1', 'google', 'google-1', 'enc-1', 'nonce-1', 'default', 'https://example.com/callback', '["openid", "email"]', '2025-01-01 00:00:00+00', '2025-01-01 00:00:00+00'),
(2, 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'client-2', 'kakao', 'kakao-1', 'enc-2', 'nonce-2', 'default', 'https://example.com/callback', '["profile_nickname"]', '2025-01-02 00:00:00+00', '2025-01-02 00:00:00+00'),
(3, 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33', 'client-3', 'naver', 'naver-1', 'enc-3', 'nonce-3', 'default', 'https://example.com/callback', '["name"]', '2025-01-03 00:00:00+00', '2025-01-03 00:00:00+00');

SELECT setval('oauth_clients_id_seq', 3, true);
