<?php
$pageTitle = 'Detail Materi';
require_once __DIR__ . '/../config.php';
requireLogin();

$userId = $_SESSION['user_id'];
$uploadId = (int)($_GET['id'] ?? ($_GET['amp;id'] ?? 0));

if ($uploadId <= 0) {
    flash('error', 'ID materi tidak valid.');
    redirect('/dashboard/');
}

// Fetch Material with parent Course or Organisation and linked Tasks
$materi = $conn->query("
    SELECT u.*,
           c.nama_mk, c.dosen, c.hari, c.ruang, c.kelas, c.jam_mulai, c.jam_selesai,
           o.nama AS org_nama, o.kategori AS org_kategori,
           ct.judul AS course_task_judul, ct.deadline AS course_task_deadline, ct.status AS course_task_status,
           ot.judul AS org_task_judul, ot.deadline AS org_task_deadline, ot.status AS org_task_status
    FROM uploads u
    LEFT JOIN courses c ON u.course_id = c.id
    LEFT JOIN organisations o ON u.org_id = o.id
    LEFT JOIN course_tasks ct ON u.course_task_id = ct.id
    LEFT JOIN org_tasks ot ON u.org_task_id = ot.id
    WHERE u.id = $uploadId AND u.user_id = $userId
")->fetch_assoc();

if (!$materi) {
    flash('error', 'Materi tidak ditemukan atau Anda tidak memiliki akses.');
    redirect('/dashboard/');
}

$pageTitle = 'Detail Materi: ' . $materi['judul'];

// Parent details
$isCourse = !empty($materi['course_id']);
$isOrg    = !empty($materi['org_id']);
$parentTitle = $isCourse ? $materi['nama_mk'] : ($isOrg ? $materi['org_nama'] : 'Kuliah');
$parentUrl   = $isCourse ? BASE_URL . '/kuliah/detail?id=' . $materi['course_id'] . '&tab=materi' : ($isOrg ? BASE_URL . '/organisasi/detail?id=' . $materi['org_id'] . '&tab=materi' : BASE_URL . '/dashboard/');

// Linked Task details
$linkedCourseTaskId = !empty($materi['course_task_id']) ? (int)$materi['course_task_id'] : 0;
$linkedOrgTaskId    = !empty($materi['org_task_id']) ? (int)$materi['org_task_id'] : 0;
$isTaskLinked       = ($linkedCourseTaskId > 0 || $linkedOrgTaskId > 0);
$linkedTaskTitle    = $linkedCourseTaskId ? $materi['course_task_judul'] : ($linkedOrgTaskId ? $materi['org_task_judul'] : '');
$linkedTaskDeadline = $linkedCourseTaskId ? $materi['course_task_deadline'] : ($linkedOrgTaskId ? $materi['org_task_deadline'] : null);
$linkedTaskStatus   = $linkedCourseTaskId ? $materi['course_task_status'] : ($linkedOrgTaskId ? $materi['org_task_status'] : 'belum');
$linkedTaskUrl      = $linkedCourseTaskId ? BASE_URL . '/tugas/detail?type=course&id=' . $linkedCourseTaskId : ($linkedOrgTaskId ? BASE_URL . '/tugas/detail?type=org&id=' . $linkedOrgTaskId : '#');

// Paket ujian (UTS/UAS) tempat materi ini keluar + daftar paket yang tersedia
$examInfo = null;
$availableExams = [];
if ($isCourse) {
    $cidExam = (int)$materi['course_id'];
    $eRes = @$conn->query("SELECT * FROM course_exams WHERE course_id = $cidExam AND user_id = $userId ORDER BY FIELD(tipe, 'uts', 'uas')");
    if ($eRes) $availableExams = $eRes->fetch_all(MYSQLI_ASSOC);
    $linkedExamId = !empty($materi['exam_id']) ? (int)$materi['exam_id'] : 0;
    foreach ($availableExams as $exRow) {
        if ((int)$exRow['id'] === $linkedExamId) {
            $examInfo = $exRow;
            break;
        }
    }
}
$examIsUts = $examInfo && ($examInfo['tipe'] ?? '') === 'uts';

// Available Tasks in this parent for linking/switching
$availableTasks = [];
if ($isCourse) {
    $cid = (int)$materi['course_id'];
    $tRes = @$conn->query("SELECT id, judul, deadline, status FROM course_tasks WHERE course_id = $cid AND user_id = $userId ORDER BY deadline ASC, created_at DESC");
    if ($tRes) $availableTasks = $tRes->fetch_all(MYSQLI_ASSOC);
} elseif ($isOrg) {
    $oid = (int)$materi['org_id'];
    $tRes = @$conn->query("SELECT id, judul, deadline, status FROM org_tasks WHERE org_id = $oid AND user_id = $userId ORDER BY deadline ASC, created_at DESC");
    if ($tRes) $availableTasks = $tRes->fetch_all(MYSQLI_ASSOC);
}

// Extra links (JSON decode)
$extraLinks = !empty($materi['extra_links']) ? json_decode($materi['extra_links'], true) : [];
if (!is_array($extraLinks)) $extraLinks = [];

$extraLinksText = '';
if (!empty($extraLinks)) {
    $lines = [];
    foreach ($extraLinks as $el) {
        if (!empty($el['url'])) {
            $t = !empty($el['title']) && $el['title'] !== parse_url($el['url'], PHP_URL_HOST) ? $el['title'] . ' | ' : '';
            $lines[] = $t . $el['url'];
        }
    }
    $extraLinksText = implode("\n", $lines);
}

// Helper functions for media
function getYouTubeId($url) {
    if (empty($url)) return null;
    if (preg_match('~[?&]v=([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    if (preg_match('~youtu\.be/([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    if (preg_match('~youtube\.com/embed/([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    if (preg_match('~youtube\.com/shorts/([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    return null;
}

function formatMateriFileSize($bytes) {
    if ($bytes <= 0) return '0 B';
    $units = ['B', 'KB', 'MB', 'GB'];
    $i = floor(log($bytes, 1024));
    return round($bytes / pow(1024, $i), 1) . ' ' . $units[$i];
}

$ytId = getYouTubeId($materi['link_url']);
$hasPhysicalFile = !empty($materi['path_file']) && file_exists(__DIR__ . '/../uploads/' . $materi['path_file']);
$isPdf = $hasPhysicalFile && (str_contains($materi['mime_type'] ?? '', 'pdf') || str_ends_with(strtolower($materi['path_file']), '.pdf'));
$isImage = $hasPhysicalFile && (str_contains($materi['mime_type'] ?? '', 'image') || preg_match('/\.(jpg|jpeg|png|webp|gif)$/i', $materi['path_file']));

require_once __DIR__ . '/../includes/header.php';
?>

<div class="breadcrumb" style="display: flex; align-items: center; gap: 0.5rem; font-size: 0.84rem; color: var(--text-muted); margin-bottom: 1.25rem; flex-wrap: wrap;">
    <a href="<?= BASE_URL ?>/dashboard/" style="color: var(--text-muted); text-decoration: none;">Dashboard</a>
    <span>/</span>
    <a href="<?= $parentUrl ?>" style="color: var(--text-muted); text-decoration: none;"><?= htmlspecialchars($parentTitle) ?></a>
    <span>/</span>
    <span style="color: var(--text-primary); font-weight: 600;">Detail Materi</span>
</div>

<!-- Header Detail Materi -->
<div class="page-header" style="margin-bottom: 1.5rem; display: flex; justify-content: space-between; align-items: flex-start; gap: 1rem; flex-wrap: wrap;">
    <div>
        <a href="<?= $parentUrl ?>" class="btn btn-ghost btn-sm" style="margin-bottom: 0.5rem; padding-left: 0; color: var(--text-muted);">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
            Kembali ke <?= $isCourse ? 'Mata Kuliah' : 'Organisasi' ?>
        </a>
        <div style="display: flex; align-items: center; gap: 0.65rem; flex-wrap: wrap;">
            <h1 style="margin: 0; font-size: 1.55rem; font-weight: 700; color: var(--text-primary);"><?= htmlspecialchars($materi['judul']) ?></h1>
            
            <?php if ($ytId): ?>
                <span class="badge" style="background: rgba(239, 68, 68, 0.12); color: #ef4444; border: 1px solid rgba(239, 68, 68, 0.25);">
                    <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor" style="vertical-align: middle; margin-right: 2px;"><path d="M22.54 6.42a2.78 2.78 0 0 0-1.94-2C18.88 4 12 4 12 4s-6.88 0-8.6.46a2.78 2.78 0 0 0-1.94 2A29 29 0 0 0 1 11.75a29 29 0 0 0 .46 5.33A2.78 2.78 0 0 0 3.4 19c1.72.46 8.6.46 8.6.46s6.88 0 8.6-.46a2.78 2.78 0 0 0 1.94-2 29 29 0 0 0 .46-5.25 29 29 0 0 0-.46-5.33z"/></svg>
                    YouTube
                </span>
            <?php elseif (!empty($materi['link_url'])): ?>
                <span class="badge badge-purple">Tautan Online</span>
            <?php endif; ?>

            <?php if ($hasPhysicalFile): ?>
                <span class="badge badge-green">Berkas Fisik</span>
            <?php endif; ?>

            <?php if ($isTaskLinked): ?>
                <a href="<?= $linkedTaskUrl ?>" class="badge badge-yellow" style="text-decoration: none;" title="Buka Tugas Terkait">
                    🔗 Terkait: <?= htmlspecialchars(mb_strimwidth($linkedTaskTitle, 0, 24, '...')) ?>
                </a>
            <?php else: ?>
                <span class="badge badge-gray">Materi Umum</span>
            <?php endif; ?>

            <?php if ($examInfo): ?>
                <a href="<?= BASE_URL ?>/kuliah/detail?id=<?= (int)$materi['course_id'] ?>&tab=ujian"
                   class="badge <?= $examIsUts ? 'badge-red' : 'badge-yellow' ?>"
                   style="text-decoration: none;"
                   title="Materi ini keluar pada paket <?= strtoupper($examInfo['tipe']) ?> — buka tab UTS &amp; UAS">
                    <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg>
                    Keluar di <?= strtoupper($examInfo['tipe']) ?>
                </a>
            <?php endif; ?>
        </div>
        <p style="margin-top: 0.35rem; color: var(--text-secondary); font-size: 0.86rem;">
            <?= htmlspecialchars($parentTitle) ?> &bull; Ditambahkan pada <?= date('d M Y, H:i', strtotime($materi['created_at'])) ?> WIB
        </p>
    </div>

    <!-- Header Action Buttons -->
    <div style="display: flex; gap: 0.5rem; align-items: center; flex-wrap: wrap;">
        <button type="button" class="btn btn-primary btn-sm" onclick="openEditMateriModal()">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
            Edit Materi
        </button>

        <?php if ($ytId): ?>
            <a href="<?= htmlspecialchars($materi['link_url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm" title="Tonton di YouTube">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#ef4444" stroke-width="2"><polygon points="23 7 16 12 23 17 23 7"/><rect x="1" y="5" width="15" height="14" rx="2" ry="2"/></svg>
                Tonton di YouTube
            </a>
        <?php elseif (!empty($materi['link_url'])): ?>
            <a href="<?= htmlspecialchars($materi['link_url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm" title="Buka Tautan Online">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
                Buka Link
            </a>
        <?php endif; ?>

        <?php if ($hasPhysicalFile): ?>
            <a href="<?= BASE_URL ?>/download?id=<?= $materi['id'] ?>" class="btn btn-secondary btn-sm" title="Unduh Berkas">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
                Unduh File
            </a>
        <?php endif; ?>

        <a href="<?= BASE_URL ?>/proses?action=delete_upload&id=<?= $materi['id'] ?>&return=<?= urlencode($parentUrl) ?>" 
           class="btn btn-danger-ghost btn-sm" 
           data-confirm="Hapus materi &quot;<?= htmlspecialchars(addslashes($materi['judul']), ENT_QUOTES) ?>&quot; secara permanen?" title="Hapus Materi">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
            Hapus
        </a>
    </div>
</div>

<!-- Layout Utama 2 Kolom: Kiri Media & Catatan, Kanan Info Tugas & Tautan Tambahan -->
<div class="materi-grid-layout">

    <!-- Kolom Kiri: Media Utama & Catatan Rangkuman -->
    <div style="display: flex; flex-direction: column; gap: 1.25rem;">

        <!-- 1. Media Utama (YouTube Embed / Preview File / Tautan) -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
                    Media / Berkas Materi
                </h3>
            </div>

            <!-- YouTube Video Embed Player -->
            <?php if ($ytId): ?>
                <div style="margin-bottom: 0.85rem;">
                    <div style="position: relative; padding-bottom: 56.25%; height: 0; overflow: hidden; border-radius: 12px; background: #000; box-shadow: 0 4px 20px rgba(0,0,0,0.18);">
                        <iframe src="https://www.youtube.com/embed/<?= $ytId ?>" 
                                title="<?= htmlspecialchars($materi['judul']) ?>" 
                                style="position: absolute; top:0; left: 0; width: 100%; height: 100%; border:0;" 
                                allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture" 
                                allowfullscreen></iframe>
                    </div>
                    <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 0.65rem; flex-wrap: wrap; gap: 0.5rem;">
                        <span style="font-size: 0.78rem; color: var(--text-muted); display: inline-flex; align-items: center; gap: 0.35rem;">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="#ef4444"><path d="M22.54 6.42a2.78 2.78 0 0 0-1.94-2C18.88 4 12 4 12 4s-6.88 0-8.6.46a2.78 2.78 0 0 0-1.94 2A29 29 0 0 0 1 11.75a29 29 0 0 0 .46 5.33A2.78 2.78 0 0 0 3.4 19c1.72.46 8.6.46 8.6.46s6.88 0 8.6-.46a2.78 2.78 0 0 0 1.94-2 29 29 0 0 0 .46-5.25 29 29 0 0 0-.46-5.33z"/></svg>
                            Pemutar Video YouTube Interaktif
                        </span>
                        <div style="display: flex; gap: 0.35rem;">
                            <a href="<?= htmlspecialchars($materi['link_url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm" style="font-size: 0.76rem; padding: 3px 8px;">
                                Buka di YouTube &rarr;
                            </a>
                            <button type="button" class="btn btn-ghost btn-sm" style="font-size: 0.76rem; padding: 3px 8px;" onclick="copyToClipboard('<?= htmlspecialchars(addslashes($materi['link_url']), ENT_QUOTES) ?>')">Salin URL</button>
                        </div>
                    </div>
                </div>

            <!-- Tautan Eksternal Lainnya (Google Drive / Docs / Loom / Web) -->
            <?php elseif (!empty($materi['link_url'])): ?>
                <div style="background: var(--bg-hover); border: 1px solid var(--border); border-radius: 12px; padding: 1rem 1.15rem; margin-bottom: 0.85rem; display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap;">
                    <div style="display: flex; align-items: center; gap: 0.85rem; min-width: 0; flex: 1;">
                        <div style="width: 42px; height: 42px; border-radius: 10px; background: rgba(99, 102, 241, 0.12); color: #6366f1; display: flex; align-items: center; justify-content: center; flex-shrink: 0;">
                            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                        </div>
                        <div style="min-width: 0; flex: 1;">
                            <div style="font-size: 0.92rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.15rem;">
                                Tautan Materi Online
                            </div>
                            <div style="font-size: 0.8rem; color: var(--accent); white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
                                <?= htmlspecialchars($materi['link_url']) ?>
                            </div>
                        </div>
                    </div>
                    <div style="display: flex; gap: 0.35rem;">
                        <a href="<?= htmlspecialchars($materi['link_url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-primary btn-sm" style="font-size: 0.78rem;">
                            Buka Tautan &rarr;
                        </a>
                        <button type="button" class="btn btn-secondary btn-sm" style="font-size: 0.78rem;" onclick="copyToClipboard('<?= htmlspecialchars(addslashes($materi['link_url']), ENT_QUOTES) ?>')">Salin</button>
                    </div>
                </div>
            <?php endif; ?>

            <!-- Berkas Fisik (PDF / Gambar / File Dokumen) -->
            <?php if ($hasPhysicalFile): ?>
                <div style="background: var(--surface); border: 1px solid var(--border); border-radius: 12px; padding: 1.15rem; <?= (!empty($materi['link_url']) || $ytId) ? 'margin-top: 1rem;' : '' ?>">
                    <div style="display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap;">
                        <div style="display: flex; align-items: center; gap: 0.85rem; min-width: 0; flex: 1;">
                            <div style="width: 42px; height: 42px; border-radius: 10px; background: rgba(2, 132, 199, 0.12); color: var(--accent); display: flex; align-items: center; justify-content: center; flex-shrink: 0;">
                                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>
                            </div>
                            <div style="min-width: 0; flex: 1;">
                                <div style="font-size: 0.92rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.15rem; word-break: break-word;">
                                    <?= htmlspecialchars($materi['nama_file'] ?: 'Berkas Dokumen') ?>
                                </div>
                                <div style="font-size: 0.76rem; color: var(--text-muted);">
                                    <?= formatMateriFileSize($materi['ukuran_file']) ?> &bull; <?= htmlspecialchars($materi['mime_type'] ?: 'Dokumen') ?>
                                </div>
                            </div>
                        </div>
                        <a href="<?= BASE_URL ?>/download?id=<?= $materi['id'] ?>" class="btn btn-secondary btn-sm" style="font-size: 0.78rem;">
                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
                            Unduh Berkas
                        </a>
                    </div>

                    <?php if ($isPdf): ?>
                        <div style="border-radius: 10px; overflow: hidden; border: 1px solid var(--border); margin-top: 1rem;">
                            <iframe src="<?= BASE_URL ?>/uploads/<?= htmlspecialchars($materi['path_file']) ?>" style="width: 100%; height: 460px; border: 0;" title="Pratinjau PDF"></iframe>
                        </div>
                    <?php elseif ($isImage): ?>
                        <div style="text-align: center; margin-top: 1rem; border-radius: 10px; overflow: hidden; background: var(--bg-hover); padding: 0.5rem; border: 1px solid var(--border);">
                            <img src="<?= BASE_URL ?>/uploads/<?= htmlspecialchars($materi['path_file']) ?>" alt="<?= htmlspecialchars($materi['judul']) ?>" style="max-width: 100%; max-height: 460px; border-radius: 8px; object-fit: contain;">
                        </div>
                    <?php endif; ?>
                </div>
            <?php endif; ?>

            <?php if (!$ytId && empty($materi['link_url']) && !$hasPhysicalFile): ?>
                <div style="text-align: center; padding: 2rem; color: var(--text-muted); font-size: 0.88rem;">
                    Belum ada berkas fisik atau tautan online untuk materi ini. Klik <strong>"Edit Materi"</strong> untuk menambahkan.
                </div>
            <?php endif; ?>
        </div>

        <!-- 2. Catatan & Rangkuman Materi -->
        <div class="task-card-box">
            <div class="task-card-box-header" style="justify-content: space-between; align-items: center;">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                    Catatan &amp; Rangkuman Materi
                </h3>
                <button type="button" class="btn btn-ghost btn-sm" onclick="openEditMateriModal('catatan')" style="font-size: 0.78rem;">
                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                    Ubah Catatan
                </button>
            </div>

            <?php if (!empty($materi['catatan'])): ?>
                <div style="font-size: 0.92rem; color: var(--text-primary); line-height: 1.65; white-space: pre-line; background: var(--bg-hover); padding: 1.15rem; border-radius: var(--radius-sm); border: 1px solid var(--border);">
                    <?= htmlspecialchars($materi['catatan']) ?>
                </div>
            <?php else: ?>
                <div style="text-align: center; padding: 2rem 1rem; color: var(--text-muted); background: var(--bg-hover); border-radius: var(--radius-sm); border: 1px dashed var(--border);">
                    <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" style="opacity: 0.6; margin-bottom: 0.35rem;"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
                    <p style="margin: 0; font-size: 0.86rem;">Belum ada catatan atau rangkuman untuk materi ini.</p>
                    <button type="button" class="btn btn-secondary btn-sm" style="margin-top: 0.75rem;" onclick="openEditMateriModal('catatan')">
                        + Tulis Catatan / Rangkuman
                    </button>
                </div>
            <?php endif; ?>
        </div>

        <!-- 3. Tautan & Video Referensi Tambahan -->
        <?php if (!empty($extraLinks)): ?>
            <div class="task-card-box">
                <div class="task-card-box-header" style="justify-content: space-between; align-items: center;">
                    <h3 class="task-card-box-title">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                        Tautan Referensi Tambahan (<?= count($extraLinks) ?>)
                    </h3>
                    <button type="button" class="btn btn-ghost btn-sm" onclick="openEditMateriModal('links')" style="font-size: 0.78rem;">
                        Ubah Tautan
                    </button>
                </div>
                <div style="display: flex; flex-direction: column; gap: 0.5rem;">
                    <?php foreach ($extraLinks as $el): 
                        $eYt = getYouTubeId($el['url'] ?? '');
                    ?>
                        <div style="background: var(--bg-hover); padding: 0.65rem 0.9rem; border-radius: var(--radius-sm); border: 1px solid var(--border); display: flex; align-items: center; justify-content: space-between; gap: 0.65rem; flex-wrap: wrap;">
                            <div style="display: flex; align-items: center; gap: 0.65rem; min-width: 0; flex: 1;">
                                <div style="width: 32px; height: 32px; border-radius: 8px; background: <?= $eYt ? 'rgba(239, 68, 68, 0.12)' : 'rgba(99, 102, 241, 0.12)' ?>; color: <?= $eYt ? '#ef4444' : '#6366f1' ?>; display: flex; align-items: center; justify-content: center; flex-shrink: 0;">
                                    <?php if ($eYt): ?>
                                        <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor"><path d="M22.54 6.42a2.78 2.78 0 0 0-1.94-2C18.88 4 12 4 12 4s-6.88 0-8.6.46a2.78 2.78 0 0 0-1.94 2A29 29 0 0 0 1 11.75a29 29 0 0 0 .46 5.33A2.78 2.78 0 0 0 3.4 19c1.72.46 8.6.46 8.6.46s6.88 0 8.6-.46a2.78 2.78 0 0 0 1.94-2 29 29 0 0 0 .46-5.25 29 29 0 0 0-.46-5.33z"/></svg>
                                    <?php else: ?>
                                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                    <?php endif; ?>
                                </div>
                                <div style="min-width: 0; flex: 1;">
                                    <div style="font-size: 0.85rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.1rem; word-break: break-word;">
                                        <?= htmlspecialchars($el['title']) ?>
                                    </div>
                                    <div style="font-size: 0.76rem; color: var(--accent); white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
                                        <?= htmlspecialchars($el['url']) ?>
                                    </div>
                                </div>
                            </div>
                            <div style="display: flex; gap: 0.35rem; align-items: center;">
                                <a href="<?= htmlspecialchars($el['url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm" style="padding: 3px 8px; font-size: 0.74rem;">Buka</a>
                                <button type="button" class="btn btn-ghost btn-sm" style="padding: 3px 8px; font-size: 0.74rem;" onclick="copyToClipboard('<?= htmlspecialchars(addslashes($el['url']), ENT_QUOTES) ?>')">Salin</button>
                            </div>
                        </div>
                    <?php endforeach; ?>
                </div>
            </div>
        <?php endif; ?>

    </div>

    <!-- Kolom Kanan: Tautan Tugas & Info Kuliah / Organisasi -->
    <div style="display: flex; flex-direction: column; gap: 1.25rem;">

        <!-- 1. Tautan Tugas -->
        <div class="task-card-box">
            <div class="task-card-box-header" style="justify-content: space-between; align-items: center;">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                    Tautan ke Tugas
                </h3>
                <button type="button" class="btn btn-ghost btn-sm" onclick="openEditMateriModal('tugas')" style="font-size: 0.76rem;">
                    Ubah
                </button>
            </div>

            <?php if ($isTaskLinked): ?>
                <?php
                $statusLabels = ['belum' => 'Belum Mulai', 'progres' => 'Sedang Dikerjakan', 'selesai' => 'Selesai'];
                $statusClasses = ['belum' => 'status-pill-belum', 'progres' => 'status-pill-progres', 'selesai' => 'status-pill-selesai'];
                $stClass = $statusClasses[$linkedTaskStatus] ?? 'status-pill-belum';
                $stLabel = $statusLabels[$linkedTaskStatus] ?? ucfirst($linkedTaskStatus);
                ?>
                <div style="background: rgba(99, 102, 241, 0.06); border: 1px solid rgba(99, 102, 241, 0.2); border-radius: 10px; padding: 1rem;">
                    <div style="display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; margin-bottom: 0.4rem;">
                        <span class="badge badge-purple" style="font-size: 0.7rem;">Khusus Tugas Ini</span>
                        <span class="status-pill <?= $stClass ?>" style="font-size: 0.7rem; padding: 2px 7px;">
                            <?= $stLabel ?>
                        </span>
                    </div>

                    <h4 style="margin: 0.3rem 0; font-size: 0.95rem; font-weight: 700; color: var(--text-primary);">
                        <?= htmlspecialchars($linkedTaskTitle) ?>
                    </h4>

                    <?php if ($linkedTaskDeadline): ?>
                        <div style="font-size: 0.78rem; color: var(--text-secondary); margin-top: 0.25rem;">
                            Deadline: <strong><?= date('d M Y, H:i', strtotime($linkedTaskDeadline)) ?> WIB</strong>
                        </div>
                    <?php endif; ?>

                    <div style="margin-top: 0.85rem;">
                        <a href="<?= $linkedTaskUrl ?>" class="btn btn-primary btn-sm" style="width: 100%; justify-content: center; font-size: 0.78rem;">
                            Buka Detail Tugas &rarr;
                        </a>
                    </div>
                </div>
            <?php else: ?>
                <div style="background: var(--bg-hover); border: 1px dashed var(--border); border-radius: 10px; padding: 1rem; text-align: center;">
                    <p style="margin: 0; font-size: 0.84rem; color: var(--text-muted);">
                        Materi Umum (Belum ditautkan ke tugas tertentu).
                    </p>
                    <button type="button" class="btn btn-secondary btn-sm" style="margin-top: 0.65rem; font-size: 0.78rem;" onclick="openEditMateriModal('tugas')">
                        🔗 Tautkan ke Tugas
                    </button>
                </div>
            <?php endif; ?>
        </div>

        <!-- 2. Paket Ujian (UTS & UAS) -->
        <?php if ($isCourse): ?>
        <div class="task-card-box">
            <div class="task-card-box-header" style="justify-content: space-between; align-items: center;">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="<?= $examIsUts ? '#ef4444' : 'var(--accent)' ?>" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/><line x1="8" y1="7" x2="16" y2="7"/><line x1="8" y1="11" x2="14" y2="11"/></svg>
                    Paket Ujian
                </h3>
                <button type="button" class="btn btn-ghost btn-sm" onclick="openEditMateriModal('ujian')" style="font-size: 0.76rem;">
                    Ubah
                </button>
            </div>

            <?php if ($examInfo): ?>
                <div style="background: <?= $examIsUts ? 'rgba(239, 68, 68, 0.06)' : 'rgba(245, 158, 11, 0.07)' ?>; border: 1px solid <?= $examIsUts ? 'rgba(239, 68, 68, 0.22)' : 'rgba(245, 158, 11, 0.28)' ?>; border-radius: 10px; padding: 1rem;">
                    <div style="display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; margin-bottom: 0.4rem;">
                        <span class="badge <?= $examIsUts ? 'badge-red' : 'badge-yellow' ?>" style="font-size: 0.7rem;"><?= strtoupper($examInfo['tipe']) ?></span>
                        <?php if (!empty($examInfo['tanggal'])): ?>
                            <span style="font-size: 0.74rem; color: var(--text-secondary); font-weight: 600;">
                                <?= date('d M Y, H:i', strtotime($examInfo['tanggal'])) ?> WIB
                            </span>
                        <?php endif; ?>
                    </div>

                    <h4 style="margin: 0.3rem 0; font-size: 0.95rem; font-weight: 700; color: var(--text-primary);">
                        <?= htmlspecialchars($examInfo['judul']) ?>
                    </h4>

                    <?php if (!empty($examInfo['deskripsi'])): ?>
                        <p style="margin: 0.35rem 0 0; font-size: 0.8rem; color: var(--text-muted); line-height: 1.5;">
                            <?= nl2br(htmlspecialchars($examInfo['deskripsi'])) ?>
                        </p>
                    <?php endif; ?>

                    <div style="margin-top: 0.85rem;">
                        <a href="<?= BASE_URL ?>/kuliah/detail?id=<?= (int)$materi['course_id'] ?>&tab=ujian" class="btn btn-primary btn-sm" style="width: 100%; justify-content: center; font-size: 0.78rem;">
                            Buka Tab UTS &amp; UAS &rarr;
                        </a>
                    </div>
                </div>
            <?php else: ?>
                <div style="background: var(--bg-hover); border: 1px dashed var(--border); border-radius: 10px; padding: 1rem; text-align: center;">
                    <p style="margin: 0; font-size: 0.84rem; color: var(--text-muted);">
                        Belum dimasukkan ke paket UTS / UAS.
                    </p>
                    <button type="button" class="btn btn-secondary btn-sm" style="margin-top: 0.65rem; font-size: 0.78rem;" onclick="openEditMateriModal('ujian')">
                        ★ Masukkan ke Paket Ujian
                    </button>
                </div>
            <?php endif; ?>
        </div>
        <?php endif; ?>

        <!-- 3. Informasi Kuliah / Organisasi -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
                    Informasi <?= $isCourse ? 'Mata Kuliah' : 'Organisasi' ?>
                </h3>
            </div>
            
            <div style="font-size: 0.86rem; color: var(--text-primary); display: flex; flex-direction: column; gap: 0.45rem;">
                <div>
                    <span style="color: var(--text-muted); font-size: 0.78rem; display: block;">Nama:</span>
                    <strong><?= htmlspecialchars($parentTitle) ?></strong>
                </div>

                <?php if ($isCourse): ?>
                    <?php if (!empty($materi['dosen'])): ?>
                        <div>
                            <span style="color: var(--text-muted); font-size: 0.78rem; display: block;">Dosen Pengampu:</span>
                            <?= htmlspecialchars($materi['dosen']) ?>
                        </div>
                    <?php endif; ?>

                    <?php if (!empty($materi['hari'])): ?>
                        <div>
                            <span style="color: var(--text-muted); font-size: 0.78rem; display: block;">Jadwal:</span>
                            <?= ucfirst($materi['hari']) ?><?= !empty($materi['jam_mulai']) ? ', ' . substr($materi['jam_mulai'], 0, 5) . ' - ' . substr($materi['jam_selesai'], 0, 5) . ' WIB' : '' ?>
                            <?= !empty($materi['ruang']) ? ' &bull; Ruang ' . htmlspecialchars($materi['ruang']) : '' ?>
                            <?= !empty($materi['kelas']) ? ' &bull; Kelas ' . htmlspecialchars($materi['kelas']) : '' ?>
                        </div>
                    <?php endif; ?>
                <?php endif; ?>

                <div style="margin-top: 0.5rem; padding-top: 0.5rem; border-top: 1px solid var(--border);">
                    <a href="<?= $parentUrl ?>" class="btn btn-secondary btn-sm" style="width: 100%; justify-content: center; font-size: 0.78rem;">
                        Lihat Berkas &amp; Tugas Lainnya &rarr;
                    </a>
                </div>
            </div>
        </div>

    </div>

</div>

<!-- ==========================================================================
     UNIFIED ALL-IN-ONE EDIT MODAL
     Semua pengeditan materi (judul, link, berkas, tugas, catatan, extra link)
     dilakukan di satu tempat tanpa ribet dan tanpa tombol terpisah-pisah!
     ========================================================================== -->
<div class="modal-overlay" id="editMateriModal">
    <div class="modal" style="max-width: 650px;">
        <div class="modal-header">
            <h2>Edit Materi</h2>
            <button class="modal-close" onclick="closeModal('editMateriModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses" enctype="multipart/form-data">
            <input type="hidden" name="action" value="edit_materi">
            <input type="hidden" name="id" value="<?= $materi['id'] ?>">
            <input type="hidden" name="return" value="/materi/detail?id=<?= $materi['id'] ?>">

            <div class="modal-body" style="display: flex; flex-direction: column; gap: 1rem;">
                
                <!-- Judul Materi -->
                <div class="form-group">
                    <label for="modal_judul">Judul Materi <span style="color: var(--danger);">*</span></label>
                    <input type="text" id="modal_judul" name="judul" class="form-control" value="<?= htmlspecialchars($materi['judul']) ?>" required placeholder="Contoh: Modul 3 - Struktur Data, Video Penjelasan Bab 4">
                </div>

                <!-- Tautan Utama / YouTube URL -->
                <div class="form-group">
                    <label for="modal_link_url">
                        Tautan Utama / Video YouTube (URL)
                    </label>
                    <input type="url" id="modal_link_url" name="link_url" class="form-control" value="<?= htmlspecialchars($materi['link_url'] ?? '') ?>" placeholder="https://www.youtube.com/watch?v=... atau https://drive.google.com/...">
                    <small style="color: var(--text-muted); font-size: 0.76rem; display: block; margin-top: 3px;">
                        Tempel link video YouTube untuk menampilkan pemutar video otomatis, atau link Google Drive/Slide/Web.
                    </small>
                </div>

                <!-- Tautkan ke Tugas -->
                <div class="form-group" id="group_task_link">
                    <label for="modal_task_link">Tautkan ke Tugas Tertentu</label>
                    <select id="modal_task_link" name="task_link" class="form-control">
                        <option value="">-- Materi Umum (Tidak Terhubung ke Tugas Tertentu) --</option>
                        <?php if ($isCourse && !empty($availableTasks)): ?>
                            <optgroup label="Daftar Tugas Kuliah: <?= htmlspecialchars($materi['nama_mk']) ?>">
                                <?php foreach ($availableTasks as $at): ?>
                                    <option value="course_<?= $at['id'] ?>" <?= ($linkedCourseTaskId == $at['id']) ? 'selected' : '' ?>>
                                        <?= htmlspecialchars($at['judul']) ?><?= !empty($at['deadline']) ? ' (DL: ' . date('d M Y, H:i', strtotime($at['deadline'])) . ')' : '' ?>
                                    </option>
                                <?php endforeach; ?>
                            </optgroup>
                        <?php elseif ($isOrg && !empty($availableTasks)): ?>
                            <optgroup label="Daftar Tugas Organisasi: <?= htmlspecialchars($materi['org_nama']) ?>">
                                <?php foreach ($availableTasks as $at): ?>
                                    <option value="org_<?= $at['id'] ?>" <?= ($linkedOrgTaskId == $at['id']) ? 'selected' : '' ?>>
                                        <?= htmlspecialchars($at['judul']) ?><?= !empty($at['deadline']) ? ' (DL: ' . date('d M Y, H:i', strtotime($at['deadline'])) . ')' : '' ?>
                                    </option>
                                <?php endforeach; ?>
                            </optgroup>
                        <?php endif; ?>
                    </select>
                    <small style="color: var(--text-muted); font-size: 0.76rem; display: block; margin-top: 3px;">
                        Pilih tugas jika materi ini adalah instruksi, modul soal, atau referensi khusus tugas tertentu.
                    </small>
                </div>

                <!-- Masukkan ke Paket UTS / UAS (khusus materi kuliah) -->
                <?php if ($isCourse): ?>
                <div class="form-group" id="group_ujian">
                    <label for="modal_exam_id">Masukkan ke Paket UTS / UAS</label>
                    <select id="modal_exam_id" name="exam_id" class="form-control">
                        <option value="">-- Bukan Materi Ujian (Hanya Materi Biasa) --</option>
                        <?php foreach ($availableExams as $exOpt): ?>
                            <option value="<?= $exOpt['id'] ?>" <?= ($materi['exam_id'] ?? '') == $exOpt['id'] ? 'selected' : '' ?>>
                                ★ <?= strtoupper($exOpt['tipe']) ?>: <?= htmlspecialchars($exOpt['judul']) ?><?= !empty($exOpt['tanggal']) ? ' (' . date('d M Y', strtotime($exOpt['tanggal'])) . ')' : '' ?>
                            </option>
                        <?php endforeach; ?>
                    </select>
                    <small style="color: var(--text-muted); font-size: 0.76rem; display: block; margin-top: 3px;">
                        Materi yang dipilih akan keluar pada paket ujian tersebut dan tampil di tab <strong>UTS &amp; UAS</strong> mata kuliah ini.
                        <?php if (empty($availableExams)): ?>
                            <br><strong style="color: var(--danger);">Belum ada paket ujian.</strong> Buat dulu di tab UTS &amp; UAS mata kuliah.
                        <?php endif; ?>
                    </small>
                </div>
                <?php endif; ?>

                <!-- Berkas Fisik (Upload Pengganti atau Hapus) -->
                <div class="form-group">
                    <label for="modal_file">Berkas Dokumen / File</label>
                    <?php if ($hasPhysicalFile): ?>
                        <div style="font-size: 0.8rem; background: var(--bg-hover); padding: 0.45rem 0.75rem; border-radius: 6px; border: 1px solid var(--border); margin-bottom: 0.5rem; display: flex; justify-content: space-between; align-items: center;">
                            <span>File saat ini: <strong><?= htmlspecialchars($materi['nama_file']) ?></strong> (<?= formatMateriFileSize($materi['ukuran_file']) ?>)</span>
                            <label style="margin: 0; font-size: 0.76rem; color: var(--danger); cursor: pointer; display: flex; align-items: center; gap: 4px;">
                                <input type="checkbox" name="hapus_file" value="1"> Hapus berkas ini
                            </label>
                        </div>
                    <?php endif; ?>
                    <input type="file" id="modal_file" name="file" class="form-control">
                    <small style="color: var(--text-muted); font-size: 0.76rem; display: block; margin-top: 3px;">
                        Pilih file baru jika ingin mengganti atau mengunggah PDF, Word, PPT, Excel, atau Gambar.
                    </small>
                </div>

                <!-- Catatan & Rangkuman Materi -->
                <div class="form-group" id="group_catatan">
                    <label for="modal_catatan">Catatan Pribadi &amp; Rangkuman Materi</label>
                    <textarea id="modal_catatan" name="catatan" class="form-control" rows="5" placeholder="Tuliskan rangkuman materi, poin kuliah, rumus penting, instruksi dosen, atau pembahasan di sini..."><?= htmlspecialchars($materi['catatan'] ?? '') ?></textarea>
                </div>

                <!-- Tautan & Video Referensi Tambahan -->
                <div class="form-group" id="group_extra_links">
                    <label for="modal_extra_links">Tautan Referensi Tambahan (YouTube / Google Drive / Web)</label>
                    <textarea id="modal_extra_links" name="extra_links_text" class="form-control" rows="3" placeholder="Satu link per baris, contoh:&#10;Video Pembahasan Bab 2 | https://youtu.be/...&#10;Modul Tambahan Google Drive | https://drive.google.com/..."><?= htmlspecialchars($extraLinksText) ?></textarea>
                    <small style="color: var(--text-muted); font-size: 0.76rem; display: block; margin-top: 3px;">
                        Format tiap baris: <code>Judul | URL</code> atau cukup tempel <code>URL</code> saja.
                    </small>
                </div>

            </div>

            <div class="modal-footer" style="display: flex; justify-content: space-between; align-items: center;">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editMateriModal')">Batal</button>
                <button type="submit" class="btn btn-primary">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"/></svg>
                    Simpan Semua Perubahan
                </button>
            </div>
        </form>
    </div>
</div>

<script>
function openEditMateriModal(focusField) {
    openModal('editMateriModal');
    if (focusField === 'catatan') {
        setTimeout(() => {
            const el = document.getElementById('modal_catatan');
            if (el) { el.focus(); el.scrollIntoView({ behavior: 'smooth', block: 'center' }); }
        }, 150);
    } else if (focusField === 'tugas') {
        setTimeout(() => {
            const el = document.getElementById('modal_task_link');
            if (el) { el.focus(); el.scrollIntoView({ behavior: 'smooth', block: 'center' }); }
        }, 150);
    } else if (focusField === 'links') {
        setTimeout(() => {
            const el = document.getElementById('modal_extra_links');
            if (el) { el.focus(); el.scrollIntoView({ behavior: 'smooth', block: 'center' }); }
        }, 150);
    } else if (focusField === 'ujian') {
        setTimeout(() => {
            const el = document.getElementById('modal_exam_id');
            if (el) { el.focus(); el.scrollIntoView({ behavior: 'smooth', block: 'center' }); }
        }, 150);
    }
}

// Buka modal otomatis jika URL parameter ?edit=1 diberikan
document.addEventListener('DOMContentLoaded', function() {
    const params = new URLSearchParams(window.location.search);
    if (params.get('edit') === '1') {
        openEditMateriModal();
    }
});
</script>

<?php require_once __DIR__ . '/../includes/footer.php'; ?>
