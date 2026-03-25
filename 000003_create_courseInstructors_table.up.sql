CREATE TABLE course_instructors (
    id SERIAL PRIMARY KEY,
    course_code TEXT NOT NULL REFERENCES courses(code) ON DELETE CASCADE,
    name TEXT NOT NULL
);