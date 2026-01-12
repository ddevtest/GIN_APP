CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    birthdate DATE,
    address TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);
select * from users

INSERT INTO users (name, email, password, birthdate, address)
VALUES
('John Doe', 'john.doe@mail.com', '$2a$10$dummyhash1', '1992-03-15', 'Jakarta'),
('Jane Smith', 'jane.smith@mail.com', '$2a$10$dummyhash2', '1994-07-22', 'Bandung'),
('Michael Tan', 'michael.tan@mail.com', '$2a$10$dummyhash3', '1989-11-05', 'Surabaya'),
('Sarah Wijaya', 'sarah.wijaya@mail.com', '$2a$10$dummyhash4', '1996-01-18', 'Depok'),
('David Lim', 'david.lim@mail.com', '$2a$10$dummyhash5', '1991-09-30', 'Bekasi'),
('Andi Pratama', 'andi.pratama@mail.com', '$2a$10$dummyhash6', '1993-05-12', 'Tangerang'),
('Maria Gonzales', 'maria.gonzales@mail.com', '$2a$10$dummyhash7', '1988-12-25', 'Bogor'),
('Kevin Hartono', 'kevin.hartono@mail.com', '$2a$10$dummyhash8', '1995-08-09', 'Semarang'),
('Lisa Chen', 'lisa.chen@mail.com', '$2a$10$dummyhash9', '1997-04-02', 'Medan'),
('Budi Santoso', 'budi.santoso@mail.com', '$2a$10$dummyhash10', '1990-06-20', 'Yogyakarta');
