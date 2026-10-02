<?php
$pageTitle = 'Jadwal Mandiri & To-Do List';
require_once __DIR__ . '/../config.php';
requireLogin();

$userId = $_SESSION['user_id'];

// Tab aktif: 'todo' atau 'rutin'
$activeTab = $_GET['tab'] ?? 'todo';
if (!in_array($activeTab, ['todo', 'rutin'])) {
    $activeTab = 'todo';
}

if (isset($_GET['delete'])) {
    $id = (int)$_GET['delete'];
    $conn->query("DELETE FROM schedules WHERE id = $id AND user_id = $userId");
    flash('success', 'Jadwal kegiatan berhasil dihapus.');
    redirect('/jadwal/?tab=rutin');
}

// Indonesian Date & Day Mappings
$hariMap = [
    'sunday' => 'minggu', 'monday' => 'senin', 'tuesday' => 'selasa', 
    'wednesday' => 'rabu', 'thursday' => 'kamis', 'friday' => 'jumat', 'saturday' => 'sabtu'
];
$hariMapIdToName = [
    'senin' => 'Senin', 'selasa' => 'Selasa', 'rabu' => 'Rabu',
    'kamis' => 'Kamis', 'jumat' => 'Jumat', 'sabtu' => 'Sabtu', 'minggu' => 'Minggu'
];
$bulanIndo = [
    1 => 'Januari', 2 => 'Februari', 3 => 'Maret', 4 => 'April', 5 => 'Mei', 6 => 'Juni',
    7 => 'Juli', 8 => 'Agustus', 9 => 'September', 10 => 'Oktober', 11 => 'November', 12 => 'Desember'
];

// Resolusi Tanggal yang Dipilih
$selectedDate = isset($_GET['date']) && preg_match('/^\d{4}-\d{2}-\d{2}$/', $_GET['date']) 
    ? $_GET['date'] 
    : date('Y-m-d');

$selectedTs = strtotime($selectedDate);
$selectedEngDay = strtolower(date('l', $selectedTs));
$selectedDayIndo = $hariMap[$selectedEngDay] ?? 'senin';
$selectedDayName = $hariMapIdToName[$selectedDayIndo] ?? ucfirst($selectedDayIndo);
$selectedDayNum = date('j', $selectedTs);
$selectedMonthNum = (int)date('n', $selectedTs);
$selectedYear = date('Y', $selectedTs);
$formattedFullDate = $selectedDayName . ', ' . $selectedDayNum . ' ' . $bulanIndo[$selectedMonthNum] . ' ' . $selectedYear;

$isToday = ($selectedDate === date('Y-m-d'));
$prevDate = date('Y-m-d', strtotime($selectedDate . ' -1 day'));
$nextDate = date('Y-m-d', strtotime($selectedDate . ' +1 day'));

// Hitung 7 Hari dalam Minggu yang Sedang Dipilih (Senin s/d Minggu)
$dayOfWeekNum = (int)date('N', $selectedTs); // 1 = Senin, 7 = Minggu
$mondayTs = strtotime('-' . ($dayOfWeekNum - 1) . ' days', $selectedTs);

$weekDays = [];
$shortDaysIndo = [1 => 'Sen', 2 => 'Sel', 3 => 'Rab', 4 => 'Kam', 5 => 'Jum', 6 => 'Sab', 7 => 'Min'];
for ($i = 0; $i < 7; $i++) {
    $curTs = strtotime("+$i days", $mondayTs);
    $dStr = date('Y-m-d', $curTs);
    $weekDays[] = [
        'date' => $dStr,
        'dayName' => $shortDaysIndo[$i + 1],
        'dayNum' => date('j', $curTs),
        'monthName' => $bulanIndo[(int)date('n', $curTs)],
        'isToday' => ($dStr === date('Y-m-d')),
        'isSelected' => ($dStr === $selectedDate),
    ];
}

$startOfWeek = $weekDays[0]['date'];
$endOfWeek = $weekDays[6]['date'];
$prevWeekDate = date('Y-m-d', strtotime($selectedDate . ' -7 days'));
$nextWeekDate = date('Y-m-d', strtotime($selectedDate . ' +7 days'));

$startDayNum = date('j', strtotime($startOfWeek));
$startMonthIndo = substr($bulanIndo[(int)date('n', strtotime($startOfWeek))], 0, 3);
$endDayNum = date('j', strtotime($endOfWeek));
$endMonthIndo = substr($bulanIndo[(int)date('n', strtotime($endOfWeek))], 0, 3);
$endYearNum = date('Y', strtotime($endOfWeek));
$formattedWeekRange = ($startMonthIndo === $endMonthIndo)
    ? "$startDayNum – $endDayNum $endMonthIndo $endYearNum"
    : "$startDayNum $startMonthIndo – $endDayNum $endMonthIndo $endYearNum";

