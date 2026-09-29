<?php
$pageTitle = 'Detail Materi';
require_once __DIR__ . '/../config.php';
requireLogin();

$userId = $_SESSION['user_id'];
$uploadId = (int)($_GET['id'] ?? 0);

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

// Helper functions for media
function getYouTubeId($url) {
    if (empty($url)) return null;
    if (preg_match('~[?&]v=([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    if (preg_match('~youtu\.be/([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    if (preg_match('~youtube\.com/embed/([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    if (preg_match('~youtube\.com/shorts/([a-zA-Z0-9_\-]{11})~i', $url, $m)) return $m[1];
    return null;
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
<div class="page-header" style="margin-bottom: 1.75rem;">
    <div>
        <a href="<?= $parentUrl ?>" class="btn btn-ghost btn-sm" style="margin-bottom: 0.5rem; padding-left: 0; color: var(--text-muted);">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
            Kembali ke <?= $isCourse ? 'Mata Kuliah' : 'Organisasi' ?>
        </a>
        <div style="display: flex; align-items: center; gap: 0.75rem; flex-wrap: wrap;">
            <h1 style="margin: 0; font-size: 1.6rem;"><?= htmlspecialchars($materi['judul']) ?></h1>
            <span class="badge badge-blue"><?= ucfirst($materi['tipe'] ?: 'Materi') ?></span>
            <?php if (!empty($materi['link_url'])): ?>
                <span class="badge badge-purple">Tautan Online</span>
            <?php endif; ?>
            <?php if ($hasPhysicalFile): ?>
                <span class="badge badge-green">Berkas Fisik</span>
            <?php endif; ?>
            <?php if ($isTaskLinked): ?>
                <span class="badge badge-yellow">Terkait Tugas</span>
            <?php else: ?>
                <span class="badge badge-gray">Materi Umum</span>
            <?php endif; ?>
        </div>
        <p style="margin-top: 0.4rem; color: var(--text-secondary); font-size: 0.88rem;">
            <?= htmlspecialchars($parentTitle) ?> 
            &bull; Ditambahkan pada <?= date('d F Y, H:i', strtotime($materi['created_at'])) ?> WIB
        </p>
    </div>
    <div class="header-actions" style="display: flex; gap: 0.5rem; align-items: center; flex-wrap: wrap;">
        <button type="button" class="btn btn-secondary btn-sm" onclick="openModal('editMateriModal')">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
            Edit Materi
        </button>
        <a href="<?= BASE_URL ?>/proses?action=delete_upload&id=<?= $materi['id'] ?>&return=<?= urlencode($parentUrl) ?>" 
           class="btn btn-danger-ghost btn-sm" 
           onclick="return confirm('Hapus materi &quot;<?= htmlspecialchars(addslashes($materi['judul']), ENT_QUOTES) ?>&quot; secara permanen?')" title="Hapus Materi">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
            Hapus
        </a>
    </div>
</div>

<!-- Layout Konten 2 Kolom -->
<div style="display: grid; grid-template-columns: 2fr 1fr; gap: 1.5rem; align-items: start;" class="materi-grid-layout">

    <!-- Kolom Kiri: Media Viewer, Catatan Pribadi, Tautan Eksternal Tambahan -->
    <div style="display: flex; flex-direction: column; gap: 1.5rem;">

        <!-- 1. Viewer / Media Utama -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
                    Media / Berkas Materi Utama
                </h3>
            </div>

            <!-- Kondisi A: YouTube Video Embed -->
            <?php if ($ytId): ?>
                <div style="margin-bottom: 1rem;">
                    <div style="position: relative; padding-bottom: 56.25%; height: 0; overflow: hidden; border-radius: 12px; background: #000; box-shadow: 0 4px 16px rgba(0,0,0,0.12);">
                        <iframe src="https://www.youtube.com/embed/<?= $ytId ?>" 
                                title="<?= htmlspecialchars($materi['judul']) ?>" 
                                style="position: absolute; top:0; left: 0; width: 100%; height: 100%; border:0;" 
                                allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture" 
                                allowfullscreen></iframe>
                    </div>
                    <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 0.75rem; flex-wrap: wrap; gap: 0.5rem;">
                        <span style="font-size: 0.8rem; color: var(--text-muted);">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#ef4444" stroke-width="2" style="vertical-align: middle; margin-right: 3px;"><path d="M22.54 6.42a2.78 2.78 0 0 0-1.94-2C18.88 4 12 4 12 4s-6.88 0-8.6.46a2.78 2.78 0 0 0-1.94 2A29 29 0 0 0 1 11.75a29 29 0 0 0 .46 5.33A2.78 2.78 0 0 0 3.4 19c1.72.46 8.6.46 8.6.46s6.88 0 8.6-.46a2.78 2.78 0 0 0 1.94-2 29 29 0 0 0 .46-5.25 29 29 0 0 0-.46-5.33z"/><polygon points="9.75 15.02 15.5 11.75 9.75 8.48 9.75 15.02"/></svg>
                            Video Pembelajaran YouTube
                        </span>
                        <div style="display: flex; gap: 0.4rem;">
                            <a href="<?= htmlspecialchars($materi['link_url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-primary btn-sm" style="font-size: 0.78rem;">
                                Tonton di YouTube
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
                            </a>
                            <button type="button" class="btn btn-secondary btn-sm" onclick="copyToClipboard('<?= htmlspecialchars(addslashes($materi['link_url']), ENT_QUOTES) ?>')">Salin Link</button>
                        </div>
                    </div>
                </div>

            <!-- Kondisi B: Tautan Eksternal Non-YouTube (Drive, Loom, Docs, Canva, dll) -->
            <?php elseif (!empty($materi['link_url'])): ?>
                <div style="background: var(--bg-hover); border: 1px solid var(--border); border-radius: 12px; padding: 1.25rem; margin-bottom: 1rem; display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap;">
                    <div style="display: flex; align-items: center; gap: 0.85rem; min-width: 0; flex: 1;">
                        <div style="width: 44px; height: 44px; border-radius: 10px; background: rgba(99, 102, 241, 0.12); color: #6366f1; display: flex; align-items: center; justify-content: center; flex-shrink: 0;">
                            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                        </div>
                        <div style="min-width: 0; flex: 1;">
                            <div style="font-size: 0.95rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.2rem;">
                                <?= htmlspecialchars($materi['nama_file'] ?: 'Tautan Eksternal') ?>
                            </div>
                            <div style="font-size: 0.8rem; color: var(--accent); white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
                                <?= htmlspecialchars($materi['link_url']) ?>
                            </div>
                        </div>
                    </div>
                    <div style="display: flex; gap: 0.4rem;">
                        <a href="<?= htmlspecialchars($materi['link_url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-primary btn-sm">
                            Buka Tautan
                            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
                        </a>
                        <button type="button" class="btn btn-secondary btn-sm" onclick="copyToClipboard('<?= htmlspecialchars(addslashes($materi['link_url']), ENT_QUOTES) ?>')">Salin</button>
                    </div>
                </div>
            <?php endif; ?>

            <!-- Kondisi C: Berkas Fisik (PDF / Gambar / Dokumen) -->
            <?php if ($hasPhysicalFile): ?>
                <div style="background: var(--surface); border: 1px solid var(--border); border-radius: 12px; padding: 1.25rem; <?= !empty($materi['link_url']) ? 'margin-top: 1rem;' : '' ?>">
                    <div style="display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap; margin-bottom: 1rem;">
                        <div style="display: flex; align-items: center; gap: 0.85rem; min-width: 0; flex: 1;">
                            <div style="width: 44px; height: 44px; border-radius: 10px; background: rgba(2, 132, 199, 0.12); color: var(--accent); display: flex; align-items: center; justify-content: center; flex-shrink: 0;">
                                <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>
                            </div>
                            <div style="min-width: 0; flex: 1;">
                                <div style="font-size: 0.95rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.2rem; word-break: break-word;">
                                    <?= htmlspecialchars($materi['nama_file'] ?: 'Berkas Dokumen') ?>
                                </div>
                                <div style="font-size: 0.78rem; color: var(--text-muted);">
                                    <?= formatDetailFileSize($materi['ukuran_file']) ?> &bull; <?= htmlspecialchars($materi['mime_type'] ?: 'application/octet-stream') ?>
                                </div>
                            </div>
                        </div>
                        <div style="display: flex; gap: 0.4rem;">
                            <a href="<?= BASE_URL ?>/download?id=<?= $materi['id'] ?>" class="btn btn-secondary btn-sm" title="Unduh File">
                                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
                                Unduh File
                            </a>
                        </div>
                    </div>

                    <!-- PDF Embedded Viewer jika PDF -->
                    <?php if ($isPdf): ?>
                        <div style="border-radius: 10px; overflow: hidden; border: 1px solid var(--border); margin-top: 1rem;">
                            <iframe src="<?= BASE_URL ?>/uploads/<?= htmlspecialchars($materi['path_file']) ?>" style="width: 100%; height: 480px; border: 0;" title="Pratinjau PDF"></iframe>
                        </div>
                    <?php elseif ($isImage): ?>
                        <div style="text-align: center; margin-top: 1rem; border-radius: 10px; overflow: hidden; background: var(--bg-hover); padding: 0.5rem; border: 1px solid var(--border);">
                            <img src="<?= BASE_URL ?>/uploads/<?= htmlspecialchars($materi['path_file']) ?>" alt="<?= htmlspecialchars($materi['judul']) ?>" style="max-width: 100%; max-height: 480px; border-radius: 8px; object-fit: contain;">
                        </div>
                    <?php endif; ?>
                </div>
            <?php endif; ?>

            <?php if (!$ytId && empty($materi['link_url']) && !$hasPhysicalFile): ?>
                <div style="text-align: center; padding: 2rem; color: var(--text-muted);">
                    Belum ada berkas fisik atau tautan online yang diunggah untuk materi ini.
                </div>
            <?php endif; ?>
        </div>

        <!-- 2. Catatan Pribadi & Rangkuman Materi -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                    Catatan Pribadi &amp; Rangkuman Materi
                </h3>
            </div>
            
            <form method="POST" action="<?= BASE_URL ?>/proses">
                <input type="hidden" name="action" value="save_materi_note">
                <input type="hidden" name="id" value="<?= $materi['id'] ?>">
                <input type="hidden" name="return" value="/materi/detail?id=<?= $materi['id'] ?>">

                <div class="form-group" style="margin-bottom: 0.85rem;">
                    <textarea name="catatan" class="form-control" rows="5" placeholder="Tuliskan catatan poin penting, instruksi dosen, ringkasan bab, rumus, atau pembahasan penting dari materi ini..."><?= htmlspecialchars($materi['catatan'] ?? '') ?></textarea>
                </div>
                <div style="display: flex; justify-content: flex-end;">
                    <button type="submit" class="btn btn-primary btn-sm">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"/></svg>
                        Simpan Catatan
                    </button>
                </div>
            </form>
        </div>

        <!-- 3. Tautan & Video Pendukung Tambahan (YouTube, Drive, Slide, dll) -->
        <div class="task-card-box">
            <div class="task-card-box-header" style="flex-wrap: wrap; gap: 0.5rem;">
                <div>
                    <h3 class="task-card-box-title">
                        <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                        Tautan Video / Referensi Tambahan (<?= count($extraLinks) ?>)
                    </h3>
                    <p style="font-size: 0.82rem; color: var(--text-secondary); margin: 0.2rem 0 0;">
                        Tambahkan link YouTube penjelasan lain, Google Drive modul tambahan, GitHub, atau website referensi.
                    </p>
                </div>
                <button type="button" class="btn btn-secondary btn-sm" onclick="openModal('addExtraLinkModal')">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                    + Tambah Link / Video
                </button>
            </div>

            <?php if (empty($extraLinks)): ?>
                <div style="text-align: center; padding: 1.5rem 1rem; color: var(--text-muted); font-size: 0.86rem; background: var(--bg-hover); border-radius: var(--radius-sm); border: 1px dashed var(--border);">
                    Belum ada tautan tambahan. Klik tombol <strong>"+ Tambah Link / Video"</strong> untuk menyematkan referensi web atau video YouTube lainnya.
                </div>
            <?php else: ?>
                <div style="display: flex; flex-direction: column; gap: 0.65rem;">
                    <?php foreach ($extraLinks as $el): 
                        $extraYt = getYouTubeId($el['url'] ?? '');
                    ?>
                        <div style="background: var(--bg-hover); padding: 0.75rem 1rem; border-radius: 10px; border: 1px solid var(--border); display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; flex-wrap: wrap;">
                            <div style="display: flex; align-items: center; gap: 0.75rem; min-width: 0; flex: 1;">
                                <div style="width: 34px; height: 34px; border-radius: 8px; background: <?= $extraYt ? 'rgba(239, 68, 68, 0.12)' : 'rgba(99, 102, 241, 0.12)' ?>; color: <?= $extraYt ? '#ef4444' : '#6366f1' ?>; display: flex; align-items: center; justify-content: center; flex-shrink: 0;">
                                    <?php if ($extraYt): ?>
                                        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22.54 6.42a2.78 2.78 0 0 0-1.94-2C18.88 4 12 4 12 4s-6.88 0-8.6.46a2.78 2.78 0 0 0-1.94 2A29 29 0 0 0 1 11.75a29 29 0 0 0 .46 5.33A2.78 2.78 0 0 0 3.4 19c1.72.46 8.6.46 8.6.46s6.88 0 8.6-.46a2.78 2.78 0 0 0 1.94-2 29 29 0 0 0 .46-5.25 29 29 0 0 0-.46-5.33z"/><polygon points="9.75 15.02 15.5 11.75 9.75 8.48 9.75 15.02"/></svg>
                                    <?php else: ?>
                                        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                    <?php endif; ?>
                                </div>
                                <div style="min-width: 0; flex: 1;">
                                    <div style="font-size: 0.88rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.15rem; word-break: break-word;">
                                        <?= htmlspecialchars($el['title']) ?>
                                    </div>
                                    <div style="font-size: 0.78rem; color: var(--accent); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 360px;">
                                        <?= htmlspecialchars($el['url']) ?>
                                    </div>
                                </div>
                            </div>
                            <div style="display: flex; gap: 0.35rem; align-items: center;">
                                <a href="<?= htmlspecialchars($el['url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-primary btn-sm" style="padding: 0.25rem 0.55rem; font-size: 0.75rem;">
                                    Buka
                                    <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
                                </a>
                                <button type="button" class="btn btn-secondary btn-sm" style="padding: 0.25rem 0.55rem; font-size: 0.75rem;" onclick="copyToClipboard('<?= htmlspecialchars(addslashes($el['url']), ENT_QUOTES) ?>')">Salin</button>
                                <a href="<?= BASE_URL ?>/proses?action=delete_materi_extra_link&id=<?= $materi['id'] ?>&link_id=<?= urlencode($el['id']) ?>&return=<?= urlencode('/materi/detail?id=' . $materi['id']) ?>" 
                                   class="btn btn-danger-ghost btn-sm" style="padding: 0.25rem 0.45rem;" onclick="return confirm('Hapus tautan ini?')" title="Hapus Tautan">
                                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                                </a>
                            </div>
                        </div>
                    <?php endforeach; ?>
                </div>
            <?php endif; ?>
        </div>

    </div>

    <!-- Kolom Kanan: Status Tautan Tugas & Info Parent -->
    <div style="display: flex; flex-direction: column; gap: 1.5rem;">

        <!-- 1. Tautan ke Tugas (Bidirectional Link) -->
        <div class="task-card-box" style="border: 2px solid <?= $isTaskLinked ? 'rgba(99, 102, 241, 0.35)' : 'var(--border)' ?>;">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                    Tautan ke Tugas
                </h3>
            </div>

            <?php if ($isTaskLinked): ?>
                <div style="background: rgba(99, 102, 241, 0.06); border: 1px solid rgba(99, 102, 241, 0.2); border-radius: 12px; padding: 1rem; margin-bottom: 1rem;">
                    <div style="display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; margin-bottom: 0.5rem;">
                        <span class="badge badge-purple" style="font-size: 0.72rem;">Khusus Tugas Ini</span>
                        <?php if ($linkedTaskDeadline): ?>
                            <span class="urgency-badge urgency-safe" style="font-size: 0.7rem; padding: 2px 7px;">
                                DL: <?= date('d M, H:i', strtotime($linkedTaskDeadline)) ?>
                            </span>
                        <?php endif; ?>
                    </div>
                    <div style="font-size: 0.96rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.75rem; line-height: 1.35;">
                        <?= htmlspecialchars($linkedTaskTitle) ?>
                    </div>
                    <div style="display: flex; gap: 0.4rem; flex-wrap: wrap;">
                        <a href="<?= $linkedTaskUrl ?>" class="btn btn-primary btn-sm" style="flex: 1; justify-content: center; font-size: 0.8rem;">
                            Buka Detail Tugas
                            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
                        </a>
                        <form method="POST" action="<?= BASE_URL ?>/proses" style="display: inline;" onsubmit="return confirm('Lepas tautan materi ini dari tugas? Materi tetap tersimpan sebagai materi umum kuliah.');">
                            <input type="hidden" name="action" value="link_upload_task">
                            <input type="hidden" name="id" value="<?= $materi['id'] ?>">
                            <input type="hidden" name="course_task_id" value="">
                            <input type="hidden" name="org_task_id" value="">
                            <input type="hidden" name="return" value="/materi/detail?id=<?= $materi['id'] ?>">
                            <button type="submit" class="btn btn-ghost btn-sm" style="font-size: 0.8rem; color: var(--danger);" title="Lepas Tautan Tugas">
                                Lepas Tautan
                            </button>
                        </form>
                    </div>
                </div>
            <?php else: ?>
                <div style="background: var(--bg-hover); border: 1px dashed var(--border); border-radius: 12px; padding: 1rem; margin-bottom: 1rem;">
                    <div style="font-size: 0.85rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.25rem;">
                        Belum Ditautkan ke Tugas
                    </div>
                    <p style="font-size: 0.8rem; color: var(--text-muted); margin: 0 0 0.85rem;">
                        Materi ini saat ini berstatus materi umum perkuliahan. Kamu bisa menghubungkannya ke salah satu tugas di bawah:
                    </p>

                    <?php if (!empty($availableTasks)): ?>
                        <form method="POST" action="<?= BASE_URL ?>/proses">
                            <input type="hidden" name="action" value="link_upload_task">
                            <input type="hidden" name="id" value="<?= $materi['id'] ?>">
                            <input type="hidden" name="return" value="/materi/detail?id=<?= $materi['id'] ?>">

                            <div class="form-group" style="margin-bottom: 0.75rem;">
                                <label style="font-size: 0.78rem; font-weight: 600;">Pilih Tugas:</label>
                                <select name="<?= $isCourse ? 'course_task_id' : 'org_task_id' ?>" class="form-control" style="font-size: 0.82rem;" required>
                                    <option value="">-- Pilih Tugas --</option>
                                    <?php foreach ($availableTasks as $t): ?>
                                        <option value="<?= $t['id'] ?>">
                                            <?= htmlspecialchars($t['judul']) ?> <?= !empty($t['deadline']) ? '(DL: ' . date('d M, H:i', strtotime($t['deadline'])) . ')' : '' ?>
                                        </option>
                                    <?php endforeach; ?>
                                </select>
                            </div>
                            <button type="submit" class="btn btn-primary btn-sm" style="width: 100%; justify-content: center; font-size: 0.82rem;">
                                🔗 Hubungkan ke Tugas Ini
                            </button>
                        </form>
                    <?php else: ?>
                        <p style="font-size: 0.8rem; color: var(--text-muted); margin: 0;">
                            Belum ada daftar tugas pada <?= $isCourse ? 'mata kuliah' : 'organisasi' ?> ini.
                        </p>
                    <?php endif; ?>
                </div>
            <?php endif; ?>
        </div>

        <!-- 2. Informasi Mata Kuliah / Organisasi -->
        <div class="task-card-box">
            <div class="task-card-box-header">
                <h3 class="task-card-box-title">
                    <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="2"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>
                    Informasi <?= $isCourse ? 'Mata Kuliah' : 'Organisasi' ?>
                </h3>
            </div>
            <div>
                <div style="font-size: 1rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.35rem;">
                    <?= htmlspecialchars($parentTitle) ?>
                </div>
                <?php if ($isCourse): ?>
                    <p style="font-size: 0.84rem; color: var(--text-secondary); margin: 0 0 0.75rem; line-height: 1.5;">
                        Dosen: <?= htmlspecialchars($materi['dosen'] ?: 'Belum ditentukan') ?><br>
                        Jadwal: <?= ucfirst($materi['hari'] ?? '') ?>, <?= substr($materi['jam_mulai'] ?? '', 0, 5) ?> - <?= substr($materi['jam_selesai'] ?? '', 0, 5) ?> WIB<br>
                        Ruang: <?= htmlspecialchars($materi['ruang'] ?: 'TBA') ?> <?= !empty($materi['kelas']) ? '(Kelas ' . htmlspecialchars($materi['kelas']) . ')' : '' ?>
                    </p>
                <?php elseif ($isOrg): ?>
                    <p style="font-size: 0.84rem; color: var(--text-secondary); margin: 0 0 0.75rem;">
                        Kategori: <?= ucfirst($materi['org_kategori'] ?? 'Organisasi') ?>
                    </p>
                <?php endif; ?>

                <a href="<?= $parentUrl ?>" class="btn btn-secondary btn-sm" style="width: 100%; justify-content: center; font-size: 0.82rem;">
                    Lihat Semua Materi di Sini
                </a>
            </div>
        </div>

    </div>
</div>

<!-- ==========================================================================
     MODALS
     ========================================================================== -->

<!-- 1. Modal Edit Materi -->
<div class="modal-overlay" id="editMateriModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Materi / Berkas</h2>
            <button class="modal-close" onclick="closeModal('editMateriModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses" enctype="multipart/form-data">
            <input type="hidden" name="action" value="edit_materi">
            <input type="hidden" name="id" value="<?= $materi['id'] ?>">
            <input type="hidden" name="return" value="/materi/detail?id=<?= $materi['id'] ?>">

            <div class="modal-body">
                <div class="form-group">
                    <label for="edit_judul">Judul Materi <span style="color:red">*</span></label>
                    <input type="text" id="edit_judul" name="judul" class="form-control" value="<?= htmlspecialchars($materi['judul']) ?>" required>
                </div>

                <div class="form-group">
                    <label for="edit_task_id">Tautan ke Tugas Kuliah / Organisasi</label>
                    <select id="edit_task_id" name="<?= $isCourse ? 'course_task_id' : 'org_task_id' ?>" class="form-control">
                        <option value="">-- Materi Umum (Tidak Terikat Tugas) --</option>
                        <?php foreach ($availableTasks as $t): ?>
                            <?php $isSelected = ($isCourse && $t['id'] == $linkedCourseTaskId) || ($isOrg && $t['id'] == $linkedOrgTaskId); ?>
                            <option value="<?= $t['id'] ?>" <?= $isSelected ? 'selected' : '' ?>>
                                <?= htmlspecialchars($t['judul']) ?> <?= !empty($t['deadline']) ? '(DL: ' . date('d M, H:i', strtotime($t['deadline'])) . ')' : '' ?>
                            </option>
                        <?php endforeach; ?>
                    </select>
                </div>

                <div class="form-group">
                    <label for="edit_link_url">Tautan / Link Online Utama (YouTube, Drive, Loom, Docs, Canva)</label>
                    <input type="url" id="edit_link_url" name="link_url" class="form-control" value="<?= htmlspecialchars($materi['link_url'] ?? '') ?>" placeholder="https://youtube.com/... atau https://drive.google.com/...">
                </div>

                <div class="form-group">
                    <label>Berkas Fisik Saat Ini</label>
                    <?php if ($hasPhysicalFile): ?>
                        <div style="background: var(--bg-hover); padding: 0.5rem 0.75rem; border-radius: 8px; font-size: 0.8rem; margin-bottom: 0.5rem; display: flex; align-items: center; justify-content: space-between;">
                            <span>📄 <?= htmlspecialchars($materi['nama_file']) ?> (<?= formatDetailFileSize($materi['ukuran_file']) ?>)</span>
                            <label style="color: var(--danger); cursor: pointer; display: inline-flex; align-items: center; gap: 0.3rem;">
                                <input type="checkbox" name="hapus_file" value="1"> Hapus berkas ini
                            </label>
                        </div>
                    <?php else: ?>
                        <div style="font-size: 0.8rem; color: var(--text-muted); margin-bottom: 0.4rem;">Belum ada berkas fisik terlampir.</div>
                    <?php endif; ?>
                    <label for="edit_file" style="font-size: 0.78rem; color: var(--text-muted);">Ganti / Unggah Berkas Baru:</label>
                    <input type="file" id="edit_file" name="file" class="form-control" accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.jpg,.jpeg,.png,.zip,.txt,.mp4">
                </div>

                <div class="form-group">
                    <label for="edit_catatan">Catatan / Rangkuman</label>
                    <textarea id="edit_catatan" name="catatan" class="form-control" rows="3"><?= htmlspecialchars($materi['catatan'] ?? '') ?></textarea>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editMateriModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<!-- 2. Modal Tambah Tautan Eksternal / Video Tambahan -->
<div class="modal-overlay" id="addExtraLinkModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah Link / Video Referensi</h2>
            <button class="modal-close" onclick="closeModal('addExtraLinkModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="add_materi_extra_link">
            <input type="hidden" name="id" value="<?= $materi['id'] ?>">
            <input type="hidden" name="return" value="/materi/detail?id=<?= $materi['id'] ?>">

            <div class="modal-body">
                <div class="form-group">
                    <label for="extra_link_title">Judul / Deskripsi Link</label>
                    <input type="text" id="extra_link_title" name="link_title" class="form-control" placeholder="Contoh: Video Praktikum Bab 3, Slide PDF Google Drive, Repositori GitHub" required>
                </div>
                <div class="form-group">
                    <label for="extra_link_url">URL / Tautan (YouTube, Drive, Loom, Website)</label>
                    <input type="url" id="extra_link_url" name="link_url" class="form-control" placeholder="https://..." required>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addExtraLinkModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Tautan</button>
            </div>
        </form>
    </div>
</div>

<style>
@media (max-width: 900px) {
    .materi-grid-layout {
        grid-template-columns: 1fr !important;
    }
}
</style>

<?php require_once __DIR__ . '/../includes/footer.php'; ?>
