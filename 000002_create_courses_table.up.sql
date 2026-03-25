CREATE TABLE courses (
    code TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    credits INT NOT NULL CHECK (credits > 0),
    enrolled INT NOT NULL DEFAULT 0 CHECK (enrolled >= 0)
);

CREATE INDEX idx_courses_title ON courses(title);