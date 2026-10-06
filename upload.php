<?php
require_once __DIR__ . '/config.php';
requireLogin();

$userId = $_SESSION['user_id'];

if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
    redirect('/dashboard/');
}

$courseId     = !empty($_POST['course_id']) ? (int)$_POST['course_id'] : null;
$taskId       = !empty($_POST['course_task_id']) ? (int)$_POST['course_task_id'] : (!empty($_POST['task_id']) ? (int)$_POST['task_id'] : null);
$orgId        = !empty($_POST['org_id']) ? (int)$_POST['org_id'] : null;
$orgTaskId    = !empty($_POST['org_task_id']) ? (int)$_POST['org_task_id'] : null;
$tipe         = in_array($_POST['tipe'] ?? '', ['soal', 'materi', 'jawaban', 'notulensi', 'panduan', 'lainnya']) ? $_POST['tipe'] : 'materi';
$judul        = sanitize($_POST['judul'] ?? '');
$catatan      = sanitize($_POST['catatan'] ?? '');
$modeUpload   = sanitize($_POST['mode_upload'] ?? 'file'); // 'file' atau 'link'
$linkUrl      = trim($_POST['link_url'] ?? '');
$customReturn = cleanReturnUrl($_POST['return_url'] ?? ($_POST['return'] ?? ''));

// Paket ujian (UTS / UAS) — hanya relevan untuk materi kuliah
$examId = 0;
if ($tipe === 'materi' && !empty($_POST['exam_id'])) {
    $examCheck = $conn->query("SELECT id FROM course_exams WHERE id = " . (int)$_POST['exam_id'] . " AND user_id = $userId")->fetch_assoc();
    if ($examCheck) {
        $examId = (int)$_POST['exam_id'];
    }
}
$examIdDb = $examId > 0 ? $examId : null;

// Tentukan default returnUrl
if (!empty($customReturn) && str_starts_with($customReturn, '/')) {
    $returnUrl = $customReturn;
} elseif (!empty($orgTaskId) && $orgTaskId > 0) {
    $returnUrl = '/tugas/detail?type=org&id=' . $orgTaskId;
} elseif (!empty($orgId) && $orgId > 0) {
    $returnUrl = '/organisasi/detail?id=' . $orgId;
} elseif (!empty($taskId) && $taskId > 0) {
    $returnUrl = '/tugas/detail?type=course&id=' . $taskId;
} elseif (!empty($courseId) && $courseId > 0) {
    $returnUrl = '/kuliah/detail?id=' . $courseId . '&tab=' . ($tipe === 'materi' ? 'materi' : 'files');
} else {
    $returnUrl = '/dashboard/';
}

// Validasi kepemilikan
if ($courseId) {
    $course = $conn->query("SELECT id FROM courses WHERE id = $courseId AND user_id = $userId")->fetch_assoc();
    if (!$course) {
        flash('error', 'Mata kuliah tidak ditemukan atau akses ditolak.');
        redirect('/kuliah/');
    }
}
if ($orgId) {
    $org = $conn->query("SELECT id FROM organisations WHERE id = $orgId AND user_id = $userId")->fetch_assoc();
    if (!$org) {
        flash('error', 'Organisasi tidak ditemukan atau akses ditolak.');
        redirect('/organisasi/');
    }
}

if (empty($judul)) {
    flash('error', 'Judul berkas / tautan wajib diisi.');
    redirect($returnUrl);
}

// ── KONDISI 1: PENGUMPULAN BERUPA TAUTAN / LINK ONLINE (Misal Video YouTube / Drive) ──
$hasFile = isset($_FILES['file']) && $_FILES['file']['error'] === UPLOAD_ERR_OK;

if (!empty($linkUrl) && (!$hasFile || $modeUpload === 'link')) {
    // Normalisasi format URL jika belum diawali http:// atau https://
    if (!preg_match('~^(?:f|ht)tps?://~i', $linkUrl)) {
        $linkUrl = 'https://' . $linkUrl;
    }

    if (!filter_var($linkUrl, FILTER_VALIDATE_URL)) {
        flash('error', 'Format tautan / link URL tidak valid. Mohon periksa kembali.');
        redirect($returnUrl);
    }

    $parsedHost = strtolower(parse_url($linkUrl, PHP_URL_HOST) ?? '');
    $linkName = 'Tautan Eksternal';
    if (str_contains($parsedHost, 'youtube.com') || str_contains($parsedHost, 'youtu.be')) {
        $linkName = 'Video YouTube';
    } elseif (str_contains($parsedHost, 'drive.google.com')) {
        $linkName = 'Google Drive';
    } elseif (str_contains($parsedHost, 'loom.com')) {
        $linkName = 'Video Loom';
    } elseif (str_contains($parsedHost, 'docs.google.com')) {
        $linkName = 'Google Docs';
    } elseif (str_contains($parsedHost, 'canva.com')) {
        $linkName = 'Proyek Canva';
    } elseif (str_contains($parsedHost, 'figma.com')) {
        $linkName = 'Desain Figma';
    } elseif (str_contains($parsedHost, 'github.com')) {
        $linkName = 'Repositori GitHub';
    } elseif (!empty($parsedHost)) {
        $linkName = 'Link ' . $parsedHost;
    }

    $zeroSize = 0;
    $mimeType = 'url';
    $emptyPath = '';

    $stmt = $conn->prepare('INSERT INTO uploads (course_task_id, course_id, org_task_id, org_id, user_id, tipe, judul, catatan, nama_file, path_file, link_url, ukuran_file, mime_type, exam_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)');
    if ($stmt) {
        $stmt->bind_param('iiiiissssssisi', $taskId, $courseId, $orgTaskId, $orgId, $userId, $tipe, $judul, $catatan, $linkName, $emptyPath, $linkUrl, $zeroSize, $mimeType, $examIdDb);
        if ($stmt->execute()) {
            $typeLabels = ['soal' => 'Soal / Instruksi', 'materi' => 'Materi', 'jawaban' => 'Hasil / Jawaban Video', 'notulensi' => 'Notulensi'];
            flash('success', ($typeLabels[$tipe] ?? 'Tautan') . ' "' . htmlspecialchars($judul) . '" berhasil disimpan.');
        } else {
            flash('error', 'Gagal menyimpan tautan ke database: ' . $conn->error);
        }
    } else {
        flash('error', 'Gagal memproses data unggahan.');
    }

    redirect($returnUrl);
    exit;
}

