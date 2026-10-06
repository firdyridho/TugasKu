<?php
$pageTitle = 'Detail Mata Kuliah';
require_once __DIR__ . '/../config.php';
requireLogin();

$userId   = $_SESSION['user_id'];
$courseId = (int)($_GET['id'] ?? ($_GET['amp;id'] ?? 0));
$activeTab = $_GET['tab'] ?? 'tugas'; // tugas | materi | ujian | files | riwayat

$course = $conn->query("SELECT * FROM courses WHERE id = $courseId AND user_id = $userId")->fetch_assoc();
if (!$course) {
    flash('error', 'Mata kuliah tidak ditemukan.');
    redirect('/kuliah/');
}

if (isset($_GET['delete_task'])) {
    $taskId = (int)$_GET['delete_task'];
    $conn->query("UPDATE uploads SET course_task_id = NULL WHERE course_task_id = $taskId AND user_id = $userId");
    $conn->query("DELETE FROM study_questions WHERE (course_task_id = $taskId OR (task_type = 'course' AND task_id = $taskId)) AND user_id = $userId");
    $conn->query("DELETE FROM course_tasks WHERE id = $taskId AND user_id = $userId");
    if (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) || isset($_GET['ajax'])) {
        header('Content-Type: application/json; charset=utf-8');
        echo json_encode(['success' => true, 'message' => 'Tugas kuliah berhasil dihapus.', 'redirect' => '/kuliah/detail?id=' . $courseId . '&tab=tugas']);
        exit;
    }
    flash('success', 'Tugas kuliah berhasil dihapus.');
    redirect('/kuliah/detail?id=' . $courseId . '&tab=tugas');
}

$filter = $_GET['filter'] ?? 'all';
$whereFilter = '';
if ($filter === 'active') {
    $whereFilter = "AND ct.status != 'selesai'";
} elseif ($filter === 'belum') {
    $whereFilter = "AND ct.status = 'belum'";
} elseif ($filter === 'progres') {
    $whereFilter = "AND ct.status = 'progres'";
} elseif ($filter === 'done') {
    $whereFilter = "AND ct.status = 'selesai'";
}

