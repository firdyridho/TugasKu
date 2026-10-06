CREATE DATABASE IF NOT EXISTS tugasku_db;
USE tugasku_db;

CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    nim VARCHAR(20),
    jurusan VARCHAR(100),
    angkatan YEAR,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE organisations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(150) NOT NULL,
    deskripsi TEXT,
    kategori ENUM('ukm','ormawa','komunitas','lainnya') DEFAULT 'ukm',
    user_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE org_tasks (
    id INT AUTO_INCREMENT PRIMARY KEY,
    org_id INT NOT NULL,
    judul VARCHAR(200) NOT NULL,
    deskripsi TEXT,
    deadline DATETIME,
    tempat_pengumpulan VARCHAR(200),
    status ENUM('belum','progres','selesai') DEFAULT 'belum',
    user_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (org_id) REFERENCES organisations(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE courses (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama_mk VARCHAR(150) NOT NULL,
    dosen VARCHAR(100),
    hari ENUM('senin','selasa','rabu','kamis','jumat','sabtu','minggu'),
    jam_mulai TIME,
    jam_selesai TIME,
    ruang VARCHAR(50),
    kelas VARCHAR(10),
    user_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Migration: add kelas to existing installations
-- ALTER TABLE courses ADD COLUMN kelas VARCHAR(10) AFTER ruang;


CREATE TABLE course_tasks (
    id INT AUTO_INCREMENT PRIMARY KEY,
    course_id INT NOT NULL,
    judul VARCHAR(200) NOT NULL,
    deskripsi TEXT,
    deadline DATETIME,
    tempat_pengumpulan VARCHAR(200),
    status ENUM('belum','progres','selesai') DEFAULT 'belum',
    user_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE schedules (
    id INT AUTO_INCREMENT PRIMARY KEY,
    judul VARCHAR(200) NOT NULL,
    deskripsi TEXT,
    hari ENUM('senin','selasa','rabu','kamis','jumat','sabtu','minggu'),
    jam_mulai TIME,
    jam_selesai TIME,
    tempat VARCHAR(200),
    tipe ENUM('mandiri','kegiatan','lainnya') DEFAULT 'mandiri',
    warna VARCHAR(7) DEFAULT '#6366f1',
    user_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE schedule_todos (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    tanggal DATE NOT NULL,
    judul VARCHAR(255) NOT NULL,
    keterangan TEXT NULL,
    jam TIME NULL,
    prioritas ENUM('rendah','sedang','tinggi') DEFAULT 'sedang',
    is_completed TINYINT(1) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_date (user_id, tanggal),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE uploads (
    id INT AUTO_INCREMENT PRIMARY KEY,
    course_task_id INT NULL,
    course_id INT NULL,
    org_id INT NULL,
    org_task_id INT NULL,
    exam_id INT NULL,
    user_id INT NOT NULL,
    tipe ENUM('soal', 'materi', 'jawaban', 'lainnya') DEFAULT 'materi',
    judul VARCHAR(255) NOT NULL,
    nama_file VARCHAR(255) NULL,
    path_file VARCHAR(255) NULL,
    link_url TEXT NULL,
    catatan LONGTEXT NULL,
    extra_links LONGTEXT NULL,
    ukuran_file INT NULL DEFAULT 0,
    mime_type VARCHAR(100) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_course (course_id),
    INDEX idx_user (user_id),
    INDEX idx_exam (exam_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE study_questions (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    course_id INT NULL,
    org_id INT NULL,
    task_type ENUM('course', 'org', 'none') DEFAULT 'none',
    task_id INT NULL,
    exam_id INT NULL,
    judul VARCHAR(255) NOT NULL,
    pertanyaan LONGTEXT NULL,
    file_soal VARCHAR(255) NULL,
    nama_file_soal VARCHAR(255) NULL,
    link_soal TEXT NULL,
    jawaban LONGTEXT NULL,
    file_jawaban VARCHAR(255) NULL,
    nama_file_jawaban VARCHAR(255) NULL,
    link_jawaban TEXT NULL,
    catatan LONGTEXT NULL,
    sumber VARCHAR(255) NULL,
    tingkat_kesulitan ENUM('mudah', 'sedang', 'sulit') DEFAULT 'sedang',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user (user_id),
    INDEX idx_course (course_id),
    INDEX idx_task (task_type, task_id),
    INDEX idx_exam (exam_id)
);

CREATE TABLE course_exams (
    id INT AUTO_INCREMENT PRIMARY KEY,
    course_id INT NOT NULL,
    user_id INT NOT NULL,
    tipe ENUM('uts','uas') NOT NULL DEFAULT 'uts',
    judul VARCHAR(150) NOT NULL,
    tanggal DATETIME NULL,
    deskripsi TEXT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uniq_course_tipe (course_id, tipe),
    INDEX idx_user (user_id),
    FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE org_agendas (
    id INT AUTO_INCREMENT PRIMARY KEY,
    org_id INT NOT NULL,
    user_id INT NOT NULL,
    judul VARCHAR(200) NOT NULL,
    deskripsi TEXT NULL,
    tanggal DATE NOT NULL,
    jam_mulai TIME NULL,
    jam_selesai TIME NULL,
    tempat VARCHAR(200) NULL,
    tipe ENUM('rapat','kegiatan','deadline','lainnya') DEFAULT 'kegiatan',
    status ENUM('direncanakan','selesai') DEFAULT 'direncanakan',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_org (org_id),
    INDEX idx_user_date (user_id, tanggal),
    FOREIGN KEY (org_id) REFERENCES organisations(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE org_materials (
    id INT AUTO_INCREMENT PRIMARY KEY,
    org_id INT NOT NULL,
    user_id INT NOT NULL,
    org_task_id INT NULL,
    judul VARCHAR(255) NOT NULL,
    tipe ENUM('notulensi', 'materi', 'panduan', 'dokumen', 'lainnya') DEFAULT 'notulensi',
    tanggal DATE NULL,
    konten LONGTEXT NULL,
    link_url TEXT NULL,
    file_url TEXT NULL,
    nama_file VARCHAR(255) NULL,
    path_file VARCHAR(255) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_org (org_id),
    INDEX idx_user (user_id),
    INDEX idx_task (org_task_id)
);


-- -- Migration untuk instalasi lama (otomatis juga dijalankan oleh config.php) --
-- ALTER TABLE uploads ADD COLUMN exam_id INT NULL AFTER org_task_id;
-- ALTER TABLE study_questions ADD COLUMN exam_id INT NULL AFTER task_id;
-- CREATE TABLE IF NOT EXISTS course_exams (...);
-- CREATE TABLE IF NOT EXISTS org_agendas (...);