// ── KONDISI 2: PENGUNGGAHAN FILE FISIK DOKUMEN ──
if (!$hasFile) {
    flash('error', 'Silakan pilih file untuk diunggah atau masukkan tautan/link URL.');
    redirect($returnUrl);
}

$errCodes = [
    UPLOAD_ERR_INI_SIZE   => 'Ukuran file melebihi batas server.',
    UPLOAD_ERR_FORM_SIZE  => 'Ukuran file melebihi batas form.',
    UPLOAD_ERR_PARTIAL    => 'File hanya terupload sebagian.',
    UPLOAD_ERR_NO_FILE    => 'Tidak ada file yang dipilih.',
    UPLOAD_ERR_NO_TMP_DIR => 'Folder sementara tidak tersedia.',
    UPLOAD_ERR_CANT_WRITE => 'Gagal menyimpan file.',
];
if ($_FILES['file']['error'] !== UPLOAD_ERR_OK) {
    flash('error', $errCodes[$_FILES['file']['error']] ?? 'Terjadi kesalahan saat upload file.');
    redirect($returnUrl);
}

$allowedMimes = [
    'application/pdf',
    'application/msword',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    'application/vnd.ms-powerpoint',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation',
    'application/vnd.ms-excel',
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
    'image/jpeg',
    'image/png',
    'image/gif',
    'image/webp',
    'video/mp4',
    'video/quicktime',
    'application/zip',
    'application/x-zip-compressed',
    'text/plain',
];

$allowedExts = ['pdf','doc','docx','ppt','pptx','xls','xlsx','jpg','jpeg','png','gif','webp','mp4','mov','zip','txt'];
$maxSize = 25 * 1024 * 1024; // 25 MB

$file     = $_FILES['file'];
$origName = basename($file['name']);
$ext      = strtolower(pathinfo($origName, PATHINFO_EXTENSION));
$size     = $file['size'];
$tmpPath  = $file['tmp_name'];

// Check real MIME
$finfo    = finfo_open(FILEINFO_MIME_TYPE);
$realMime = finfo_file($finfo, $tmpPath);
finfo_close($finfo);

if (!in_array($ext, $allowedExts)) {
    flash('error', 'Tipe file tidak diizinkan. Gunakan PDF, DOCX, PPTX, XLS, JPG, PNG, MP4, atau ZIP.');
    redirect($returnUrl);
}

if (!in_array($realMime, $allowedMimes)) {
    flash('error', 'Format file tidak valid atau tidak aman.');
    redirect($returnUrl);
}

if ($size > $maxSize) {
    flash('error', 'Ukuran file melebihi batas maksimum 25 MB.');
    redirect($returnUrl);
}

// Build safe filename
$safeBase    = preg_replace('/[^a-z0-9_\-]/i', '_', pathinfo($origName, PATHINFO_FILENAME));
$uniqueName  = date('Ymd_His') . '_' . $userId . '_' . substr($safeBase, 0, 40) . '.' . $ext;
$uploadDir   = __DIR__ . '/uploads/';
$destPath    = $uploadDir . $uniqueName;

if (!is_dir($uploadDir)) {
    mkdir($uploadDir, 0755, true);
}

if (!move_uploaded_file($tmpPath, $destPath)) {
    flash('error', 'Gagal memindahkan file ke server.');
    redirect($returnUrl);
}

// Save to DB
$stmt = $conn->prepare('INSERT INTO uploads (course_task_id, course_id, org_task_id, org_id, user_id, tipe, judul, catatan, nama_file, path_file, link_url, ukuran_file, mime_type, exam_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)');
if ($stmt) {
    $stmt->bind_param('iiiiissssssisi', $taskId, $courseId, $orgTaskId, $orgId, $userId, $tipe, $judul, $catatan, $origName, $uniqueName, $linkUrl, $size, $realMime, $examIdDb);
    if ($stmt->execute()) {
        $typeLabels = ['soal' => 'Soal', 'materi' => 'Materi', 'jawaban' => 'Jawaban', 'notulensi' => 'Notulensi'];
        flash('success', ($typeLabels[$tipe] ?? 'Berkas') . ' "' . htmlspecialchars($judul) . '" berhasil diunggah.');
    } else {
        @unlink($destPath);
        flash('error', 'Gagal menyimpan data berkas ke database: ' . $conn->error);
    }
} else {
    @unlink($destPath);
    flash('error', 'Gagal menyiapkan query upload.');
}

redirect($returnUrl);