$tasks = $conn->query("
    SELECT ct.* FROM course_tasks ct 
    WHERE ct.course_id = $courseId AND ct.user_id = $userId $whereFilter 
    ORDER BY 
        CASE ct.status WHEN 'progres' THEN 0 WHEN 'belum' THEN 1 ELSE 2 END,
        ct.deadline ASC
")->fetch_all(MYSQLI_ASSOC);


$countsRes = $conn->query("
    SELECT 
        COUNT(*) as total,
        SUM(CASE WHEN status = 'belum' THEN 1 ELSE 0 END) as belum,
        SUM(CASE WHEN status = 'progres' THEN 1 ELSE 0 END) as progres,
        SUM(CASE WHEN status = 'selesai' THEN 1 ELSE 0 END) as selesai
    FROM course_tasks 
    WHERE course_id = $courseId AND user_id = $userId
");
$counts = ($countsRes && ($cr = $countsRes->fetch_assoc())) ? $cr : ['total' => 0, 'belum' => 0, 'progres' => 0, 'selesai' => 0];

// Fetch uploads by type with joined task info
$matRes = @$conn->query("
    SELECT u.*, ct.judul AS task_judul, ct.deadline AS task_deadline, ct.status AS task_status
    FROM uploads u
    LEFT JOIN course_tasks ct ON (ct.id = u.course_task_id)
    WHERE u.course_id = $courseId AND u.user_id = $userId AND u.tipe = 'materi'
    ORDER BY u.created_at DESC
");
if (!$matRes) {
    $matRes = @$conn->query("SELECT *, NULL AS task_judul, NULL AS task_deadline, NULL AS task_status FROM uploads WHERE course_id = $courseId AND user_id = $userId AND tipe = 'materi' ORDER BY created_at DESC");
}
$materi = $matRes ? $matRes->fetch_all(MYSQLI_ASSOC) : [];

$soalRes = @$conn->query("
    SELECT u.*, ct.judul AS task_judul, ct.deadline AS task_deadline, ct.status AS task_status
    FROM uploads u
    LEFT JOIN course_tasks ct ON (ct.id = u.course_task_id)
    WHERE u.course_id = $courseId AND u.user_id = $userId AND u.tipe = 'soal'
    ORDER BY u.created_at DESC
");
if (!$soalRes) {
    $soalRes = @$conn->query("SELECT *, NULL AS task_judul, NULL AS task_deadline, NULL AS task_status FROM uploads WHERE course_id = $courseId AND user_id = $userId AND tipe = 'soal' ORDER BY created_at DESC");
}
$soal = $soalRes ? $soalRes->fetch_all(MYSQLI_ASSOC) : [];

$jawabanRes = @$conn->query("
    SELECT u.*, ct.judul AS task_judul, ct.deadline AS task_deadline, ct.status AS task_status
    FROM uploads u
    LEFT JOIN course_tasks ct ON (ct.id = u.course_task_id)
    WHERE u.course_id = $courseId AND u.user_id = $userId AND u.tipe = 'jawaban'
    ORDER BY u.created_at DESC
");
if (!$jawabanRes) {
    $jawabanRes = @$conn->query("SELECT *, NULL AS task_judul, NULL AS task_deadline, NULL AS task_status FROM uploads WHERE course_id = $courseId AND user_id = $userId AND tipe = 'jawaban' ORDER BY created_at DESC");
}
$jawaban = $jawabanRes ? $jawabanRes->fetch_all(MYSQLI_ASSOC) : [];

$allUploadsRes = @$conn->query("
    SELECT u.*, ct.judul AS task_judul, ct.deadline AS task_deadline, ct.status AS task_status
    FROM uploads u
    LEFT JOIN course_tasks ct ON (ct.id = u.course_task_id)
    WHERE u.course_id = $courseId AND u.user_id = $userId
    ORDER BY u.created_at DESC
");
if (!$allUploadsRes) {
    $allUploadsRes = @$conn->query("SELECT *, NULL AS task_judul, NULL AS task_deadline, NULL AS task_status FROM uploads WHERE course_id = $courseId AND user_id = $userId ORDER BY created_at DESC");
}
$allUploads = $allUploadsRes ? $allUploadsRes->fetch_all(MYSQLI_ASSOC) : [];

// Pastikan tabel study_questions ada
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

$sqRes = @$conn->query("
    SELECT sq.*, ct.judul AS task_judul, ct.deadline AS task_deadline, ct.status AS task_status 
    FROM study_questions sq
    LEFT JOIN course_tasks ct ON (ct.id = sq.task_id AND sq.task_type = 'course')
    WHERE sq.user_id = $userId AND (sq.course_id = $courseId OR (sq.task_type = 'course' AND ct.course_id = $courseId))
    ORDER BY sq.created_at DESC
");
if (!$sqRes) {
    $sqRes = @$conn->query("
        SELECT sq.*, NULL AS task_judul, NULL AS task_deadline, NULL AS task_status 
        FROM study_questions sq
        WHERE sq.user_id = $userId AND sq.course_id = $courseId
        ORDER BY sq.created_at DESC
    ");
}
$studyQuestions = $sqRes ? $sqRes->fetch_all(MYSQLI_ASSOC) : [];

$allTasksRes = $conn->query("SELECT id, judul, deadline, status FROM course_tasks WHERE course_id = $courseId AND user_id = $userId ORDER BY deadline ASC, id DESC");
$allCourseTasks = $allTasksRes ? $allTasksRes->fetch_all(MYSQLI_ASSOC) : [];

// ── Paket Ujian: UTS & UAS (maksimal 1 paket per tipe per mata kuliah) ──
$examRes = @$conn->query("SELECT * FROM course_exams WHERE course_id = $courseId AND user_id = $userId ORDER BY FIELD(tipe, 'uts', 'uas')");
$exams = is_object($examRes) ? $examRes->fetch_all(MYSQLI_ASSOC) : [];

$examByTipe = ['uts' => null, 'uas' => null];
$examLabelById = [];
$examClassById = [];
foreach ($exams as $exr) {
    $examByTipe[$exr['tipe']] = $exr;
    $examLabelById[(int)$exr['id']] = strtoupper($exr['tipe']);
    $examClassById[(int)$exr['id']] = $exr['tipe'] === 'uts' ? 'badge-red' : 'badge-yellow';
}

// Kelompokkan materi & soal yang sudah ditautkan ke paket ujian
$examMateri = [];
$examSoal = [];
$examMateriCount = ['uts' => 0, 'uas' => 0];
$examSoalCount = ['uts' => 0, 'uas' => 0];
$materiUtsCount = 0;
$materiUasCount = 0;
foreach ($materi as $mi => $mv) {
    $eId = (int)($mv['exam_id'] ?? 0);
    if ($eId > 0) {
        $examMateri[$eId][] = $mv;
        if (isset($examByTipe['uts']['id']) && (int)$examByTipe['uts']['id'] === $eId) $materiUtsCount++;
        if (isset($examByTipe['uas']['id']) && (int)$examByTipe['uas']['id'] === $eId) $materiUasCount++;
    }
}
$soalUtsCount = 0;
$soalUasCount = 0;
foreach ($studyQuestions as $sq) {
    $eId = (int)($sq['exam_id'] ?? 0);
    if ($eId > 0) {
        $examSoal[$eId][] = $sq;
        if (isset($examByTipe['uts']['id']) && (int)$examByTipe['uts']['id'] === $eId) $soalUtsCount++;
        if (isset($examByTipe['uas']['id']) && (int)$examByTipe['uas']['id'] === $eId) $soalUasCount++;
    }
}
$examLinkedTotal = $materiUtsCount + $materiUasCount + $soalUtsCount + $soalUasCount;

// Struktur blok paket (dipakai tab UTS & UAS + modal pengaturan/tautan)
$examBlocks = [];
foreach (['uts', 'uas'] as $tipeExam) {
    $ex = $examByTipe[$tipeExam];
    $exId = $ex ? (int)$ex['id'] : 0;
    $examBlocks[$tipeExam] = [
        'exam'   => $ex,
        'id'     => $exId,
        'label'  => strtoupper($tipeExam),
        'color'  => $tipeExam === 'uts' ? '#ef4444' : '#f59e0b',
        'materi' => $exId ? ($examMateri[$exId] ?? []) : [],
        'soal'   => $exId ? ($examSoal[$exId] ?? []) : [],
    ];
}

// Hitung keterhubungan tugas dengan soal & upload
$taskQuestionCount = [];
foreach ($studyQuestions as $sq) {
    if (!empty($sq['task_id']) && ($sq['task_type'] ?? 'course') === 'course') {
        $taskQuestionCount[$sq['task_id']] = ($taskQuestionCount[$sq['task_id']] ?? 0) + 1;
    }
}
$taskUploadCount = [];
foreach ($allUploads as $u) {
    if (!empty($u['course_task_id'])) {
        $taskUploadCount[$u['course_task_id']] = ($taskUploadCount[$u['course_task_id']] ?? 0) + 1;
    }
}

$linkedQuestionsCount = 0;
$standaloneQuestionsCount = 0;
foreach ($studyQuestions as $sq) {
    if (!empty($sq['task_id']) && ($sq['task_type'] ?? 'course') === 'course') {
        $linkedQuestionsCount++;
    } else {
        $standaloneQuestionsCount++;
    }
}

require_once __DIR__ . '/../includes/header.php';

function formatFileSize($bytes) {
    if ($bytes >= 1048576) return number_format($bytes / 1048576, 1) . ' MB';
    if ($bytes >= 1024)    return number_format($bytes / 1024, 1) . ' KB';
    return $bytes . ' B';
}

function fileIcon($mime, $linkUrl = '') {
    $mime = $mime ?? '';
    $linkUrl = strtolower($linkUrl ?? '');
    if (!empty($linkUrl) || $mime === 'url') {
        if (str_contains($linkUrl, 'youtube.com') || str_contains($linkUrl, 'youtu.be')) {
            return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#ef4444" stroke-width="2"><path d="M22.54 6.42a2.78 2.78 0 0 0-1.94-2C18.88 4 12 4 12 4s-6.88 0-8.6.46a2.78 2.78 0 0 0-1.94 2A29 29 0 0 0 1 11.75a29 29 0 0 0 .46 5.33A2.78 2.78 0 0 0 3.4 19c1.72.46 8.6.46 8.6.46s6.88 0 8.6-.46a2.78 2.78 0 0 0 1.94-2 29 29 0 0 0 .46-5.25 29 29 0 0 0-.46-5.33z"/><polygon points="9.75 15.02 15.5 11.75 9.75 8.48 9.75 15.02"/></svg>';
        }
        if (str_contains($linkUrl, 'drive.google.com')) {
            return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#2563eb" stroke-width="2"><path d="M12 2L2 19h20L12 2z"/><line x1="2" y1="19" x2="12" y2="2"/></svg>';
        }
        return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#6366f1" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>';
    }
    if (str_contains($mime, 'pdf')) return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>';
    if (str_contains($mime, 'image')) return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><polyline points="21 15 16 10 5 21"/></svg>';
    if (str_contains($mime, 'video')) return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#ef4444" stroke-width="2"><polygon points="23 7 16 12 23 17 23 7"/><rect x="1" y="5" width="15" height="14" rx="2" ry="2"/></svg>';
    if (str_contains($mime, 'powerpoint') || str_contains($mime, 'presentation')) return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="2" y="3" width="20" height="14" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>';
    if (str_contains($mime, 'zip')) return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/></svg>';
    return '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>';
}
?>

<div class="page-header">
    <div>
        <a href="<?= BASE_URL ?>/kuliah/" class="btn btn-ghost btn-sm" style="margin-bottom: 0.5rem; padding-left: 0; color: var(--text-muted);">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
            Kembali ke Jadwal Kuliah
        </a>
        <div style="display: flex; align-items: center; gap: 0.75rem; flex-wrap: wrap; max-width: 100%;">
            <h1 class="truncate" style="margin: 0; max-width: 600px;" title="<?= htmlspecialchars($course['nama_mk']) ?>"><?= htmlspecialchars($course['nama_mk']) ?></h1>
            <span class="badge badge-blue"><?= ucfirst($course['hari']) ?></span>
            <span class="badge badge-gray"><?= substr($course['jam_mulai'], 0, 5) ?> - <?= substr($course['jam_selesai'], 0, 5) ?> WIB</span>
            <?php if ($course['kelas']): ?>
                <span class="badge badge-purple">Kelas <?= htmlspecialchars($course['kelas']) ?></span>
            <?php endif; ?>
        </div>
        <p style="margin-top: 0.35rem;" class="truncate" title="<?= htmlspecialchars($course['dosen'] ?: 'Dosen belum ditentukan') ?> &bull; Ruang <?= htmlspecialchars($course['ruang'] ?: 'TBA') ?>">
            <?= htmlspecialchars($course['dosen'] ?: 'Dosen belum ditentukan') ?> 
            &bull; Ruang <?= htmlspecialchars($course['ruang'] ?: 'TBA') ?>
        </p>
    </div>
    <div class="header-actions">
        <button class="btn btn-primary" onclick="openModal('addCourseTaskModal')">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            Tambah Tugas
        </button>
    </div>
</div>

<!-- Tab Navigation -->
<div class="detail-tabs" style="margin-bottom: 2rem;">
    <a href="?id=<?= $courseId ?>&tab=tugas" class="detail-tab <?= $activeTab === 'tugas' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
        Tugas <span class="detail-tab-count"><?= (int)$counts['total'] ?></span>
    </a>
    <a href="?id=<?= $courseId ?>&tab=materi" class="detail-tab <?= $activeTab === 'materi' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>
        Materi <span class="detail-tab-count"><?= count($materi) ?></span>
    </a>
    <a href="?id=<?= $courseId ?>&tab=ujian" class="detail-tab <?= $activeTab === 'ujian' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/><line x1="8" y1="7" x2="16" y2="7"/><line x1="8" y1="11" x2="14" y2="11"/></svg>
        UTS &amp; UAS <span class="detail-tab-count"><?= $examLinkedTotal ?></span>
    </a>
    <a href="?id=<?= $courseId ?>&tab=files" class="detail-tab <?= $activeTab === 'files' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
        Soal &amp; Jawaban <span class="detail-tab-count"><?= count($studyQuestions) ?></span>
    </a>
    <a href="?id=<?= $courseId ?>&tab=riwayat" class="detail-tab <?= $activeTab === 'riwayat' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
        Semua Riwayat <span class="detail-tab-count"><?= count($allUploads) ?></span>
    </a>
</div>

<!-- ===== TAB: TUGAS ===== -->
<?php if ($activeTab === 'tugas'): ?>
<div style="background: linear-gradient(135deg, rgba(2, 132, 199, 0.08) 0%, rgba(99, 102, 241, 0.08) 100%); border: 1px solid rgba(2, 132, 199, 0.22); border-radius: 12px; padding: 0.9rem 1.25rem; margin-bottom: 1.25rem; display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap;">
    <div style="display: flex; align-items: center; gap: 0.85rem;">
        <div style="display: flex; align-items: center; justify-content: center; width: 36px; height: 36px; border-radius: 10px; background: var(--accent); color: #fff; flex-shrink: 0; box-shadow: 0 2px 8px rgba(2, 132, 199, 0.3);">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
        </div>
        <div style="font-size: 0.88rem; color: var(--text-primary); line-height: 1.45;">
            <strong>Alur Kerja:</strong> Buat tugas kuliah terlebih dahulu. Setelah dibuat, klik <strong>Buka Detail</strong> untuk mengisi butir soal &amp; kunci jawaban tugas serta mengunggah berkas penunjang.
        </div>
    </div>
    <button class="btn btn-primary btn-sm" onclick="openModal('addCourseTaskModal')">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
        + Tambah Tugas
    </button>
</div>

<div class="filter-bar">
    <div class="tabs">
        <a href="?id=<?= $courseId ?>&tab=tugas&filter=all" class="tab <?= $filter === 'all' ? 'active' : '' ?>">
            Semua (<?= (int)$counts['total'] ?>)
        </a>
        <a href="?id=<?= $courseId ?>&tab=tugas&filter=belum" class="tab <?= $filter === 'belum' ? 'active' : '' ?>">
            Belum (<?= (int)$counts['belum'] ?>)
        </a>
        <a href="?id=<?= $courseId ?>&tab=tugas&filter=progres" class="tab <?= $filter === 'progres' ? 'active' : '' ?>">
            Dikerjakan (<?= (int)$counts['progres'] ?>)
        </a>
        <a href="?id=<?= $courseId ?>&tab=tugas&filter=done" class="tab <?= $filter === 'done' ? 'active' : '' ?>">
            Selesai (<?= (int)$counts['selesai'] ?>)
        </a>
    </div>
    <div class="search-box">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
        <input type="text" class="search-input" placeholder="Cari tugas..." data-search-target=".task-item" data-search-empty="searchEmpty">
    </div>
</div>
<div id="searchEmpty" style="display: none; text-align: center; padding: 3rem 1rem; color: var(--text-muted);">Tidak ada tugas yang sesuai pencarian.</div>

<?php if (empty($tasks)): ?>
    <div class="empty-state">
        <div class="empty-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
        </div>
        <h3>Belum Ada Tugas</h3>
        <p>Catat pekerjaan rumah, laporan, kuis, atau tugas proyek dari dosen pengampu.</p>
        <button class="btn btn-primary" onclick="openModal('addCourseTaskModal')">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            Tambah Tugas Sekarang
        </button>
    </div>
<?php else: ?>
    <div class="task-list">
        <?php foreach ($tasks as $task):
            $isDone   = ($task['status'] === 'selesai');
            $isProgres = ($task['status'] === 'progres');
            $urgencyClass = 'urgency-safe'; $urgencyLabel = '';
            if ($task['deadline']) {
                $deadlineTs = strtotime($task['deadline']);
                $diff = $deadlineTs - time();
                $diffDays = floor($diff / 86400);
                if ($isDone) { $urgencyClass = 'urgency-safe'; $urgencyLabel = 'Selesai'; }
                elseif ($diff < 0) { $urgencyClass = 'urgency-overdue'; $urgencyLabel = 'Terlewat'; }
                elseif ($diffDays == 0) { $urgencyClass = 'urgency-urgent'; $urgencyLabel = 'Hari Ini (' . date('H:i', $deadlineTs) . ')'; }
                elseif ($diffDays == 1) { $urgencyClass = 'urgency-soon'; $urgencyLabel = 'Besok'; }
                else { $urgencyClass = 'urgency-safe'; $urgencyLabel = $diffDays . ' hari lagi'; }
            }
            $statusLabel = 'Belum Mulai'; $statusClass = 'status-belum'; $nextStatus = 'progres';
            if ($task['status'] === 'progres') { $statusLabel = 'Dikerjakan'; $statusClass = 'status-progres'; $nextStatus = 'selesai'; }
            elseif ($task['status'] === 'selesai') { $statusLabel = 'Selesai'; $statusClass = 'status-selesai'; $nextStatus = 'belum'; }
            
            $qCount = $taskQuestionCount[$task['id']] ?? 0;
            $uCount = $taskUploadCount[$task['id']] ?? 0;
        ?>
            <div class="task-item">
                <a href="<?= BASE_URL ?>/proses?action=update_status&type=course&id=<?= $task['id'] ?>&status=<?= $nextStatus ?>&return=<?= urlencode('/kuliah/detail?id=' . $courseId . '&tab=tugas') ?>"
                   class="status-pill <?= $statusClass ?>" title="Klik untuk ubah status">
                    <?php if ($task['status'] === 'selesai'): ?>
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><polyline points="20 6 9 17 4 12"/></svg>
                    <?php elseif ($task['status'] === 'progres'): ?>
                        <span style="width:6px;height:6px;border-radius:50%;background:#0284c7;display:inline-block;"></span>
                    <?php else: ?>
                        <span style="width:6px;height:6px;border-radius:50%;background:#94a3b8;display:inline-block;"></span>
                    <?php endif; ?>
                    <?= $statusLabel ?>
                </a>

                <div class="task-content <?= $isDone ? 'task-item-done' : '' ?>" style="min-width: 0;">
                    <div style="display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap; margin-bottom: 0.25rem;">
                        <h4 style="margin: 0; max-width: 100%;" class="truncate" title="<?= htmlspecialchars($task['judul']) ?>"><?= htmlspecialchars($task['judul']) ?></h4>
                        <?php if ($qCount > 0 || $uCount > 0): ?>
                            <span class="badge badge-purple" style="font-size: 0.7rem; padding: 1px 7px; flex-shrink: 0;" title="Ada soal & berkas terhubung ke tugas ini">
                                <?= $qCount > 0 ? $qCount . ' Soal & Jawaban' : '' ?>
                                <?= ($qCount > 0 && $uCount > 0) ? ' &bull; ' : '' ?>
                                <?= $uCount > 0 ? $uCount . ' Berkas' : '' ?>
                            </span>
                        <?php endif; ?>
                    </div>
                    <?php if ($task['deskripsi']): ?>
                        <p class="truncate-2" title="<?= htmlspecialchars($task['deskripsi']) ?>"><?= htmlspecialchars(preg_replace('/\\s+/', ' ', trim($task['deskripsi']))) ?></p>
                    <?php endif; ?>
                </div>

                <div style="display: flex; align-items: center; gap: 0.85rem; flex-wrap: wrap;">
                    <?php if ($task['deadline']): ?>
                        <span class="task-deadline">
                            <span class="urgency-badge <?= $urgencyClass ?>"><?= $urgencyLabel ?></span>
                            <span><?= date('d M Y, H:i', strtotime($task['deadline'])) ?></span>
                        </span>
                    <?php endif; ?>
                    <?php if ($task['tempat_pengumpulan']): 
                        $tp = $task['tempat_pengumpulan'];
                        $isUrl = preg_match('~^https?://~i', $tp);
                    ?>
                        <?php if ($isUrl): ?>
                            <a href="<?= htmlspecialchars($tp) ?>" target="_blank" rel="noopener noreferrer" class="task-place-badge is-link" title="Buka Tautan: <?= htmlspecialchars($tp) ?>" style="max-width: 180px;">
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                <span class="task-place-text truncate-1"><?= htmlspecialchars($tp) ?></span>
                            </a>
                        <?php else: ?>
                            <span class="task-place-badge" title="Tempat Pengumpulan: <?= htmlspecialchars($tp) ?>" style="max-width: 180px;">
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>
                                <span class="task-place-text truncate-1"><?= htmlspecialchars($tp) ?></span>
                            </span>
                        <?php endif; ?>
                    <?php endif; ?>
                    <div style="display: flex; gap: 0.35rem; align-items: center;">
                        <a href="<?= BASE_URL ?>/tugas/detail?type=course&id=<?= $task['id'] ?>" class="btn btn-primary btn-sm" title="Buka Detail Tugas untuk kelola soal, jawaban & berkas">
                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
                            Buka Detail
                        </a>
                        <button type="button" class="btn btn-ghost btn-sm" 
                                data-task="<?= htmlspecialchars(json_encode($task), ENT_QUOTES, 'UTF-8') ?>" 
                                onclick="openEditCourseTaskModal(this)" title="Edit Tugas">
                            Edit
                        </button>
                        <a href="?id=<?= $courseId ?>&delete_task=<?= $task['id'] ?>&tab=tugas" class="btn btn-danger-ghost btn-sm" data-confirm="Hapus tugas &quot;<?= htmlspecialchars(addslashes($task['judul']), ENT_QUOTES) ?>&quot; secara permanen?">Hapus</a>
                    </div>
                </div>
            </div>
        <?php endforeach; ?>
    </div>
<?php endif; ?>

<!-- ===== TAB: MATERI ===== -->
<?php elseif ($activeTab === 'materi'): 
    $linkedMateriCount = 0;
    $generalMateriCount = 0;
    foreach ($materi as $m) {
        if (!empty($m['course_task_id'])) {
            $linkedMateriCount++;
        } else {
            $generalMateriCount++;
        }
    }
?>
<div class="upload-tab-header">
    <div>
        <h3 style="font-size: 1.1rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.3rem;">Materi Kuliah &amp; Dokumen Referensi</h3>
        <p style="font-size: 0.88rem; color: var(--text-secondary);">Upload slide, modul materi umum kuliah, atau tautkan berkas materi ke tugas tertentu.</p>
    </div>
    <button class="btn btn-primary btn-sm" onclick="openModal('uploadMateriModal')">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
        Upload Materi
    </button>
</div>

<div style="display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; flex-wrap: wrap; background: linear-gradient(135deg, rgba(239, 68, 68, 0.07) 0%, rgba(245, 158, 11, 0.07) 100%); border: 1px solid rgba(239, 68, 68, 0.2); border-radius: 12px; padding: 0.75rem 1.1rem; margin-bottom: 1.25rem;">
    <div style="font-size: 0.85rem; color: var(--text-secondary); line-height: 1.5;">
        <strong style="color: var(--text-primary);">Paket UTS &amp; UAS:</strong>
        Tentukan materi mana saja yang keluar di ujian, atur jadwalnya, dan kumpulkan soal latihannya.
    </div>
    <a href="?id=<?= $courseId ?>&tab=ujian" class="btn btn-secondary btn-sm" style="text-decoration: none; flex-shrink: 0;">
        Buka Tab UTS &amp; UAS &rarr;
    </a>
</div>

<?php if (empty($materi)): ?>
    <div class="empty-state" style="margin-top: 1.5rem;">
        <div class="empty-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>
        </div>
        <h3>Belum Ada Materi</h3>
        <p>Upload slide PPT, modul PDF, atau bahan ajar lainnya dari dosen.</p>
        <button class="btn btn-primary" onclick="openModal('uploadMateriModal')">Upload Materi Pertama</button>
    </div>
<?php else: ?>
    <!-- Sub-Filter Materi -->
    <div class="tabs materi-filter-tabs" style="margin-bottom: 1.25rem;">
        <button type="button" class="tab active" onclick="filterMateri('all', this)">
            Semua Materi (<?= count($materi) ?>)
        </button>
        <button type="button" class="tab" onclick="filterMateri('linked', this)">
            Terkait Tugas Kuliah (<?= $linkedMateriCount ?>)
        </button>
        <button type="button" class="tab" onclick="filterMateri('general', this)">
            Materi Umum Kuliah (<?= $generalMateriCount ?>)
        </button>
        <button type="button" class="tab" onclick="filterMateri('uts', this)" title="Materi yang keluar di paket UTS">
            ★ Paket UTS (<?= $materiUtsCount ?>)
        </button>
        <button type="button" class="tab" onclick="filterMateri('uas', this)" title="Materi yang keluar di paket UAS">
            ★ Paket UAS (<?= $materiUasCount ?>)
        </button>
    </div>

    <div class="upload-file-grid">
        <?php foreach ($materi as $f): 
            $isUrl = !empty($f['link_url']) || ($f['mime_type'] === 'url');
            $targetLink = $isUrl ? ($f['link_url'] ?: $f['path_file']) : (BASE_URL . '/download?id=' . $f['id']);
            $isLinked = !empty($f['course_task_id']);
            $matExamId = (int)($f['exam_id'] ?? 0);
            $matExamLabel = $examLabelById[$matExamId] ?? null;
            $matExamClass = $examClassById[$matExamId] ?? 'badge-gray';
        ?>
            <div class="upload-file-card materi-card-item" data-materi-type="<?= $isLinked ? 'linked' : 'general' ?>" data-materi-exam="<?= $matExamLabel ? strtolower($matExamLabel) : '' ?>">
                <div class="upload-file-icon type-materi"><?= fileIcon($f['mime_type'], $f['link_url'] ?? '') ?></div>
                <div class="upload-file-info" style="min-width: 0;">
                    <div class="upload-file-title truncate" title="<?= htmlspecialchars($f['judul']) ?>"><a href="<?= BASE_URL ?>/materi/detail?id=<?= $f['id'] ?>" style="color: inherit; text-decoration: none;" title="Buka Detail Materi"><?= htmlspecialchars($f['judul']) ?></a></div>
                    <div class="upload-file-meta">
                        <span class="truncate-1" style="max-width: 200px;" title="<?= htmlspecialchars($f['nama_file'] ?: '') ?>"><?= htmlspecialchars($f['nama_file'] ?: ($isUrl ? 'Tautan Online' : 'Berkas')) ?></span>
                        <span><?= $isUrl ? 'Tautan / Link' : formatFileSize($f['ukuran_file']) ?></span>
                        <span><?= date('d M Y', strtotime($f['created_at'])) ?></span>
                    </div>

                    <!-- Keterhubungan dengan Tugas & Paket Ujian -->
                    <div style="margin-top: 0.45rem; display: flex; align-items: center; gap: 0.4rem; flex-wrap: wrap;">
                        <?php if ($matExamLabel): ?>
                            <a href="?id=<?= $courseId ?>&tab=ujian" class="badge <?= $matExamClass ?>" style="font-size: 0.72rem; text-decoration: none;" title="Materi ini keluar pada paket <?= $matExamLabel ?> — buka tab UTS &amp; UAS">
                                <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg>
                                <?= $matExamLabel ?>
                            </a>
                        <?php endif; ?>
                        <?php if ($isLinked): ?>
                            <a href="<?= BASE_URL ?>/tugas/detail?type=course&id=<?= $f['course_task_id'] ?>" class="badge badge-blue truncate-1" style="font-size: 0.72rem; text-decoration: none; max-width: 240px;" title="Buka Detail Tugas: <?= htmlspecialchars($f['task_judul'] ?? '') ?>">
                                <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                Tugas: <?= htmlspecialchars(mb_strimwidth($f['task_judul'] ?? 'Tugas Kuliah', 0, 24, '...')) ?>
                            </a>
                            <?php if (!empty($f['task_deadline'])): ?>
                                <span class="urgency-badge urgency-safe" style="font-size: 0.68rem; padding: 1px 6px;">
                                    DL: <?= date('d M H:i', strtotime($f['task_deadline'])) ?>
                                </span>
                            <?php endif; ?>
                        <?php else: ?>
                            <span class="badge badge-gray" style="font-size: 0.7rem; color: var(--text-muted);">
                                Materi Umum Kuliah
                            </span>
                        <?php endif; ?>
                    </div>

                    <?php if ($isUrl): ?>
                        <div style="font-size: 0.78rem; color: var(--accent); margin-top: 5px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 280px;">
                            <a href="<?= htmlspecialchars($targetLink) ?>" target="_blank" rel="noopener noreferrer" style="color: inherit; text-decoration: underline;" title="<?= htmlspecialchars($targetLink) ?>">
                                <?= htmlspecialchars($targetLink) ?>
                            </a>
                        </div>
                    <?php endif; ?>

                    <?php if (!empty($f['catatan'])): ?>
                        <div style="margin-top: 0.6rem; padding: 0.45rem 0.75rem; background: var(--surface); border-left: 3px solid var(--accent); border-radius: 6px; font-size: 0.8rem; color: var(--text-secondary); line-height: 1.45;">
                            <strong style="color: var(--text-primary);"><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align: middle; margin-right: 3px;"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg> Catatan:</strong>
                            <div class="truncate-2" title="<?= htmlspecialchars($f['catatan']) ?>"><?= nl2br(htmlspecialchars($f['catatan'])) ?></div>
                        </div>
                    <?php endif; ?>
                </div>
                <div class="upload-file-actions">
                    <a href="<?= BASE_URL ?>/materi/detail?id=<?= $f['id'] ?>" class="btn btn-primary-ghost btn-sm" title="Buka Detail Materi">
                        Detail
                    </a>
                    <a href="<?= BASE_URL ?>/materi/detail?id=<?= $f['id'] ?>&edit=1" class="btn btn-ghost btn-sm" title="Edit Materi">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                        Edit
                    </a>
                    <a href="<?= BASE_URL ?>/proses?action=delete_upload&id=<?= $f['id'] ?>&course_id=<?= $courseId ?>&tab=materi" class="btn btn-danger-ghost btn-sm" data-confirm="Hapus materi &quot;<?= htmlspecialchars(addslashes($f['judul']), ENT_QUOTES) ?>&quot; secara permanen?">Hapus</a>
                </div>
            </div>
        <?php endforeach; ?>
    </div>
<?php endif; ?>

<!-- ===== TAB: UTS & UAS ===== -->
<?php elseif ($activeTab === 'ujian'):
?>
<div class="upload-tab-header">
    <div>
        <h3 style="font-size: 1.1rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.3rem;">Paket Ujian: UTS &amp; UAS</h3>
        <p style="font-size: 0.88rem; color: var(--text-secondary);">Tentukan materi apa saja yang keluar di UTS &amp; UAS, atur jadwalnya, lalu kumpulkan soal latihan ujiannya di satu tempat.</p>
    </div>
</div>

<!-- Dua Kartu Paket (UTS & UAS) -->
<div class="exam-packet-grid">
    <?php foreach ($examBlocks as $tipeExam => $blk): 
        $ex = $blk['exam'];
        $exId = $blk['id'];
        $exLabel = $blk['label'];
        $exColor = $blk['color'];
        $exTanggal = ($ex && !empty($ex['tanggal'])) ? $ex['tanggal'] : null;
        $exStatusClass = 'badge-gray';
        $exStatusText = 'Belum diatur';
        if ($ex) {
            if ($exTanggal) {
                $sisaDetik = strtotime($exTanggal) - time();
                if ($sisaDetik < 0) {
                    $exStatusClass = 'badge-gray';
                    $exStatusText = 'Sudah lewat';
                } elseif ($sisaDetik < 86400) {
                    $exStatusClass = 'badge-red';
                    $exStatusText = 'Hari ini';
                } elseif ($sisaDetik <= 7 * 86400) {
                    $exStatusClass = 'badge-red';
                    $exStatusText = floor($sisaDetik / 86400) . ' hari lagi';
                } else {
                    $exStatusClass = 'badge-green';
                    $exStatusText = floor($sisaDetik / 86400) . ' hari lagi';
                }
            } else {
                $exStatusClass = 'badge-yellow';
                $exStatusText = 'Jadwal belum ada';
            }
        }
    ?>
        <div class="exam-packet-card" style="--exam-color: <?= $exColor ?>;">
            <div class="exam-packet-head">
                <span class="exam-packet-badge"><?= $exLabel ?></span>
                <?php if ($ex): ?>
                    <span class="badge <?= $exStatusClass ?>" style="font-size: 0.7rem;"><?= $exStatusText ?></span>
                <?php endif; ?>
            </div>

            <h4 class="exam-packet-title">
                <?= $ex ? htmlspecialchars($ex['judul']) : 'Paket ' . $exLabel . ' Belum Dibuat' ?>
            </h4>

            <?php if ($ex && $exTanggal): ?>
                <div class="exam-packet-date">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
                    <?= date('d M Y, H:i', strtotime($exTanggal)) ?> WIB
                </div>
            <?php elseif ($ex): ?>
                <div class="exam-packet-date" style="color: var(--text-muted);">Jadwal ujian belum ditentukan.</div>
            <?php else: ?>
                <div class="exam-packet-date" style="color: var(--text-muted);">Buat paket untuk mulai menentukan materi &amp; soal <?= $exLabel ?>.</div>
            <?php endif; ?>

            <?php if ($ex && !empty($ex['deskripsi'])): ?>
                <p class="exam-packet-desc"><?= nl2br(htmlspecialchars($ex['deskripsi'])) ?></p>
            <?php endif; ?>

            <div class="exam-packet-stats">
                <div class="exam-stat">
                    <strong><?= count($blk['materi']) ?></strong>
                    <span>Materi Keluar</span>
                </div>
                <div class="exam-stat">
                    <strong><?= count($blk['soal']) ?></strong>
                    <span>Soal Latihan</span>
                </div>
            </div>

            <div class="exam-packet-actions">
                <?php if (!$ex): ?>
                    <button type="button" class="btn btn-primary btn-sm" onclick="openModal('examSettingModal_<?= $tipeExam ?>')">
                        Buat &amp; Atur Paket <?= $exLabel ?>
                    </button>
                    <a href="?id=<?= $courseId ?>&tab=materi" class="btn btn-secondary btn-sm" style="text-decoration: none;">
                        Lihat Materi Kuliah
                    </a>
                <?php else: ?>
                    <button type="button" class="btn btn-primary btn-sm" onclick="openModal('examLinksModal_<?= $exId ?>')">
                        Kelola Isi (<?= count($blk['materi']) + count($blk['soal']) ?>)
                    </button>
                    <button type="button" class="btn btn-secondary btn-sm" onclick="prefillExamQuestion('<?= $exId ?>', '<?= $tipeExam ?>')">
                        + Soal Latihan
                    </button>
                    <button type="button" class="btn btn-ghost btn-sm" onclick="openModal('examSettingModal_<?= $tipeExam ?>')">
                        Edit Jadwal
                    </button>
                <?php endif; ?>
            </div>
        </div>
    <?php endforeach; ?>
</div>

<!-- Materi Keluaran UTS & UAS -->
<div style="margin-top: 2rem;">
    <div style="display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; flex-wrap: wrap; margin-bottom: 1rem;">
        <div>
            <h3 style="font-size: 1.05rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.2rem;">Materi Keluaran UTS &amp; UAS</h3>
            <p style="font-size: 0.85rem; color: var(--text-secondary); margin: 0;">Daftar materi yang ditautkan ke masing-masing paket ujian.</p>
        </div>
        <a href="?id=<?= $courseId ?>&tab=materi" class="btn btn-secondary btn-sm" style="text-decoration: none;">
            Kelola di Tab Materi &rarr;
        </a>
    </div>

    <?php
    $totalExamMateri = 0;
    foreach ($examBlocks as $blk) $totalExamMateri += count($blk['materi']);
    ?>

    <?php if ($totalExamMateri === 0): ?>
        <div class="empty-state" style="padding: 2rem 1.5rem;">
            <div class="empty-icon">
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>
            </div>
            <h3>Belum Ada Materi di Paket Ujian</h3>
            <p>Buat paket UTS/UAS terlebih dahulu, lalu klik <strong>Kelola Isi</strong> untuk memilih materi mana saja yang keluar di ujian.</p>
        </div>
    <?php else: ?>
        <?php foreach ($examBlocks as $tipeExam => $blk): if (empty($blk['materi'])) continue; ?>
            <div style="margin-bottom: 1.25rem;">
                <div style="display: flex; align-items: center; gap: 0.5rem; margin-bottom: 0.6rem;">
                    <span class="badge" style="background: <?= $blk['color'] ?>; color: #fff; border: none; font-size: 0.72rem;"><?= $blk['label'] ?></span>
                    <span style="font-size: 0.85rem; font-weight: 600; color: var(--text-secondary);"><?= htmlspecialchars($blk['exam']['judul']) ?> &bull; <?= count($blk['materi']) ?> materi</span>
                </div>
                <div class="upload-file-grid">
                    <?php foreach ($blk['materi'] as $f): 
                        $isUrl = !empty($f['link_url']) || ($f['mime_type'] === 'url');
                        $isLinkedTask = !empty($f['course_task_id']);
                    ?>
                        <div class="upload-file-card">
                            <div class="upload-file-icon type-materi"><?= fileIcon($f['mime_type'], $f['link_url'] ?? '') ?></div>
                            <div class="upload-file-info" style="min-width: 0;">
                                <div class="upload-file-title truncate" title="<?= htmlspecialchars($f['judul']) ?>">
                                    <a href="<?= BASE_URL ?>/materi/detail?id=<?= $f['id'] ?>" style="color: inherit; text-decoration: none;"><?= htmlspecialchars($f['judul']) ?></a>
                                </div>
                                <div class="upload-file-meta">
                                    <span class="truncate-1" style="max-width: 200px;" title="<?= htmlspecialchars($f['nama_file'] ?: '') ?>"><?= htmlspecialchars($f['nama_file'] ?: ($isUrl ? 'Tautan Online' : 'Berkas')) ?></span>
                                    <span><?= date('d M Y', strtotime($f['created_at'])) ?></span>
                                </div>
                                <div style="margin-top: 0.45rem; display: flex; align-items: center; gap: 0.4rem; flex-wrap: wrap;">
                                    <span class="badge" style="background: <?= $blk['color'] ?>; color: #fff; border: none; font-size: 0.7rem;"><?= $blk['label'] ?></span>
                                    <?php if ($isLinkedTask && !empty($f['task_judul'])): ?>
                                        <span class="badge badge-blue" style="font-size: 0.7rem;">Tugas: <?= htmlspecialchars(mb_strimwidth($f['task_judul'], 0, 20, '...')) ?></span>
                                    <?php endif; ?>
                                </div>
                            </div>
                            <div class="upload-file-actions">
                                <a href="<?= BASE_URL ?>/materi/detail?id=<?= $f['id'] ?>" class="btn btn-primary-ghost btn-sm">Detail</a>
                                <a href="<?= BASE_URL ?>/materi/detail?id=<?= $f['id'] ?>&edit=1" class="btn btn-ghost btn-sm">Edit</a>
                                <a href="<?= BASE_URL ?>/proses?action=unlink_exam_item&type=upload&id=<?= $f['id'] ?>&return=<?= urlencode('/kuliah/detail?id=' . $courseId . '&tab=ujian') ?>"
                                   class="btn btn-danger-ghost btn-sm"
                                   data-confirm="Lepas materi &quot;<?= htmlspecialchars(addslashes($f['judul']), ENT_QUOTES) ?>&quot; dari paket <?= $blk['label'] ?>? Materi tidak akan terhapus.">Lepas</a>
                            </div>
                        </div>
                    <?php endforeach; ?>
                </div>
            </div>
        <?php endforeach; ?>
    <?php endif; ?>
</div>

<!-- Soal Latihan UTS & UAS -->
<div style="margin-top: 2rem;">
    <div style="display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; flex-wrap: wrap; margin-bottom: 1rem;">
        <div>
            <h3 style="font-size: 1.05rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.2rem;">Soal Latihan UTS &amp; UAS</h3>
            <p style="font-size: 0.85rem; color: var(--text-secondary); margin: 0;">Bank soal untuk latihan mandiri sebelum ujian, lengkap dengan kunci jawaban.</p>
        </div>
        <button type="button" class="btn btn-primary btn-sm" onclick="openExamQuestionPicker()">
            + Buat / Tautkan Soal
        </button>
    </div>

    <?php
    $totalExamSoal = 0;
    foreach ($examBlocks as $blk) $totalExamSoal += count($blk['soal']);
    ?>

    <?php if ($totalExamSoal === 0): ?>
        <div style="text-align: center; padding: 2rem 1rem; background: var(--surface); border: 1px dashed var(--border); border-radius: var(--radius-md);">
            <div style="width: 44px; height: 44px; margin: 0 auto 0.75rem; background: var(--accent-light); color: var(--accent); border-radius: 50%; display: flex; align-items: center; justify-content: center;">
                <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
            </div>
            <h4 style="font-size: 0.95rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.35rem;">Belum Ada Soal Latihan UTS / UAS</h4>
            <p style="font-size: 0.84rem; color: var(--text-muted); max-width: 500px; margin: 0 auto 1rem;">
                Buat soal baru langsung dari sini, atau tautkan soal latihan yang sudah ada di tab Soal &amp; Jawaban.
            </p>
            <button type="button" class="btn btn-primary btn-sm" onclick="openExamQuestionPicker()">Buat Soal Pertama</button>
        </div>
    <?php else: ?>
        <?php foreach ($examBlocks as $tipeExam => $blk): if (empty($blk['soal'])) continue; ?>
            <div style="margin-bottom: 1.25rem;">
                <div style="display: flex; align-items: center; gap: 0.5rem; margin-bottom: 0.6rem;">
                    <span class="badge" style="background: <?= $blk['color'] ?>; color: #fff; border: none; font-size: 0.72rem;"><?= $blk['label'] ?></span>
                    <span style="font-size: 0.85rem; font-weight: 600; color: var(--text-secondary);"><?= htmlspecialchars($blk['exam']['judul']) ?> &bull; <?= count($blk['soal']) ?> soal</span>
                </div>
                <div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 300px), 1fr)); gap: 1rem;">
                    <?php foreach ($blk['soal'] as $q): 
                        $diffClass = 'diff-badge-' . ($q['tingkat_kesulitan'] ?? 'sedang');
                        $diffLabel = ucfirst($q['tingkat_kesulitan'] ?? 'sedang');
                    ?>
                        <div class="question-card">
                            <div style="display: flex; justify-content: space-between; align-items: center; gap: 0.5rem; margin-bottom: 0.75rem; flex-wrap: wrap;">
                                <div style="display: flex; align-items: center; gap: 0.4rem; flex-wrap: wrap;">
                                    <span class="badge <?= $diffClass ?>" style="font-size: 0.7rem;"><?= $diffLabel ?></span>
                                    <span class="badge" style="background: <?= $blk['color'] ?>; color: #fff; border: none; font-size: 0.7rem;"><?= $blk['label'] ?></span>
                                </div>
                                <div style="display: flex; gap: 0.25rem; align-items: center;">
                                    <button type="button" class="btn btn-ghost btn-sm"
                                            style="padding: 2px 7px; font-size: 0.75rem;"
                                            data-question="<?= htmlspecialchars(json_encode($q), ENT_QUOTES, 'UTF-8') ?>"
                                            onclick="openEditCourseQuestionModal(this)" title="Edit Soal &amp; Jawaban">Edit</button>
                                    <a href="<?= BASE_URL ?>/proses?action=unlink_exam_item&type=question&id=<?= $q['id'] ?>&return=<?= urlencode('/kuliah/detail?id=' . $courseId . '&tab=ujian') ?>"
                                       class="btn btn-ghost btn-sm" style="padding: 2px 7px; font-size: 0.75rem;"
                                       data-confirm="Lepas soal ini dari paket <?= $blk['label'] ?>? Soal tetap tersimpan sebagai latihan mandiri.">Lepas</a>
                                    <a href="<?= BASE_URL ?>/proses?action=delete_question&id=<?= $q['id'] ?>&return=<?= urlencode('/kuliah/detail?id=' . $courseId . '&tab=ujian') ?>"
                                       class="btn btn-danger-ghost btn-sm" style="padding: 2px 7px; font-size: 0.75rem;"
                                       data-confirm="Hapus butir latihan / soal ini secara permanen?">Hapus</a>
                                </div>
                            </div>

                            <?php if (!empty($q['judul'])): ?>
                                <h4 style="margin: 0 0 0.35rem 0; font-size: 0.92rem; font-weight: 600; color: var(--text-primary);" class="truncate" title="<?= htmlspecialchars($q['judul']) ?>">
                                    <?= htmlspecialchars($q['judul']) ?>
                                </h4>
                            <?php endif; ?>

                            <div class="question-q-text">
                                <strong style="color: var(--accent); margin-right: 4px;">Q:</strong>
                                <?= nl2br(htmlspecialchars($q['pertanyaan'] ?: '(Lihat lampiran berkas atau tautan soal di bawah)')) ?>
                            </div>

                            <?php if (!empty($q['file_soal']) || !empty($q['link_soal'])): ?>
                                <div style="margin-top: 0.6rem; display: flex; flex-direction: column; gap: 0.35rem;">
                                    <?php if (!empty($q['file_soal'])): ?>
                                        <a href="<?= BASE_URL ?>/download?sq_id=<?= $q['id'] ?>&type=soal" class="btn btn-secondary btn-sm" style="font-size: 0.75rem; padding: 4px 8px; justify-content: flex-start; text-decoration: none;">
                                            Berkas Soal: <?= htmlspecialchars($q['nama_file_soal'] ?: 'Unduh File') ?>
                                        </a>
                                    <?php endif; ?>
                                    <?php if (!empty($q['link_soal'])): ?>
                                        <a href="<?= htmlspecialchars($q['link_soal']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-ghost btn-sm" style="font-size: 0.75rem; padding: 4px 8px; justify-content: flex-start; color: var(--accent); text-decoration: none;">
                                            Tautan Soal: <?= htmlspecialchars($q['link_soal']) ?>
                                        </a>
                                    <?php endif; ?>
                                </div>
                            <?php endif; ?>

                            <div style="margin-top: 0.75rem;">
                                <button type="button" class="btn-toggle-answer" onclick="toggleAnswer(<?= $q['id'] ?>, this)">
                                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="6 9 12 15 18 9"/></svg>
                                    <span>Lihat Kunci Jawaban</span>
                                </button>
                                <div class="question-ans-box" id="ans-box-<?= $q['id'] ?>">
                                    <div style="font-size: 0.72rem; font-weight: 700; text-transform: uppercase; color: var(--accent); margin-bottom: 0.3rem;">Kunci Jawaban / Solusi:</div>
                                    <div><?= nl2br(htmlspecialchars($q['jawaban'] ?: 'Belum ada penjelasan atau jawaban tertulis.')) ?></div>
                                </div>
                            </div>
                        </div>
                    <?php endforeach; ?>
                </div>
            </div>
        <?php endforeach; ?>
    <?php endif; ?>
</div>

<!-- ===== TAB: SOAL & JAWABAN ===== -->
<?php elseif ($activeTab === 'files'): ?>

<!-- Section: Bank Soal & Latihan Interaktif (Tugas & Latihan Kelas) -->
<div style="background: var(--card-bg); border: 1px solid var(--border); border-radius: var(--radius-lg); padding: 1.5rem; margin-bottom: 2rem;">
    <div style="display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 1rem; margin-bottom: 1.25rem;">
        <div>
            <h3 style="font-size: 1.15rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.25rem; display: flex; align-items: center; gap: 0.5rem;">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
                Bank Soal, Latihan &amp; Kunci Jawaban
            </h3>
            <p style="font-size: 0.86rem; color: var(--text-secondary); margin: 0;">
                Kelola latihan mandiri di kelas maupun butir soal yang ditautkan langsung ke tugas resmi (lengkap dengan deadline &amp; kunci jawaban).
            </p>
        </div>
        <button class="btn btn-primary btn-sm" onclick="openModal('addCourseQuestionModal')">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            + Buat Soal &amp; Jawaban
        </button>
    </div>

    <?php if (empty($studyQuestions)): ?>
        <div style="text-align: center; padding: 2rem 1rem; background: var(--surface); border: 1px dashed var(--border); border-radius: var(--radius-md);">
            <div style="width: 44px; height: 44px; margin: 0 auto 0.75rem; background: var(--accent-light); color: var(--accent); border-radius: 50%; display: flex; align-items: center; justify-content: center;">
                <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
            </div>
            <h4 style="font-size: 0.95rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.35rem;">Belum Ada Bank Soal / Latihan</h4>
            <p style="font-size: 0.84rem; color: var(--text-muted); max-width: 480px; margin: 0 auto 1rem;">
                Kamu bisa mencatat soal latihan yang diberikan dosen di kelas tanpa harus menjadikannya tugas, atau langsung menautkannya ke tugas kuliah tertentu.
            </p>
            <button class="btn btn-primary btn-sm" onclick="openModal('addCourseQuestionModal')">Buat Soal Pertama</button>
        </div>
    <?php else: ?>
        <!-- Sub-Filter Soal & Jawaban -->
        <div class="tabs question-filter-tabs" style="margin-bottom: 1.25rem;">
            <button type="button" class="tab active" onclick="filterQuestions('all', this)">
                Semua Soal (<?= count($studyQuestions) ?>)
            </button>
            <button type="button" class="tab" onclick="filterQuestions('linked', this)">
                Terkait Tugas Kuliah (<?= $linkedQuestionsCount ?>)
            </button>
            <button type="button" class="tab" onclick="filterQuestions('standalone', this)">
                Latihan Mandiri / Kelas (<?= $standaloneQuestionsCount ?>)
            </button>
            <button type="button" class="tab" onclick="filterQuestions('uts', this)" title="Soal latihan untuk paket UTS">
                ★ Latihan UTS (<?= $soalUtsCount ?>)
            </button>
            <button type="button" class="tab" onclick="filterQuestions('uas', this)" title="Soal latihan untuk paket UAS">
                ★ Latihan UAS (<?= $soalUasCount ?>)
            </button>
        </div>

        <div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 300px), 1fr)); gap: 1rem;">
            <?php foreach ($studyQuestions as $q): 
                $diffClass = 'diff-badge-' . ($q['tingkat_kesulitan'] ?? 'sedang');
                $diffLabel = ucfirst($q['tingkat_kesulitan'] ?? 'sedang');
                $linkedTaskId = !empty($q['task_id']) ? $q['task_id'] : (!empty($q['course_task_id']) ? $q['course_task_id'] : null);
                $isTaskLinked = !empty($linkedTaskId) && ($q['task_type'] ?? 'course') === 'course';
                $qExamId = (int)($q['exam_id'] ?? 0);
                $qExamLabel = $examLabelById[$qExamId] ?? null;
                $qExamClass = $examClassById[$qExamId] ?? 'badge-gray';
            ?>
                <div class="question-card question-card-item" data-question-type="<?= $isTaskLinked ? 'linked' : 'standalone' ?>" data-question-exam="<?= $qExamLabel ? strtolower($qExamLabel) : '' ?>">
                    <div style="display: flex; justify-content: space-between; align-items: center; gap: 0.5rem; margin-bottom: 0.75rem; flex-wrap: wrap;">
                        <div style="display: flex; align-items: center; gap: 0.4rem; flex-wrap: wrap;">
                            <span class="badge <?= $diffClass ?>" style="font-size: 0.7rem;"><?= $diffLabel ?></span>
                            <?php if ($qExamLabel): ?>
                                <a href="?id=<?= $courseId ?>&tab=ujian" class="badge <?= $qExamClass ?>" style="font-size: 0.72rem; text-decoration: none;" title="Soal latihan untuk paket <?= $qExamLabel ?> — buka tab UTS &amp; UAS">
                                    ★ <?= $qExamLabel ?>
                                </a>
                            <?php endif; ?>
                            <?php if ($isTaskLinked): ?>
                                <a href="<?= BASE_URL ?>/tugas/detail?type=course&id=<?= $linkedTaskId ?>" class="badge badge-blue" style="font-size: 0.72rem; text-decoration: none;" title="Buka Halaman Detail Tugas">
                                    <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                    Tugas: <?= htmlspecialchars(mb_strimwidth($q['task_judul'] ?? 'Tugas Kuliah', 0, 20, '...')) ?>
                                </a>
                                <?php if (!empty($q['task_deadline'])): ?>
                                    <span class="urgency-badge urgency-safe" style="font-size: 0.68rem; padding: 1px 6px;">
                                        DL: <?= date('d M H:i', strtotime($q['task_deadline'])) ?>
                                    </span>
                                <?php endif; ?>
                            <?php else: ?>
                                <span class="badge badge-purple" style="font-size: 0.72rem;" title="Soal Latihan di Kelas (Bukan Tugas)">
                                    <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 14 14"/></svg>
                                    Latihan Mandiri / Kelas
                                </span>
                            <?php endif; ?>
                        </div>
                        <div style="display: flex; gap: 0.25rem; align-items: center;">
                            <?php if ($isTaskLinked): ?>
                                <a href="<?= BASE_URL ?>/tugas/detail?type=course&id=<?= $linkedTaskId ?>" class="btn btn-primary-ghost btn-sm" style="padding: 2px 7px; font-size: 0.75rem;" title="Lihat di Detail Tugas">
                                    Detail
                                </a>
                                <button type="button" class="btn btn-ghost btn-sm" style="padding: 2px 7px; font-size: 0.75rem;" onclick="openLinkQuestionModal(<?= $q['id'] ?>, <?= $linkedTaskId ?>, '<?= htmlspecialchars(addslashes($q['judul'] ?: $q['pertanyaan']), ENT_QUOTES) ?>')" title="Ubah atau lepas tautan tugas">
                                    Tautan
                                </button>
                            <?php else: ?>
                                <button type="button" class="btn btn-sm" style="padding: 2px 7px; font-size: 0.75rem; background: var(--accent-light); color: var(--accent); border: 1px solid var(--accent); border-radius: 6px;" onclick="openLinkQuestionModal(<?= $q['id'] ?>, null, '<?= htmlspecialchars(addslashes($q['judul'] ?: $q['pertanyaan']), ENT_QUOTES) ?>')" title="Tautkan soal latihan ini ke tugas kuliah resmi">
                                    🔗 Tautkan ke Tugas
                                </button>
                            <?php endif; ?>

                            <button type="button" class="btn btn-ghost btn-sm" 
                                    style="padding: 2px 7px; font-size: 0.75rem;" 
                                    data-question="<?= htmlspecialchars(json_encode($q), ENT_QUOTES, 'UTF-8') ?>"
                                    onclick="openEditCourseQuestionModal(this)" title="Edit Soal &amp; Jawaban">
                                Edit
                            </button>
                            <a href="<?= BASE_URL ?>/proses?action=delete_question&id=<?= $q['id'] ?>&return=<?= urlencode('/kuliah/detail?id=' . $courseId . '&tab=files') ?>" 
                               class="btn btn-danger-ghost btn-sm" 
                               style="padding: 2px 7px; font-size: 0.75rem;" 
                               data-confirm="Hapus butir latihan / soal ini secara permanen?">Hapus</a>
                        </div>
                    </div>

                    <?php if (!empty($q['judul'])): ?>
                        <h4 style="margin: 0 0 0.35rem 0; font-size: 0.92rem; font-weight: 600; color: var(--text-primary);" class="truncate" title="<?= htmlspecialchars($q['judul']) ?>">
                            <?= htmlspecialchars($q['judul']) ?>
                        </h4>
                    <?php endif; ?>

                    <div class="question-q-text">
                        <strong style="color: var(--accent); margin-right: 4px;">Q:</strong>
                        <?= nl2br(htmlspecialchars($q['pertanyaan'] ?: '(Lihat lampiran berkas atau tautan soal di bawah)')) ?>
                    </div>

                    <?php if (!empty($q['file_soal']) || !empty($q['link_soal'])): ?>
                        <div style="margin-top: 0.6rem; display: flex; flex-direction: column; gap: 0.35rem;">
                            <?php if (!empty($q['file_soal'])): ?>
                                <a href="<?= BASE_URL ?>/download?sq_id=<?= $q['id'] ?>&type=soal" class="btn btn-secondary btn-sm" style="font-size: 0.75rem; padding: 4px 8px; justify-content: flex-start; text-decoration: none;" title="Unduh Berkas Soal">
                                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="18" x2="12" y2="12"/><line x1="9" y1="15" x2="15" y2="15"/></svg>
                                    <span style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">Berkas Soal: <?= htmlspecialchars($q['nama_file_soal'] ?: 'Unduh File') ?></span>
                                </a>
                            <?php endif; ?>
                            <?php if (!empty($q['link_soal'])): ?>
                                <a href="<?= htmlspecialchars($q['link_soal']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-ghost btn-sm" style="font-size: 0.75rem; padding: 4px 8px; justify-content: flex-start; color: var(--accent); text-decoration: none;" title="Buka Tautan Soal Online">
                                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                    <span style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">Tautan Soal: <?= htmlspecialchars($q['link_soal']) ?></span>
                                </a>
                            <?php endif; ?>
                        </div>
                    <?php endif; ?>

                    <?php 
                    $catatanQ = !empty($q['catatan']) ? $q['catatan'] : ($q['sumber'] ?? '');
                    if (!empty($catatanQ)): 
                    ?>
                        <div style="font-size: 0.75rem; color: var(--text-muted); margin-top: 0.5rem; margin-bottom: 0.5rem;">
                            Catatan / Sumber: <?= htmlspecialchars($catatanQ) ?>
                        </div>
                    <?php endif; ?>

                    <div style="margin-top: 0.75rem;">
                        <button type="button" class="btn-toggle-answer" onclick="toggleAnswer(<?= $q['id'] ?>, this)">
                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="6 9 12 15 18 9"/></svg>
                            <span>Lihat Kunci Jawaban</span>
                        </button>
                        <div class="question-ans-box" id="ans-box-<?= $q['id'] ?>">
                            <div style="font-size: 0.72rem; font-weight: 700; text-transform: uppercase; color: var(--accent); margin-bottom: 0.3rem;">Kunci Jawaban / Solusi:</div>
                            <div><?= nl2br(htmlspecialchars($q['jawaban'] ?: 'Belum ada penjelasan atau jawaban tertulis.')) ?></div>

                            <?php if (!empty($q['file_jawaban']) || !empty($q['link_jawaban'])): ?>
                                <div style="margin-top: 0.65rem; padding-top: 0.65rem; border-top: 1px dashed var(--border); display: flex; flex-direction: column; gap: 0.35rem;">
                                    <?php if (!empty($q['file_jawaban'])): ?>
                                        <a href="<?= BASE_URL ?>/download?sq_id=<?= $q['id'] ?>&type=jawaban" class="btn btn-secondary btn-sm" style="font-size: 0.75rem; padding: 4px 8px; justify-content: flex-start; text-decoration: none;" title="Unduh Berkas Jawaban">
                                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="#10b981" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="18" x2="12" y2="12"/><line x1="9" y1="15" x2="15" y2="15"/></svg>
                                            <span style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">Berkas Jawaban: <?= htmlspecialchars($q['nama_file_jawaban'] ?: 'Unduh File') ?></span>
                                        </a>
                                    <?php endif; ?>
                                    <?php if (!empty($q['link_jawaban'])): ?>
                                        <a href="<?= htmlspecialchars($q['link_jawaban']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-ghost btn-sm" style="font-size: 0.75rem; padding: 4px 8px; justify-content: flex-start; color: #10b981; text-decoration: none;" title="Buka Tautan Jawaban / Video">
                                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="23 7 16 12 23 17 23 7"/><rect x="1" y="5" width="15" height="14" rx="2" ry="2"/></svg>
                                            <span style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">Tautan Jawaban / Video: <?= htmlspecialchars($q['link_jawaban']) ?></span>
                                        </a>
                                    <?php endif; ?>
                                </div>
                            <?php endif; ?>
                        </div>
                    </div>
                </div>
            <?php endforeach; ?>
        </div>
    <?php endif; ?>
</div>

<!-- ===== TAB: RIWAYAT ===== -->
<?php elseif ($activeTab === 'riwayat'): ?>
<div style="margin-bottom: 1.5rem;">
    <h3 style="font-size: 1.1rem; font-weight: 700; margin-bottom: 0.35rem;">Semua Riwayat Upload &amp; Tautan</h3>
    <p style="font-size: 0.88rem; color: var(--text-secondary);">Seluruh file dan tautan video yang pernah kamu cantumkan untuk mata kuliah ini.</p>
</div>

<?php if (empty($allUploads)): ?>
    <div class="empty-state">
        <div class="empty-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
        </div>
        <h3>Belum Ada Riwayat Upload</h3>
        <p>Upload materi, soal, atau tautan jawaban di tab yang tersedia untuk mulai membangun arsip kuliah kamu.</p>
    </div>
<?php else: ?>
    <div class="upload-history-list">
        <?php foreach ($allUploads as $f): 
            $typeColors = ['soal' => 'badge-yellow', 'materi' => 'badge-blue', 'jawaban' => 'badge-green'];
            $typeLabels = ['soal' => 'Soal', 'materi' => 'Materi', 'jawaban' => 'Jawaban'];
            $tabMap = ['soal' => 'files', 'materi' => 'materi', 'jawaban' => 'files'];
            $isUrl = !empty($f['link_url']) || ($f['mime_type'] === 'url');
            $targetLink = $isUrl ? ($f['link_url'] ?: $f['path_file']) : (BASE_URL . '/download?id=' . $f['id']);
        ?>
            <div class="upload-history-item">
                <div class="upload-history-icon"><?= fileIcon($f['mime_type'], $f['link_url'] ?? '') ?></div>
                <div class="upload-history-info" style="min-width: 0;">
                    <div class="upload-history-title truncate" title="<?= htmlspecialchars($f['judul']) ?>"><?= htmlspecialchars($f['judul']) ?></div>
                    <div class="upload-history-meta">
                        <span class="badge <?= $typeColors[$f['tipe']] ?>" style="font-size: 0.7rem; flex-shrink: 0;"><?= $typeLabels[$f['tipe']] ?></span>
                        <span class="truncate-1" style="max-width: 220px;" title="<?= htmlspecialchars($f['nama_file'] ?: '') ?>"><?= htmlspecialchars($f['nama_file'] ?: ($isUrl ? 'Tautan Online' : 'Berkas')) ?></span>
                        <span><?= $isUrl ? 'Tautan / Link' : formatFileSize($f['ukuran_file']) ?></span>
                        <span><?= date('d M Y, H:i', strtotime($f['created_at'])) ?></span>
                    </div>
                    <?php if ($isUrl): ?>
                        <div style="font-size: 0.78rem; color: var(--accent); margin-top: 3px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 320px;">
                            <a href="<?= htmlspecialchars($targetLink) ?>" target="_blank" rel="noopener noreferrer" style="color: inherit; text-decoration: underline;" title="<?= htmlspecialchars($targetLink) ?>">
                                <?= htmlspecialchars($targetLink) ?>
                            </a>
                        </div>
                    <?php endif; ?>
                </div>
                <div class="upload-history-actions">
                    <?php if ($isUrl): ?>
                        <a href="<?= htmlspecialchars($targetLink) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-primary btn-sm" title="Buka Tautan">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
                            Buka
                        </a>
                    <?php else: ?>
                        <a href="<?= BASE_URL ?>/download?id=<?= $f['id'] ?>" class="btn btn-secondary btn-sm" title="Unduh File">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
                            Unduh
                        </a>
                    <?php endif; ?>
                    <a href="<?= BASE_URL ?>/proses?action=delete_upload&id=<?= $f['id'] ?>&course_id=<?= $courseId ?>&tab=riwayat" class="btn btn-danger-ghost btn-sm" data-confirm="Hapus berkas ini dari riwayat?">Hapus</a>
                </div>
            </div>
        <?php endforeach; ?>
    </div>
<?php endif; ?>
<?php endif; ?>

<!-- ===== MODALS ===== -->

<!-- Modal Tambah Tugas -->
<div class="modal-overlay" id="addCourseTaskModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah Tugas Kuliah</h2>
            <button class="modal-close" onclick="closeModal('addCourseTaskModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="add_course_task">
                <input type="hidden" name="course_id" value="<?= $courseId ?>">
                <div class="form-group">
                    <label for="judul">Nama / Judul Tugas</label>
                    <input type="text" id="judul" name="judul" class="form-control" placeholder="Contoh: Laporan Praktikum 2 - Algoritma Sorting" required>
                </div>
                <div class="form-group">
                    <label for="deskripsi">Deskripsi &amp; Instruksi</label>
                    <textarea id="deskripsi" name="deskripsi" class="form-control" placeholder="Format pengumpulan, bab materi, link rujukan..."></textarea>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="deadline">Batas Waktu (Deadline)</label>
                        <input type="datetime-local" id="deadline" name="deadline" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="tempat">Tempat / Portal Pengumpulan</label>
                        <input type="text" id="tempat" name="tempat" class="form-control" placeholder="LMS, Email Dosen, dll.">
                    </div>
                </div>
                <div class="form-group">
                    <label for="status">Status Pengerjaan</label>
                    <select id="status" name="status" class="form-control">
                        <option value="belum">Belum Mulai</option>
                        <option value="progres">Sedang Dikerjakan</option>
                        <option value="selesai">Selesai</option>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addCourseTaskModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Tugas</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Edit Tugas -->
<div class="modal-overlay" id="editCourseTaskModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Tugas Kuliah</h2>
            <button class="modal-close" onclick="closeModal('editCourseTaskModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="edit_course_task">
                <input type="hidden" name="id" id="edit_course_task_id">
                <input type="hidden" name="course_id" id="edit_course_task_course_id" value="<?= $courseId ?>">
                <div class="form-group">
                    <label for="edit_course_task_judul">Nama / Judul Tugas</label>
                    <input type="text" id="edit_course_task_judul" name="judul" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="edit_course_task_deskripsi">Deskripsi &amp; Instruksi</label>
                    <textarea id="edit_course_task_deskripsi" name="deskripsi" class="form-control" rows="4"></textarea>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_course_task_deadline">Batas Waktu</label>
                        <input type="datetime-local" id="edit_course_task_deadline" name="deadline" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="edit_course_task_tempat">Tempat / Tautan Pengumpulan</label>
                        <input type="text" id="edit_course_task_tempat" name="tempat" class="form-control" placeholder="LMS, Link Drive, Email Dosen...">
                    </div>
                </div>
                <div class="form-group">
                    <label for="edit_course_task_status">Status</label>
                    <select id="edit_course_task_status" name="status" class="form-control">
                        <option value="belum">Belum Mulai</option>
                        <option value="progres">Sedang Dikerjakan</option>
                        <option value="selesai">Selesai</option>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editCourseTaskModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Upload Materi -->
<div class="modal-overlay" id="uploadMateriModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Upload Materi Kuliah</h2>
            <button class="modal-close" onclick="closeModal('uploadMateriModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/upload" enctype="multipart/form-data">
            <div class="modal-body">
                <input type="hidden" name="course_id" value="<?= $courseId ?>">
                <input type="hidden" name="tipe" value="materi">
                <input type="hidden" name="mode_upload" id="uploadMateriModeInput" value="file">

                <div class="form-group">
                    <label>Metode Materi</label>
                    <div style="display: flex; gap: 0.5rem; margin-bottom: 0.75rem;">
                        <button type="button" class="btn btn-sm btn-primary btn-mode-file active" onclick="switchUploadMode('uploadMateriModal', 'file')" style="flex: 1; border-radius: 8px;">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
                            Unggah File
                        </button>
                        <button type="button" class="btn btn-sm btn-secondary btn-mode-link" onclick="switchUploadMode('uploadMateriModal', 'link')" style="flex: 1; border-radius: 8px;">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                            Tautan / Link Materi
                        </button>
                    </div>
                </div>

                <div class="form-group">
                    <label for="materi_judul">Nama / Judul Materi</label>
                    <input type="text" id="materi_judul" name="judul" class="form-control" placeholder="Contoh: Slide Pertemuan 3 - Array dan Pointer" required>
                </div>

                <div class="form-group">
                    <label for="materi_course_task_id">Tautkan ke Tugas Kuliah (Opsional)</label>
                    <select id="materi_course_task_id" name="course_task_id" class="form-control">
                        <option value="">-- Materi Umum Kuliah (Tidak Terikat Tugas) --</option>
                        <?php foreach ($allCourseTasks as $ct): ?>
                            <option value="<?= $ct['id'] ?>">Tugas: <?= htmlspecialchars($ct['judul']) ?> <?= !empty($ct['deadline']) ? '(DL: ' . date('d M Y, H:i', strtotime($ct['deadline'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                    <small style="color: var(--text-muted); font-size: 0.75rem; margin-top: 3px; display: block;">
                        Jika materi ini adalah referensi tugas tertentu, pilih tugas di atas agar otomatis muncul di halaman detail tugas.
                    </small>
                </div>

                <div class="form-group">
                    <label for="materi_exam_id">Masukkan ke Paket UTS / UAS (Opsional)</label>
                    <select id="materi_exam_id" name="exam_id" class="form-control">
                        <option value="">-- Bukan Materi Ujian (Hanya Materi Biasa) --</option>
                        <?php foreach ($exams as $exOpt): ?>
                            <option value="<?= $exOpt['id'] ?>">★ <?= strtoupper($exOpt['tipe']) ?>: <?= htmlspecialchars($exOpt['judul']) ?><?= !empty($exOpt['tanggal']) ? ' (' . date('d M Y', strtotime($exOpt['tanggal'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                    <small style="color: var(--text-muted); font-size: 0.75rem; margin-top: 3px; display: block;">
                        Materi yang dipilih akan otomatis keluar di paket ujian tersebut dan muncul di tab <strong>UTS &amp; UAS</strong>.
                    </small>
                </div>

                <!-- Bagian 1: File -->
                <div class="upload-section-file">
                    <div class="form-group">
                        <label for="materi_file">Pilih Berkas File</label>
                        <div class="file-upload-zone" id="materiUploadZone">
                            <input type="file" id="materi_file" name="file" class="file-upload-input" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt,.mp4">
                            <div class="file-upload-placeholder">
                                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
                                <p>Klik atau drag &amp; drop file di sini</p>
                                <span>PDF, DOCX, PPTX, XLS, Gambar, ZIP — maks. 25 MB</span>
                            </div>
                            <div class="file-upload-selected" id="materiSelected" style="display:none;"></div>
                        </div>
                    </div>
                </div>

                <!-- Bagian 2: Tautan Link / Video -->
                <div class="upload-section-link" style="display: none;">
                    <div class="form-group">
                        <label for="materi_link_url">Tautan / Link Online (YouTube, Google Drive, SlideShare, dll.)</label>
                        <div style="position: relative;">
                            <input type="url" id="materi_link_url" name="link_url" class="form-control" placeholder="https://youtube.com/watch?v=... atau https://drive.google.com/..." style="padding-left: 2.5rem;">
                            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="position: absolute; left: 0.85rem; top: 50%; transform: translateY(-50%); color: var(--text-muted);"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                        </div>
                        <span style="display: block; font-size: 0.78rem; color: var(--text-muted); margin-top: 0.4rem;">
                            💡 Tidak perlu upload file fisik. Tautan akan langsung bisa dibuka di tab baru.
                        </span>
                    </div>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('uploadMateriModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Materi</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Upload Soal/Jawaban (dinamis) -->
<div class="modal-overlay" id="uploadFileModal">
    <div class="modal">
        <div class="modal-header">
            <h2 id="uploadFileModalTitle">Upload Berkas / Tautan Tugas</h2>
            <button class="modal-close" onclick="closeModal('uploadFileModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/upload" enctype="multipart/form-data">
            <div class="modal-body">
                <input type="hidden" name="course_id" value="<?= $courseId ?>">
                <input type="hidden" name="tipe" id="uploadFileTipe" value="soal">
                <input type="hidden" name="mode_upload" id="uploadFileModeInput" value="file">

                <div class="form-group">
                    <label>Metode Pengumpulan / Berkas</label>
                    <div style="display: flex; gap: 0.5rem; margin-bottom: 0.75rem;">
                        <button type="button" class="btn btn-sm btn-primary btn-mode-file active" onclick="switchUploadMode('uploadFileModal', 'file')" style="flex: 1; border-radius: 8px;">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
                            Unggah File
                        </button>
                        <button type="button" class="btn btn-sm btn-secondary btn-mode-link" onclick="switchUploadMode('uploadFileModal', 'link')" style="flex: 1; border-radius: 8px;">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                            Tautan / Link Video &amp; Jawaban
                        </button>
                    </div>
                </div>

                <div class="form-group">
                    <label for="file_judul">Nama / Judul Berkas</label>
                    <input type="text" id="file_judul" name="judul" class="form-control" placeholder="Contoh: Jawaban Video Praktikum / Soal UTS" required>
                </div>

                <div class="form-group">
                    <label for="upload_course_task_id">Tautkan ke Tugas (Opsional)</label>
                    <select id="upload_course_task_id" name="course_task_id" class="form-control">
                        <option value="">-- Berkas Umum Kuliah --</option>
                        <?php foreach ($allCourseTasks as $ct): ?>
                            <option value="<?= $ct['id'] ?>">Tugas: <?= htmlspecialchars($ct['judul']) ?> <?= !empty($ct['deadline']) ? '(DL: ' . date('d M Y, H:i', strtotime($ct['deadline'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                </div>

                <!-- Bagian 1: File Fisik -->
                <div class="upload-section-file">
                    <div class="form-group">
                        <label for="upload_file">Pilih Berkas</label>
                        <div class="file-upload-zone" id="fileUploadZone">
                            <input type="file" id="upload_file" name="file" class="file-upload-input" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt,.mp4,.mov">
                            <div class="file-upload-placeholder">
                                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
                                <p>Klik atau drag &amp; drop file di sini</p>
                                <span>PDF, DOCX, PPTX, XLS, Gambar, MP4, ZIP — maks. 25 MB</span>
                            </div>
                            <div class="file-upload-selected" id="fileSelected" style="display:none;"></div>
                        </div>
                    </div>
                </div>

                <!-- Bagian 2: Tautan Link / Video -->
                <div class="upload-section-link" style="display: none;">
                    <div class="form-group">
                        <label for="upload_link_url">Tautan / Link Video atau Jawaban Online</label>
                        <div style="position: relative;">
                            <input type="url" id="upload_link_url" name="link_url" class="form-control" placeholder="https://youtube.com/watch?v=... atau https://drive.google.com/..." style="padding-left: 2.5rem;">
                            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="position: absolute; left: 0.85rem; top: 50%; transform: translateY(-50%); color: var(--text-muted);"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                        </div>
                        <div style="margin-top: 0.5rem; font-size: 0.78rem; color: var(--text-secondary); line-height: 1.45; background: var(--bg-secondary); padding: 0.65rem 0.85rem; border-radius: 8px; border: 1px solid var(--border);">
                            💡 <strong>Sangat cocok untuk:</strong> Video presentasi YouTube, Google Drive, Loom, Google Docs, Canva, Figma, atau website tugas tanpa perlu mengunggah berkas.
                        </div>
                    </div>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('uploadFileModal')">Batal</button>
                <button type="submit" class="btn btn-primary" id="uploadFileSubmitBtn">Simpan Berkas</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Tambah Soal / Latihan Kuliah -->
<div class="modal-overlay" id="addCourseQuestionModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Buat Soal &amp; Jawaban Baru</h2>
            <button class="modal-close" onclick="closeModal('addCourseQuestionModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses" enctype="multipart/form-data">
            <input type="hidden" name="action" value="add_question">
            <input type="hidden" name="course_id" value="<?= $courseId ?>">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/kuliah/detail?id=' . $courseId . '&tab=files') ?>">
            
            <div class="modal-body">
                <div class="form-group">
                    <label for="q_task_link">Kategori / Tautkan ke Tugas Kuliah</label>
                    <select id="q_task_link" name="course_task_id" class="form-control">
                        <option value="" selected>-- Latihan Mandiri / Kelas (Bukan Tugas) --</option>
                        <?php foreach ($allCourseTasks as $ct): ?>
                            <option value="<?= $ct['id'] ?>">Tugas: <?= htmlspecialchars($ct['judul']) ?> <?= !empty($ct['deadline']) ? '(DL: ' . date('d M Y, H:i', strtotime($ct['deadline'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                    <small style="color: var(--text-muted); font-size: 0.75rem; margin-top: 4px; display: block;">
                        Pilih "Latihan Mandiri / Kelas" jika ini latihan umum atau kuis mendadak di kelas. Atau pilih Tugas Kuliah untuk menjadikannya soal resmi tugas tersebut.
                    </small>
                </div>

                <div class="form-group">
                    <label for="q_exam_id">Paket UTS / UAS (Opsional)</label>
                    <select id="q_exam_id" name="exam_id" class="form-control">
                        <option value="">-- Latihan Biasa (Tidak di Paket Ujian) --</option>
                        <?php foreach ($exams as $exOpt): ?>
                            <option value="<?= $exOpt['id'] ?>">★ <?= strtoupper($exOpt['tipe']) ?>: <?= htmlspecialchars($exOpt['judul']) ?><?= !empty($exOpt['tanggal']) ? ' (' . date('d M Y', strtotime($exOpt['tanggal'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                    <small style="color: var(--text-muted); font-size: 0.75rem; margin-top: 4px; display: block;">
                        Pilih paket ujian agar soal ini langsung masuk ke tab <strong>UTS &amp; UAS</strong> sebagai bahan latihan.
                    </small>
                </div>

                <div class="form-group">
                    <label for="q_pertanyaan">Pertanyaan / Soal <span style="font-weight: normal; color: var(--text-muted); font-size: 0.8rem;">(Teks butir soal atau keterangan)</span></label>
                    <textarea id="q_pertanyaan" name="pertanyaan" class="form-control" rows="3" placeholder="Tuliskan butir soal atau studi kasus yang diberikan dosen..."></textarea>
                </div>

                <!-- Berkas & Link Lampiran Soal -->
                <div style="background: var(--bg-hover); padding: 0.85rem; border-radius: 8px; border: 1px dashed var(--border); margin-bottom: 1rem;">
                    <label style="font-size: 0.85rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.4rem; display: flex; align-items: center; gap: 0.4rem;">
                        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>
                        Lampiran Berkas / Tautan Soal (Opsional)
                    </label>
                    <div class="grid-2-responsive">
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Upload File Soal (PDF / Word / Gambar)</label>
                            <input type="file" name="file_soal" class="form-control" style="font-size: 0.8rem; padding: 0.35rem 0.5rem;" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt">
                        </div>
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Atau Tautan / Link Soal Online</label>
                            <input type="url" name="link_soal" class="form-control" placeholder="https://..." style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="form-group">
                    <label for="q_jawaban">Kunci Jawaban / Solusi &amp; Penjelasan</label>
                    <textarea id="q_jawaban" name="jawaban" class="form-control" rows="3" placeholder="Tuliskan kunci jawaban, rumus, atau pembahasan soal di sini..."></textarea>
                </div>

                <!-- Berkas & Link Lampiran Jawaban -->
                <div style="background: rgba(16, 185, 129, 0.05); padding: 0.85rem; border-radius: 8px; border: 1px dashed rgba(16, 185, 129, 0.3); margin-bottom: 1rem;">
                    <label style="font-size: 0.85rem; font-weight: 600; color: #10b981; margin-bottom: 0.4rem; display: flex; align-items: center; gap: 0.4rem;">
                        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="#10b981" stroke-width="2"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>
                        Lampiran Berkas / Video Jawaban (Opsional)
                    </label>
                    <div class="grid-2-responsive">
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Upload File Jawaban (PDF / Doc / ZIP / MP4)</label>
                            <input type="file" name="file_jawaban" class="form-control" style="font-size: 0.8rem; padding: 0.35rem 0.5rem;" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt,.mp4">
                        </div>
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Atau Link Video / Jawaban (YouTube / Drive)</label>
                            <input type="url" name="link_jawaban" class="form-control" placeholder="https://youtube.com/... atau Drive" style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="grid-2-responsive">
                    <div class="form-group">
                        <label for="q_kesulitan">Tingkat Kesulitan</label>
                        <select id="q_kesulitan" name="tingkat_kesulitan" class="form-control">
                            <option value="mudah">Mudah</option>
                            <option value="sedang" selected>Sedang</option>
                            <option value="sulit">Sulit</option>
                        </select>
                    </div>
                    <div class="form-group">
                        <label for="q_sumber">Sumber / Referensi</label>
                        <input type="text" id="q_sumber" name="sumber" class="form-control" placeholder="Contoh: Slide Pertemuan 3 / Buku Hal 45">
                    </div>
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addCourseQuestionModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Soal &amp; Jawaban</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Edit Soal / Latihan Kuliah -->
<div class="modal-overlay" id="editCourseQuestionModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Soal &amp; Jawaban</h2>
            <button class="modal-close" onclick="closeModal('editCourseQuestionModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses" enctype="multipart/form-data">
            <input type="hidden" name="action" value="edit_question">
            <input type="hidden" name="id" id="edit_q_id">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/kuliah/detail?id=' . $courseId . '&tab=files') ?>">
            
            <div class="modal-body">
                <div class="form-group">
                    <label for="edit_q_course_task_id">Tautkan ke Tugas Kuliah</label>
                    <select id="edit_q_course_task_id" name="course_task_id" class="form-control">
                        <option value="">-- Latihan Mandiri / Kelas (Bukan Tugas) --</option>
                        <?php foreach ($allCourseTasks as $ct): ?>
                            <option value="<?= $ct['id'] ?>">Tugas: <?= htmlspecialchars($ct['judul']) ?> <?= !empty($ct['deadline']) ? '(DL: ' . date('d M Y, H:i', strtotime($ct['deadline'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                </div>

                <div class="form-group">
                    <label for="edit_q_exam_id">Paket UTS / UAS</label>
                    <select id="edit_q_exam_id" name="exam_id" class="form-control">
                        <option value="">-- Latihan Biasa (Tidak di Paket Ujian) --</option>
                        <?php foreach ($exams as $exOpt): ?>
                            <option value="<?= $exOpt['id'] ?>">★ <?= strtoupper($exOpt['tipe']) ?>: <?= htmlspecialchars($exOpt['judul']) ?><?= !empty($exOpt['tanggal']) ? ' (' . date('d M Y', strtotime($exOpt['tanggal'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                    <small style="color: var(--text-muted); font-size: 0.75rem; margin-top: 4px; display: block;">
                        Ganti paket ujian soal ini, atau kosongkan untuk mengeluarkannya dari paket UTS/UAS.
                    </small>
                </div>

                <div class="form-group">
                    <label for="edit_q_judul">Judul / Topik Soal</label>
                    <input type="text" id="edit_q_judul" name="judul" class="form-control" placeholder="Contoh: Soal UTS Pertemuan 4 / Latihan Integral">
                </div>

                <div class="form-group">
                    <label for="edit_q_pertanyaan">Pertanyaan / Soal</label>
                    <textarea id="edit_q_pertanyaan" name="pertanyaan" class="form-control" rows="3"></textarea>
                </div>

                <!-- Berkas & Link Lampiran Soal -->
                <div style="background: var(--bg-hover); padding: 0.85rem; border-radius: 8px; border: 1px dashed var(--border); margin-bottom: 1rem;">
                    <label style="font-size: 0.85rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.4rem; display: flex; align-items: center; gap: 0.4rem;">
                        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>
                        Lampiran Berkas / Tautan Soal
                    </label>
                    <div id="edit_q_file_soal_info"></div>
                    <div class="grid-2-responsive">
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Ganti File Soal</label>
                            <input type="file" name="file_soal" class="form-control" style="font-size: 0.8rem; padding: 0.35rem 0.5rem;" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt">
                        </div>
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Tautan / Link Soal</label>
                            <input type="url" id="edit_q_link_soal" name="link_soal" class="form-control" placeholder="https://..." style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="form-group">
                    <label for="edit_q_jawaban">Kunci Jawaban / Solusi &amp; Penjelasan</label>
                    <textarea id="edit_q_jawaban" name="jawaban" class="form-control" rows="3"></textarea>
                </div>

                <!-- Berkas & Link Lampiran Jawaban -->
                <div style="background: rgba(16, 185, 129, 0.05); padding: 0.85rem; border-radius: 8px; border: 1px dashed rgba(16, 185, 129, 0.3); margin-bottom: 1rem;">
                    <label style="font-size: 0.85rem; font-weight: 600; color: #10b981; margin-bottom: 0.4rem; display: flex; align-items: center; gap: 0.4rem;">
                        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="#10b981" stroke-width="2"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>
                        Lampiran Berkas / Video Jawaban
                    </label>
                    <div id="edit_q_file_jawaban_info"></div>
                    <div class="grid-2-responsive">
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Ganti File Jawaban</label>
                            <input type="file" name="file_jawaban" class="form-control" style="font-size: 0.8rem; padding: 0.35rem 0.5rem;" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt,.mp4">
                        </div>
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Link Video / Jawaban</label>
                            <input type="url" id="edit_q_link_jawaban" name="link_jawaban" class="form-control" placeholder="https://youtube.com/..." style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="grid-2-responsive">
                    <div class="form-group">
                        <label for="edit_q_kesulitan">Tingkat Kesulitan</label>
                        <select id="edit_q_kesulitan" name="tingkat_kesulitan" class="form-control">
                            <option value="mudah">Mudah</option>
                            <option value="sedang">Sedang</option>
                            <option value="sulit">Sulit</option>
                        </select>
                    </div>
                    <div class="form-group">
                        <label for="edit_q_sumber">Sumber / Referensi</label>
                        <input type="text" id="edit_q_sumber" name="sumber" class="form-control">
                    </div>
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editCourseQuestionModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Quick Link / Tautkan Materi ke Tugas -->
<div class="modal-overlay" id="linkMateriModal">
    <div class="modal">
        <div class="modal-header">
            <h2 id="linkMateriModalTitle">Tautkan Materi ke Tugas</h2>
            <button class="modal-close" onclick="closeModal('linkMateriModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="link_upload_task">
            <input type="hidden" name="id" id="link_materi_id">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/kuliah/detail?id=' . $courseId . '&tab=materi') ?>">
            <div class="modal-body">
                <p style="font-size: 0.88rem; color: var(--text-secondary); margin-bottom: 1rem;">
                    Pilih tugas kuliah yang akan dihubungkan dengan materi <strong id="link_materi_judul_display" style="color: var(--text-primary);"></strong>. Berkas ini nantinya juga akan muncul di halaman detail tugas.
                </p>
                <div class="form-group">
                    <label for="link_materi_course_task_id">Pilih Tugas Kuliah</label>
                    <select id="link_materi_course_task_id" name="course_task_id" class="form-control">
                        <option value="">-- Lepas Tautan (Jadikan Materi Umum Kuliah) --</option>
                        <?php foreach ($allCourseTasks as $ct): ?>
                            <option value="<?= $ct['id'] ?>">Tugas: <?= htmlspecialchars($ct['judul']) ?> <?= !empty($ct['deadline']) ? '(DL: ' . date('d M Y, H:i', strtotime($ct['deadline'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('linkMateriModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Tautan</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Quick Link / Tautkan Soal ke Tugas -->
<div class="modal-overlay" id="linkQuestionModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tautkan Soal ke Tugas Kuliah</h2>
            <button class="modal-close" onclick="closeModal('linkQuestionModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="link_question_task">
            <input type="hidden" name="id" id="link_q_id">
            <input type="hidden" name="task_type" value="course">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/kuliah/detail?id=' . $courseId . '&tab=files') ?>">
            <div class="modal-body">
                <p style="font-size: 0.88rem; color: var(--text-secondary); margin-bottom: 1rem;">
                    Tautkan butir latihan <strong id="link_q_judul_display" style="color: var(--text-primary);"></strong> ke tugas resmi kuliah. Setelah ditautkan, soal akan menampilkan deadline tugas dan langsung terhubung di halaman detail tugas.
                </p>
                <div class="form-group">
                    <label for="link_q_course_task_id">Pilih Tugas Kuliah</label>
                    <select id="link_q_course_task_id" name="course_task_id" class="form-control">
                        <option value="">-- Latihan Mandiri / Kelas (Bukan Tugas) --</option>
                        <?php foreach ($allCourseTasks as $ct): ?>
                            <option value="<?= $ct['id'] ?>">Tugas: <?= htmlspecialchars($ct['judul']) ?> <?= !empty($ct['deadline']) ? '(DL: ' . date('d M Y, H:i', strtotime($ct['deadline'])) . ')' : '' ?></option>
                        <?php endforeach; ?>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('linkQuestionModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Tautan</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Edit Catatan Berkas/Materi -->
<div class="modal-overlay" id="editUploadNoteModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Catatan Materi / Berkas</h2>
            <button class="modal-close" onclick="closeModal('editUploadNoteModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="save_upload_note">
            <input type="hidden" name="id" id="edit_upload_note_id">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/kuliah/detail?id=' . $courseId . '&tab=materi') ?>">
            
            <div class="modal-body">
                <div class="form-group">
                    <label for="edit_upload_note_text">Catatan Pribadi</label>
                    <textarea id="edit_upload_note_text" name="catatan" class="form-control" rows="5" placeholder="Tuliskan catatan penting, poin rangkuman, atau informasi dosen terkait berkas/materi ini..."></textarea>
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editUploadNoteModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Catatan</button>
            </div>
        </form>
    </div>
</div>

<!-- ===== MODAL PAKET UJIAN (UTS & UAS) ===== -->
<?php foreach ($examBlocks as $tipeExam => $blk):
    $blkEx = $blk['exam'];
    $blkExId = $blk['id'];
    $blkLabel = $blk['label'];
    $blkJudul = $blkEx ? $blkEx['judul'] : ($blkLabel === 'UTS' ? 'UTS' : 'UAS');
    $blkTanggal = ($blkEx && !empty($blkEx['tanggal'])) ? date('Y-m-d\TH:i', strtotime($blkEx['tanggal'])) : '';
    $blkDeskripsi = $blkEx ? ($blkEx['deskripsi'] ?? '') : '';
?>
<!-- Modal Pengaturan Paket <?= $blkLabel ?> -->
<div class="modal-overlay" id="examSettingModal_<?= $tipeExam ?>">
    <div class="modal">
        <div class="modal-header">
            <h2><?= $blkEx ? 'Edit' : 'Buat' ?> Paket <?= $blkLabel ?></h2>
            <button class="modal-close" onclick="closeModal('examSettingModal_<?= $tipeExam ?>')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="save_exam">
            <input type="hidden" name="course_id" value="<?= $courseId ?>">
            <input type="hidden" name="id" value="<?= $blkExId ?>">
            <input type="hidden" name="tipe" value="<?= $tipeExam ?>">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/kuliah/detail?id=' . $courseId . '&tab=ujian') ?>">

            <div class="modal-body">
                <?php if (!$blkEx): ?>
                    <div style="background: rgba(239, 68, 68, 0.07); border: 1px solid rgba(239, 68, 68, 0.2); border-radius: 8px; padding: 0.65rem 0.85rem; margin-bottom: 1rem; font-size: 0.82rem; color: var(--text-secondary);">
                        Paket <?= $blkLabel ?> belum ada untuk mata kuliah ini. Isi formulir di bawah untuk membuatnya — maksimal <strong>1 paket UTS</strong> dan <strong>1 paket UAS</strong> per mata kuliah.
                    </div>
                <?php endif; ?>

                <div class="form-group">
                    <label for="exam_judul_<?= $tipeExam ?>">Judul Paket <?= $blkLabel ?> <span style="color: var(--danger);">*</span></label>
                    <input type="text" id="exam_judul_<?= $tipeExam ?>" name="judul" class="form-control" value="<?= htmlspecialchars($blkJudul) ?>" placeholder="Contoh: UTS Semester Genap / UAS Mata Kuliah Pemrograman" required>
                </div>

                <div class="form-group">
                    <label for="exam_tanggal_<?= $tipeExam ?>">Jadwal Ujian (Opsional)</label>
                    <input type="datetime-local" id="exam_tanggal_<?= $tipeExam ?>" name="tanggal" class="form-control" value="<?= $blkTanggal ?>">
                    <small style="color: var(--text-muted); font-size: 0.75rem; margin-top: 3px; display: block;">
                        Ditunggukan bila ingin menampilkan hitung mundur &amp; badge "X hari lagi" di kartu paket dan Kalender.
                    </small>
                </div>

                <div class="form-group">
                    <label for="exam_deskripsi_<?= $tipeExam ?>">Catatan / Deskripsi (Opsional)</label>
                    <textarea id="exam_deskripsi_<?= $tipeExam ?>" name="deskripsi" class="form-control" rows="3" placeholder="Cakupan materi, bobot soal, aturan ujian, dll."><?= htmlspecialchars($blkDeskripsi) ?></textarea>
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('examSettingModal_<?= $tipeExam ?>')">Batal</button>
                <button type="submit" class="btn btn-primary"><?= $blkEx ? 'Simpan Perubahan' : 'Buat Paket ' . $blkLabel ?></button>
            </div>
        </form>
    </div>
</div>

<?php if ($blkEx): ?>
<!-- Modal Kelola Isi Paket <?= $blkLabel ?> (materi + soal) -->
<div class="modal-overlay" id="examLinksModal_<?= $blkExId ?>">
    <div class="modal" style="max-width: 760px;">
        <div class="modal-header">
            <h2>Kelola Isi Paket <?= $blkLabel ?> — <?= htmlspecialchars($blkJudul) ?></h2>
            <button class="modal-close" onclick="closeModal('examLinksModal_<?= $blkExId ?>')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="save_exam_links">
            <input type="hidden" name="course_id" value="<?= $courseId ?>">
            <input type="hidden" name="exam_id" value="<?= $blkExId ?>">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/kuliah/detail?id=' . $courseId . '&tab=ujian') ?>">

            <div class="modal-body" style="max-height: 65vh; overflow-y: auto;">
                <div class="form-group">
                    <label style="display: flex; align-items: center; gap: 0.4rem; margin-bottom: 0.5rem;">
                        <span class="badge" style="background: <?= $blk['color'] ?>; color: #fff; border: none; font-size: 0.7rem;"><?= $blkLabel ?></span>
                        Materi Keluaran (<?= count($materi) ?>)
                    </label>

                    <?php if (empty($materi)): ?>
                        <p style="font-size: 0.84rem; color: var(--text-muted); margin: 0;">Belum ada materi di kuliah ini. Upload materi dulu di tab <strong>Materi</strong>.</p>
                    <?php else: ?>
                        <div class="exam-check-list">
                            <?php foreach ($materi as $m):
                                $mExamId = (int)($m['exam_id'] ?? 0);
                                $mChecked = ($mExamId === $blkExId);
                                $mOtherLabel = ($mExamId > 0 && $mExamId !== $blkExId) ? ($examLabelById[$mExamId] ?? null) : null;
                            ?>
                                <label class="exam-check-item">
                                    <input type="checkbox" name="upload_ids[]" value="<?= $m['id'] ?>" <?= $mChecked ? 'checked' : '' ?>>
                                    <span class="exam-check-text">
                                        <strong><?= htmlspecialchars($m['judul']) ?></strong>
                                        <small><?= htmlspecialchars($m['nama_file'] ?: (!empty($m['link_url']) ? 'Tautan Online' : 'Berkas')) ?> &bull; <?= date('d M Y', strtotime($m['created_at'])) ?></small>
                                    </span>
                                    <?php if ($mOtherLabel): ?>
                                        <span class="badge badge-gray" style="font-size: 0.68rem; flex-shrink: 0;">Sebelumnya <?= $mOtherLabel ?></span>
                                    <?php endif; ?>
                                </label>
                            <?php endforeach; ?>
                        </div>
                    <?php endif; ?>
                    <small style="color: var(--text-muted); font-size: 0.75rem; display: block; margin-top: 0.35rem;">
                        Centang materi yang keluar di <?= $blkLabel ?>. Materi yang belum dicentang otomatis dikeluarkan dari paket ini.
                    </small>
                </div>

                <div class="form-group" style="margin-top: 1.25rem;">
                    <label style="display: flex; align-items: center; gap: 0.4rem; margin-bottom: 0.5rem;">
                        <span class="badge" style="background: <?= $blk['color'] ?>; color: #fff; border: none; font-size: 0.7rem;"><?= $blkLabel ?></span>
                        Soal Latihan (<?= count($studyQuestions) ?>)
                    </label>

                    <?php if (empty($studyQuestions)): ?>
                        <p style="font-size: 0.84rem; color: var(--text-muted); margin: 0;">Belum ada soal. Buat soal baru lewat tombol <strong>+ Soal Latihan</strong> di kartu paket, atau di tab <strong>Soal &amp; Jawaban</strong>.</p>
                    <?php else: ?>
                        <div class="exam-check-list">
                            <?php foreach ($studyQuestions as $sq):
                                $qExamId = (int)($sq['exam_id'] ?? 0);
                                $qChecked = ($qExamId === $blkExId);
                                $qOtherLabel = ($qExamId > 0 && $qExamId !== $blkExId) ? ($examLabelById[$qExamId] ?? null) : null;
                                $qJudul = !empty($sq['judul']) ? $sq['judul'] : mb_strimwidth(strip_tags($sq['pertanyaan'] ?? ''), 0, 60, '...');
                            ?>
                                <label class="exam-check-item">
                                    <input type="checkbox" name="question_ids[]" value="<?= $sq['id'] ?>" <?= $qChecked ? 'checked' : '' ?>>
                                    <span class="exam-check-text">
                                        <strong><?= htmlspecialchars($qJudul ?: 'Soal Tanpa Judul') ?></strong>
                                        <small><?= ucfirst($sq['tingkat_kesulitan'] ?? 'sedang') ?> &bull; <?= date('d M Y', strtotime($sq['created_at'])) ?></small>
                                    </span>
                                    <?php if ($qOtherLabel): ?>
                                        <span class="badge badge-gray" style="font-size: 0.68rem; flex-shrink: 0;">Sebelumnya <?= $qOtherLabel ?></span>
                                    <?php endif; ?>
                                </label>
                            <?php endforeach; ?>
                        </div>
                    <?php endif; ?>
                    <small style="color: var(--text-muted); font-size: 0.75rem; display: block; margin-top: 0.35rem;">
                        Centang soal latihan untuk <?= $blkLabel ?>. Soal yang berpindah otomatis dilepas dari paket lain.
                    </small>
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('examLinksModal_<?= $blkExId ?>')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Isi Paket</button>
            </div>
        </form>
    </div>
</div>
<?php endif; ?>
<?php endforeach; ?>

<script>
// Filter Tab Materi (Semua, Terkait Tugas, Materi Umum, Paket UTS/UAS)
function filterMateri(type, btn) {
    document.querySelectorAll('.materi-filter-tabs .tab').forEach(t => t.classList.remove('active'));
    if (btn) btn.classList.add('active');
    document.querySelectorAll('.materi-card-item').forEach(card => {
        const dataType = card.getAttribute('data-materi-type');
        const dataExam = card.getAttribute('data-materi-exam') || '';
        let show = false;
        if (type === 'all') {
            show = true;
        } else if (type === 'uts' || type === 'uas') {
            show = (dataExam === type);
        } else {
            show = (dataType === type);
        }
        card.style.display = show ? '' : 'none';
    });
}

// Filter Tab Soal (Semua, Terkait Tugas, Latihan Mandiri, Latihan UTS/UAS)
function filterQuestions(type, btn) {
    document.querySelectorAll('.question-filter-tabs .tab').forEach(t => t.classList.remove('active'));
    if (btn) btn.classList.add('active');
    document.querySelectorAll('.question-card-item').forEach(card => {
        const dataType = card.getAttribute('data-question-type');
        const dataExam = card.getAttribute('data-question-exam') || '';
        let show = false;
        if (type === 'all') {
            show = true;
        } else if (type === 'uts' || type === 'uas') {
            show = (dataExam === type);
        } else {
            show = (dataType === type);
        }
        card.style.display = show ? '' : 'none';
    });
}

// Buka modal Buat Soal dari kartu paket, paket UTS/UAS-nya sudah terpilih
function prefillExamQuestion(examId, tipe) {
    openExamQuestionPicker(examId);
}

// Buka modal Buat Soal (opsional: isi select paket ujian)
function openExamQuestionPicker(examId) {
    const sel = document.getElementById('q_exam_id');
    if (sel) {
        sel.value = examId ? String(examId) : '';
    }
    setQuestionModalReturn(examId ? 'ujian' : 'files');
    openModal('addCourseQuestionModal');
}

// Sesuaikan URL kembali setelah simpan soal dengan tab yang sedang dibuka
function setQuestionModalReturn(tab) {
    const target = '/kuliah/detail?id=<?= $courseId ?>&tab=' + tab;
    const addRet = document.querySelector('#addCourseQuestionModal input[name="return"]');
    if (addRet) addRet.value = target;
    const editRet = document.querySelector('#editCourseQuestionModal input[name="return"]');
    if (editRet) editRet.value = target;
}

function openLinkMateriModal(id, currentTaskId, title) {
    document.getElementById('link_materi_id').value = id;
    document.getElementById('link_materi_judul_display').textContent = '"' + title + '"';
    const select = document.getElementById('link_materi_course_task_id');
    if (select) {
        select.value = currentTaskId ? currentTaskId : '';
    }
    openModal('linkMateriModal');
}

function openLinkQuestionModal(id, currentTaskId, title) {
    document.getElementById('link_q_id').value = id;
    document.getElementById('link_q_judul_display').textContent = '"' + title + '"';
    const select = document.getElementById('link_q_course_task_id');
    if (select) {
        select.value = currentTaskId ? currentTaskId : '';
    }
    openModal('linkQuestionModal');
}

function toggleAnswer(id, btn) {
    const box = document.getElementById('ans-box-' + id);
    if (!box) return;
    if (box.classList.contains('show')) {
        box.classList.remove('show');
        btn.classList.remove('active');
        btn.querySelector('span').textContent = 'Lihat Kunci Jawaban';
    } else {
        box.classList.add('show');
        btn.classList.add('active');
        btn.querySelector('span').textContent = 'Sembunyikan Kunci Jawaban';
    }
}

function openEditCourseQuestionModal(btn) {
    try {
        const q = JSON.parse(btn.getAttribute('data-question'));
        document.getElementById('edit_q_id').value = q.id;
        if (document.getElementById('edit_q_judul')) {
            document.getElementById('edit_q_judul').value = q.judul || '';
        }
        document.getElementById('edit_q_pertanyaan').value = q.pertanyaan || '';
        document.getElementById('edit_q_jawaban').value = q.jawaban || '';
        document.getElementById('edit_q_kesulitan').value = q.tingkat_kesulitan || 'sedang';
        document.getElementById('edit_q_sumber').value = q.catatan || q.sumber || '';
        if (document.getElementById('edit_q_link_soal')) {
            document.getElementById('edit_q_link_soal').value = q.link_soal || '';
        }
        if (document.getElementById('edit_q_link_jawaban')) {
            document.getElementById('edit_q_link_jawaban').value = q.link_jawaban || '';
        }

        const taskSelect = document.getElementById('edit_q_course_task_id');
        if (taskSelect) {
            const tId = q.task_id || q.course_task_id || '';
            taskSelect.value = (q.task_type === 'course' || !q.task_type) ? tId : '';
        }

        const examSelect = document.getElementById('edit_q_exam_id');
        if (examSelect) {
            examSelect.value = q.exam_id ? String(q.exam_id) : '';
        }

        const currentTab = new URLSearchParams(window.location.search).get('tab') || 'tugas';
        setQuestionModalReturn(currentTab);

        const fSoalInfo = document.getElementById('edit_q_file_soal_info');
        if (fSoalInfo) {
            if (q.file_soal) {
                fSoalInfo.innerHTML = '<div style="font-size:0.75rem; color:var(--accent); margin-bottom:0.4rem; background:rgba(2,132,199,0.08); padding:4px 8px; border-radius:6px;">📄 File Soal: <strong>' + (q.nama_file_soal || 'File') + '</strong> <label style="margin-left:0.6rem; color:var(--danger); cursor:pointer;"><input type="checkbox" name="hapus_file_soal" value="1"> Hapus file ini</label></div>';
            } else {
                fSoalInfo.innerHTML = '';
            }
        }

        const fJawabanInfo = document.getElementById('edit_q_file_jawaban_info');
        if (fJawabanInfo) {
            if (q.file_jawaban) {
                fJawabanInfo.innerHTML = '<div style="font-size:0.75rem; color:#10b981; margin-bottom:0.4rem; background:rgba(16,185,129,0.08); padding:4px 8px; border-radius:6px;">📄 File Jawaban: <strong>' + (q.nama_file_jawaban || 'File') + '</strong> <label style="margin-left:0.6rem; color:var(--danger); cursor:pointer;"><input type="checkbox" name="hapus_file_jawaban" value="1"> Hapus file ini</label></div>';
            } else {
                fJawabanInfo.innerHTML = '';
            }
        }

        openModal('editCourseQuestionModal');
    } catch (e) {
        console.error('Error opening question modal', e);
    }
}

function openEditNoteModal(uploadId, currentNote) {
    document.getElementById('edit_upload_note_id').value = uploadId;
    document.getElementById('edit_upload_note_text').value = currentNote || '';
    openModal('editUploadNoteModal');
}
// Fungsi Buka Modal Edit Tugas Kuliah (Aman dari kutip, newline, karakter khusus)
function openEditCourseTaskModal(btn) {
    try {
        const data = JSON.parse(btn.getAttribute('data-task'));
        document.getElementById('edit_course_task_id').value = data.id;
        const cidEl = document.getElementById('edit_course_task_course_id');
        if (cidEl) cidEl.value = data.course_id;
        document.getElementById('edit_course_task_judul').value = data.judul || '';
        document.getElementById('edit_course_task_deskripsi').value = data.deskripsi || '';
        if (data.deadline && data.deadline.length >= 16) {
            document.getElementById('edit_course_task_deadline').value = data.deadline.substring(0, 16).replace(' ', 'T');
        } else {
            document.getElementById('edit_course_task_deadline').value = '';
        }
        document.getElementById('edit_course_task_tempat').value = data.tempat_pengumpulan || '';
        document.getElementById('edit_course_task_status').value = data.status || 'belum';
        openModal('editCourseTaskModal');
    } catch (e) {
        console.error('Gagal membuka modal edit tugas kuliah', e);
    }
}

// Buka Modal Upload File / Link Tautan
function openUploadModal(tipe) {
    document.getElementById('uploadFileTipe').value = tipe;
    const titles = { 
        soal: 'Upload Soal / Tautan Tugas', 
        jawaban: 'Upload Hasil Jawaban / Tautan Video' 
    };
    document.getElementById('uploadFileModalTitle').textContent = titles[tipe] || 'Upload Berkas / Tautan';
    switchUploadMode('uploadFileModal', 'file');
    openModal('uploadFileModal');
}

// Switcher Mode Upload antara "File Fisik" dan "Tautan / Link Video"
function switchUploadMode(modalId, mode) {
    const modal = document.getElementById(modalId);
    if (!modal) return;
    const modeInput = modal.querySelector('input[name="mode_upload"]');
    const fileSec = modal.querySelector('.upload-section-file');
    const linkSec = modal.querySelector('.upload-section-link');
    const fileInput = modal.querySelector('input[type="file"]');
    const linkInput = modal.querySelector('input[name="link_url"]');
    const btnFile = modal.querySelector('.btn-mode-file');
    const btnLink = modal.querySelector('.btn-mode-link');
    const submitBtn = modal.querySelector('button[type="submit"]');

    if (mode === 'link') {
        if (modeInput) modeInput.value = 'link';
        if (fileSec) fileSec.style.display = 'none';
        if (linkSec) linkSec.style.display = 'block';
        if (fileInput) fileInput.required = false;
        if (linkInput) {
            linkInput.required = true;
            setTimeout(() => linkInput.focus(), 100);
        }
        if (btnFile) {
            btnFile.classList.remove('btn-primary', 'active');
            btnFile.classList.add('btn-secondary');
        }
        if (btnLink) {
            btnLink.classList.remove('btn-secondary');
            btnLink.classList.add('btn-primary', 'active');
        }
        if (submitBtn) submitBtn.textContent = 'Simpan Tautan Link';
    } else {
        if (modeInput) modeInput.value = 'file';
        if (fileSec) fileSec.style.display = 'block';
        if (linkSec) linkSec.style.display = 'none';
        if (fileInput) fileInput.required = true;
        if (linkInput) {
            linkInput.required = false;
        }
        if (btnFile) {
            btnFile.classList.remove('btn-secondary');
            btnFile.classList.add('btn-primary', 'active');
        }
        if (btnLink) {
            btnLink.classList.remove('btn-primary', 'active');
            btnLink.classList.add('btn-secondary');
        }
        if (submitBtn) submitBtn.textContent = 'Upload File';
    }
}

// File upload zone interactivity
function setupFileZone(inputId, selectedId, zoneId) {
    const input = document.getElementById(inputId);
    const selected = document.getElementById(selectedId);
    const zone = document.getElementById(zoneId);
    if (!input || !zone) return;
    
    input.addEventListener('change', function() {
        if (this.files && this.files[0]) {
            const f = this.files[0];
            const kb = f.size < 1048576 ? (f.size/1024).toFixed(1) + ' KB' : (f.size/1048576).toFixed(1) + ' MB';
            selected.innerHTML = `<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="var(--success)" stroke-width="2"><polyline points="20 6 9 17 4 12"/></svg><span>${f.name}</span><small>${kb}</small>`;
            selected.style.display = 'flex';
            zone.querySelector('.file-upload-placeholder').style.display = 'none';
        }
    });
    
    ['dragover','dragenter'].forEach(e => zone.addEventListener(e, ev => { ev.preventDefault(); zone.classList.add('drag-over'); }));
    ['dragleave','drop'].forEach(e => zone.addEventListener(e, ev => { zone.classList.remove('drag-over'); }));
    zone.addEventListener('drop', function(ev) {
        ev.preventDefault();
        if (ev.dataTransfer.files && ev.dataTransfer.files[0]) {
            input.files = ev.dataTransfer.files;
            input.dispatchEvent(new Event('change'));
        }
    });
}

setupFileZone('materi_file', 'materiSelected', 'materiUploadZone');
setupFileZone('upload_file', 'fileSelected', 'fileUploadZone');
</script>

<?php require_once __DIR__ . '/../includes/footer.php'; ?>
