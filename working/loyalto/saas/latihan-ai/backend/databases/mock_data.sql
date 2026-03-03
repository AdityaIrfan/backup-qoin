-- Mock Data for Users Table
-- This file contains SQL insert statements for testing purposes

-- Sample Users with Pre-generated Password Hash and Salt
-- Password for all users: Test@12345

-- User 1: john_doe (5-10 chars, meets requirements)
INSERT INTO users (id, username, password_hash, password_salt, created_at) VALUES
('550e8400-e29b-41d4-a716-446655440001', 'john_doe', '8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92', 'a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2', NOW());

-- User 2: alice_01 (5-10 chars, meets requirements)
INSERT INTO users (id, username, password_hash, password_salt, created_at) VALUES
('550e8400-e29b-41d4-a716-446655440002', 'alice_01', '8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92', 'b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d', NOW());

-- User 3: bob_smith (5-10 chars, meets requirements)
INSERT INTO users (id, username, password_hash, password_salt, created_at) VALUES
('550e8400-e29b-41d4-a716-446655440003', 'bob_smith', '8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92', 'c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4e5', NOW());

-- User 4: charlie99 (5-10 chars, meets requirements)
INSERT INTO users (id, username, password_hash, password_salt, created_at) VALUES
('550e8400-e29b-41d4-a716-446655440004', 'charlie99', '8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92', 'd4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4e5f6', NOW());

-- User 5: diana_ev (5-10 chars, meets requirements)
INSERT INTO users (id, username, password_hash, password_salt, created_at) VALUES
('550e8400-e29b-41d4-a716-446655440005', 'diana_ev', '8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92', 'e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4e5f6a7', NOW());

-- Note: The password hash above is just an example.
-- In real usage, you should generate the hash using the helper functions:
-- salt = GenerateSalt()
-- hash = HashPassword("Test@12345", salt)
