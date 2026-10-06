<?php
$pageTitle = 'Detail Organisasi';
require_once __DIR__ . '/../config.php';
requireLogin();

$userId = $_SESSION['user_id'];
$orgId = (int)($_GET['id'] ?? ($_GET['amp;id'] ?? 0));
$activeTab = $_GET['tab'] ?? 'tugas'; // tugas | materi | agenda

$org = $conn->query("SELECT * FROM organisations WHERE id = $orgId AND user_id = $userId")->fetch_assoc();
if (!$org) {
    flash('error', 'Organisasi tidak ditemukan.');
    redirect('/organisasi/');
}

// Handle Delete Task
if (isset($_GET['delete_task'])) {
    $taskId = (int)$_GET['delete_task'];
    $conn->query("UPDATE uploads SET org_task_id = NULL WHERE org_task_id = $taskId AND user_id = $userId");
    $conn->query("DELETE FROM study_questions WHERE task_type = 'org' AND task_id = $taskId AND user_id = $userId");
    $conn->query("DELETE FROM org_tasks WHERE id = $taskId AND user_id = $userId");
    if (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) || isset($_GET['ajax'])) {
        header('Content-Type: application/json; charset=utf-8');
        echo json_encode(['success' => true, 'message' => 'Tugas organisasi berhasil dihapus.', 'redirect' => '/organisasi/detail?id=' . $orgId . '&tab=tugas']);
        exit;
    }
    flash('success', 'Tugas organisasi berhasil dihapus.');
    redirect('/organisasi/detail?id=' . $orgId . '&tab=tugas');
}

// Filter Status Tugas
$filter = $_GET['filter'] ?? 'all';
$whereFilter = '';
if ($filter === 'active') {
    $whereFilter = "AND ot.status != 'selesai'";
} elseif ($filter === 'belum') {
    $whereFilter = "AND ot.status = 'belum'";
} elseif ($filter === 'progres') {
    $whereFilter = "AND ot.status = 'progres'";
} elseif ($filter === 'done') {
    $whereFilter = "AND ot.status = 'selesai'";
}

