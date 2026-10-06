<?php
if (session_status() === PHP_SESSION_NONE) {
    // If remember me cookie is present or user opted in, extend session cookie lifetime
    if (!empty($_COOKIE['tugasku_remember'])) {
        ini_set('session.gc_maxlifetime', 30 * 86400);
        session_set_cookie_params([
            'lifetime' => 30 * 86400,
            'path' => '/',
            'secure' => isset($_SERVER['HTTPS']) && $_SERVER['HTTPS'] === 'on',
            'httponly' => true,
            'samesite' => 'Lax'
        ]);
    }
    session_start();
}
date_default_timezone_set('Asia/Jakarta');

// Versioning for static asset cache-busting
if (!defined('APP_VERSION')) define('APP_VERSION', '2.10.0');

// Load local/hosting configuration if present (e.g. on live web server)
if (file_exists(__DIR__ . '/config_local.php')) {
    require_once __DIR__ . '/config_local.php';
}

if (!defined('DB_HOST')) define('DB_HOST', getenv('DB_HOST') ?: 'sql101.infinityfree.com');
if (!defined('DB_USER')) define('DB_USER', getenv('DB_USER') ?: 'if0_42968898');
if (!defined('DB_PASS')) define('DB_PASS', getenv('DB_PASS') !== false ? getenv('DB_PASS') : 'FOF3RwgiSuq');
if (!defined('DB_NAME')) define('DB_NAME', getenv('DB_NAME') ?: 'if0_42968898_tugasku');

if (!defined('BASE_URL')) {
    $uri = $_SERVER['REQUEST_URI'] ?? '';
    if (strpos($uri, '/TugasKu') === 0) {
        define('BASE_URL', '/TugasKu');
    } else {
        define('BASE_URL', '');
    }
}

