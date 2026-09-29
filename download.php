<?php
require_once __DIR__ . '/config.php';
requireLogin();

$userId     = $_SESSION['user_id'];
$uploadId   = (int)($_GET['id'] ?? 0);
$sqId       = (int)($_GET['sq_id'] ?? 0);
$sqType     = $_GET['type'] ?? 'soal';

// Download berkas lampiran soal atau jawaban dari study_questions
if ($sqId > 0) {
    $q = $conn->query("SELECT * FROM study_questions WHERE id = $sqId AND user_id = $userId")->fetch_assoc();
    if (!$q) {
        flash('error', 'Akses ditolak atau berkas tidak ditemukan.');
        redirect('/dashboard/');
    }
    $pathCol = ($sqType === 'jawaban') ? ($q['file_jawaban'] ?? '') : ($q['file_soal'] ?? '');
    $nameCol = ($sqType === 'jawaban') ? ($q['nama_file_jawaban'] ?? 'berkas_jawaban') : ($q['nama_file_soal'] ?? 'berkas_soal');
    if (empty($pathCol)) {
        flash('error', 'Berkas fisik tidak tercantum.');
        redirect('/dashboard/');
    }
    $filePath = __DIR__ . '/uploads/' . $pathCol;
    if (!file_exists($filePath)) {
        flash('error', 'File fisik tidak ditemukan di server.');
        redirect('/dashboard/');
    }
    $mime = function_exists('mime_content_type') ? @mime_content_type($filePath) : 'application/octet-stream';
    header('Content-Type: ' . ($mime ?: 'application/octet-stream'));
    header('Content-Disposition: attachment; filename="' . addslashes($nameCol) . '"');
    header('Content-Length: ' . filesize($filePath));
    header('Cache-Control: no-cache, no-store, must-revalidate');
    header('Pragma: no-cache');
    header('Expires: 0');
    ob_clean();
    flush();
    readfile($filePath);
    exit;
}

if (!$uploadId) {
    flash('error', 'File tidak ditemukan.');
    redirect('/kuliah/');
}

// Only allow download of files belonging to this user
$upload = $conn->query("SELECT * FROM uploads WHERE id = $uploadId AND user_id = $userId")->fetch_assoc();

if (!$upload) {
    flash('error', 'Akses ditolak atau file tidak ditemukan.');
    redirect('/kuliah/');
}

$filePath = __DIR__ . '/uploads/' . $upload['path_file'];

if (!file_exists($filePath)) {
    flash('error', 'File fisik tidak ditemukan di server.');
    redirect('/kuliah/detail?id=' . $upload['course_id']);
}

// Deliver file to browser
$mime     = $upload['mime_type'] ?: 'application/octet-stream';
$fileName = $upload['nama_file'];

header('Content-Type: ' . $mime);
header('Content-Disposition: attachment; filename="' . addslashes($fileName) . '"');
header('Content-Length: ' . filesize($filePath));
header('Cache-Control: no-cache, no-store, must-revalidate');
header('Pragma: no-cache');
header('Expires: 0');
ob_clean();
flush();
readfile($filePath);
exit;