$tasksRes = $conn->query("
    SELECT ot.* FROM org_tasks ot 
    WHERE ot.org_id = $orgId AND ot.user_id = $userId $whereFilter 
    ORDER BY 
        CASE ot.status WHEN 'progres' THEN 0 WHEN 'belum' THEN 1 ELSE 2 END,
        ot.deadline ASC
");
$tasks = $tasksRes ? $tasksRes->fetch_all(MYSQLI_ASSOC) : [];

// Counts per status
$countRes = $conn->query("
    SELECT 
        COUNT(*) as total,
        SUM(CASE WHEN status = 'belum' THEN 1 ELSE 0 END) as belum,
        SUM(CASE WHEN status = 'progres' THEN 1 ELSE 0 END) as progres,
        SUM(CASE WHEN status = 'selesai' THEN 1 ELSE 0 END) as selesai
    FROM org_tasks 
    WHERE org_id = $orgId AND user_id = $userId
");
$counts = ($countRes && ($cr = $countRes->fetch_assoc())) ? $cr : [
    'total' => 0, 'belum' => 0, 'progres' => 0, 'selesai' => 0
];

// Filter Materi & Notulensi
$matFilter = $_GET['mat_filter'] ?? 'all';
$matWhere = '';
if (in_array($matFilter, ['notulensi', 'materi', 'panduan', 'lainnya'])) {
    $matWhere = "AND om.tipe = '" . $conn->real_escape_string($matFilter) . "'";
}

// Pastikan tabel org_materials dan kolom org_task_id ada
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
    INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");
@$conn->query("ALTER TABLE org_materials ADD COLUMN org_task_id INT NULL AFTER user_id");
@$conn->query("ALTER TABLE org_materials ADD COLUMN file_url TEXT NULL AFTER link_url");

$materials = [];
$matQuery = "
    SELECT om.*, ot.judul AS task_judul 
    FROM org_materials om
    LEFT JOIN org_tasks ot ON ot.id = om.org_task_id
    WHERE om.org_id = $orgId AND om.user_id = $userId $matWhere
    ORDER BY om.tanggal DESC, om.created_at DESC
";
$matRes = @$conn->query($matQuery);
if (!$matRes) {
    // Fallback jika join org_task_id gagal
    $matRes = @$conn->query("
        SELECT om.*, NULL AS task_judul 
        FROM org_materials om
        WHERE om.org_id = $orgId AND om.user_id = $userId $matWhere
        ORDER BY om.tanggal DESC, om.created_at DESC
    ");
}
if ($matRes) {
    $materials = $matRes->fetch_all(MYSQLI_ASSOC);
}

$totalMaterialsCount = 0;
$cntRes = @$conn->query("SELECT COUNT(*) as c FROM org_materials WHERE org_id = $orgId AND user_id = $userId");
if ($cntRes && ($cntRow = $cntRes->fetch_assoc())) {
    $totalMaterialsCount = (int)$cntRow['c'];
}

$allOrgTasks = [];
$allTasksRes = @$conn->query("SELECT id, judul FROM org_tasks WHERE org_id = $orgId AND user_id = $userId ORDER BY deadline ASC, id DESC");
if ($allTasksRes) {
    $allOrgTasks = $allTasksRes->fetch_all(MYSQLI_ASSOC);
}

// ── Agenda Organisasi (rapat / kegiatan / deadline) ──
$agendaFilter = $_GET['agenda_filter'] ?? 'all';
$agendaWhere = '';
if ($agendaFilter === 'upcoming') {
    $agendaWhere = "AND status = 'direncanakan'";
} elseif ($agendaFilter === 'done') {
    $agendaWhere = "AND status = 'selesai'";
}
$agendaRes = @$conn->query("SELECT * FROM org_agendas WHERE org_id = $orgId AND user_id = $userId $agendaWhere ORDER BY FIELD(status, 'direncanakan', 'selesai'), tanggal ASC, jam_mulai ASC, id ASC");
$agendas = $agendaRes ? $agendaRes->fetch_all(MYSQLI_ASSOC) : [];

$agendaTotalRes = @$conn->query("SELECT COUNT(*) AS total, SUM(CASE WHEN status = 'selesai' THEN 1 ELSE 0 END) AS selesai FROM org_agendas WHERE org_id = $orgId AND user_id = $userId");
$agendaTotalRow = ($agendaTotalRes && ($ar = $agendaTotalRes->fetch_assoc())) ? $ar : ['total' => 0, 'selesai' => 0];
$agendaTotal = (int)($agendaTotalRow['total'] ?? 0);
$agendaSelesai = (int)($agendaTotalRow['selesai'] ?? 0);
$agendaUpcoming = max(0, $agendaTotal - $agendaSelesai);
$todayStr = date('Y-m-d');

$tipeAgendaLabel = ['rapat' => 'Rapat', 'kegiatan' => 'Kegiatan', 'deadline' => 'Deadline', 'lainnya' => 'Lainnya'];
$tipeAgendaClass = ['rapat' => 'badge-purple', 'kegiatan' => 'badge-blue', 'deadline' => 'badge-red', 'lainnya' => 'badge-gray'];

require_once __DIR__ . '/../includes/header.php';
?>

<div class="page-header">
    <div>
        <a href="<?= BASE_URL ?>/organisasi/" class="btn btn-ghost btn-sm" style="margin-bottom: 0.5rem; padding-left: 0; color: var(--text-muted);">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
            Kembali ke Daftar Organisasi
        </a>
        <div style="display: flex; align-items: center; gap: 0.75rem; flex-wrap: wrap;">
            <h1><?= htmlspecialchars($org['nama']) ?></h1>
            <span class="badge badge-purple"><?= ucfirst($org['kategori']) ?></span>
        </div>
        <p><?= htmlspecialchars($org['deskripsi'] ?: 'Tidak ada deskripsi tambahan.') ?></p>
    </div>
    <div class="header-actions" style="display: flex; gap: 0.5rem; flex-wrap: wrap;">
        <button class="btn btn-secondary" onclick="openModal('addOrgMaterialModal')">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
            + Materi / Notulensi
        </button>
        <button class="btn btn-primary" onclick="openModal('addTaskModal')">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            + Tambah Tugas
        </button>
    </div>
</div>

<!-- Tab Navigation -->
<div class="detail-tabs" style="margin-bottom: 2rem;">
    <a href="?id=<?= $orgId ?>&tab=tugas" class="detail-tab <?= $activeTab === 'tugas' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
        Daftar Tugas <span class="detail-tab-count"><?= (int)$counts['total'] ?></span>
    </a>
    <a href="?id=<?= $orgId ?>&tab=materi" class="detail-tab <?= $activeTab === 'materi' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>
        Materi &amp; Notulensi Rapat <span class="detail-tab-count"><?= $totalMaterialsCount ?></span>
    </a>
    <a href="?id=<?= $orgId ?>&tab=agenda" class="detail-tab <?= $activeTab === 'agenda' ? 'active' : '' ?>">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
        Agenda &amp; Jadwal <span class="detail-tab-count"><?= $agendaTotal ?></span>
    </a>
</div>

<!-- ==================== TAB 1: DAFTAR TUGAS ==================== -->
<?php if ($activeTab === 'tugas'): ?>

<div class="filter-bar">
    <div class="tabs">
        <a href="?id=<?= $orgId ?>&tab=tugas&filter=all" class="tab <?= $filter === 'all' ? 'active' : '' ?>">
            Semua (<?= (int)$counts['total'] ?>)
        </a>
        <a href="?id=<?= $orgId ?>&tab=tugas&filter=belum" class="tab <?= $filter === 'belum' ? 'active' : '' ?>">
            Belum Mulai (<?= (int)$counts['belum'] ?>)
        </a>
        <a href="?id=<?= $orgId ?>&tab=tugas&filter=progres" class="tab <?= $filter === 'progres' ? 'active' : '' ?>">
            Sedang Dikerjakan (<?= (int)$counts['progres'] ?>)
        </a>
        <a href="?id=<?= $orgId ?>&tab=tugas&filter=done" class="tab <?= $filter === 'done' ? 'active' : '' ?>">
            Selesai (<?= (int)$counts['selesai'] ?>)
        </a>
    </div>
    <div class="search-box">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
        <input type="text" class="search-input" placeholder="Cari tugas organisasi..." data-search-target=".task-item" data-search-empty="searchTasksEmpty">
    </div>
</div>

<div id="searchTasksEmpty" style="display: none; text-align: center; padding: 3rem 1rem; color: var(--text-muted);">
    Tidak ada tugas yang sesuai dengan pencarian.
</div>

<?php if (empty($tasks)): ?>
    <div class="empty-state">
        <div class="empty-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
        </div>
        <h3>Belum Ada Tugas di Kategori Ini</h3>
        <p>Tambahkan tugas atau agenda kepengurusan untuk organisasi ini agar seluruh tenggat waktu terkontrol.</p>
        <button class="btn btn-primary" onclick="openModal('addTaskModal')">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            Tambah Tugas Sekarang
        </button>
    </div>
<?php else: ?>
    <div class="task-list">
        <?php foreach ($tasks as $task): ?>
            <?php
            $isDone = ($task['status'] === 'selesai');
            $isProgres = ($task['status'] === 'progres');
            
            // Perhitungan Urgensi Deadline
            $urgencyClass = 'urgency-safe';
            $urgencyLabel = '';
            if ($task['deadline']) {
                $deadlineTs = strtotime($task['deadline']);
                $diff = $deadlineTs - time();
                $diffDays = floor($diff / 86400);

                if ($isDone) {
                    $urgencyClass = 'urgency-safe';
                    $urgencyLabel = 'Selesai';
                } elseif ($diff < 0) {
                    $urgencyClass = 'urgency-overdue';
                    $urgencyLabel = 'Terlewat';
                } elseif ($diffDays == 0) {
                    $urgencyClass = 'urgency-urgent';
                    $urgencyLabel = 'Hari Ini (' . date('H:i', $deadlineTs) . ')';
                } elseif ($diffDays == 1) {
                    $urgencyClass = 'urgency-soon';
                    $urgencyLabel = 'Besok (' . date('H:i', $deadlineTs) . ')';
                } else {
                    $urgencyClass = 'urgency-safe';
                    $urgencyLabel = $diffDays . ' hari lagi';
                }
            }

            // Status Badge & Tombol Siklus
            $statusLabel = 'Belum Mulai';
            $statusClass = 'status-belum';
            $nextStatus = 'progres';
            if ($task['status'] === 'progres') {
                $statusLabel = 'Sedang Dikerjakan';
                $statusClass = 'status-progres';
                $nextStatus = 'selesai';
            } elseif ($task['status'] === 'selesai') {
                $statusLabel = 'Selesai';
                $statusClass = 'status-selesai';
                $nextStatus = 'belum';
            }
            ?>
            <div class="task-item">
                <!-- Status Quick Cycle -->
                <a href="<?= BASE_URL ?>/proses?action=update_status&type=org&id=<?= $task['id'] ?>&status=<?= $nextStatus ?>&return=<?= urlencode('/organisasi/detail?id=' . $orgId . '&tab=tugas') ?>" 
                   class="status-pill <?= $statusClass ?>" 
                   title="Klik untuk ubah status ke: <?= ucfirst($nextStatus) ?>">
                    <?php if ($task['status'] === 'selesai'): ?>
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><polyline points="20 6 9 17 4 12"/></svg>
                    <?php elseif ($task['status'] === 'progres'): ?>
                        <span style="width: 6px; height: 6px; border-radius: 50%; background: #0284c7; display: inline-block;"></span>
                    <?php else: ?>
                        <span style="width: 6px; height: 6px; border-radius: 50%; background: #94a3b8; display: inline-block;"></span>
                    <?php endif; ?>
                    <?= $statusLabel ?>
                </a>

                <div class="task-content <?= $isDone ? 'task-item-done' : '' ?>">
                    <h4><?= htmlspecialchars($task['judul']) ?></h4>
                    <?php if ($task['deskripsi']): ?>
                        <p title="<?= htmlspecialchars($task['deskripsi']) ?>"><?= htmlspecialchars(preg_replace('/\\s+/', ' ', trim($task['deskripsi']))) ?></p>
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
                            <a href="<?= htmlspecialchars($tp) ?>" target="_blank" rel="noopener noreferrer" class="task-place-badge is-link" title="Buka Tautan: <?= htmlspecialchars($tp) ?>">
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                                <span class="task-place-text"><?= htmlspecialchars($tp) ?></span>
                            </a>
                        <?php else: ?>
                            <span class="task-place-badge" title="Tempat Pengumpulan: <?= htmlspecialchars($tp) ?>">
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>
                                <span class="task-place-text"><?= htmlspecialchars($tp) ?></span>
                            </span>
                        <?php endif; ?>
                    <?php endif; ?>

                    <div style="display: flex; gap: 0.35rem; align-items: center;">
                        <a href="<?= BASE_URL ?>/tugas/detail?type=org&id=<?= $task['id'] ?>" class="btn btn-primary-ghost btn-sm" title="Lihat Halaman Detail Tugas">
                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
                            Detail
                        </a>
                        <button type="button" class="btn btn-ghost btn-sm" 
                                data-task="<?= htmlspecialchars(json_encode($task), ENT_QUOTES, 'UTF-8') ?>" 
                                onclick="openEditOrgTaskModal(this)" title="Edit Tugas">
                            Edit
                        </button>
                        <a href="?id=<?= $orgId ?>&delete_task=<?= $task['id'] ?>&tab=tugas" class="btn btn-danger-ghost btn-sm" data-confirm="Hapus tugas organisasi &quot;<?= htmlspecialchars(addslashes($task['judul']), ENT_QUOTES) ?>&quot; secara permanen?" title="Hapus Tugas">
                            Hapus
                        </a>
                    </div>
                </div>
            </div>
        <?php endforeach; ?>
    </div>
<?php endif; ?>

<!-- ==================== TAB 2: MATERI & NOTULENSI ==================== -->
<?php elseif ($activeTab === 'materi'): ?>

<div class="filter-bar">
    <div class="tabs">
        <a href="?id=<?= $orgId ?>&tab=materi&mat_filter=all" class="tab <?= $matFilter === 'all' ? 'active' : '' ?>">
            Semua (<?= $totalMaterialsCount ?>)
        </a>
        <a href="?id=<?= $orgId ?>&tab=materi&mat_filter=notulensi" class="tab <?= $matFilter === 'notulensi' ? 'active' : '' ?>">
            Notulensi Rapat
        </a>
        <a href="?id=<?= $orgId ?>&tab=materi&mat_filter=materi" class="tab <?= $matFilter === 'materi' ? 'active' : '' ?>">
            Materi &amp; Modul
        </a>
        <a href="?id=<?= $orgId ?>&tab=materi&mat_filter=panduan" class="tab <?= $matFilter === 'panduan' ? 'active' : '' ?>">
            Panduan &amp; SOP
        </a>
        <a href="?id=<?= $orgId ?>&tab=materi&mat_filter=lainnya" class="tab <?= $matFilter === 'lainnya' ? 'active' : '' ?>">
            Lainnya
        </a>
    </div>
    <div class="search-box">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
        <input type="text" class="search-input" placeholder="Cari notulensi atau materi..." data-search-target=".org-mat-card" data-search-empty="searchMatEmpty">
    </div>
</div>

<div id="searchMatEmpty" style="display: none; text-align: center; padding: 3rem 1rem; color: var(--text-muted);">
    Tidak ada dokumen materi atau notulensi yang cocok.
</div>

<?php if (empty($materials)): ?>
    <div class="empty-state">
        <div class="empty-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>
        </div>
        <h3>Belum Ada Materi atau Notulensi</h3>
        <p>Arsipkan hasil rapat divisi, notulensi musyawarah, slide presentasi materi, atau SOP organisasi kamu di sini.</p>
        <button class="btn btn-primary" onclick="openModal('addOrgMaterialModal')">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            Tambah Notulensi / Materi
        </button>
    </div>
<?php else: ?>
    <div class="org-mat-grid">
        <?php foreach ($materials as $m): 
            $typeBadges = [
                'notulensi' => ['class' => 'badge-blue', 'label' => 'Notulensi Rapat'],
                'materi'    => ['class' => 'badge-purple', 'label' => 'Materi / Modul'],
                'panduan'   => ['class' => 'badge-green', 'label' => 'Panduan / SOP'],
                'lainnya'   => ['class' => 'badge-gray', 'label' => 'Dokumen'],
            ];
            $tb = $typeBadges[$m['tipe']] ?? ['class' => 'badge-gray', 'label' => ucfirst($m['tipe'])];
        ?>
            <div class="org-mat-card">
                <div class="org-mat-header">
                    <div style="display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap;">
                        <span class="badge <?= $tb['class'] ?>" style="font-size: 0.72rem;"><?= $tb['label'] ?></span>
                        <span class="org-mat-date">
                            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
                            <?= date('d M Y', strtotime($m['tanggal'])) ?>
                        </span>
                        <?php if (!empty($m['org_task_id'])): ?>
                            <a href="<?= BASE_URL ?>/tugas/detail?type=org&id=<?= $m['org_task_id'] ?>" class="badge badge-purple" style="font-size: 0.7rem; text-decoration: none;" title="Terkait Tugas">
                                Agenda: <?= htmlspecialchars(mb_strimwidth($m['task_judul'] ?? 'Tugas', 0, 18, '...')) ?>
                            </a>
                        <?php endif; ?>
                    </div>
                </div>

                <h4 class="org-mat-title"><?= htmlspecialchars($m['judul']) ?></h4>

                <div class="org-mat-snippet">
                    <?= nl2br(htmlspecialchars($m['konten'] ?: 'Tidak ada catatan tertulis.')) ?>
                </div>

                <?php if (!empty($m['file_url'])): ?>
                    <div style="margin-bottom: 1rem;">
                        <a href="<?= htmlspecialchars($m['file_url']) ?>" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm" style="display: inline-flex; align-items: center; gap: 0.4rem; font-size: 0.76rem;">
                            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                            Buka Berkas / Tautan Terlampir
                        </a>
                    </div>
                <?php endif; ?>

                <div class="org-mat-footer">
                    <button type="button" class="btn btn-primary-ghost btn-sm" 
                            data-mat="<?= htmlspecialchars(json_encode($m), ENT_QUOTES, 'UTF-8') ?>"
                            onclick="openViewOrgMaterialModal(this)">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
                        Baca Notulensi
                    </button>
                    <div style="display: flex; gap: 0.25rem;">
                        <button type="button" class="btn btn-ghost btn-sm" 
                                data-mat="<?= htmlspecialchars(json_encode($m), ENT_QUOTES, 'UTF-8') ?>"
                                onclick="openEditOrgMaterialModal(this)" title="Edit Notulensi">
                            Edit
                        </button>
                        <a href="<?= BASE_URL ?>/proses?action=delete_org_material&id=<?= $m['id'] ?>&org_id=<?= $orgId ?>&return=<?= urlencode('/organisasi/detail?id=' . $orgId . '&tab=materi') ?>" 
                           class="btn btn-danger-ghost btn-sm" 
                           data-confirm="Hapus notulensi / materi &quot;<?= htmlspecialchars(addslashes($m['judul']), ENT_QUOTES) ?>&quot; secara permanen?">Hapus</a>
                    </div>
                </div>
            </div>
        <?php endforeach; ?>
    </div>
<?php endif; ?>

<!-- ==================== TAB 3: AGENDA & JADWAL ==================== -->
<?php elseif ($activeTab === 'agenda'): ?>

<div style="display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap; margin-bottom: 1.25rem;">
    <div>
        <h3 style="font-size: 1.1rem; font-weight: 700; color: var(--text-primary); margin-bottom: 0.25rem;">Agenda &amp; Jadwal Organisasi</h3>
        <p style="font-size: 0.86rem; color: var(--text-secondary); margin: 0;">
            Rapat, kegiatan, dan deadline organisasi. Semua agenda ini juga otomatis muncul di halaman <a href="<?= BASE_URL ?>/kalender/" style="color: var(--accent);">Kalender</a>.
        </p>
    </div>
    <button type="button" class="btn btn-primary" onclick="openModal('addAgendaModal')">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
        Tambah Agenda
    </button>
</div>

<div class="filter-bar">
    <div class="tabs">
        <a href="?id=<?= $orgId ?>&tab=agenda&agenda_filter=all" class="tab <?= $agendaFilter === 'all' ? 'active' : '' ?>">
            Semua (<?= $agendaTotal ?>)
        </a>
        <a href="?id=<?= $orgId ?>&tab=agenda&agenda_filter=upcoming" class="tab <?= $agendaFilter === 'upcoming' ? 'active' : '' ?>">
            Akan Datang (<?= $agendaUpcoming ?>)
        </a>
        <a href="?id=<?= $orgId ?>&tab=agenda&agenda_filter=done" class="tab <?= $agendaFilter === 'done' ? 'active' : '' ?>">
            Selesai (<?= $agendaSelesai ?>)
        </a>
    </div>
</div>

<?php if (empty($agendas)): ?>
    <div class="empty-state">
        <div class="empty-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
        </div>
        <h3>Belum Ada Agenda</h3>
        <p>
            <?= $agendaFilter === 'all'
                ? 'Catat jadwal rapat, kegiatan, atau deadline organisasi agar tidak terlewat.'
                : 'Tidak ada agenda pada filter ini.' ?>
        </p>
        <?php if ($agendaFilter === 'all'): ?>
            <div class="dash-empty-actions" style="display: flex; gap: 0.5rem; justify-content: center; flex-wrap: wrap;">
                <button type="button" class="btn btn-primary btn-sm" onclick="openModal('addAgendaModal')">+ Tambah Agenda</button>
            </div>
        <?php else: ?>
            <div class="dash-empty-actions" style="display: flex; gap: 0.5rem; justify-content: center; flex-wrap: wrap;">
                <a href="?id=<?= $orgId ?>&tab=agenda" class="btn btn-secondary btn-sm" style="text-decoration: none;">Lihat Semua Agenda</a>
            </div>
        <?php endif; ?>
    </div>
<?php else: ?>
    <div style="display: grid; gap: 0.75rem;">
        <?php foreach ($agendas as $ag):
            $agId = (int)$ag['id'];
            $agDone = ($ag['status'] ?? '') === 'selesai';
            $agToday = ($ag['tanggal'] ?? '') === $todayStr;
            $agPast = !$agDone && !empty($ag['tanggal']) && $ag['tanggal'] < $todayStr;
            $agTipe = $ag['tipe'] ?? 'kegiatan';
            $agTipeLabel = $tipeAgendaLabel[$agTipe] ?? 'Lainnya';
            $agTipeClass = $tipeAgendaClass[$agTipe] ?? 'badge-gray';
            $agColor = ['rapat' => '#8b5cf6', 'kegiatan' => '#0284c7', 'deadline' => '#ef4444', 'lainnya' => '#64748b'][$agTipe] ?? '#0284c7';
            $agTime = '';
            if (!empty($ag['jam_mulai'])) {
                $agTime = substr($ag['jam_mulai'], 0, 5) . (!empty($ag['jam_selesai']) ? ' - ' . substr($ag['jam_selesai'], 0, 5) : '') . ' WIB';
            }
        ?>
            <div class="agenda-card" style="position: relative; background: var(--surface); border: 1px solid var(--border); border-left: 4px solid <?= $agColor ?>; border-radius: var(--radius-md, 12px); padding: 1rem 1.1rem; <?= $agDone ? 'opacity: 0.72;' : '' ?>">
                <div style="display: flex; justify-content: space-between; gap: 1rem; align-items: flex-start; flex-wrap: wrap;">
                    <div style="flex: 1; min-width: 240px;">
                        <div style="display: flex; align-items: center; gap: 0.4rem; flex-wrap: wrap; margin-bottom: 0.4rem;">
                            <span class="badge <?= $agTipeClass ?>" style="font-size: 0.7rem;"><?= $agTipeLabel ?></span>
                            <?php if ($agToday): ?>
                                <span class="badge badge-green" style="font-size: 0.7rem;">Hari Ini</span>
                            <?php elseif ($agPast): ?>
                                <span class="badge badge-red" style="font-size: 0.7rem;">Lewat Jadwal</span>
                            <?php endif; ?>
                            <?php if ($agDone): ?>
                                <span class="badge badge-gray" style="font-size: 0.7rem;">&#10003; Selesai</span>
                            <?php endif; ?>
                        </div>

                        <h4 style="margin: 0 0 0.3rem 0; font-size: 1rem; font-weight: 700; color: var(--text-primary); <?= $agDone ? 'text-decoration: line-through;' : '' ?>">
                            <?= htmlspecialchars($ag['judul']) ?>
                        </h4>

                        <div style="display: flex; align-items: center; gap: 0.85rem; flex-wrap: wrap; font-size: 0.82rem; color: var(--text-secondary);">
                            <span style="display: inline-flex; align-items: center; gap: 0.3rem;">
                                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
                                <?= date('D, d M Y', strtotime($ag['tanggal'])) ?>
                            </span>
                            <?php if ($agTime): ?>
                                <span style="display: inline-flex; align-items: center; gap: 0.3rem;">
                                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
                                    <?= $agTime ?>
                                </span>
                            <?php endif; ?>
                            <?php if (!empty($ag['tempat'])): ?>
                                <span style="display: inline-flex; align-items: center; gap: 0.3rem;" title="<?= htmlspecialchars($ag['tempat']) ?>">
                                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>
                                    <?= htmlspecialchars(mb_strimwidth($ag['tempat'], 0, 40, '...')) ?>
                                </span>
                            <?php endif; ?>
                        </div>

                        <?php if (!empty($ag['deskripsi'])): ?>
                            <p style="margin: 0.55rem 0 0; font-size: 0.84rem; color: var(--text-muted); line-height: 1.55;">
                                <?= nl2br(htmlspecialchars($ag['deskripsi'])) ?>
                            </p>
                        <?php endif; ?>
                    </div>

                    <div style="display: flex; gap: 0.3rem; align-items: center; flex-wrap: wrap;">
                        <a href="<?= BASE_URL ?>/proses?action=toggle_org_agenda&id=<?= $agId ?>&return=<?= urlencode('/organisasi/detail?id=' . $orgId . '&tab=agenda&agenda_filter=' . $agendaFilter) ?>"
                           class="btn <?= $agDone ? 'btn-ghost' : 'btn-secondary' ?> btn-sm"
                           title="<?= $agDone ? 'Kembalikan ke direncanakan' : 'Tandai selesai' ?>">
                            <?= $agDone ? 'Aktifkan Lagi' : 'Tandai Selesai' ?>
                        </a>
                        <button type="button" class="btn btn-ghost btn-sm"
                                data-agenda="<?= htmlspecialchars(json_encode($ag), ENT_QUOTES, 'UTF-8') ?>"
                                onclick="openEditAgendaModal(this)" title="Edit Agenda">Edit</button>
                        <a href="<?= BASE_URL ?>/proses?action=delete_org_agenda&id=<?= $agId ?>&org_id=<?= $orgId ?>&return=<?= urlencode('/organisasi/detail?id=' . $orgId . '&tab=agenda&agenda_filter=' . $agendaFilter) ?>"
                           class="btn btn-danger-ghost btn-sm"
                           data-confirm="Hapus agenda &quot;<?= htmlspecialchars(addslashes($ag['judul']), ENT_QUOTES) ?>&quot; secara permanen?">Hapus</a>
                    </div>
                </div>
            </div>
        <?php endforeach; ?>
    </div>
<?php endif; ?>

<?php endif; ?>

<!-- ==================== MODALS ==================== -->

<!-- Modal Tambah Tugas -->
<div class="modal-overlay" id="addTaskModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah Tugas Organisasi</h2>
            <button class="modal-close" onclick="closeModal('addTaskModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="add_org_task">
                <input type="hidden" name="org_id" value="<?= $orgId ?>">
                <div class="form-group">
                    <label for="judul">Nama / Judul Tugas</label>
                    <input type="text" id="judul" name="judul" class="form-control" placeholder="Contoh: Buat Proposal Kegiatan Dies Natalis" required>
                </div>
                <div class="form-group">
                    <label for="deskripsi">Deskripsi &amp; Rincian</label>
                    <textarea id="deskripsi" name="deskripsi" class="form-control" placeholder="Rincian yang harus dikerjakan, pembagian tim, dsb..."></textarea>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="deadline">Batas Waktu (Deadline)</label>
                        <input type="datetime-local" id="deadline" name="deadline" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="tempat">Tempat / Tautan Pengumpulan</label>
                        <input type="text" id="tempat" name="tempat" class="form-control" placeholder="Contoh: Google Drive, Ruang BEM">
                    </div>
                </div>
                <div class="form-group">
                    <label for="status">Status Pengerjaan Awal</label>
                    <select id="status" name="status" class="form-control">
                        <option value="belum">Belum Mulai</option>
                        <option value="progres">Sedang Dikerjakan</option>
                        <option value="selesai">Selesai</option>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addTaskModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Tugas</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Edit Tugas -->
<div class="modal-overlay" id="editTaskModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Tugas Organisasi</h2>
            <button class="modal-close" onclick="closeModal('editTaskModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="edit_org_task">
                <input type="hidden" name="id" id="edit_task_id">
                <input type="hidden" name="org_id" id="edit_task_org_id" value="<?= $orgId ?>">
                <div class="form-group">
                    <label for="edit_task_judul">Nama / Judul Tugas</label>
                    <input type="text" id="edit_task_judul" name="judul" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="edit_task_deskripsi">Deskripsi &amp; Rincian</label>
                    <textarea id="edit_task_deskripsi" name="deskripsi" class="form-control"></textarea>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_task_deadline">Batas Waktu (Deadline)</label>
                        <input type="datetime-local" id="edit_task_deadline" name="deadline" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="edit_task_tempat">Tempat / Tautan Pengumpulan</label>
                        <input type="text" id="edit_task_tempat" name="tempat" class="form-control">
                    </div>
                </div>
                <div class="form-group">
                    <label for="edit_task_status">Status Pengerjaan</label>
                    <select id="edit_task_status" name="status" class="form-control">
                        <option value="belum">Belum Mulai</option>
                        <option value="progres">Sedang Dikerjakan</option>
                        <option value="selesai">Selesai</option>
                    </select>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editTaskModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Tambah Materi / Notulensi Organisasi -->
<div class="modal-overlay" id="addOrgMaterialModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah Materi &amp; Notulensi Rapat</h2>
            <button class="modal-close" onclick="closeModal('addOrgMaterialModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="add_org_material">
            <input type="hidden" name="org_id" value="<?= $orgId ?>">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/organisasi/detail?id=' . $orgId . '&tab=materi') ?>">
            
            <div class="modal-body">
                <div class="form-group">
                    <label for="mat_judul">Judul Dokumen / Agenda Rapat <span style="color:red">*</span></label>
                    <input type="text" id="mat_judul" name="judul" class="form-control" placeholder="Contoh: Notulensi Rapat Pleno 1 / SOP Kepanitiaan" required>
                </div>

                <div class="form-row">
                    <div class="form-group">
                        <label for="mat_tipe">Kategori Dokumen</label>
                        <select id="mat_tipe" name="tipe" class="form-control">
                            <option value="notulensi" selected>Notulensi Rapat</option>
                            <option value="materi">Materi / Modul Pelatihan</option>
                            <option value="panduan">Panduan / SOP Organisasi</option>
                            <option value="lainnya">Lainnya</option>
                        </select>
                    </div>
                    <div class="form-group">
                        <label for="mat_tanggal">Tanggal Rapat / Pelaksanaan</label>
                        <input type="date" id="mat_tanggal" name="tanggal" class="form-control" value="<?= date('Y-m-d') ?>" required>
                    </div>
                </div>

                <div class="form-group">
                    <label for="mat_task_id">Tautkan ke Agenda / Tugas Tertentu (Opsional)</label>
                    <select id="mat_task_id" name="org_task_id" class="form-control">
                        <option value="">-- Tidak Terhubung ke Tugas Khusus --</option>
                        <?php foreach ($allOrgTasks as $ot): ?>
                            <option value="<?= $ot['id'] ?>"><?= htmlspecialchars($ot['judul']) ?></option>
                        <?php endforeach; ?>
                    </select>
                </div>

                <div class="form-group">
                    <label for="mat_konten">Isi Notulensi / Catatan Rangkuman</label>
                    <textarea id="mat_konten" name="konten" class="form-control" rows="6" placeholder="Tuliskan poin penting pembahasan, keputusan rapat, pembagian tugas anggota, dsb..."></textarea>
                </div>

                <div class="form-group">
                    <label for="mat_file_url">Tautan / Link Berkas (Google Drive / Docs / Canva / Zoom)</label>
                    <input type="url" id="mat_file_url" name="file_url" class="form-control" placeholder="https://drive.google.com/...">
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addOrgMaterialModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Dokumen</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Edit Materi / Notulensi Organisasi -->
<div class="modal-overlay" id="editOrgMaterialModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Notulensi &amp; Materi</h2>
            <button class="modal-close" onclick="closeModal('editOrgMaterialModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="edit_org_material">
            <input type="hidden" name="id" id="edit_mat_id">
            <input type="hidden" name="org_id" value="<?= $orgId ?>">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/organisasi/detail?id=' . $orgId . '&tab=materi') ?>">
            
            <div class="modal-body">
                <div class="form-group">
                    <label for="edit_mat_judul">Judul Dokumen / Agenda Rapat <span style="color:red">*</span></label>
                    <input type="text" id="edit_mat_judul" name="judul" class="form-control" required>
                </div>

                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_mat_tipe">Kategori Dokumen</label>
                        <select id="edit_mat_tipe" name="tipe" class="form-control">
                            <option value="notulensi">Notulensi Rapat</option>
                            <option value="materi">Materi / Modul Pelatihan</option>
                            <option value="panduan">Panduan / SOP Organisasi</option>
                            <option value="lainnya">Lainnya</option>
                        </select>
                    </div>
                    <div class="form-group">
                        <label for="edit_mat_tanggal">Tanggal</label>
                        <input type="date" id="edit_mat_tanggal" name="tanggal" class="form-control" required>
                    </div>
                </div>

                <div class="form-group">
                    <label for="edit_mat_konten">Isi Notulensi / Catatan</label>
                    <textarea id="edit_mat_konten" name="konten" class="form-control" rows="6"></textarea>
                </div>

                <div class="form-group">
                    <label for="edit_mat_file_url">Tautan / Link Berkas</label>
                    <input type="url" id="edit_mat_file_url" name="file_url" class="form-control">
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editOrgMaterialModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Baca Notulensi Lengkap -->
<div class="modal-overlay" id="viewOrgMaterialModal">
    <div class="modal" style="max-width: 650px;">
        <div class="modal-header">
            <div>
                <span id="view_mat_badge" class="badge badge-blue" style="font-size: 0.72rem; margin-bottom: 0.25rem;"></span>
                <h2 id="view_mat_judul" style="font-size: 1.25rem; font-weight: 700; color: var(--text-primary); margin: 0;"></h2>
                <div id="view_mat_date" style="font-size: 0.8rem; color: var(--text-muted); margin-top: 0.2rem;"></div>
            </div>
            <button class="modal-close" onclick="closeModal('viewOrgMaterialModal')">&times;</button>
        </div>
        <div class="modal-body">
            <div id="view_mat_konten" style="white-space: pre-wrap; font-size: 0.92rem; line-height: 1.65; color: var(--text-primary); background: var(--surface); padding: 1.25rem; border-radius: 8px; border: 1px solid var(--border); max-height: 380px; overflow-y: auto;"></div>

            <div id="view_mat_link_box" style="margin-top: 1rem; display: none;">
                <a href="#" id="view_mat_link_btn" target="_blank" rel="noopener noreferrer" class="btn btn-primary" style="display: inline-flex; align-items: center; gap: 0.45rem;">
                    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
                    Buka Berkas / Tautan Terlampir
                </a>
            </div>
        </div>
        <div class="modal-footer">
            <button type="button" class="btn btn-secondary" onclick="closeModal('viewOrgMaterialModal')">Tutup</button>
        </div>
    </div>
</div>

<!-- ==================== MODAL AGENDA (TAMBAH & EDIT) ==================== -->

<!-- Modal Tambah Agenda -->
<div class="modal-overlay" id="addAgendaModal">
    <div class="modal" style="max-width: 600px;">
        <div class="modal-header">
            <h2>Tambah Agenda Organisasi</h2>
            <button class="modal-close" onclick="closeModal('addAgendaModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="add_org_agenda">
            <input type="hidden" name="org_id" value="<?= $orgId ?>">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/organisasi/detail?id=' . $orgId . '&tab=agenda') ?>">

            <div class="modal-body">
                <div class="form-group">
                    <label for="agenda_judul">Judul Agenda <span style="color: var(--danger);">*</span></label>
                    <input type="text" id="agenda_judul" name="judul" class="form-control" required placeholder="Contoh: Rapat Koordinasi Bulanan / Deadline Laporan Kegiatan">
                </div>

                <div class="grid-2-responsive">
                    <div class="form-group">
                        <label for="agenda_tanggal">Tanggal</label>
                        <input type="date" id="agenda_tanggal" name="tanggal" class="form-control" value="<?= $todayStr ?>">
                    </div>
                    <div class="form-group">
                        <label for="agenda_tipe">Jenis Agenda</label>
                        <select id="agenda_tipe" name="tipe" class="form-control">
                            <option value="rapat">Rapat</option>
                            <option value="kegiatan" selected>Kegiatan</option>
                            <option value="deadline">Deadline</option>
                            <option value="lainnya">Lainnya</option>
                        </select>
                    </div>
                </div>

                <div class="grid-2-responsive">
                    <div class="form-group">
                        <label for="agenda_jam_mulai">Jam Mulai</label>
                        <input type="time" id="agenda_jam_mulai" name="jam_mulai" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="agenda_jam_selesai">Jam Selesai</label>
                        <input type="time" id="agenda_jam_selesai" name="jam_selesai" class="form-control">
                    </div>
                </div>

                <div class="form-group">
                    <label for="agenda_tempat">Tempat / Link Zoom</label>
                    <input type="text" id="agenda_tempat" name="tempat" class="form-control" placeholder="Contoh: Ruang Rapat BEM / https://zoom.us/j/...">
                </div>

                <div class="form-group">
                    <label for="agenda_deskripsi">Catatan (Opsional)</label>
                    <textarea id="agenda_deskripsi" name="deskripsi" class="form-control" rows="3" placeholder="Agenda pembahasan, bahan yang harus dibawa, tautan dokumen, dll."></textarea>
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addAgendaModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Agenda</button>
            </div>
        </form>
    </div>
</div>

<!-- Modal Edit Agenda -->
<div class="modal-overlay" id="editAgendaModal">
    <div class="modal" style="max-width: 600px;">
        <div class="modal-header">
            <h2>Edit Agenda</h2>
            <button class="modal-close" onclick="closeModal('editAgendaModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <input type="hidden" name="action" value="edit_org_agenda">
            <input type="hidden" name="id" id="edit_agenda_id">
            <input type="hidden" name="return" value="<?= htmlspecialchars('/organisasi/detail?id=' . $orgId . '&tab=agenda&agenda_filter=' . $agendaFilter) ?>">

            <div class="modal-body">
                <div class="form-group">
                    <label for="edit_agenda_judul">Judul Agenda <span style="color: var(--danger);">*</span></label>
                    <input type="text" id="edit_agenda_judul" name="judul" class="form-control" required>
                </div>

                <div class="grid-2-responsive">
                    <div class="form-group">
                        <label for="edit_agenda_tanggal">Tanggal</label>
                        <input type="date" id="edit_agenda_tanggal" name="tanggal" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="edit_agenda_tipe">Jenis Agenda</label>
                        <select id="edit_agenda_tipe" name="tipe" class="form-control">
                            <option value="rapat">Rapat</option>
                            <option value="kegiatan">Kegiatan</option>
                            <option value="deadline">Deadline</option>
                            <option value="lainnya">Lainnya</option>
                        </select>
                    </div>
                </div>

                <div class="grid-2-responsive">
                    <div class="form-group">
                        <label for="edit_agenda_jam_mulai">Jam Mulai</label>
                        <input type="time" id="edit_agenda_jam_mulai" name="jam_mulai" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="edit_agenda_jam_selesai">Jam Selesai</label>
                        <input type="time" id="edit_agenda_jam_selesai" name="jam_selesai" class="form-control">
                    </div>
                </div>

                <div class="form-group">
                    <label for="edit_agenda_tempat">Tempat / Link Zoom</label>
                    <input type="text" id="edit_agenda_tempat" name="tempat" class="form-control">
                </div>

                <div class="form-group">
                    <label for="edit_agenda_deskripsi">Catatan</label>
                    <textarea id="edit_agenda_deskripsi" name="deskripsi" class="form-control" rows="3"></textarea>
                </div>
            </div>

            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editAgendaModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<script>
function openEditAgendaModal(btn) {
    try {
        const a = JSON.parse(btn.getAttribute('data-agenda'));
        document.getElementById('edit_agenda_id').value = a.id;
        document.getElementById('edit_agenda_judul').value = a.judul || '';
        document.getElementById('edit_agenda_tanggal').value = a.tanggal || '';
        document.getElementById('edit_agenda_jam_mulai').value = a.jam_mulai ? String(a.jam_mulai).substring(0, 5) : '';
        document.getElementById('edit_agenda_jam_selesai').value = a.jam_selesai ? String(a.jam_selesai).substring(0, 5) : '';
        document.getElementById('edit_agenda_tempat').value = a.tempat || '';
        document.getElementById('edit_agenda_tipe').value = a.tipe || 'kegiatan';
        document.getElementById('edit_agenda_deskripsi').value = a.deskripsi || '';
        openModal('editAgendaModal');
    } catch (e) {
        console.error('Gagal membuka modal edit agenda', e);
    }
}

function openEditOrgTaskModal(btn) {
    try {
        const data = JSON.parse(btn.getAttribute('data-task'));
        document.getElementById('edit_task_id').value = data.id;
        document.getElementById('edit_task_org_id').value = data.org_id;
        document.getElementById('edit_task_judul').value = data.judul || '';
        document.getElementById('edit_task_deskripsi').value = data.deskripsi || '';
        if (data.deadline && data.deadline.length >= 16) {
            document.getElementById('edit_task_deadline').value = data.deadline.substring(0, 16).replace(' ', 'T');
        } else {
            document.getElementById('edit_task_deadline').value = '';
        }
        document.getElementById('edit_task_tempat').value = data.tempat_pengumpulan || '';
        document.getElementById('edit_task_status').value = data.status || 'belum';
        openModal('editTaskModal');
    } catch (e) {
        console.error('Gagal membuka modal edit tugas organisasi', e);
    }
}

function openEditOrgMaterialModal(btn) {
    try {
        const m = JSON.parse(btn.getAttribute('data-mat'));
        document.getElementById('edit_mat_id').value = m.id;
        document.getElementById('edit_mat_judul').value = m.judul || '';
        document.getElementById('edit_mat_tipe').value = m.tipe || 'notulensi';
        document.getElementById('edit_mat_tanggal').value = m.tanggal || '';
        document.getElementById('edit_mat_konten').value = m.konten || '';
        document.getElementById('edit_mat_file_url').value = m.file_url || '';
        openModal('editOrgMaterialModal');
    } catch (e) {
        console.error('Gagal membuka modal edit notulensi', e);
    }
}

function openViewOrgMaterialModal(btn) {
    try {
        const m = JSON.parse(btn.getAttribute('data-mat'));
        document.getElementById('view_mat_judul').textContent = m.judul || 'Dokumen';
        document.getElementById('view_mat_badge').textContent = (m.tipe || 'Dokumen').toUpperCase();
        document.getElementById('view_mat_date').textContent = 'Tanggal: ' + (m.tanggal || '-');
        document.getElementById('view_mat_konten').textContent = m.konten || 'Tidak ada catatan tertulis.';
        
        const linkBox = document.getElementById('view_mat_link_box');
        const linkBtn = document.getElementById('view_mat_link_btn');
        if (m.file_url && m.file_url.trim() !== '') {
            linkBtn.href = m.file_url;
            linkBox.style.display = 'block';
        } else {
            linkBox.style.display = 'none';
        }
        openModal('viewOrgMaterialModal');
    } catch (e) {
        console.error('Gagal membuka modal baca notulensi', e);
    }
}
</script>

<?php require_once __DIR__ . '/../includes/footer.php'; ?>