// Query Jumlah To-Do dalam 1 Minggu Ini untuk Penanda Kalender Strip
$weekCountsRes = $conn->query("
    SELECT tanggal, COUNT(*) as total, SUM(is_completed) as completed
    FROM schedule_todos
    WHERE user_id = $userId AND tanggal BETWEEN '$startOfWeek' AND '$endOfWeek'
    GROUP BY tanggal
");
$weekCounts = [];
if ($weekCountsRes) {
    while ($row = $weekCountsRes->fetch_assoc()) {
        $weekCounts[$row['tanggal']] = $row;
    }
}

// Data Tab: Jumlah Pending Hari Ini & Total Rutinitas
$todayPendingRes = $conn->query("SELECT COUNT(*) as c FROM schedule_todos WHERE user_id = $userId AND tanggal = CURDATE() AND is_completed = 0");
$todayPendingCount = $todayPendingRes ? (int)$todayPendingRes->fetch_assoc()['c'] : 0;

$totalRoutinesRes = $conn->query("SELECT COUNT(*) as c FROM schedules WHERE user_id = $userId");
$totalRoutinesCount = $totalRoutinesRes ? (int)$totalRoutinesRes->fetch_assoc()['c'] : 0;

// Query To-Do List Pada Tanggal Terpilih
$todos = $conn->query("
    SELECT * FROM schedule_todos 
    WHERE user_id = $userId AND tanggal = '$selectedDate' 
    ORDER BY is_completed ASC, CASE WHEN jam IS NULL THEN 1 ELSE 0 END, jam ASC, id DESC
")->fetch_all(MYSQLI_ASSOC);

$totalTodos = count($todos);
$completedTodos = 0;
foreach ($todos as $t) {
    if ($t['is_completed']) $completedTodos++;
}
$pendingTodos = $totalTodos - $completedTodos;
$percentCompleted = $totalTodos > 0 ? round(($completedTodos / $totalTodos) * 100) : 0;

// Query Jadwal Rutin yang Bertepatan dengan Hari Ini
$dayRoutines = $conn->query("
    SELECT * FROM schedules 
    WHERE user_id = $userId AND hari = '$selectedDayIndo' 
    ORDER BY jam_mulai ASC
")->fetch_all(MYSQLI_ASSOC);

// Query Seluruh Jadwal Rutin (untuk Tab Rutinitas Mingguan)
$schedules = $conn->query("
    SELECT * FROM schedules 
    WHERE user_id = $userId 
    ORDER BY FIELD(hari, 'senin','selasa','rabu','kamis','jumat','sabtu','minggu'), jam_mulai ASC
")->fetch_all(MYSQLI_ASSOC);

$hariOrder = ['senin', 'selasa', 'rabu', 'kamis', 'jumat', 'sabtu', 'minggu'];
$grouped = [];
foreach ($schedules as $s) {
    $grouped[$s['hari']][] = $s;
}

require_once __DIR__ . '/../includes/header.php';
?>

<div class="page-header">
    <div>
        <h1>Jadwal Mandiri & To-Do List</h1>
        <p>Atur checklist to-do harian berdasarkan tanggal tertentu, serta kelola rutinitas kegiatan mingguan Anda.</p>
    </div>
    <div class="header-actions">
        <?php if ($activeTab === 'todo'): ?>
            <button class="btn btn-primary" onclick="openModal('addTodoModal')">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                Tambah To-Do
            </button>
        <?php else: ?>
            <button class="btn btn-primary" onclick="openModal('addScheduleModal')">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                Tambah Jadwal Rutin
            </button>
        <?php endif; ?>
    </div>
</div>

<!-- Tab Navigasi Fitur -->
<div class="detail-tabs" style="margin-bottom: 1.75rem;">
    <a href="?tab=todo&date=<?= $selectedDate ?>" class="detail-tab <?= $activeTab === 'todo' ? 'active' : '' ?>">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/></svg>
        To-Do List Harian
        <?php if ($todayPendingCount > 0): ?>
            <span class="detail-tab-count"><?= $todayPendingCount ?></span>
        <?php endif; ?>
    </a>
    <a href="?tab=rutin" class="detail-tab <?= $activeTab === 'rutin' ? 'active' : '' ?>">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
        Rutinitas Mingguan
        <span class="detail-tab-count"><?= $totalRoutinesCount ?></span>
    </a>
</div>

<?php if ($activeTab === 'todo'): ?>
    <!-- UNIFIED HERO CARD (APPLE/NOTION STYLE DATE WIDGET, WEEK GRID & PROGRESS) -->
    <div class="todo-hero-card">
        <!-- Top Section: Date Info & Quick Navigation -->
        <div class="todo-hero-top">
            <div class="todo-hero-date-info">
                <!-- Mini Calendar Badge -->
                <div class="todo-cal-badge" title="<?= $formattedFullDate ?>">
                    <span class="todo-cal-badge-month"><?= substr($bulanIndo[$selectedMonthNum], 0, 3) ?></span>
                    <span class="todo-cal-badge-day"><?= $selectedDayNum ?></span>
                </div>
                <div>
                    <div class="todo-hero-title-row">
                        <h2 class="todo-hero-heading"><?= $formattedFullDate ?></h2>
                        <?php if ($isToday): ?>
                            <span class="badge badge-blue">Hari Ini</span>
                        <?php endif; ?>
                    </div>
                    <div class="todo-hero-meta">
                        <span id="todoStatsSummary">
                            <strong><?= $completedTodos ?></strong> dari <strong><?= $totalTodos ?></strong> to-do selesai
                        </span>
                        <span>&bull;</span>
                        <span id="todoStatsPercentBadge" style="font-weight: 700; color: var(--accent);"><?= $percentCompleted ?>%</span>
                    </div>
                </div>
            </div>

            <!-- Controls (Nav buttons & Date picker) -->
            <div class="todo-hero-controls">
                <div class="todo-nav-btn-group">
                    <a href="?tab=todo&date=<?= $prevDate ?>" class="btn" title="Hari Sebelumnya (<?= date('d/m', strtotime($prevDate)) ?>)">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
                        <span>Kemarin</span>
                    </a>
                    <a href="?tab=todo&date=<?= date('Y-m-d') ?>" class="btn <?= $isToday ? 'active' : '' ?>" title="Hari Ini">
                        Hari Ini
                    </a>
                    <a href="?tab=todo&date=<?= $nextDate ?>" class="btn" title="Hari Berikutnya (<?= date('d/m', strtotime($nextDate)) ?>)">
                        <span>Besok</span>
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="9 18 15 12 9 6"/></svg>
                    </a>
                </div>
                <div class="todo-custom-date">
                    <input type="date" value="<?= $selectedDate ?>" class="form-control" onchange="window.location.href='<?= BASE_URL ?>/jadwal/?tab=todo&date='+this.value" title="Pilih Tanggal Spesifik">
                </div>
            </div>
        </div>

        <!-- Middle Section: 7-Day Week Grid with Header Nav -->
        <div class="todo-week-section">
            <div class="todo-week-header">
                <div class="todo-week-title">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
                    <span>Minggu: <?= $formattedWeekRange ?></span>
                </div>
                <div class="todo-week-nav">
                    <a href="?tab=todo&date=<?= $prevWeekDate ?>" class="btn-week-arrow" title="1 Minggu Sebelumnya">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
                        <span class="week-arrow-text">Minggu Lalu</span>
                    </a>
                    <a href="?tab=todo&date=<?= $nextWeekDate ?>" class="btn-week-arrow" title="1 Minggu Berikutnya">
                        <span class="week-arrow-text">Minggu Depan</span>
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="9 18 15 12 9 6"/></svg>
                    </a>
                </div>
            </div>

            <div class="todo-week-grid" id="todoWeekGrid">
                <?php foreach ($weekDays as $w): ?>
                    <?php
                    $wDate = $w['date'];
                    $hasData = isset($weekCounts[$wDate]);
                    $cTotal = $hasData ? (int)$weekCounts[$wDate]['total'] : 0;
                    $cDone = $hasData ? (int)$weekCounts[$wDate]['completed'] : 0;
                    $isAllDone = ($cTotal > 0 && $cDone === $cTotal);
                    ?>
                    <a href="?tab=todo&date=<?= $wDate ?>" class="todo-day-pill <?= $w['isSelected'] ? 'active' : '' ?> <?= $w['isToday'] ? 'is-today' : '' ?>">
                        <span class="todo-pill-day"><?= $w['dayName'] ?></span>
                        <span class="todo-pill-num"><?= $w['dayNum'] ?></span>
                        <?php if ($w['isToday']): ?>
                            <span class="todo-pill-today-tag">Hari ini</span>
                        <?php elseif ($cTotal > 0): ?>
                            <div class="<?= $isAllDone ? 'todo-pill-dot-done' : 'todo-pill-dot' ?>" title="<?= $cDone ?>/<?= $cTotal ?> selesai"></div>
                        <?php else: ?>
                            <div style="height: 5px; margin-top: 2px;"></div>
                        <?php endif; ?>
                    </a>
                <?php endforeach; ?>
            </div>
        </div>

        <!-- Bottom Section: Slim Progress Bar -->
        <div class="todo-hero-progress">
            <div class="todo-progress-track">
                <div id="todoProgressBar" class="todo-progress-fill" style="width: <?= $percentCompleted ?>%;"></div>
            </div>
            <div id="todoCheerAlert" style="display: <?= ($totalTodos > 0 && $completedTodos === $totalTodos) ? 'flex' : 'none' ?>; margin-top: 0.5rem; font-size: 0.82rem; font-weight: 600; color: var(--success); align-items: center; gap: 0.4rem;">
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>
                Luar biasa! Seluruh to-do pada hari ini sudah berhasil Anda selesaikan!
            </div>
        </div>
    </div>

    <!-- Quick Add Form (Task Composer Cepat & Responsif) -->
    <div class="todo-quick-card">
        <form method="POST" action="<?= BASE_URL ?>/proses" class="todo-quick-form" id="quickTodoForm">
            <input type="hidden" name="action" value="add_todo">
            <input type="hidden" name="tanggal" value="<?= $selectedDate ?>">
            
            <div class="todo-quick-top-row">
                <span class="todo-quick-icon">
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><circle cx="12" cy="12" r="9"/><line x1="12" y1="8" x2="12" y2="16"/><line x1="8" y1="12" x2="16" y2="12"/></svg>
                </span>
                <input type="text" name="judul" class="todo-quick-input" placeholder="Tulis to-do baru hari ini... (tekan Enter untuk simpan)" required autocomplete="off">
                <button type="submit" class="btn btn-primary todo-quick-submit-btn" title="Simpan To-Do">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                    <span>Tambah</span>
                </button>
            </div>

            <div class="todo-quick-bottom-row">
                <div class="todo-quick-chips">
                    <div class="todo-chip-item">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
                        <input type="time" name="jam" class="todo-chip-input" title="Jam kegiatan (opsional)">
                    </div>
                    <div class="todo-chip-item">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>
                        <select name="prioritas" class="todo-chip-select" title="Prioritas">
                            <option value="sedang">Sedang</option>
                            <option value="tinggi">Tinggi</option>
                            <option value="rendah">Rendah</option>
                        </select>
                    </div>
                </div>
                <button type="button" class="btn-quick-detail" onclick="openModal('addTodoModal')" title="Tambah dengan rincian lengkap">
                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                    <span>Catatan Lengkap</span>
                </button>
            </div>
        </form>
    </div>

    <!-- Filter & Pencarian To-Do -->
    <div class="todo-filter-bar">
        <div class="todo-filter-pills">
            <button type="button" class="todo-filter-btn active" onclick="filterTodos('all', this)">
                Semua <span class="todo-filter-count" id="countFilterAll">(<?= $totalTodos ?>)</span>
            </button>
            <button type="button" class="todo-filter-btn" onclick="filterTodos('pending', this)">
                Belum Selesai <span class="todo-filter-count" id="countFilterPending">(<?= $pendingTodos ?>)</span>
            </button>
            <button type="button" class="todo-filter-btn" onclick="filterTodos('completed', this)">
                Selesai <span class="todo-filter-count" id="countFilterDone">(<?= $completedTodos ?>)</span>
            </button>
        </div>

        <?php if (!empty($todos)): ?>
            <div class="search-box todo-search-box">
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                <input type="text" class="search-input" placeholder="Cari to-do hari ini..." data-search-target=".todo-item" data-search-empty="searchTodoEmpty">
            </div>
        <?php endif; ?>
    </div>

    <div id="searchTodoEmpty" style="display: none; text-align: center; padding: 2.5rem 1rem; color: var(--text-muted);">
        Tidak ada to-do yang sesuai dengan kata kunci pencarian.
    </div>

    <!-- List Item To-Do -->
    <?php if (empty($todos)): ?>
        <div class="empty-state" style="padding: 2.5rem 1.5rem;">
            <div class="empty-icon">
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/></svg>
            </div>
            <h3>Belum Ada To-Do untuk Hari Ini</h3>
            <p>Rencanakan agenda belajar mandiri, tugas, atau hal penting yang ingin Anda selesaikan di hari <?= $selectedDayName ?>, <?= $selectedDayNum ?> <?= $bulanIndo[$selectedMonthNum] ?> <?= $selectedYear ?>.</p>
            <button class="btn btn-primary" onclick="openModal('addTodoModal')">
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                Buat To-Do Sekarang
            </button>
        </div>
    <?php else: ?>
        <div id="todoListContainer">
            <?php foreach ($todos as $todo): ?>
                <?php
                $isDone = (bool)$todo['is_completed'];
                $prio = $todo['prioritas'] ?: 'sedang';
                $jamFormatted = $todo['jam'] ? substr($todo['jam'], 0, 5) . ' WIB' : '';
                ?>
                <div class="todo-item <?= $isDone ? 'todo-done' : '' ?> prio-<?= $prio ?>" data-id="<?= $todo['id'] ?>" data-status="<?= $isDone ? 'completed' : 'pending' ?>">
                    <!-- Checkbox Bulat Interaktif -->
                    <button type="button" class="todo-check-btn" onclick="toggleTodoStatus(<?= $todo['id'] ?>, this)" title="<?= $isDone ? 'Tandai belum selesai' : 'Tandai selesai' ?>" aria-checked="<?= $isDone ? 'true' : 'false' ?>">
                        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>
                    </button>

                    <!-- Konten To-Do -->
                    <div class="todo-item-body">
                        <div class="todo-item-title"><?= htmlspecialchars($todo['judul']) ?></div>
                        <?php if (!empty($todo['keterangan'])): ?>
                            <div class="todo-item-desc"><?= nl2br(htmlspecialchars($todo['keterangan'])) ?></div>
                        <?php endif; ?>
                        
                        <div class="todo-item-meta">
                            <span class="todo-priority-badge todo-priority-<?= $prio ?>">
                                <?= ucfirst($prio) ?>
                            </span>
                            <?php if ($jamFormatted): ?>
                                <span class="todo-time-badge">
                                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
                                    <?= $jamFormatted ?>
                                </span>
                            <?php endif; ?>
                        </div>
                    </div>

                    <!-- Tombol Aksi -->
                    <div class="todo-item-actions">
                        <button type="button" class="todo-action-icon-btn" data-todo="<?= htmlspecialchars(json_encode($todo), ENT_QUOTES, 'UTF-8') ?>" onclick="openEditTodoModal(this)" title="Edit To-Do" aria-label="Edit">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                        </button>
                        <a href="<?= BASE_URL ?>/proses?action=delete_todo&id=<?= $todo['id'] ?>&date=<?= $selectedDate ?>" class="todo-action-icon-btn delete-btn" data-confirm="Hapus to-do &quot;<?= htmlspecialchars(addslashes($todo['judul']), ENT_QUOTES) ?>&quot;?" title="Hapus To-Do" aria-label="Hapus">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                        </a>
                    </div>
                </div>
            <?php endforeach; ?>
        </div>
    <?php endif; ?>

    <!-- Integrasi dengan Rutinitas Mingguan di Hari yang Sama -->
    <?php if (!empty($dayRoutines)): ?>
        <div class="todo-routine-box">
            <div class="todo-routine-header">
                <div style="display: flex; align-items: center; gap: 0.5rem;">
                    <div style="width: 8px; height: 8px; border-radius: 50%; background: var(--accent);"></div>
                    <span style="font-size: 0.92rem; font-weight: 700; color: var(--text-primary);">
                        Jadwal Rutin di Hari <?= $selectedDayName ?>
                    </span>
                    <span class="badge badge-gray" style="font-size: 0.72rem;"><?= count($dayRoutines) ?> rutinitas</span>
                </div>
                <a href="?tab=rutin" class="btn btn-ghost btn-sm" style="font-size: 0.78rem;">
                    Kelola Rutinitas &rarr;
                </a>
            </div>
            <p style="font-size: 0.82rem; color: var(--text-secondary); margin-bottom: 0.75rem;">
                Kegiatan rutin mingguan di hari <?= $selectedDayName ?> bisa langsung Anda jadikan To-Do untuk tanggal ini:
            </p>
            <div class="todo-routine-list">
                <?php foreach ($dayRoutines as $r): ?>
                    <div class="todo-routine-item-row">
                        <div style="display: flex; align-items: center; gap: 0.5rem; min-width: 0; flex-wrap: wrap; flex: 1;">
                            <div style="width: 8px; height: 8px; border-radius: 2px; background: <?= htmlspecialchars($r['warna'] ?: '#6366f1') ?>; flex-shrink: 0;"></div>
                            <span style="font-size: 0.88rem; font-weight: 600; color: var(--text-primary); word-break: break-word;"><?= htmlspecialchars($r['judul']) ?></span>
                            <span style="font-size: 0.78rem; color: var(--text-muted); white-space: nowrap;">&bull; <?= substr($r['jam_mulai'], 0, 5) ?> - <?= substr($r['jam_selesai'], 0, 5) ?> WIB</span>
                            <?php if ($r['tempat']): ?>
                                <span style="font-size: 0.78rem; color: var(--text-muted); word-break: break-word;">(<?= htmlspecialchars($r['tempat']) ?>)</span>
                            <?php endif; ?>
                        </div>
                        <form method="POST" action="<?= BASE_URL ?>/proses" style="margin: 0;">
                            <input type="hidden" name="action" value="copy_routine_to_todo">
                            <input type="hidden" name="schedule_id" value="<?= $r['id'] ?>">
                            <input type="hidden" name="tanggal" value="<?= $selectedDate ?>">
                            <button type="submit" class="btn btn-secondary btn-sm" style="font-size: 0.75rem; padding: 0.3rem 0.65rem;">
                                + Jadikan To-Do
                            </button>
                        </form>
                    </div>
                <?php endforeach; ?>
            </div>
        </div>
    <?php endif; ?>

<?php else: ?>
    <!-- TAB 2: RUTINITAS MINGGUAN (JADWAL TETAP SENIN - MINGGU) -->

    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 1.5rem; flex-wrap: wrap; gap: 0.75rem;">
        <div>
            <h2 style="font-size: 1.15rem; font-weight: 700; color: var(--text-primary); margin: 0;">Rutinitas Jadwal Mingguan</h2>
            <p style="font-size: 0.84rem; color: var(--text-secondary); margin-top: 0.2rem;">Jadwal belajar mandiri, olahraga, atau kegiatan rutin per hari.</p>
        </div>
        <?php if (!empty($schedules)): ?>
            <div class="search-box">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                <input type="text" class="search-input" placeholder="Cari kegiatan mandiri..." data-search-target=".data-card" data-search-empty="searchScheduleEmpty">
            </div>
        <?php endif; ?>
    </div>

    <?php if (empty($schedules)): ?>
        <div class="empty-state">
            <div class="empty-icon">
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
            </div>
            <h3>Belum Ada Jadwal Mandiri</h3>
            <p>Buat jadwal kegiatan pribadi seperti jam belajar mandiri, diskusi kelompok, olahraga, atau kegiatan rutin lainnya.</p>
            <button class="btn btn-primary" onclick="openModal('addScheduleModal')">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                Buat Jadwal Pertama
            </button>
        </div>
    <?php else: ?>
        <div id="searchScheduleEmpty" style="display: none; text-align: center; padding: 3rem 1rem; color: var(--text-muted);">
            Tidak ada jadwal yang sesuai dengan kata kunci pencarian.
        </div>
        <?php foreach ($hariOrder as $hari): ?>
            <?php if (!empty($grouped[$hari])): ?>
                <div style="margin-bottom: 2.25rem;">
                    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 1rem;">
                        <div style="display: flex; align-items: center; gap: 0.5rem;">
                            <div style="width: 8px; height: 8px; border-radius: 50%; background: var(--success);"></div>
                            <h2 style="font-size: 1.05rem; font-weight: 700; color: var(--text-primary); text-transform: uppercase; letter-spacing: 0.04em;">
                                <?= ucfirst($hari) ?>
                            </h2>
                            <span class="badge badge-gray" style="font-size: 0.72rem;"><?= count($grouped[$hari]) ?> aktivitas</span>
                        </div>
                    </div>
                    <div class="data-grid">
                        <?php foreach ($grouped[$hari] as $s): ?>
                            <?php
                            $color = htmlspecialchars($s['warna'] ?: '#6366f1');
                            ?>
                            <div class="data-card" style="border-left: 3.5px solid <?= $color ?>;">
                                <div class="data-card-header">
                                    <div style="display: flex; align-items: center; gap: 0.5rem;">
                                        <div style="width: 10px; height: 10px; border-radius: 3px; background: <?= $color ?>;"></div>
                                        <span class="badge" style="background: <?= $color ?>18; color: <?= $color ?>; border: 1px solid <?= $color ?>30;">
                                            <?= ucfirst($s['tipe']) ?>
                                        </span>
                                    </div>
                                    <div style="display: flex; gap: 0.25rem;">
                                        <button class="btn btn-ghost btn-sm" data-schedule="<?= htmlspecialchars(json_encode($s), ENT_QUOTES, 'UTF-8') ?>" onclick="openEditScheduleModal(this)" title="Edit Jadwal">
                                            Edit
                                        </button>
                                        <a href="?delete=<?= $s['id'] ?>" class="btn btn-danger-ghost btn-sm" data-confirm="Hapus jadwal mandiri &quot;<?= htmlspecialchars(addslashes($s['judul']), ENT_QUOTES) ?>&quot;?" title="Hapus Jadwal">
                                            Hapus
                                        </a>
                                    </div>
                                </div>
                                <h3><?= htmlspecialchars($s['judul']) ?></h3>
                                <p><?= htmlspecialchars($s['deskripsi'] ?: 'Tidak ada catatan.') ?></p>
                                <div class="data-card-meta">
                                    <span>
                                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
                                        <?= substr($s['jam_mulai'], 0, 5) ?> - <?= substr($s['jam_selesai'], 0, 5) ?> WIB
                                    </span>
                                    <?php if ($s['tempat']): ?>
                                        <span>
                                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>
                                            <?= htmlspecialchars($s['tempat']) ?>
                                        </span>
                                    <?php endif; ?>
                                </div>
                            </div>
                        <?php endforeach; ?>
                    </div>
                </div>
            <?php endif; ?>
        <?php endforeach; ?>
    <?php endif; ?>

<?php endif; ?>

<!-- ==========================================================================
     MODALS
     ========================================================================== -->

<!-- 1. Modal Tambah To-Do -->
<div class="modal-overlay" id="addTodoModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah To-Do Harian</h2>
            <button class="modal-close" onclick="closeModal('addTodoModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="add_todo">
                <div class="form-group">
                    <label for="todo_tanggal">Tanggal Kegiatan</label>
                    <input type="date" id="todo_tanggal" name="tanggal" class="form-control" value="<?= $selectedDate ?>" required>
                    <small style="color: var(--text-muted); font-size: 0.78rem;">To-Do ini hanya akan aktif dan tampil pada tanggal tersebut.</small>
                </div>
                <div class="form-group">
                    <label for="todo_judul">Judul To-Do</label>
                    <input type="text" id="todo_judul" name="judul" class="form-control" placeholder="Contoh: Baca buku referensi bab 3, Selesaikan resume" required>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="todo_jam">Jam / Waktu (Opsional)</label>
                        <input type="time" id="todo_jam" name="jam" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="todo_prioritas">Tingkat Prioritas</label>
                        <select id="todo_prioritas" name="prioritas" class="form-control">
                            <option value="rendah">Rendah (Santai)</option>
                            <option value="sedang" selected>Sedang (Biasa)</option>
                            <option value="tinggi">Tinggi (Penting)</option>
                        </select>
                    </div>
                </div>
                <div class="form-group">
                    <label for="todo_keterangan">Catatan Tambahan (Opsional)</label>
                    <textarea id="todo_keterangan" name="keterangan" class="form-control" placeholder="Rincian langkah, link referensi, catatan pribadi..."></textarea>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addTodoModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan To-Do</button>
            </div>
        </form>
    </div>
</div>

<!-- 2. Modal Edit To-Do -->
<div class="modal-overlay" id="editTodoModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit To-Do Harian</h2>
            <button class="modal-close" onclick="closeModal('editTodoModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="edit_todo">
                <input type="hidden" name="id" id="edit_todo_id">
                <div class="form-group">
                    <label for="edit_todo_tanggal">Tanggal Kegiatan</label>
                    <input type="date" id="edit_todo_tanggal" name="tanggal" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="edit_todo_judul">Judul To-Do</label>
                    <input type="text" id="edit_todo_judul" name="judul" class="form-control" required>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_todo_jam">Jam / Waktu (Opsional)</label>
                        <input type="time" id="edit_todo_jam" name="jam" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="edit_todo_prioritas">Tingkat Prioritas</label>
                        <select id="edit_todo_prioritas" name="prioritas" class="form-control">
                            <option value="rendah">Rendah (Santai)</option>
                            <option value="sedang">Sedang (Biasa)</option>
                            <option value="tinggi">Tinggi (Penting)</option>
                        </select>
                    </div>
                </div>
                <div class="form-group">
                    <label for="edit_todo_keterangan">Catatan Tambahan (Opsional)</label>
                    <textarea id="edit_todo_keterangan" name="keterangan" class="form-control"></textarea>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editTodoModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<!-- 3. Modal Tambah Jadwal Rutin -->
<div class="modal-overlay" id="addScheduleModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Tambah Jadwal Rutin Mingguan</h2>
            <button class="modal-close" onclick="closeModal('addScheduleModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="add_schedule">
                <div class="form-group">
                    <label for="judul">Nama Kegiatan / Agenda</label>
                    <input type="text" id="judul" name="judul" class="form-control" placeholder="Contoh: Belajar Pemrograman Web Lanjutan" required>
                </div>
                <div class="form-group">
                    <label for="deskripsi">Deskripsi Singkat</label>
                    <textarea id="deskripsi" name="deskripsi" class="form-control" placeholder="Target belajar, modul yang dipelajari, dsb..."></textarea>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="hari">Hari Kegiatan</label>
                        <select id="hari" name="hari" class="form-control" required>
                            <option value="senin" <?= $selectedDayIndo === 'senin' ? 'selected' : '' ?>>Senin</option>
                            <option value="selasa" <?= $selectedDayIndo === 'selasa' ? 'selected' : '' ?>>Selasa</option>
                            <option value="rabu" <?= $selectedDayIndo === 'rabu' ? 'selected' : '' ?>>Rabu</option>
                            <option value="kamis" <?= $selectedDayIndo === 'kamis' ? 'selected' : '' ?>>Kamis</option>
                            <option value="jumat" <?= $selectedDayIndo === 'jumat' ? 'selected' : '' ?>>Jumat</option>
                            <option value="sabtu" <?= $selectedDayIndo === 'sabtu' ? 'selected' : '' ?>>Sabtu</option>
                            <option value="minggu" <?= $selectedDayIndo === 'minggu' ? 'selected' : '' ?>>Minggu</option>
                        </select>
                    </div>
                    <div class="form-group">
                        <label for="tipe">Jenis Kegiatan</label>
                        <select id="tipe" name="tipe" class="form-control">
                            <option value="mandiri">Belajar Mandiri</option>
                            <option value="kegiatan">Kegiatan / Hobi</option>
                            <option value="lainnya">Lainnya</option>
                        </select>
                    </div>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="jam_mulai">Jam Mulai</label>
                        <input type="time" id="jam_mulai" name="jam_mulai" class="form-control" required value="08:00">
                    </div>
                    <div class="form-group">
                        <label for="jam_selesai">Jam Selesai</label>
                        <input type="time" id="jam_selesai" name="jam_selesai" class="form-control" required value="09:00">
                    </div>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="tempat">Lokasi / Tempat</label>
                        <input type="text" id="tempat" name="tempat" class="form-control" placeholder="Contoh: Perpustakaan Pusat, Kamar">
                    </div>
                    <div class="form-group">
                        <label for="warna">Warna Penanda</label>
                        <input type="color" id="warna" name="warna" class="form-control" value="#6366f1" style="height: 42px; padding: 4px; cursor: pointer;">
                    </div>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('addScheduleModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Jadwal</button>
            </div>
        </form>
    </div>
</div>

<!-- 4. Modal Edit Jadwal Rutin -->
<div class="modal-overlay" id="editScheduleModal">
    <div class="modal">
        <div class="modal-header">
            <h2>Edit Jadwal Rutin Mingguan</h2>
            <button class="modal-close" onclick="closeModal('editScheduleModal')">&times;</button>
        </div>
        <form method="POST" action="<?= BASE_URL ?>/proses">
            <div class="modal-body">
                <input type="hidden" name="action" value="edit_schedule">
                <input type="hidden" name="id" id="edit_schedule_id">
                <div class="form-group">
                    <label for="edit_schedule_judul">Nama Kegiatan / Agenda</label>
                    <input type="text" id="edit_schedule_judul" name="judul" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="edit_schedule_deskripsi">Deskripsi Singkat</label>
                    <textarea id="edit_schedule_deskripsi" name="deskripsi" class="form-control"></textarea>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_schedule_hari">Hari Kegiatan</label>
                        <select id="edit_schedule_hari" name="hari" class="form-control" required>
                            <option value="senin">Senin</option>
                            <option value="selasa">Selasa</option>
                            <option value="rabu">Rabu</option>
                            <option value="kamis">Kamis</option>
                            <option value="jumat">Jumat</option>
                            <option value="sabtu">Sabtu</option>
                            <option value="minggu">Minggu</option>
                        </select>
                    </div>
                    <div class="form-group">
                        <label for="edit_schedule_tipe">Jenis Kegiatan</label>
                        <select id="edit_schedule_tipe" name="tipe" class="form-control">
                            <option value="mandiri">Belajar Mandiri</option>
                            <option value="kegiatan">Kegiatan / Hobi</option>
                            <option value="lainnya">Lainnya</option>
                        </select>
                    </div>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_schedule_jam_mulai">Jam Mulai</label>
                        <input type="time" id="edit_schedule_jam_mulai" name="jam_mulai" class="form-control" required>
                    </div>
                    <div class="form-group">
                        <label for="edit_schedule_jam_selesai">Jam Selesai</label>
                        <input type="time" id="edit_schedule_jam_selesai" name="jam_selesai" class="form-control" required>
                    </div>
                </div>
                <div class="form-row">
                    <div class="form-group">
                        <label for="edit_schedule_tempat">Lokasi / Tempat</label>
                        <input type="text" id="edit_schedule_tempat" name="tempat" class="form-control">
                    </div>
                    <div class="form-group">
                        <label for="edit_schedule_warna">Warna Penanda</label>
                        <input type="color" id="edit_schedule_warna" name="warna" class="form-control" style="height: 42px; padding: 4px; cursor: pointer;">
                    </div>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" onclick="closeModal('editScheduleModal')">Batal</button>
                <button type="submit" class="btn btn-primary">Simpan Perubahan</button>
            </div>
        </form>
    </div>
</div>

<script>
// Toggle To-Do Status Secara Instan via AJAX
function toggleTodoStatus(id, btn) {
    if (!id) return;
    const item = btn.closest('.todo-item');
    if (!item) return;

    const isCurrentlyDone = item.classList.contains('todo-done');
    const newStatus = !isCurrentlyDone;

    // Optimistic UI Update
    item.classList.toggle('todo-done', newStatus);
    item.setAttribute('data-status', newStatus ? 'completed' : 'pending');
    btn.setAttribute('aria-checked', newStatus ? 'true' : 'false');
    btn.setAttribute('title', newStatus ? 'Tandai belum selesai' : 'Tandai selesai');

    // Update Progress Bar & Counters di UI
    updateTodoProgress();

    // Fetch ke backend
    fetch('<?= BASE_URL ?>/proses?action=toggle_todo&id=' + id + '&ajax=1', {
        headers: { 'X-Requested-With': 'XMLHttpRequest' }
    })
    .then(res => res.json())
    .catch(err => {
        console.error('Error toggling todo:', err);
    });
}

// Hitung ulang progress bar & angka counter
function updateTodoProgress() {
    const items = document.querySelectorAll('.todo-item');
    const total = items.length;
    let completed = 0;
    items.forEach(el => {
        if (el.classList.contains('todo-done')) completed++;
    });
    const pending = total - completed;
    const percent = total > 0 ? Math.round((completed / total) * 100) : 0;

    const bar = document.getElementById('todoProgressBar');
    if (bar) bar.style.width = percent + '%';

    const pBadge = document.getElementById('todoStatsPercentBadge') || document.getElementById('todoStatsPercent');
    if (pBadge) pBadge.textContent = percent + '%';

    const sSummary = document.getElementById('todoStatsSummary');
    if (sSummary) {
        sSummary.innerHTML = '<strong>' + completed + '</strong> dari <strong>' + total + '</strong> to-do selesai';
    } else {
        const sText = document.getElementById('todoStatsText');
        if (sText) sText.textContent = completed + ' dari ' + total + ' to-do selesai';
    }

    const fAll = document.getElementById('countFilterAll');
    if (fAll) fAll.textContent = '(' + total + ')';

    const fPending = document.getElementById('countFilterPending');
    if (fPending) fPending.textContent = '(' + pending + ')';

    const fDone = document.getElementById('countFilterDone');
    if (fDone) fDone.textContent = '(' + completed + ')';

    const cheer = document.getElementById('todoCheerAlert');
    if (cheer) {
        cheer.style.display = (total > 0 && completed === total) ? 'flex' : 'none';
    }
}

// Client-Side Filter: Semua / Belum / Selesai
function filterTodos(type, btn) {
    document.querySelectorAll('.todo-filter-btn').forEach(b => b.classList.remove('active'));
    if (btn) btn.classList.add('active');

    const items = document.querySelectorAll('.todo-item');
    items.forEach(item => {
        const isDone = item.classList.contains('todo-done');
        if (type === 'all') {
            item.style.display = '';
        } else if (type === 'pending') {
            item.style.display = isDone ? 'none' : '';
        } else if (type === 'completed') {
            item.style.display = isDone ? '' : 'none';
        }
    });
}

// Modal Edit To-Do
function openEditTodoModal(btn) {
    if (!btn) return;
    const raw = btn.getAttribute('data-todo');
    if (!raw) return;
    try {
        const t = JSON.parse(raw);
        document.getElementById('edit_todo_id').value = t.id || '';
        document.getElementById('edit_todo_tanggal').value = t.tanggal || '';
        document.getElementById('edit_todo_judul').value = t.judul || '';
        document.getElementById('edit_todo_jam').value = t.jam ? t.jam.substring(0, 5) : '';
        document.getElementById('edit_todo_prioritas').value = t.prioritas || 'sedang';
        document.getElementById('edit_todo_keterangan').value = t.keterangan || '';
        openModal('editTodoModal');
    } catch(e) {
        console.error('Error parsing todo:', e);
    }
}

// Auto center active pill pada layar mobile
document.addEventListener('DOMContentLoaded', function() {
    const activePill = document.querySelector('.todo-day-pill.active');
    if (activePill && window.innerWidth <= 768) {
        setTimeout(function() {
            activePill.scrollIntoView({ behavior: 'smooth', inline: 'center', block: 'nearest' });
        }, 150);
    }
});
</script>

<?php require_once __DIR__ . '/../includes/footer.php'; ?>
