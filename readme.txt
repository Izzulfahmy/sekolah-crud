Menyalakan Backend 
go run main.go

Untuk menyalakan Frontend
npm start

Membuat Database Postgresql

CREATE DATABASE sekolah_db;

\c sekolah_db
CREATE TABLE kelas (
    id SERIAL PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    kelas VARCHAR(100) NOT NULL
);