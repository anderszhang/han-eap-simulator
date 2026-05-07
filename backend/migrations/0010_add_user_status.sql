-- Add status column to users table
ALTER TABLE users ADD COLUMN status TEXT NOT NULL DEFAULT 'enabled';

-- Set all existing users to enabled
UPDATE users SET status = 'enabled';