try {
    mysqli_report(MYSQLI_REPORT_OFF);
    $conn = @new mysqli(DB_HOST, DB_USER, DB_PASS, DB_NAME);

    if ($conn->connect_error) {
        throw new Exception($conn->connect_error);
    }

    $conn->set_charset('utf8mb4');
    @$conn->query("SET time_zone = '+07:00'");

    // ── Auto Migrations (Safely executed) ────────────────────────────────
    $checkKelas = @$conn->query("SHOW COLUMNS FROM courses LIKE 'kelas'");
    if ($checkKelas && $checkKelas->num_rows === 0) {
        @$conn->query("ALTER TABLE courses ADD COLUMN kelas VARCHAR(10) AFTER ruang");
    }

    $checkLink = @$conn->query("SHOW COLUMNS FROM uploads LIKE 'link_url'");
    if ($checkLink && $checkLink->num_rows === 0) {
        @$conn->query("ALTER TABLE uploads ADD COLUMN link_url TEXT AFTER path_file");
        @$conn->query("ALTER TABLE uploads MODIFY COLUMN nama_file VARCHAR(255) NULL");
        @$conn->query("ALTER TABLE uploads MODIFY COLUMN path_file VARCHAR(255) NULL");
        @$conn->query("ALTER TABLE uploads MODIFY COLUMN ukuran_file INT NULL DEFAULT 0");
        @$conn->query("ALTER TABLE uploads MODIFY COLUMN mime_type VARCHAR(100) NULL");
    }

    // Auto-create remember_tokens table for persistent "Tetap Login"
    @$conn->query("CREATE TABLE IF NOT EXISTS remember_tokens (
        id INT AUTO_INCREMENT PRIMARY KEY,
        user_id INT NOT NULL,
        token_hash VARCHAR(64) NOT NULL,
        expires_at DATETIME NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        INDEX idx_user (user_id),
        INDEX idx_token (token_hash)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");

    // Auto-create schedule_todos table for daily To-Do lists
    @$conn->query("CREATE TABLE IF NOT EXISTS schedule_todos (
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
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");

    // Catatan untuk Tugas Kuliah
    $checkCtCatatan = @$conn->query("SHOW COLUMNS FROM course_tasks LIKE 'catatan'");
    if ($checkCtCatatan && $checkCtCatatan->num_rows === 0) {
        @$conn->query("ALTER TABLE course_tasks ADD COLUMN catatan LONGTEXT NULL AFTER deskripsi");
    }

    // Catatan untuk Tugas Organisasi
    $checkOtCatatan = @$conn->query("SHOW COLUMNS FROM org_tasks LIKE 'catatan'");
    if ($checkOtCatatan && $checkOtCatatan->num_rows === 0) {
        @$conn->query("ALTER TABLE org_tasks ADD COLUMN catatan LONGTEXT NULL AFTER deskripsi");
    }

    // Catatan & relasi organisasi pada uploads (materi/file)
    $checkUpCatatan = @$conn->query("SHOW COLUMNS FROM uploads LIKE 'catatan'");
    if ($checkUpCatatan && $checkUpCatatan->num_rows === 0) {
        @$conn->query("ALTER TABLE uploads ADD COLUMN catatan LONGTEXT NULL AFTER link_url");
    }
    $checkUpOrgId = @$conn->query("SHOW COLUMNS FROM uploads LIKE 'org_id'");
    if ($checkUpOrgId && $checkUpOrgId->num_rows === 0) {
        @$conn->query("ALTER TABLE uploads ADD COLUMN org_id INT NULL AFTER course_id");
    }
    $checkUpOrgTaskId = @$conn->query("SHOW COLUMNS FROM uploads LIKE 'org_task_id'");
    if ($checkUpOrgTaskId && $checkUpOrgTaskId->num_rows === 0) {
        @$conn->query("ALTER TABLE uploads ADD COLUMN org_task_id INT NULL AFTER org_id");
    }
    $checkUpExtraLinks = @$conn->query("SHOW COLUMNS FROM uploads LIKE 'extra_links'");
    if ($checkUpExtraLinks && $checkUpExtraLinks->num_rows === 0) {
        @$conn->query("ALTER TABLE uploads ADD COLUMN extra_links LONGTEXT NULL AFTER catatan");
    }

    // Tabel Bank Soal & Jawaban (Q&A / Latihan Soal Terkait Tugas maupun Mandiri di Kelas)
    @$conn->query("CREATE TABLE IF NOT EXISTS study_questions (
        id INT AUTO_INCREMENT PRIMARY KEY,
        user_id INT NOT NULL,
        course_id INT NULL,
        org_id INT NULL,
        task_type ENUM('course', 'org', 'none') DEFAULT 'none',
        task_id INT NULL,
        judul VARCHAR(255) NOT NULL,
        pertanyaan LONGTEXT NOT NULL,
        jawaban LONGTEXT NULL,
        catatan LONGTEXT NULL,
        sumber VARCHAR(255) NULL,
        tingkat_kesulitan ENUM('mudah', 'sedang', 'sulit') DEFAULT 'sedang',
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        INDEX idx_user (user_id),
        INDEX idx_course (course_id),
        INDEX idx_task (task_type, task_id)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");
    @$conn->query("ALTER TABLE study_questions ADD COLUMN sumber VARCHAR(255) NULL");
    @$conn->query("ALTER TABLE study_questions MODIFY COLUMN pertanyaan LONGTEXT NULL");
    @$conn->query("ALTER TABLE study_questions ADD COLUMN file_soal VARCHAR(255) NULL");
    @$conn->query("ALTER TABLE study_questions ADD COLUMN nama_file_soal VARCHAR(255) NULL");
    @$conn->query("ALTER TABLE study_questions ADD COLUMN link_soal TEXT NULL");
    @$conn->query("ALTER TABLE study_questions ADD COLUMN file_jawaban VARCHAR(255) NULL");
    @$conn->query("ALTER TABLE study_questions ADD COLUMN nama_file_jawaban VARCHAR(255) NULL");
    @$conn->query("ALTER TABLE study_questions ADD COLUMN link_jawaban TEXT NULL");

    // Tabel Materi & Notulensi Organisasi
    @$conn->query("CREATE TABLE IF NOT EXISTS org_materials (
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
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");
    @$conn->query("ALTER TABLE org_materials ADD COLUMN org_task_id INT NULL AFTER user_id");
    @$conn->query("ALTER TABLE org_materials ADD COLUMN file_url TEXT NULL AFTER link_url");

    // Paket Ujian (UTS & UAS) per mata kuliah: 1 paket UTS + 1 paket UAS
    @$conn->query("CREATE TABLE IF NOT EXISTS course_exams (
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
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");

    // Relasi materi & soal ke paket ujian (UTS / UAS)
    $checkUpExam = @$conn->query("SHOW COLUMNS FROM uploads LIKE 'exam_id'");
    if ($checkUpExam && $checkUpExam->num_rows === 0) {
        @$conn->query("ALTER TABLE uploads ADD COLUMN exam_id INT NULL AFTER org_task_id");
        @$conn->query("ALTER TABLE uploads ADD INDEX idx_exam (exam_id)");
    }
    $checkSqExam = @$conn->query("SHOW COLUMNS FROM study_questions LIKE 'exam_id'");
    if ($checkSqExam && $checkSqExam->num_rows === 0) {
        @$conn->query("ALTER TABLE study_questions ADD COLUMN exam_id INT NULL AFTER task_id");
        @$conn->query("ALTER TABLE study_questions ADD INDEX idx_exam (exam_id)");
    }

    // Jadwal / Agenda kegiatan organisasi
    @$conn->query("CREATE TABLE IF NOT EXISTS org_agendas (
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
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");

    // Auto-login from Remember Me cookie if session is not active
    if (!isset($_SESSION['user_id']) && !empty($_COOKIE['tugasku_remember'])) {
        $rememberParts = explode(':', $_COOKIE['tugasku_remember'], 2);
        if (count($rememberParts) === 2) {
            $cUserId = (int)$rememberParts[0];
            $cToken = $rememberParts[1];
            $cTokenHash = hash('sha256', $cToken);

            $stmtRemember = $conn->prepare("SELECT user_id FROM remember_tokens WHERE user_id = ? AND token_hash = ? AND expires_at > NOW() LIMIT 1");
            if ($stmtRemember) {
                $stmtRemember->bind_param('is', $cUserId, $cTokenHash);
                $stmtRemember->execute();
                $tokenRow = $stmtRemember->get_result()->fetch_assoc();
                if ($tokenRow) {
                    $_SESSION['user_id'] = (int)$tokenRow['user_id'];
                } else {
                    setcookie('tugasku_remember', '', time() - 3600, '/');
                }
            }
        }
    }
} catch (Throwable $e) {
    http_response_code(500);
?>
    <!DOCTYPE html>
    <html lang="id">

    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Koneksi Database Gagal - TugasKu</title>
        <style>
            body {
                font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
                background: #f8fafc;
                color: #1e293b;
                display: flex;
                align-items: center;
                justify-content: center;
                min-height: 100vh;
                margin: 0;
                padding: 1.5rem;
                box-sizing: border-box;
            }

            .err-card {
                background: #fff;
                border: 1px solid #e2e8f0;
                border-radius: 16px;
                padding: 2rem;
                max-width: 540px;
                width: 100%;
                box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.05);
            }

            h2 {
                color: #dc2626;
                margin-top: 0;
                font-size: 1.3rem;
                display: flex;
                align-items: center;
                gap: 0.5rem;
            }

            p {
                font-size: 0.92rem;
                line-height: 1.6;
                color: #475569;
            }

            .err-code {
                background: #fee2e2;
                color: #991b1b;
                padding: 0.75rem 1rem;
                border-radius: 8px;
                font-family: monospace;
                font-size: 0.85rem;
                word-break: break-all;
                margin: 1rem 0;
            }

            .tips {
                background: #f1f5f9;
                padding: 1rem;
                border-radius: 8px;
                font-size: 0.85rem;
                line-height: 1.6;
            }

            .tips ol {
                margin: 0.5rem 0 0;
                padding-left: 1.25rem;
            }

            .btn {
                display: inline-block;
                margin-top: 1.25rem;
                background: #2563eb;
                color: #fff;
                padding: 0.65rem 1.25rem;
                border-radius: 8px;
                text-decoration: none;
                font-weight: 600;
                font-size: 0.9rem;
            }
        </style>
    </head>

    <body>
        <div class="err-card">
            <h2>
                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <circle cx="12" cy="12" r="10" />
                    <line x1="12" y1="8" x2="12" y2="12" />
                    <line x1="12" y1="16" x2="12.01" y2="16" />
                </svg>
                Koneksi Database Gagal
            </h2>
            <p>Aplikasi tidak dapat terhubung ke database MySQL. Jika Anda baru mendeploy ke hosting, periksa pengaturan database berikut:</p>
            <div class="err-code"><?= htmlspecialchars($e->getMessage()) ?></div>
            <div class="tips">
                <strong>Panduan Periksa Hosting (InfinityFree / cPanel):</strong>
                <ol>
                    <li>Buka <strong>Control Panel</strong> hosting Anda &gt; menu <strong>MySQL Databases</strong>.</li>
                    <li>Pastikan <strong>MySQL Hostname</strong> (contoh: <code>sql101.infinityfree.com</code> atau nomor server akun Anda) sudah tepat.</li>
                    <li>Pastikan <strong>Username</strong>, <strong>Password</strong>, dan <strong>Database Name</strong> sesuai.</li>
                    <li>Buat file <code>config_local.php</code> di hosting atau ubah kredensial di <code>config.php</code>.</li>
                    <li>Pastikan tabel sudah diimport via <strong>phpMyAdmin</strong> menggunakan file <code>database.sql</code>.</li>
                </ol>
            </div>
            <a href="javascript:location.reload()" class="btn">Coba Muat Ulang</a>
        </div>
    </body>

    </html>
<?php
    exit;
}
// ─────────────────────────────────────────────────────────────────────

function isLoggedIn()
{
    return isset($_SESSION['user_id']);
}

function requireLogin()
{
    if (!isLoggedIn()) {
        header('Location: ' . BASE_URL . '/auth/login');
        exit;
    }
}

function getUser()
{
    global $conn;
    if (!isLoggedIn()) return null;
    $stmt = $conn->prepare('SELECT * FROM users WHERE id = ?');
    $stmt->bind_param('i', $_SESSION['user_id']);
    $stmt->execute();
    return $stmt->get_result()->fetch_assoc();
}

function cleanReturnUrl($url)
{
    if (empty($url) || !is_string($url)) return '';
    $url = trim($url);
    $url = html_entity_decode($url, ENT_QUOTES, 'UTF-8');
    $url = str_replace('&amp;', '&', $url);
    if (str_starts_with($url, '/')) {
        if (preg_match('/[?&]id=(?:0|&|$)/', $url)) {
            return '';
        }
        return $url;
    }
    return '';
}

function redirect($path)
{
    $path = str_replace('&amp;', '&', $path);
    $targetUrl = (defined('BASE_URL') && BASE_URL !== '' && str_starts_with($path, BASE_URL)) ? $path : (BASE_URL . $path);

    $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest')
              || (!empty($_POST['ajax']) || !empty($_GET['ajax']))
              || (isset($_SERVER['HTTP_ACCEPT']) && str_contains($_SERVER['HTTP_ACCEPT'], 'application/json'));

    if ($isAjax) {
        $error = flash('error');
        $success = flash('success');
        $info = flash('info');

        header('Content-Type: application/json; charset=utf-8');
        echo json_encode([
            'success' => empty($error),
            'message' => $error ?: ($success ?: ($info ?: 'Berhasil diproses')),
            'status'  => $error ? 'error' : 'success',
            'redirect' => $targetUrl
        ]);
        exit;
    }

    header('Location: ' . $targetUrl);
    exit;
}

function sanitize($data)
{
    global $conn;
    return $conn->real_escape_string(htmlspecialchars(trim($data)));
}

function flash($key, $message = null)
{
    if ($message !== null) {
        $_SESSION['flash'][$key] = $message;
    } else {
        $msg = $_SESSION['flash'][$key] ?? null;
        unset($_SESSION['flash'][$key]);
        return $msg;
    }
}
