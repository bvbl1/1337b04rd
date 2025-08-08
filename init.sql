-- init.sql - Database initialization for 1337b04rd
-- This file will be executed automatically when PostgreSQL container starts

-- Create extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users/Sessions table
CREATE TABLE IF NOT EXISTS user_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id VARCHAR(255) UNIQUE NOT NULL,
    avatar_url VARCHAR(500) NOT NULL,
    character_name VARCHAR(255) NOT NULL,
    custom_username VARCHAR(255), -- User can override character name
    character_id INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    last_accessed TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Posts table
CREATE TABLE IF NOT EXISTS posts (
    id VARCHAR(255) PRIMARY KEY, -- Custom ID generation in Go
    title VARCHAR(500) NOT NULL,
    content TEXT NOT NULL,
    image_url VARCHAR(1000), -- S3 URL for uploaded images
    user_session_id UUID NOT NULL REFERENCES user_sessions(id) ON DELETE CASCADE,
    avatar_url VARCHAR(500) NOT NULL, -- Denormalized for performance
    username VARCHAR(255) NOT NULL, -- Denormalized username (custom or character name)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    last_comment_at TIMESTAMP WITH TIME ZONE, -- For deletion logic
    is_archived BOOLEAN DEFAULT FALSE,
    archived_at TIMESTAMP WITH TIME ZONE
);

-- Comments table
CREATE TABLE IF NOT EXISTS comments (
    id VARCHAR(255) PRIMARY KEY, -- Custom ID generation in Go
    post_id VARCHAR(255) NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    parent_comment_id VARCHAR(255) REFERENCES comments(id) ON DELETE CASCADE, -- NULL if reply to post
    content TEXT NOT NULL,
    user_session_id UUID NOT NULL REFERENCES user_sessions(id) ON DELETE CASCADE,
    avatar_url VARCHAR(500) NOT NULL, -- Denormalized for performance
    username VARCHAR(255) NOT NULL, -- Denormalized username
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_posts_archived ON posts(is_archived);
CREATE INDEX IF NOT EXISTS idx_posts_last_comment ON posts(last_comment_at);
CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments(post_id);
CREATE INDEX IF NOT EXISTS idx_comments_parent ON comments(parent_comment_id);
CREATE INDEX IF NOT EXISTS idx_comments_created_at ON comments(created_at);
CREATE INDEX IF NOT EXISTS idx_sessions_session_id ON user_sessions(session_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON user_sessions(expires_at);

-- Create a function to update last_comment_at when comments are added
CREATE OR REPLACE FUNCTION update_post_last_comment()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE posts 
    SET last_comment_at = NEW.created_at 
    WHERE id = NEW.post_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically update last_comment_at
DROP TRIGGER IF EXISTS trigger_update_post_last_comment ON comments;
CREATE TRIGGER trigger_update_post_last_comment
    AFTER INSERT ON comments
    FOR EACH ROW
    EXECUTE FUNCTION update_post_last_comment();

-- Insert some sample data for development (optional)
-- You can remove this in production

-- Sample session
INSERT INTO user_sessions (session_id, avatar_url, character_name, character_id, expires_at) 
VALUES ('dev-session-123', 'https://rickandmortyapi.com/api/character/avatar/1.jpeg', 'Rick Sanchez', 1, CURRENT_TIMESTAMP + INTERVAL '7 days')
ON CONFLICT (session_id) DO NOTHING;

-- Sample post
INSERT INTO posts (id, title, content, user_session_id, avatar_url, username, last_comment_at)
SELECT 
    'post-001',
    'Welcome to 1337b04rd!',
    'This is the first post on our anonymous imageboard. Feel free to reply!',
    s.id,
    s.avatar_url,
    COALESCE(s.custom_username, s.character_name),
    CURRENT_TIMESTAMP
FROM user_sessions s 
WHERE s.session_id = 'dev-session-123'
ON CONFLICT (id) DO NOTHING;

-- Sample comment
INSERT INTO comments (id, post_id, content, user_session_id, avatar_url, username)
SELECT 
    'comment-001',
    'post-001',
    'Great to see this board up and running!',
    s.id,
    s.avatar_url,
    COALESCE(s.custom_username, s.character_name)
FROM user_sessions s 
WHERE s.session_id = 'dev-session-123'
ON CONFLICT (id) DO NOTHING;