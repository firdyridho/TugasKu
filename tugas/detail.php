<?php
$pageTitle = 'Detail Tugas';
require_once __DIR__ . '/../config.php';
requireLogin();

$userId = $_SESSION['user_id'];
$taskId = (int)($_GET['id'] ?? ($_GET['amp;id'] ?? 0));
$type   = $_GET['type'] ?? ($_GET['amp;type'] ?? 'course'); // 'course' | 'org'
if (!in_array($type, ['course', 'org'])) {
    $type = 'course';
}

if ($taskId <= 0) {
    flash('error', 'ID tugas tidak valid.');
    redirect('/dashboard/');
}

// Fetch Task Data
if ($type === 'course') {
    $task = $conn->query("
        SELECT ct.*, c.nama_mk, c.dosen, c.hari, c.ruang, c.kelas, c.jam_mulai, c.jam_selesai
        FROM course_tasks ct
        JOIN courses c ON ct.course_id = c.id
        WHERE ct.id = $taskId AND ct.user_id = $userId
    ")->fetch_assoc();
    $parentTitle = $task ? $task['nama_mk'] : '';
    $parentUrl   = $task ? BASE_URL . '/kuliah/detail?id=' . $task['course_id'] : BASE_URL . '/kuliah/';
    $parentType  = 'Mata Kuliah';
} else {
    $task = $conn->query("
        SELECT ot.*, o.nama AS org_nama, o.kategori AS org_kategori
        FROM org_tasks ot
        JOIN organisations o ON ot.org_id = o.id
        WHERE ot.id = $taskId AND ot.user_id = $userId
    ")->fetch_assoc();
    $parentTitle = $task ? $task['org_nama'] : '';
    $parentUrl   = $task ? BASE_URL . '/organisasi/detail?id=' . $task['org_id'] : BASE_URL . '/organisasi/';
    $parentType  = 'Organisasi';
}

if (!$task) {
    flash('error', 'Tugas tidak ditemukan atau Anda tidak memiliki akses.');
    redirect($type === 'course' ? '/kuliah/' : '/organisasi/');
}

$pageTitle = 'Detail Tugas: ' . $task['judul'];

// Status Calculations
$isDone    = ($task['status'] === 'selesai');
$isProgres = ($task['status'] === 'progres');

$statusLabels = [
    'belum'   => 'Belum Mulai',
    'progres' => 'Sedang Dikerjakan',
    'selesai' => 'Selesai'
];
$statusClasses = [
    'belum'   => 'status-belum',
    'progres' => 'status-progres',
    'selesai' => 'status-selesai'
];
$nextStatusMap = [
    'belum'   => 'progres',
    'progres' => 'selesai',
    'selesai' => 'belum'
];
$currentStatusLabel = $statusLabels[$task['status']] ?? 'Belum Mulai';
$currentStatusClass = $statusClasses[$task['status']] ?? 'status-belum';
$nextStatus         = $nextStatusMap[$task['status']] ?? 'progres';

// Deadline Urgency Calculation
$urgencyClass = 'urgency-safe';
$urgencyLabel = '';
$deadlineText = '-';
if (!empty($task['deadline'])) {
    $deadlineTs = strtotime($task['deadline']);
    $diff = $deadlineTs - time();
    $diffDays = floor($diff / 86400);
    $deadlineText = date('d F Y, H:i', $deadlineTs) . ' WIB';

    if ($isDone) {
        $urgencyClass = 'urgency-safe';
        $urgencyLabel = 'Tugas Selesai';
    } elseif ($diff < 0) {
        $urgencyClass = 'urgency-overdue';
        $urgencyLabel = 'Batas Waktu Terlewat (' . abs($diffDays) . ' hari lalu)';
    } elseif ($diffDays == 0) {
        $urgencyClass = 'urgency-urgent';
        $urgencyLabel = 'Deadline Hari Ini (' . date('H:i', $deadlineTs) . ' WIB)';
    } elseif ($diffDays == 1) {
        $urgencyClass = 'urgency-soon';
        $urgencyLabel = 'Deadline Besok (' . date('H:i', $deadlineTs) . ' WIB)';
    } else {
        $urgencyClass = 'urgency-safe';
        $urgencyLabel = $diffDays . ' hari lagi';
    }
}

// Check if tempat_pengumpulan is a link
$isLinkPortal = false;
$portalUrl = trim($task['tempat_pengumpulan'] ?? '');
if (!empty($portalUrl) && (preg_match('~^https?://~i', $portalUrl) || filter_var($portalUrl, FILTER_VALIDATE_URL))) {
    $isLinkPortal = true;
}

// Fetch Materials / Uploads linked to this task
$materials = [];
if ($type === 'course') {
    $courseId = (int)$task['course_id'];
    $matRes = @$conn->query("
        SELECT * FROM uploads 
        WHERE user_id = $userId AND (course_task_id = $taskId OR (course_id = $courseId AND course_task_id IS NULL))
        ORDER BY CASE WHEN course_task_id = $taskId THEN 0 ELSE 1 END, created_at DESC
    ");
} else {
    $matRes = @$conn->query("
        SELECT * FROM uploads 
        WHERE user_id = $userId AND org_task_id = $taskId
        ORDER BY created_at DESC
    ");
}
if ($matRes) {
    $materials = $matRes->fetch_all(MYSQLI_ASSOC);
}

// Fetch Questions (Bank Soal & Jawaban) linked to this task
$questions = [];
$qRes = @$conn->query("
    SELECT * FROM study_questions 
    WHERE user_id = $userId AND task_type = '$type' AND task_id = $taskId 
    ORDER BY id ASC
");
if ($qRes) {
    $questions = $qRes->fetch_all(MYSQLI_ASSOC);
}

// Fetch Unlinked / Standalone Questions that can be attached to this task
$unlinkedQuestions = [];
if ($type === 'course') {
    $courseId = (int)$task['course_id'];
    $uqRes = @$conn->query("
        SELECT * FROM study_questions 
        WHERE user_id = $userId AND course_id = $courseId AND (task_id IS NULL OR task_type = 'none' OR task_id = 0)
        ORDER BY created_at DESC
    ");
    $unlinkedQuestions = $uqRes ? $uqRes->fetch_all(MYSQLI_ASSOC) : [];
} else {
    $orgId = (int)$task['org_id'];
    $uqRes = @$conn->query("
        SELECT * FROM study_questions 
        WHERE user_id = $userId AND org_id = $orgId AND (task_id IS NULL OR task_type = 'none' OR task_id = 0)
        ORDER BY created_at DESC
    ");
    $unlinkedQuestions = $uqRes ? $uqRes->fetch_all(MYSQLI_ASSOC) : [];
}

// Fetch General Materials from this course not yet specifically assigned to this task
$generalCourseMaterials = [];
if ($type === 'course') {
    $gmatRes = @$conn->query("
        SELECT * FROM uploads 
        WHERE user_id = $userId AND course_id = $courseId AND (course_task_id IS NULL OR course_task_id = 0)
        ORDER BY created_at DESC
    ");
    $generalCourseMaterials = $gmatRes ? $gmatRes->fetch_all(MYSQLI_ASSOC) : [];
}

require_once __DIR__ . '/../includes/header.php';

function formatDetailFileSize($bytes) {
    if ($bytes >= 1048576) return number_format($bytes / 1048576, 1) . ' MB';
    if ($bytes >= 1024)    return number_format($bytes / 1024, 1) . ' KB';
    return $bytes . ' B';
}
?>

<div class="breadcrumb" style="display: flex; align-items: center; gap: 0.5rem; font-size: 0.84rem; color: var(--text-muted); margin-bottom: 1rem; flex-wrap: wrap;">
    <a href="<?= BASE_URL ?>/dashboard/" style="color: var(--text-muted); text-decoration: none;">Dashboard</a>
    <span>/</span>
    <a href="<?= $parentUrl ?>" style="color: var(--text-muted); text-decoration: none;"><?= htmlspecialchars($parentTitle) ?></a>
    <span>/</span>
    <span style="color: var(--text-primary); font-weight: 600;">Detail Tugas</span>
</div>

<!-- Header Card Detail Tugas -->
<div class="task-detail-header-card">
    <div class="task-detail-title-row">
        <div>
            <div class="task-detail-badges" style="margin-bottom: 0.5rem;">
                <a href="<?= $parentUrl ?>" class="badge badge-purple" style="text-decoration: none;" title="Buka <?= $parentType ?>">
                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg>
                    <?= htmlspecialchars($parentTitle) ?>
                </a>
                <?php if ($type === 'course' && !empty($task['dosen'])): ?>
                    <span class="badge badge-gray" title="Dosen Pengampu">
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
                        <?= htmlspecialchars($task['dosen']) ?>
                    </span>
                <?php endif; ?>
                <?php if ($type === 'course' && !empty($task['kelas'])): ?>
                    <span class="badge badge-blue">Kelas <?= htmlspecialchars($task['kelas']) ?></span>
                <?php endif; ?>
            </div>
            <h1 class="task-detail-title"><?= htmlspecialchars($task['judul']) ?></h1>
        </div>

        <!-- Tombol Aksi Status & Navigasi -->
        <div style="display: flex; align-items: center; gap: 0.65rem; flex-wrap: wrap;">
            <a href="<?= BASE_URL ?>/proses?action=update_status&type=<?= $type ?>&id=<?= $taskId ?>&status=<?= $nextStatus ?>&return=<?= urlencode('/tugas/detail?type=' . $type . '&id=' . $taskId) ?>" 
               class="status-pill <?= $currentStatusClass ?>" 
               style="font-size: 0.85rem; padding: 0.45rem 0.95rem; cursor: pointer; text-decoration: none;"
               title="Klik untuk ubah status ke: <?= ucfirst($statusLabels[$nextStatus] ?? $nextStatus) ?>">
                <?php if ($isDone): ?>
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><polyline points="20 6 9 17 4 12"/></svg>
                <?php elseif ($isProgres): ?>
                    <span style="width: 7px; height: 7px; border-radius: 50%; background: #0284c7; display: inline-block;"></span>
                <?php else: ?>
                    <span style="width: 7px; height: 7px; border-radius: 50%; background: #94a3b8; display: inline-block;"></span>
                <?php endif; ?>
                <span>Status: <strong><?= $currentStatusLabel ?></strong> (Ganti &rarr;)</span>
            </a>

                        <button type="button" class="btn btn-secondary btn-sm" onclick="openEditTaskModal()">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                Edit Tugas
            </button>

            <?php if ($type === 'course'): ?>
                <a href="<?= BASE_URL ?>/proses?action=delete_course_task&id=<?= $taskId ?>&course_id=<?= $task['course_id'] ?>" 
                   class="btn btn-danger-ghost btn-sm" 
                   data-confirm="Hapus tugas &quot;<?= htmlspecialchars(addslashes($task['judul']), ENT_QUOTES) ?>&quot; secara permanen?" 
                   title="Hapus Tugas">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                    Hapus Tugas
                </a>
            <?php else: ?>
                <a href="<?= BASE_URL ?>/proses?action=delete_org_task&id=<?= $taskId ?>&org_id=<?= $task['org_id'] ?>" 
                   class="btn btn-danger-ghost btn-sm" 
                   data-confirm="Hapus tugas organisasi &quot;<?= htmlspecialchars(addslashes($task['judul']), ENT_QUOTES) ?>&quot; secara permanen?" 
                   title="Hapus Tugas">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                    Hapus Tugas
                </a>
            <?php endif; ?>
        </div>
    </div>
</div>

<!-- Layout 2 Kolom: Kiri Informasi & Catatan, Kanan Tempat Pengumpulan & Deadline -->
<div class="task-detail-grid">
    <!-- Kolom Kiri: Deskripsi Tugas & Catatan Tambahan -->
    <div>
        <!-- Deskripsi Tugas -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/><line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/><line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/></svg>
                    Deskripsi & Instruksi Tugas
                </h3>
            </div>
            <div style="font-size: 0.92rem; color: var(--text-primary); line-height: 1.65; white-space: pre-line;">
                <?= !empty($task['deskripsi']) ? htmlspecialchars($task['deskripsi']) : '<em style="color: var(--text-muted);">Tidak ada deskripsi rincian untuk tugas ini.</em>' ?>
            </div>
        </div>

        <!-- Catatan Pribadi / Progress Tugas -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>
                    Catatan Pribadi & Konsep Pengerjaan
                </h3>
                <span id="noteSaveStatus" style="font-size: 0.78rem; color: var(--success); display: none;">Tersimpan!</span>
            </div>
            <p style="font-size: 0.82rem; color: var(--text-secondary); margin-bottom: 0.75rem;">
                Tuliskan draft ide, referensi pustaka, pembagian kelompok, atau catatan pribadi terkait pengerjaan tugas ini:
            </p>
            <form method="POST" action="<?= BASE_URL ?>/proses" id="taskNoteForm">
                <input type="hidden" name="action" value="save_task_note">
                <input type="hidden" name="task_type" value="<?= $type ?>">
                <input type="hidden" name="task_id" value="<?= $taskId ?>">
                <textarea name="catatan" class="task-note-textarea" placeholder="Tulis catatan, link referensi, pembagian tugas kelompok, atau draft jawaban di sini..."><?= htmlspecialchars($task['catatan'] ?? '') ?></textarea>
                <div style="display: flex; justify-content: flex-end; margin-top: 0.65rem;">
                    <button type="submit" class="btn btn-primary btn-sm">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/></svg>
                        Simpan Catatan
                    </button>
                </div>
            </form>
        </div>

        <!-- Seksi Bank Soal & Jawaban Terkait Tugas Ini -->
        <div class="task-card-box">
            <div class="task-card-box-header" style="flex-wrap: wrap; gap: 0.5rem;">
                <div>
                    <h3 class="task-card-box-title">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
                        Latihan, Soal &amp; Kunci Jawaban
                    </h3>
                    <p style="font-size: 0.8rem; color: var(--text-secondary); margin: 0.2rem 0 0;">
                        Kumpulan pertanyaan/soal dan jawaban yang terhubung dengan tugas ini.
                    </p>
                </div>
                <div style="display: flex; gap: 0.4rem; align-items: center; flex-wrap: wrap;">
                    <?php if (!empty($unlinkedQuestions)): ?>
                        <button type="button" class="btn btn-secondary btn-sm" onclick="openLinkExistingQuestionModal()" title="Tautkan soal latihan mandiri yang sudah ada">
                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                            Tautkan Soal Mandiri (<?= count($unlinkedQuestions) ?>)
                        </button>
                    <?php endif; ?>
                    <button type="button" class="btn btn-primary btn-sm" onclick="openAddQuestionModal()">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                        + Tambah Soal Baru
                    </button>
                </div>
            </div>

            <?php if (empty($questions)): ?>
                <div style="text-align: center; padding: 2rem 1rem; color: var(--text-muted); background: var(--bg-hover); border-radius: var(--radius-sm);">
                    <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" style="opacity: 0.6; margin-bottom: 0.4rem;"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>
                    <p style="margin: 0; font-size: 0.88rem;">Belum ada soal &amp; jawaban yang ditautkan ke tugas ini.</p>
                    <p style="margin: 0.25rem 0 0; font-size: 0.78rem;">Anda bisa menambahkan butir soal baru atau menautkan dari bank soal latihan mandiri.</p>
                    <?php if (!empty($unlinkedQuestions)): ?>
                        <div style="margin-top: 0.85rem;">
                            <button type="button" class="btn btn-secondary btn-sm" onclick="openLinkExistingQuestionModal()">
                                🔗 Pilih dari Latihan Mandiri (<?= count($unlinkedQuestions) ?> tersedia)
                            </button>
                        </div>
                    <?php endif; ?>
                </div>
            <?php else: ?>
                <div style="display: flex; flex-direction: column; gap: 0.75rem;">
                    <?php foreach ($questions as $q): ?>
                        <?php
                        $diffClass = 'diff-badge-' . ($q['tingkat_kesulitan'] ?: 'sedang');
                        ?>
                        <div class="question-card" id="q-card-<?= $q['id'] ?>">
                            <div class="question-card-top">
                                <div>
                                    <div class="question-card-meta">
                                        <span class="<?= $diffClass ?>"><?= ucfirst($q['tingkat_kesulitan'] ?: 'Sedang') ?></span>
                                        <span style="font-size: 0.75rem; color: var(--text-muted);">&bull; <?= date('d M Y', strtotime($q['created_at'])) ?></span>
                                    </div>
                                    <h4 class="question-card-title"><?= htmlspecialchars($q['judul']) ?></h4>
                                </div>
                                <div style="display: flex; gap: 0.25rem; align-items: center;">
                                    <button type="button" class="btn btn-ghost btn-sm" 
                                            data-id="<?= $q['id'] ?>" 
                                            onclick="openEditQuestionModal(<?= (int)$q['id'] ?>)" title="Edit Soal">
                                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                                    </button>
                                    <form method="POST" action="<?= BASE_URL ?>/proses" style="display: inline;" data-confirm="Lepas tautan soal ini dari tugas? Soal akan beralih menjadi latihan mandiri tanpa dihapus.">
                                        <input type="hidden" name="action" value="link_question_task">
                                        <input type="hidden" name="id" value="<?= $q['id'] ?>">
                                        <input type="hidden" name="task_type" value="none">
                                        <input type="hidden" name="task_id" value="">
                                        <input type="hidden" name="return" value="/tugas/detail?type=<?= $type ?>&id=<?= $taskId ?>">
                                        <button type="submit" class="btn btn-ghost btn-sm" title="Lepas tautan dari tugas (jadikan latihan mandiri)">
                                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
                                        </button>
                                    </form>
                                    <a href="<?= BASE_URL ?>/proses?action=delete_question&id=<?= $q['id'] ?>&return=<?= urlencode('/tugas/detail?type=' . $type . '&id=' . $taskId) ?>" 
                                       class="btn btn-danger-ghost btn-sm" data-confirm="Hapus butir soal &amp; kunci jawaban ini secara permanen?" title="Hapus Soal">
                                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                                    </a>
                                </div>
                            </div>

                            <!-- Pertanyaan / Soal -->
                            <div class="question-q-text">
                                <?= nl2br(htmlspecialchars($q['pertanyaan'] ?: '(Lihat berkas atau tautan soal di bawah)')) ?>
                            </div>

                            <!-- Lampiran Berkas / Tautan Soal jika ada -->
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

                            <!-- Jawaban & Pembahasan (Toggle Accordion) -->
                            <div class="question-ans-wrapper">
                                <button type="button" class="btn-toggle-answer" onclick="toggleAnswer(<?= $q['id'] ?>, this)">
                                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
                                    <span>Tampilkan Jawaban &amp; Pembahasan</span>
                                </button>

                                <div class="question-ans-box" id="ans-box-<?= $q['id'] ?>">
                                    <div class="question-ans-header">
                                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"/></svg>
                                        Kunci Jawaban
                                    </div>
                                    <div class="question-ans-content">
                                        <?= !empty($q['jawaban']) ? nl2br(htmlspecialchars($q['jawaban'])) : '<em style="color: var(--text-muted);">Belum ada jawaban tertulis.</em>' ?>
                                    </div>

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

                                    <?php if (!empty($q['catatan'])): ?>
                                        <div class="question-note-content">
                                            <strong>Pembahasan / Catatan:</strong><br>
                                            <?= nl2br(htmlspecialchars($q['catatan'])) ?>
                                        </div>
                                    <?php endif; ?>
                                </div>
                            </div>
                        </div>
                    <?php endforeach; ?>
                </div>
            <?php endif; ?>
        </div>
    </div>

    <!-- Kolom Kanan: Deadline, Portal/Tempat Pengumpulan & Berkas/Materi -->
    <div>
        <!-- Card 1: Batas Waktu / Deadline -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
                    Batas Waktu Pengumpulan
                </h3>
            </div>
            <div>
                <span class="urgency-badge <?= $urgencyClass ?>" style="font-size: 0.82rem; padding: 0.25rem 0.65rem;">
                    <?= $urgencyLabel ?>
                </span>
                <div style="font-size: 1.05rem; font-weight: 700; color: var(--text-primary); margin-top: 0.65rem;">
                    <?= $deadlineText ?>
                </div>
            </div>
        </div>

        <!-- Card 2: Tempat / Portal Pengumpulan -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>
                    Tempat / Portal Pengumpulan
                </h3>
            </div>

            <?php if (!empty($task['tempat_pengumpulan'])): ?>
                <?php if ($isLinkPortal): ?>
                    <div class="portal-action-box">
                        <div class="portal-action-text" title="<?= htmlspecialchars($portalUrl) ?>">
                            <span class="task-place-badge is-link" style="max-width: 100%;">
                                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                <span class="task-place-text"><?= htmlspecialchars($portalUrl) ?></span>
                            </span>
                        </div>
                        <div style="display: flex; gap: 0.4rem; width: 100%; margin-top: 0.35rem;">
                            <a href="<?= htmlspecialchars($portalUrl) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-primary btn-sm" style="flex: 1; justify-content: center; font-size: 0.78rem;">
                                Buka Tautan
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
                            </a>
                            <button type="button" class="btn btn-secondary btn-sm" onclick="copyPortalLink('<?= htmlspecialchars(addslashes($portalUrl)) ?>')" title="Salin Tautan">
                                Salin
                            </button>
                        </div>
                    </div>
                <?php else: ?>
                    <div style="background: var(--bg-hover); padding: 0.75rem 0.9rem; border-radius: var(--radius-sm); font-size: 0.9rem; color: var(--text-primary); display: flex; align-items: center; gap: 0.5rem;">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>
                        <span><?= htmlspecialchars($task['tempat_pengumpulan']) ?></span>
                    </div>
                <?php endif; ?>
            <?php else: ?>
                <p style="font-size: 0.84rem; color: var(--text-muted); margin: 0;">
                    Belum ditentukan tempat atau portal pengumpulan.
                </p>
            <?php endif; ?>
        </div>

        <!-- Card 3: Berkas & Materi Terkait Tugas -->
        <div class="task-card-box">
            <div class="task-card-box-header" style="flex-wrap: wrap; gap: 0.5rem;">
                <div>
                    <h3 class="task-card-box-title">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
                        Materi &amp; Berkas Terkait
                    </h3>
                </div>
                <div style="display: flex; gap: 0.35rem; align-items: center; flex-wrap: wrap;">
                    <?php if (!empty($generalCourseMaterials)): ?>
                        <button type="button" class="btn btn-secondary btn-sm" onclick="openLinkExistingMaterialModal()" title="Tautkan materi umum kuliah ke tugas ini">
                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                            Tautkan Materi (<?= count($generalCourseMaterials) ?>)
                        </button>
                    <?php endif; ?>
                    <button type="button" class="btn btn-ghost btn-sm" onclick="openUploadModal()" title="Tambah berkas / link materi baru">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                        Upload Baru
                    </button>
                </div>
            </div>

            <?php if (empty($materials)): ?>
                <p style="font-size: 0.84rem; color: var(--text-muted); margin: 0; text-align: center; padding: 1.25rem 0;">
                    Belum ada berkas atau tautan materi yang ditautkan ke tugas ini.
                </p>
            <?php else: ?>
                <div style="display: flex; flex-direction: column; gap: 0.5rem;">
                    <?php foreach ($materials as $m): ?>
                        <?php
                        $isTaskSpecific = ($m['course_task_id'] == $taskId || ($type === 'org' && $m['org_task_id'] == $taskId));
                        $isUrl = !empty($m['link_url']);
                        ?>
                        <div style="background: var(--bg-hover); padding: 0.65rem 0.85rem; border-radius: var(--radius-sm); border: 1px solid var(--border); display: flex; align-items: flex-start; justify-content: space-between; gap: 0.5rem;">
                            <div style="min-width: 0; flex: 1;">
                                <div style="display: flex; align-items: center; gap: 0.4rem; flex-wrap: wrap;">
                                    <span style="font-size: 0.86rem; font-weight: 600; color: var(--text-primary); word-break: break-word;">
                                        <?= htmlspecialchars($m['judul']) ?>
                                    </span>
                                    <?php if ($isTaskSpecific): ?>
                                        <span class="badge badge-purple" style="font-size: 0.65rem;">Khusus Tugas Ini</span>
                                    <?php else: ?>
                                        <span class="badge badge-gray" style="font-size: 0.65rem; color: var(--text-muted);">Materi Umum Kuliah</span>
                                    <?php endif; ?>
                                </div>
                                <?php if (!empty($m['catatan'])): ?>
                                    <p style="font-size: 0.78rem; color: var(--text-secondary); margin: 0.25rem 0 0;">
                                        <?= htmlspecialchars($m['catatan']) ?>
                                    </p>
                                <?php endif; ?>
                                <span style="font-size: 0.72rem; color: var(--text-muted); display: block; margin-top: 0.2rem;">
                                    <?= $isUrl ? 'Tautan Eksternal' : formatDetailFileSize($m['ukuran_file']) ?> &bull; <?= date('d M Y', strtotime($m['created_at'])) ?>
                                </span>
                            </div>

                            <div style="display: flex; gap: 0.35rem; flex-shrink: 0; align-items: center; flex-wrap: wrap;">
                                <a href="<?= BASE_URL ?>/materi/detail?id=<?= $m['id'] ?>" class="btn btn-primary-ghost btn-sm" style="padding: 0.25rem 0.5rem; font-size: 0.75rem;" title="Buka Detail Materi">
                                    Detail
                                </a>
                                <a href="<?= BASE_URL ?>/materi/detail?id=<?= $m['id'] ?>&edit=1" class="btn btn-ghost btn-sm" style="padding: 0.25rem 0.45rem; font-size: 0.75rem;" title="Edit Materi">
                                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                                    Edit
                                </a>
                                <a href="<?= BASE_URL ?>/proses?action=delete_upload&id=<?= $m['id'] ?>&return=<?= urlencode('/tugas/detail?type=' . $type . '&id=' . $taskId) ?>" 
                                   class="btn btn-danger-ghost btn-sm" style="padding: 0.25rem 0.45rem; font-size: 0.75rem;" data-confirm="Hapus materi &quot;<?= htmlspecialchars(addslashes($m['judul']), ENT_QUOTES) ?>&quot; secara permanen?" title="Hapus Materi">
                                    Hapus
                                </a>
                            </div>
                        </div>
                    <?php endforeach; ?>
                </div>
            <?php endif; ?>
        </div>
    </div>
</div>

<!-- ==========================================================================
     MODALS
     ========================================================================== -->

<!-- 1. Modal Edit Tugas -->
<div class="modal-overlay" id="editTaskModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Tugas</h2>
            <button class="modal-close" onclick="closeModal('editTaskModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses" id="formEditTask">
            <div class="modal-body">
                <input type="hidden" name="action" value="<?= $type === 'course' ? 'edit_course_task' : 'edit_org_task' ?>">
                <input type="hidden" name="id" value="<?= $taskId ?>">
                <input type="hidden" name="task_id" value="<?= $taskId ?>">
                <input type="hidden" name="type" value="<?= $type ?>">
                <?php if ($type === 'course'): ?>
                    <input type="hidden" name="course_id" value="<?= $task['course_id'] ?>">
                <?php else: ?>
                    <input type="hidden" name="org_id" value="<?= $task['org_id'] ?>">
                <?php endif; ?>
                <input type="hidden" name="return" value="/tugas/detail?type=<?= $type ?>&id=<?= $taskId ?>">

                <div class="form-group">
                    <label for="edit_judul">Judul Tugas</label>
                    <input type="text" id="edit_judul" name="judul" class="form-control" value="<?= htmlspecialchars($task['judul']) ?>" required>
                </div>
                <div class="form-group">
                    <label for="edit_deskripsi">Deskripsi & Catatan Tugas</label>
                    <textarea id="edit_deskripsi" name="deskripsi" class="form-control" rows="4"><?= htmlspecialchars($task['deskripsi'] ?? '') ?></textarea>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_deadline">Tenggat Waktu (Deadline)</label>
                        <input type="datetime-local" id="edit_deadline" name="deadline" class="form-control" value="<?= !empty($task['deadline']) ? date('Y-m-d\TH:i', strtotime($task['deadline'])) : '' ?>">
                    </div>
                    <div class="form-group">
                        <label for="edit_status">Status Tugas</label>
                        <select id="edit_status" name="status" class="form-control">
                            <option value="belum" <?= $task['status'] === 'belum' ? 'selected' : '' ?>>Belum Mulai</option>
                            <option value="progres" <?= $task['status'] === 'progres' ? 'selected' : '' ?>>Sedang Dikerjakan</option>
                            <option value="selesai" <?= $task['status'] === 'selesai' ? 'selected' : '' ?>>Selesai</option>
                        </select>
                    </div>
                </div>
                <div class="form-group">
                    <label for="edit_tempat">Tempat / Portal Pengumpulan</label>
                    <input type="text" id="edit_tempat" name="tempat" class="form-control" value="<?= htmlspecialchars($task['tempat_pengumpulan'] ?? '') ?>" placeholder="Link Google Classroom, SPADA, Email, atau Ruangan...">
                    <small style="color: var(--text-muted); font-size: 0.78rem;">Masukkan link URL lengkap (misal https://...) jika dikumpulkan online.</small>
                </div>
            </div>
            <div class="modal-footer" style="display: flex; justify-content: space-between; align-items: center;">
                <?php if ($type === 'course'): ?>
                    <a href="<?= BASE_URL ?>/proses?action=delete_course_task&id=<?= $taskId ?>&course_id=<?= $task['course_id'] ?>" 
                       class="btn btn-danger-ghost btn-sm" 
                       data-confirm="Hapus tugas ini secara permanen?">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                        Hapus Tugas
                    </a>
                <?php else: ?>
                    <a href="<?= BASE_URL ?>/proses?action=delete_org_task&id=<?= $taskId ?>&org_id=<?= $task['org_id'] ?>" 
                       class="btn btn-danger-ghost btn-sm" 
                       data-confirm="Hapus tugas ini secara permanen?">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                        Hapus Tugas
                    </a>
                <?php endif; ?>
                <div style="display: flex; gap: 0.5rem;">
                    <button type="button" class="btn btn-secondary" onclick="closeModal('editTaskModal')">Batal</button>
                    <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
                </div>
            </div>
        </form>
    </div>
</div>

<!-- 2. Modal Tambah Soal & Jawaban -->
<div class="modal-overlay" id="addQuestionModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah Soal &amp; Kunci Jawaban</h2>
            <button class="modal-close" onclick="closeModal('addQuestionModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses" enctype="multipart/form-data">
            <div class="modal-body">
                <input type="hidden" name="action" value="add_question">
                <input type="hidden" name="task_type" value="<?= $type ?>">
                <input type="hidden" name="task_id" value="<?= $taskId ?>">
                <?php if ($type === 'course'): ?>
                    <input type="hidden" name="course_id" value="<?= $task['course_id'] ?>">
                <?php else: ?>
                    <input type="hidden" name="org_id" value="<?= $task['org_id'] ?>">
                <?php endif; ?>
                <input type="hidden" name="return" value="/tugas/detail?type=<?= $type ?>&id=<?= $taskId ?>">

                <div class="form-group">
                    <label for="q_judul">Judul / Topik Soal</label>
                    <input type="text" id="q_judul" name="judul" class="form-control" placeholder="Contoh: Soal No. 1 - Algoritma Dijkstra, Latihan Kuis 2" required>
                </div>
                <div class="form-group">
                    <label for="q_tingkat">Tingkat Kesulitan</label>
                    <select id="q_tingkat" name="tingkat_kesulitan" class="form-control">
                        <option value="mudah">Mudah</option>
                        <option value="sedang" selected>Sedang</option>
                        <option value="sulit">Sulit</option>
                    </select>
                </div>
                <div class="form-group">
                    <label for="q_pertanyaan">Pertanyaan / Soal</label>
                    <textarea id="q_pertanyaan" name="pertanyaan" class="form-control" rows="3" placeholder="Tuliskan isi pertanyaan atau soal di sini..."></textarea>
                </div>

                <!-- Lampiran Berkas / Link Soal -->
                <div style="background: var(--bg-hover); padding: 0.85rem; border-radius: 8px; border: 1px dashed var(--border); margin-bottom: 1rem;">
                    <label style="font-size: 0.85rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.4rem; display: flex; align-items: center; gap: 0.4rem;">
                        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>
                        Lampiran Berkas / Tautan Soal (Opsional)
                    </label>
                    <div class="grid-2-responsive">
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Upload File Soal</label>
                            <input type="file" name="file_soal" class="form-control" style="font-size: 0.8rem; padding: 0.35rem 0.5rem;" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt">
                        </div>
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Link Soal Online</label>
                            <input type="url" name="link_soal" class="form-control" placeholder="https://..." style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="form-group">
                    <label for="q_jawaban">Kunci Jawaban</label>
                    <textarea id="q_jawaban" name="jawaban" class="form-control" rows="3" placeholder="Tuliskan kunci jawaban yang benar..."></textarea>
                </div>

                <!-- Lampiran Berkas / Link Jawaban -->
                <div style="background: rgba(16, 185, 129, 0.05); padding: 0.85rem; border-radius: 8px; border: 1px dashed rgba(16, 185, 129, 0.3); margin-bottom: 1rem;">
                    <label style="font-size: 0.85rem; font-weight: 600; color: #10b981; margin-bottom: 0.4rem; display: flex; align-items: center; gap: 0.4rem;">
                        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="#10b981" stroke-width="2"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>
                        Lampiran Berkas / Video Jawaban (Opsional)
                    </label>
                    <div class="grid-2-responsive">
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Upload File Jawaban</label>
                            <input type="file" name="file_jawaban" class="form-control" style="font-size: 0.8rem; padding: 0.35rem 0.5rem;" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt,.mp4">
                        </div>
                        <div>
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Link Video / Jawaban</label>
                            <input type="url" name="link_jawaban" class="form-control" placeholder="https://youtube.com/..." style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="form-group">
                    <label for="q_catatan">Catatan / Pembahasan Tambahan (Opsional)</label>
                    <textarea id="q_catatan" name="catatan" class="form-control" rows="2" placeholder="Langkah penyelesaian, rumus yang digunakan, dsb..."></textarea>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addQuestionModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Soal</button>
            </div>
        </form>
    </div>
</div>

<!-- 3. Modal Edit Soal & Jawaban -->
<div class="modal-overlay" id="editQuestionModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Soal &amp; Jawaban</h2>
            <button class="modal-close" onclick="closeModal('editQuestionModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses" enctype="multipart/form-data">
            <div class="modal-body">
                <input type="hidden" name="action" value="edit_question">
                <input type="hidden" name="id" id="edit_q_id">
                <input type="hidden" name="task_type" value="<?= $type ?>">
                <input type="hidden" name="task_id" value="<?= $taskId ?>">
                <?php if ($type === 'course'): ?>
                    <input type="hidden" name="course_id" value="<?= $task['course_id'] ?>">
                <?php else: ?>
                    <input type="hidden" name="org_id" value="<?= $task['org_id'] ?>">
                <?php endif; ?>
                <input type="hidden" name="return" value="/tugas/detail?type=<?= $type ?>&id=<?= $taskId ?>">

                <div class="form-group">
                    <label for="edit_q_judul">Judul / Topik Soal</label>
                    <input type="text" id="edit_q_judul" name="judul" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="edit_q_tingkat">Tingkat Kesulitan</label>
                    <select id="edit_q_tingkat" name="tingkat_kesulitan" class="form-control">
                        <option value="mudah">Mudah</option>
                        <option value="sedang">Sedang</option>
                        <option value="sulit">Sulit</option>
                    </select>
                </div>
                <div class="form-group">
                    <label for="edit_q_pertanyaan">Pertanyaan / Soal</label>
                    <textarea id="edit_q_pertanyaan" name="pertanyaan" class="form-control" rows="3"></textarea>
                </div>

                <!-- Lampiran Berkas / Link Soal -->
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
                            <label style="font-size: 0.78rem; color: var(--text-muted); margin-bottom: 0.25rem; display: block;">Link Soal Online</label>
                            <input type="text" inputmode="url" id="edit_q_link_soal" name="link_soal" class="form-control" placeholder="https://..." style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="form-group">
                    <label for="edit_q_jawaban">Kunci Jawaban</label>
                    <textarea id="edit_q_jawaban" name="jawaban" class="form-control" rows="3"></textarea>
                </div>

                <!-- Lampiran Berkas / Link Jawaban -->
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
                            <input type="text" inputmode="url" id="edit_q_link_jawaban" name="link_jawaban" class="form-control" placeholder="https://youtube.com/..." style="font-size: 0.8rem; padding: 0.35rem 0.5rem;">
                        </div>
                    </div>
                </div>

                <div class="form-group">
                    <label for="edit_q_catatan">Catatan / Pembahasan Tambahan (Opsional)</label>
                    <textarea id="edit_q_catatan" name="catatan" class="form-control" rows="2"></textarea>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editQuestionModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<!-- 4. Modal Upload / Tautan Berkas Terkait Tugas -->
<div class="modal-overlay" id="uploadModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah Berkas / Tautan Materi</h2>
            <button class="modal-close" onclick="closeModal('uploadModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/upload" enctype="multipart/form-data">
            <div class="modal-body">
                <input type="hidden" name="user_id" value="<?= $userId ?>">
                <?php if ($type === 'course'): ?>
                    <input type="hidden" name="course_id" value="<?= $task['course_id'] ?>">
                    <input type="hidden" name="task_id" value="<?= $taskId ?>">
                <?php else: ?>
                    <input type="hidden" name="org_id" value="<?= $task['org_id'] ?>">
                    <input type="hidden" name="org_task_id" value="<?= $taskId ?>">
                <?php endif; ?>
                <input type="hidden" name="return_url" value="/tugas/detail?type=<?= $type ?>&id=<?= $taskId ?>">

                <div class="form-group">
                    <label for="upload_tipe">Jenis Berkas</label>
                    <select id="upload_tipe" name="tipe" class="form-control">
                        <option value="materi">Materi / Modul Penunjang</option>
                        <option value="soal">Soal / Instruksi Tambahan</option>
                        <option value="jawaban">Hasil / Jawaban Tugas</option>
                    </select>
                </div>
                <div class="form-group">
                    <label for="upload_judul">Judul Berkas / Materi</label>
                    <input type="text" id="upload_judul" name="judul" class="form-control" placeholder="Contoh: Modul Praktikum Bab 3, Link Referensi" required>
                </div>

                <div class="form-group">
                    <label>Metode Input</label>
                    <div style="display: flex; gap: 1rem; margin-bottom: 0.5rem;">
                        <label style="display: inline-flex; align-items: center; gap: 0.35rem; cursor: pointer;">
                            <input type="radio" name="upload_method" value="link" checked onchange="toggleUploadMethod('link')"> Tautan / Link Online (G-Drive, YouTube, dsb)
                        </label>
                        <label style="display: inline-flex; align-items: center; gap: 0.35rem; cursor: pointer;">
                            <input type="radio" name="upload_method" value="file" onchange="toggleUploadMethod('file')"> Unggah File Langsung
                        </label>
                    </div>
                </div>

                <div class="form-group" id="group_link_url">
                    <label for="upload_link_url">URL / Tautan Dokumen</label>
                    <input type="url" id="upload_link_url" name="link_url" class="form-control" placeholder="https://drive.google.com/..." autocomplete="off">
                </div>

                <div class="form-group" id="group_file_upload" style="display: none;">
                    <label for="upload_file">Pilih Berkas (PDF, DOCX, PPTX, ZIP, Gambar - Maks. 10MB)</label>
                    <input type="file" id="upload_file" name="file" class="form-control">
                </div>

                <div class="form-group">
                    <label for="upload_catatan">Catatan Singkat (Opsional)</label>
                    <input type="text" id="upload_catatan" name="catatan" class="form-control" placeholder="Ringkasan poin penting berkas ini...">
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('uploadModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Berkas</button>
            </div>
        </form>
    </div>
</div>

<!-- 5. Modal Tautkan Soal Mandiri yang Sudah Ada -->
<div class="modal-overlay" id="linkExistingQuestionModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tautkan Soal Latihan Mandiri ke Tugas Ini</h2>
            <button class="modal-close" onclick="closeModal('linkExistingQuestionModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="link_question_task">
                <input type="hidden" name="task_type" value="<?= $type ?>">
                <input type="hidden" name="task_id" value="<?= $taskId ?>">
                <input type="hidden" name="return" value="/tugas/detail?type=<?= $type ?>&id=<?= $taskId ?>">

                <p style="font-size: 0.88rem; color: var(--text-secondary); margin-bottom: 1rem;">
                    Pilih butir soal dari bank latihan mandiri untuk dihubungkan ke tugas <strong><?= htmlspecialchars($task['judul']) ?></strong>.
                </p>

                <div class="form-group">
                    <label for="select_existing_question">Pilih Butir Soal Latihan</label>
                    <select id="select_existing_question" name="id" class="form-control" required>
                        <option value="">-- Pilih Soal Latihan --</option>
                        <?php foreach ($unlinkedQuestions as $uq): ?>
                            <option value="<?= $uq['id'] ?>">
                                [<?= ucfirst($uq['tingkat_kesulitan'] ?: 'Sedang') ?>] <?= htmlspecialchars(mb_strimwidth($uq['judul'] ?: $uq['pertanyaan'], 0, 60, '...')) ?>
                            </option>
                        <?php endforeach; ?>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('linkExistingQuestionModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Tautkan ke Tugas Ini</button>
            </div>
        </form>
    </div>
</div>

<!-- 6. Modal Tautkan Materi Kuliah yang Sudah Ada -->
<div class="modal-overlay" id="linkExistingMaterialModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tautkan Materi Kuliah ke Tugas Ini</h2>
            <button class="modal-close" onclick="closeModal('linkExistingMaterialModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="link_upload_task">
                <input type="hidden" name="course_task_id" value="<?= $type === 'course' ? $taskId : '' ?>">
                <input type="hidden" name="org_task_id" value="<?= $type === 'org' ? $taskId : '' ?>">
                <input type="hidden" name="return" value="/tugas/detail?type=<?= $type ?>&id=<?= $taskId ?>">

                <p style="font-size: 0.88rem; color: var(--text-secondary); margin-bottom: 1rem;">
                    Pilih berkas atau tautan materi dari mata kuliah ini untuk dikaitkan secara khusus dengan tugas <strong><?= htmlspecialchars($task['judul']) ?></strong>.
                </p>

                <div class="form-group">
                    <label for="select_existing_material">Pilih Berkas / Materi</label>
                    <select id="select_existing_material" name="id" class="form-control" required>
                        <option value="">-- Pilih Materi Kuliah --</option>
                        <?php foreach ($generalCourseMaterials as $gm): ?>
                            <option value="<?= $gm['id'] ?>">
                                [<?= ucfirst($gm['tipe']) ?>] <?= htmlspecialchars($gm['judul']) ?> (<?= !empty($gm['link_url']) ? 'Tautan' : formatDetailFileSize($gm['ukuran_file']) ?>)
                            </option>
                        <?php endforeach; ?>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('linkExistingMaterialModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Tautkan ke Tugas Ini</button>
            </div>
        </form>
    </div>
</div>

<script type="application/json" id="taskQuestionsJson"><?= json_encode($questions, JSON_HEX_TAG | JSON_HEX_AMP | JSON_UNESCAPED_UNICODE) ?: '[]' ?></script>

<script>
function openLinkExistingQuestionModal() {
    openModal('linkExistingQuestionModal');
}

function openLinkExistingMaterialModal() {
    openModal('linkExistingMaterialModal');
}

function openEditTaskModal() {
    openModal('editTaskModal');
}

function openAddQuestionModal() {
    openModal('addQuestionModal');
}

let taskQuestionsData = [];
try {
    const qDataEl = document.getElementById('taskQuestionsJson');
    if (qDataEl && qDataEl.textContent) {
        taskQuestionsData = JSON.parse(qDataEl.textContent.trim());
    }
} catch (e) {
    console.error('Error parsing taskQuestionsJson:', e);
}

function openEditQuestionModal(target) {
    if (!target && target !== 0) return;
    let q = null;

    // 1. If target is question ID (number or numeric string)
    if (typeof target === 'number' || (typeof target === 'string' && /^\d+$/.test(target.trim()))) {
        const id = parseInt(target, 10);
        if (Array.isArray(taskQuestionsData)) {
            q = taskQuestionsData.find(item => item && parseInt(item.id, 10) === id);
        }
    }
    // 2. If target is already a question object
    else if (target && typeof target === 'object' && target.id && !target.getAttribute) {
        q = target;
    }
    // 3. If target is an HTMLElement (the button or child SVG/path)
    else if (target && (target instanceof HTMLElement || target.getAttribute)) {
        const btn = target.closest ? (target.closest('button[data-id], button[data-question]') || target) : target;
        const qId = btn.getAttribute ? btn.getAttribute('data-id') : null;
        if (qId && Array.isArray(taskQuestionsData)) {
            const id = parseInt(qId, 10);
            q = taskQuestionsData.find(item => item && parseInt(item.id, 10) === id);
        }
        if (!q && btn.getAttribute) {
            const raw = btn.getAttribute('data-question');
            if (raw) {
                try {
                    q = JSON.parse(raw);
                } catch(err) {
                    console.error('Failed to parse question JSON:', err);
                }
            }
        }
    }

    if (!q) {
        console.error('Data soal tidak ditemukan untuk edit modal:', target);
        return;
    }

    const setVal = (id, val) => {
        const el = document.getElementById(id);
        if (el) el.value = val !== undefined && val !== null ? val : '';
    };

    setVal('edit_q_id', q.id);
    setVal('edit_q_judul', q.judul || '');
    setVal('edit_q_tingkat', (q.tingkat_kesulitan || 'sedang').toLowerCase());
    setVal('edit_q_pertanyaan', q.pertanyaan || '');
    setVal('edit_q_jawaban', q.jawaban || '');
    setVal('edit_q_catatan', q.catatan || q.sumber || '');
    setVal('edit_q_link_soal', q.link_soal || '');
    setVal('edit_q_link_jawaban', q.link_jawaban || '');

    const escapeHtml = (str) => {
        if (!str) return '';
        const p = document.createElement('p');
        p.textContent = str;
        return p.innerHTML;
    };

    const fSoalInfo = document.getElementById('edit_q_file_soal_info');
    if (fSoalInfo) {
        if (q.file_soal) {
            const fName = escapeHtml(q.nama_file_soal || 'File Soal');
            fSoalInfo.innerHTML = '<div style="font-size:0.75rem; color:var(--accent); margin-bottom:0.4rem; background:rgba(2,132,199,0.08); padding:4px 8px; border-radius:6px; display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:4px;"><span>📄 File Soal: <strong>' + fName + '</strong></span> <label style="color:var(--danger); cursor:pointer; font-weight:500;"><input type="checkbox" name="hapus_file_soal" value="1"> Hapus file ini</label></div>';
        } else {
            fSoalInfo.innerHTML = '';
        }
    }

    const fJawabanInfo = document.getElementById('edit_q_file_jawaban_info');
    if (fZawabanInfo) {
        if (q.file_jawaban) {
            const fName = escapeHtml(q.nama_file_jawaban || 'File Jawaban');
            fZawabanInfo.innerHTML = '<div style="font-size:0.75rem; color:#10b981; margin-bottom:0.4rem; background:rgba(16,185,129,0.08); padding:4px 8px; border-radius:6px; display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:4px;"><span>📄 File Jawaban: <strong>' + fName + '</strong></span> <label style="color:var(--danger); cursor:pointer; font-weight:500;"><input type="checkbox" name="hapus_file_jawaban" value="1"> Hapus file ini</label></div>';
        } else {
            fZawabanInfo.innerHTML = '';
        }
    }

    if (typeof openModal === 'function') {
        openModal('editQuestionModal');
    } else {
        const modal = document.getElementById('editQuestionModal');
        if (modal) {
            modal.classList.add('active');
            document.body.style.overflow = 'hidden';
            const firstInput = modal.querySelector('input:not([type=hidden]), select, textarea');
            if (firstInput) setTimeout(() => firstInput.focus(), 100);
        }
    }
}

function openUploadModal() {
    openModal('uploadModal');
}

function toggleUploadMethod(method) {
    if (method === 'file') {
        document.getElementById('group_file_upload').style.display = 'block';
        document.getElementById('group_link_url').style.display = 'none';
        document.getElementById('upload_link_url').required = false;
        document.getElementById('upload_file').required = true;
    } else {
        document.getElementById('group_file_upload').style.display = 'none';
        document.getElementById('group_link_url').style.display = 'block';
        document.getElementById('upload_link_url').required = true;
        document.getElementById('upload_file').required = false;
    }
}

function toggleAnswer(id, btn) {
    const box = document.getElementById('ans-box-' + id);
    if (!box) return;
    const isShowing = box.classList.contains('show');
    if (isShowing) {
        box.classList.remove('show');
        btn.querySelector('span').textContent = 'Tampilkan Jawaban & Pembahasan';
    } else {
        box.classList.add('show');
        btn.querySelector('span').textContent = 'Sembunyikan Jawaban';
    }
}

function copyPortalLink(url) {
    if (!url) return;
    if (window.copyToClipboard) {
        window.copyToClipboard(url, 'Tautan pengumpulan berhasil disalin ke clipboard!');
    } else {
        navigator.clipboard.writeText(url).then(function() {
            if (window.showToast) window.showToast('Tautan pengumpulan berhasil disalin!');
            else alert('Tautan pengumpulan berhasil disalin!');
        });
    }
}
</script>

<?php require_once __DIR__ . '/../includes/footer.php'; ?>
