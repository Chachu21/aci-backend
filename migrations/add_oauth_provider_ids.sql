-- Migration: Add OAuth Provider ID columns to users table
-- Date: 2025-11-02
-- Description: Adds google_id and microsoft_id columns to support OAuth authentication

-- Add columns
ALTER TABLE users 
ADD COLUMN IF NOT EXISTS google_id VARCHAR(255),
ADD COLUMN IF NOT EXISTS microsoft_id VARCHAR(255);

-- Create unique indexes
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id) WHERE google_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_microsoft_id ON users(microsoft_id) WHERE microsoft_id IS NOT NULL;

-- Add comments
COMMENT ON COLUMN users.google_id IS 'Google OAuth provider user ID';
COMMENT ON COLUMN users.microsoft_id IS 'Microsoft OAuth provider user ID';

