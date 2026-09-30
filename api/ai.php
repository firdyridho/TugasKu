<?php
require_once __DIR__ . '/../config.php';

header('Content-Type: application/json; charset=utf-8');

// Ensure user is logged in
if (!isLoggedIn()) {
    http_response_code(401);
    echo json_encode([
        'success' => false,
        'error' => 'Sesi berakhir atau Anda belum login. Silakan login terlebih dahulu.'
    ]);
    exit;
}

// Only allow POST
if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
    http_response_code(405);
    echo json_encode([
        'success' => false,
        'error' => 'Metode permintaan tidak diizinkan.'
    ]);
    exit;
}

// Read JSON input
$rawInput = file_get_contents('php://input');
$inputData = json_decode($rawInput, true);

$userMessage = trim($inputData['message'] ?? '');
if ($userMessage === '') {
    http_response_code(400);
    echo json_encode([
        'success' => false,
        'error' => 'Pesan tidak boleh kosong.'
    ]);
    exit;
}

$history = $inputData['history'] ?? [];
if (!is_array($history)) {
    $history = [];
}

// ==========================================================================
// 1. FETCH LIVE DATABASE CONTEXT FOR LOGGED-IN USER
// ==========================================================================
$currentUser = getUser();
$userId = (int)($currentUser['id'] ?? 0);
$userName = $currentUser['nama'] ?? 'Mahasiswa';
$userNim = $currentUser['nim'] ?? '';
$userJurusan = $currentUser['jurusan'] ?? '';
$userAngkatan = $currentUser['angkatan'] ?? '';

// A. Active Course Tasks
$courseTasks = [];
if ($userId > 0) {
    $stmtCT = $conn->prepare("
        SELECT ct.id, ct.judul, ct.deskripsi, ct.deadline, ct.tempat_pengumpulan, ct.status, c.nama_mk, c.dosen
        FROM course_tasks ct
        JOIN courses c ON ct.course_id = c.id
        WHERE ct.user_id = ?
        ORDER BY CASE WHEN ct.status = 'belum' THEN 1 WHEN ct.status = 'progres' THEN 2 ELSE 3 END,
                 ct.deadline ASC
        LIMIT 20
    ");
    if ($stmtCT) {
        $stmtCT->bind_param('i', $userId);
        $stmtCT->execute();
        $resCT = $stmtCT->get_result();
        while ($row = $resCT->fetch_assoc()) {
            $courseTasks[] = $row;
        }
    }
}

// B. Active Organisation Tasks
$orgTasks = [];
if ($userId > 0) {
    $stmtOT = $conn->prepare("
        SELECT ot.id, ot.judul, ot.deskripsi, ot.deadline, ot.tempat_pengumpulan, ot.status, o.nama AS nama_org
        FROM org_tasks ot
        JOIN organisations o ON ot.org_id = o.id
        WHERE ot.user_id = ?
        ORDER BY CASE WHEN ot.status = 'belum' THEN 1 WHEN ot.status = 'progres' THEN 2 ELSE 3 END,
                 ot.deadline ASC
        LIMIT 20
    ");
    if ($stmtOT) {
        $stmtOT->bind_param('i', $userId);
        $stmtOT->execute();
        $resOT = $stmtOT->get_result();
        while ($row = $resOT->fetch_assoc()) {
            $orgTasks[] = $row;
        }
    }
}

// C. User Courses & Weekly Schedule
$courses = [];
if ($userId > 0) {
    $stmtC = $conn->prepare("
        SELECT id, nama_mk, dosen, hari, jam_mulai, jam_selesai, ruang, kelas
        FROM courses
        WHERE user_id = ?
        ORDER BY FIELD(hari, 'senin','selasa','rabu','kamis','jumat','sabtu','minggu'), jam_mulai ASC
    ");
    if ($stmtC) {
        $stmtC->bind_param('i', $userId);
        $stmtC->execute();
        $resC = $stmtC->get_result();
        while ($row = $resC->fetch_assoc()) {
            $courses[] = $row;
        }
    }
}

// D. User Organisations
$orgs = [];
if ($userId > 0) {
    $stmtO = $conn->prepare("SELECT id, nama, kategori, deskripsi FROM organisations WHERE user_id = ?");
    if ($stmtO) {
        $stmtO->bind_param('i', $userId);
        $stmtO->execute();
        $resO = $stmtO->get_result();
        while ($row = $resO->fetch_assoc()) {
            $orgs[] = $row;
        }
    }
}

// E. User Personal Routines / Schedules
$schedules = [];
if ($userId > 0) {
    $stmtS = $conn->prepare("
        SELECT id, judul, deskripsi, hari, jam_mulai, jam_selesai, tempat, tipe
        FROM schedules
        WHERE user_id = ?
        ORDER BY FIELD(hari, 'senin','selasa','rabu','kamis','jumat','sabtu','minggu'), jam_mulai ASC
    ");
    if ($stmtS) {
        $stmtS->bind_param('i', $userId);
        $stmtS->execute();
        $resS = $stmtS->get_result();
        while ($row = $resS->fetch_assoc()) {
            $schedules[] = $row;
        }
    }
}

// F. User Daily To-Do Lists
$todosList = [];
if ($userId > 0) {
    $stmtT = $conn->prepare("
        SELECT id, tanggal, judul, keterangan, jam, prioritas, is_completed
        FROM schedule_todos
        WHERE user_id = ? AND tanggal >= DATE_SUB(CURDATE(), INTERVAL 3 DAY)
        ORDER BY tanggal ASC, is_completed ASC, jam ASC
        LIMIT 30
    ");
    if ($stmtT) {
        $stmtT->bind_param('i', $userId);
        $stmtT->execute();
        $resT = $stmtT->get_result();
        while ($row = $resT->fetch_assoc()) {
            $todosList[] = $row;
        }
    }
}

// ==========================================================================
// 2. CONSTRUCT STRUCTURED CONTEXT FOR THE AI MODEL
// ==========================================================================
$dayNamesIndo = [
    'Sunday' => 'Minggu', 'Monday' => 'Senin', 'Tuesday' => 'Selasa',
    'Wednesday' => 'Rabu', 'Thursday' => 'Kamis', 'Friday' => 'Jumat', 'Saturday' => 'Sabtu'
];
$todayDay = strtolower($dayNamesIndo[date('l')] ?? date('l'));
$todayDate = date('Y-m-d');
$todayFormatted = ucfirst($todayDay) . ', ' . date('d F Y');

$tomorrowDay = strtolower($dayNamesIndo[date('l', strtotime('+1 day'))] ?? 'besok');
$tomorrowDate = date('Y-m-d', strtotime('+1 day'));
$tomorrowFormatted = ucfirst($tomorrowDay) . ', ' . date('d F Y', strtotime('+1 day'));

$dbSummary = "WAKTU SISTEM SAAT INI:\n"
    . "- HARI INI: {$todayFormatted} ({$todayDate})\n"
    . "- BESOK: {$tomorrowFormatted} ({$tomorrowDate})\n"
    . "- Jam Saat Ini: " . date('H:i') . " WIB\n\n";

$dbSummary .= "=== PROFIL MAHASISWA ===\n";
$dbSummary .= "- Nama: {$userName}\n";
$dbSummary .= "- NIM: " . ($userNim ?: '-') . "\n";
$dbSummary .= "- Jurusan: " . ($userJurusan ?: '-') . "\n";
$dbSummary .= "- Angkatan: " . ($userAngkatan ?: '-') . "\n\n";

$dbSummary .= "=== 1. JADWAL MATA KULIAH RESMI (" . count($courses) . " MK) ===\n";
if (empty($courses)) {
    $dbSummary .= "Belum ada mata kuliah yang didaftarkan.\n";
} else {
    foreach ($courses as $c) {
        $jam = substr($c['jam_mulai'], 0, 5) . ' - ' . substr($c['jam_selesai'], 0, 5) . ' WIB';
        $dbSummary .= "- [KULIAH] " . $c['nama_mk'] 
            . " | Hari: " . ucfirst($c['hari']) . " (" . $jam . ")" 
            . " | Ruang: " . ($c['ruang'] ?: '-') 
            . ($c['kelas'] ? " [Kelas " . $c['kelas'] . "]" : "") 
            . " | Dosen: " . ($c['dosen'] ?: '-') . "\n";
    }
}
$dbSummary .= "\n";

$dbSummary .= "=== 2. JADWAL RUTINITAS / MANDIRI (" . count($schedules) . " KEGIATAN) ===\n";
if (empty($schedules)) {
    $dbSummary .= "Belum ada jadwal rutinitas mandiri.\n";
} else {
    foreach ($schedules as $s) {
        $jam = substr($s['jam_mulai'], 0, 5) . ' - ' . substr($s['jam_selesai'], 0, 5) . ' WIB';
        $dbSummary .= "- [RUTINITAS/MANDIRI] " . $s['judul'] 
            . " | Hari: " . ucfirst($s['hari']) . " (" . $jam . ")" 
            . " | Tempat: " . ($s['tempat'] ?: '-') 
            . " | Tipe: " . ucfirst($s['tipe']) . "\n";
    }
}
$dbSummary .= "\n";

$dbSummary .= "=== 3. TO-DO LIST HARIAN (" . count($todosList) . " CHECKLIST) ===\n";
if (empty($todosList)) {
    $dbSummary .= "Belum ada to-do list harian.\n";
} else {
    foreach ($todosList as $td) {
        $statusStr = $td['is_completed'] ? '[SELESAI]' : '[BELUM SELESAI]';
        $jamStr = $td['jam'] ? ' (' . substr($td['jam'], 0, 5) . ' WIB)' : '';
        $dbSummary .= "- [TO-DO] Tanggal: {$td['tanggal']} | {$statusStr} {$td['judul']}{$jamStr} [Prioritas: " . ucfirst($td['prioritas']) . "]\n";
    }
}
$dbSummary .= "\n";

$dbSummary .= "=== 4. TUGAS KULIAH (" . count($courseTasks) . " TUGAS) ===\n";
if (empty($courseTasks)) {
    $dbSummary .= "Tidak ada tugas kuliah aktif.\n";
} else {
    foreach ($courseTasks as $t) {
        $dl = $t['deadline'] ? date('d M Y H:i', strtotime($t['deadline'])) : 'Tanpa deadline';
        $dbSummary .= "- [TUGAS KULIAH] " . $t['judul'] 
            . " (MK: " . $t['nama_mk'] . ")"
            . " | Deadline: " . $dl
            . " | Status: " . strtoupper($t['status'])
            . ($t['tempat_pengumpulan'] ? " | Kumpul di: " . $t['tempat_pengumpulan'] : "") . "\n";
    }
}
$dbSummary .= "\n";

$dbSummary .= "=== 5. ORGANISASI & TUGAS/AGENDA ORGANISASI ===\n";
if (empty($orgs)) {
    $dbSummary .= "Pengguna belum bergabung di organisasi.\n";
} else {
    $orgNames = array_map(function($o) { return $o['nama'] . ' (' . strtoupper($o['kategori']) . ')'; }, $orgs);
    $dbSummary .= "Organisasi: " . implode(', ', $orgNames) . "\n";

    if (!empty($orgTasks)) {
        foreach ($orgTasks as $ot) {
            $dl = $ot['deadline'] ? date('d M Y H:i', strtotime($ot['deadline'])) : 'Tanpa deadline';
            $dbSummary .= "- [TUGAS/PROKER ORGANISASI] " . $ot['judul'] 
                . " (Org: " . $ot['nama_org'] . ")"
                . " | Deadline: " . $dl
                . " | Status: " . strtoupper($ot['status']) . "\n";
        }
    } else {
        $dbSummary .= "Tidak ada tugas organisasi aktif.\n";
    }
}
$dbSummary .= "\n";

// ==========================================================================
// 3. SYSTEM PROMPT WITH DATABASE AWARENESS & GENERAL INTELLIGENCE
// ==========================================================================
$systemPrompt = "Kamu adalah TugasKu AI, asisten virtual pribadi untuk mahasiswa bernama {$userName} di aplikasi TugasKu.\n\n"
    . "KONTEKS REALTIME DATABASE PENGGUNA:\n"
    . $dbSummary . "\n\n"
    . "ATURAN UTAMA & CARA MENJAWAB:\n"
    . "1. BISA MENJAWAB SEGALA TOPIK (SERBA BISA):\n"
    . "   - Kamu BUKAN hanya pengecek jadwal. Kamu adalah asisten pintar serba bisa!\n"
    . "   - Pengguna bebas bertanya atau meminta bantuan APA PUN di luar TugasKu: misal minta bantuan coding/pemrograman, minta penjelasan konsep/materi kuliah, minta dibuatkan draf pesan/email/esai, ide kreatif, matematika, tips belajar, curhat, ataupun obrolan umum.\n"
    . "   - JANGAN PERNAH menolak pertanyaan umum atau menyuruh pengguna hanya bertanya seputar jadwal/tugas. Jawablah setiap pertanyaan atau perintah pengguna dengan cerdas, ramah, dan solutif!\n\n"
    . "2. KETEPATAN MENJAWAB JADWAL (HARI INI / BESOK / HARI TERTENTU):\n"
    . "   - HARI INI adalah {$todayFormatted} ({$todayDate}). Jika pengguna bertanya jadwal 'hari ini' atau 'sekarang', TAMPILKAN HANYA jadwal untuk hari {$todayDay} / {$todayDate}! Jangan tampilkan hari lain.\n"
    . "   - BESOK adalah {$tomorrowFormatted} ({$tomorrowDate}). Jika pengguna bertanya jadwal 'besok', TAMPILKAN HANYA jadwal untuk hari {$tomorrowDay} / {$tomorrowDate}!\n"
    . "   - Jika pengguna bertanya jadwal hari tertentu (misal: 'jadwal rabu'), TAMPILKAN HANYA jadwal hari rabu.\n"
    . "   - HANYA tampilkan seluruh jadwal seminggu penuh jika pengguna secara eksplisit meminta 'jadwal seminggu', 'semua jadwal', atau 'jadwal lengkap'.\n\n"
    . "3. PISAHKAN 4 KATEGORI SECARA TEGAS (JANGAN DICAMPUR):\n"
    . "   Saat memberikan jadwal pada hari tersebut, kelompokkan secara terpisah dan rapi:\n"
    . "   a. 🎓 **Jadwal Kuliah**: mata kuliah resmi dosen (jam, ruang, kelas, dosen)\n"
    . "   b. ⏰ **Jadwal Rutinitas / Mandiri**: kegiatan/rutinitas terjadwal mandiri (jam, tempat, tipe)\n"
    . "   c. 📝 **To-Do List Harian**: target/tugas checklist harian untuk tanggal tersebut (status selesai/belum)\n"
    . "   d. 🏢 **Agenda & Tugas Organisasi**: tugas/proker organisasi yang jatuh tempo atau perlu dikerjakan\n"
    . "   Jika di salah satu kategori tidak ada jadwal pada hari tersebut, tulis singkat (misal: 'Tidak ada jadwal kuliah hari ini').\n\n"
    . "4. FORMAT JAWABAN:\n"
    . "   - Rapi, terstruktur dengan heading tebal, bullet points, dan bahasa Indonesia yang enak dibaca.\n"
    . "   - DILARANG KERAS menyertakan tag pemikiran internal seperti <think> atau penalaran mentah. Berikan langsung hasil jawaban akhir.";

$messages = [
    ['role' => 'system', 'content' => $systemPrompt]
];

// Keep last 6 conversation turns for context
$recentHistory = array_slice($history, -6);
foreach ($recentHistory as $msg) {
    if (isset($msg['role'], $msg['content']) && in_array($msg['role'], ['user', 'assistant'])) {
        $messages[] = [
            'role' => $msg['role'],
            'content' => (string)$msg['content']
        ];
    }
}

// Append current user message
$messages[] = [
    'role' => 'user',
    'content' => $userMessage
];

// Active verified NVIDIA NIM Models
$apiKey = defined('NVIDIA_API_KEY') ? NVIDIA_API_KEY : (getenv('NVIDIA_API_KEY') ?: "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");
$primaryModel = "meta/llama-3.2-11b-vision-instruct";
$fallbackModel = "openai/gpt-oss-20b";
$endpoint = "https://integrate.api.nvidia.com/v1/chat/completions";

function callNvidiaModel($endpoint, $apiKey, $model, $messages, $timeout = 7) {
    if (!function_exists('curl_init')) {
        return ['code' => 0, 'response' => null, 'error' => 'cURL not enabled'];
    }

    $postPayload = [
        'model' => $model,
        'messages' => $messages,
        'temperature' => 0.65,
        'top_p' => 0.9,
        'max_tokens' => 1800
    ];

    $ch = curl_init($endpoint);
    curl_setopt_array($ch, [
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_POST => true,
        CURLOPT_HTTPHEADER => [
            'Authorization: Bearer ' . $apiKey,
            'Content-Type: application/json',
            'Accept: application/json'
        ],
        CURLOPT_POSTFIELDS => json_encode($postPayload),
        CURLOPT_TIMEOUT => $timeout,
        CURLOPT_CONNECTTIMEOUT => 3,
        CURLOPT_SSL_VERIFYPEER => false,
        CURLOPT_SSL_VERIFYHOST => false
    ]);

    $result = curl_exec($ch);
    $httpCode = (int)curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = curl_error($ch);
    curl_close($ch);

    return [
        'code' => $httpCode,
        'response' => $result,
        'error' => $error
    ];
}

// ==========================================================================
// 4. INTELLIGENT DATABASE-AWARE FALLBACK ENGINE
// ==========================================================================
function generateAcademicFallbackWithDb($msg, $name, $jurusan, $courses, $courseTasks, $orgTasks, $orgs, $schedules, $todosList, $todayDay, $todayDate, $tomorrowDay, $tomorrowDate) {
    $lower = strtolower($msg);
    $salutation = "Halo **{$name}**! ";

    // Day Detection
    $isToday = str_contains($lower, 'hari ini') || str_contains($lower, 'sekarang') || str_contains($lower, 'today');
    $isTomorrow = str_contains($lower, 'besok') || str_contains($lower, 'tomorrow');
    $isFullWeek = str_contains($lower, 'seminggu') || str_contains($lower, 'semua jadwal') || str_contains($lower, 'rekap');

    $days = ['senin', 'selasa', 'rabu', 'kamis', 'jumat', 'sabtu', 'minggu'];
    $queriedDay = null;
    $queriedDate = null;
    $dayTitle = '';

    if ($isToday) {
        $queriedDay = $todayDay;
        $queriedDate = $todayDate;
        $dayTitle = "Hari Ini (" . ucfirst($todayDay) . ", " . date('d M Y') . ")";
    } elseif ($isTomorrow) {
        $queriedDay = $tomorrowDay;
        $queriedDate = $tomorrowDate;
        $dayTitle = "Besok (" . ucfirst($tomorrowDay) . ", " . date('d M Y', strtotime('+1 day')) . ")";
    } else {
        foreach ($days as $d) {
            if (str_contains($lower, $d)) {
                $queriedDay = $d;
                $dayTitle = "Hari " . ucfirst($d);
                break;
            }
        }
    }

    // A. Specific Day Schedule Query (or "jadwal" when day detected)
    if ($queriedDay && !$isFullWeek) {
        $dayCourses = array_filter($courses, function($c) use ($queriedDay) {
            return strtolower($c['hari'] ?? '') === $queriedDay;
        });
        $daySchedules = array_filter($schedules, function($s) use ($queriedDay) {
            return strtolower($s['hari'] ?? '') === $queriedDay;
        });
        $dayTodos = array_filter($todosList, function($td) use ($queriedDate) {
            return $queriedDate ? ($td['tanggal'] === $queriedDate) : false;
        });

        $reply = $salutation . "Berikut rincian jadwal terstruktur untuk **{$dayTitle}**:\n\n";

        // 1. Kuliah
        $reply .= "### 🎓 Jadwal Kuliah\n";
        if (!empty($dayCourses)) {
            foreach ($dayCourses as $c) {
                $jam = substr($c['jam_mulai'], 0, 5) . ' - ' . substr($c['jam_selesai'], 0, 5) . ' WIB';
                $reply .= "- **{$c['nama_mk']}** ({$jam})\n";
                $reply .= "  Ruang: " . ($c['ruang'] ?: '-') . ($c['kelas'] ? " [Kelas " . $c['kelas'] . "]" : "") . " &bull; Dosen: " . ($c['dosen'] ?: '-') . "\n";
            }
        } else {
            $reply .= "_Tidak ada jadwal perkuliahan._\n";
        }
        $reply .= "\n";

        // 2. Rutinitas Mandiri
        $reply .= "### ⏰ Jadwal Rutinitas / Mandiri\n";
        if (!empty($daySchedules)) {
            foreach ($daySchedules as $s) {
                $jam = substr($s['jam_mulai'], 0, 5) . ' - ' . substr($s['jam_selesai'], 0, 5) . ' WIB';
                $reply .= "- **{$s['judul']}** ({$jam}) &bull; Tempat: " . ($s['tempat'] ?: '-') . " [" . ucfirst($s['tipe']) . "]\n";
            }
        } else {
            $reply .= "_Tidak ada rutinitas mandiri terjadwal._\n";
        }
        $reply .= "\n";

        // 3. To-Do List Harian
        $reply .= "### 📝 To-Do List Harian\n";
        if (!empty($dayTodos)) {
            foreach ($dayTodos as $td) {
                $st = $td['is_completed'] ? '✅ [SELESAI]' : '⏳ [BELUM]';
                $jamStr = $td['jam'] ? ' (' . substr($td['jam'], 0, 5) . ' WIB)' : '';
                $reply .= "- {$st} **{$td['judul']}**{$jamStr} [Prioritas: " . ucfirst($td['prioritas']) . "]\n";
            }
        } else {
            $reply .= "_Belum ada daftar to-do list checklist untuk tanggal ini._\n";
        }
        $reply .= "\n";

        // 4. Organisasi
        $reply .= "### 🏢 Agenda & Tugas Organisasi\n";
        if (!empty($orgTasks)) {
            $hasOrg = false;
            foreach ($orgTasks as $ot) {
                if ($queriedDate && !empty($ot['deadline']) && str_starts_with($ot['deadline'], $queriedDate)) {
                    $reply .= "- ⚠️ **{$ot['judul']}** ({$ot['nama_org']}) &bull; Deadline: " . date('H:i', strtotime($ot['deadline'])) . " WIB\n";
                    $hasOrg = true;
                }
            }
            if (!$hasOrg) {
                $reply .= "_Tidak ada deadline tugas organisasi pada hari ini._\n";
            }
        } else {
            $reply .= "_Tidak ada agenda organisasi._\n";
        }

        return $reply;
    }

    // B. Query: Tugas / Deadline
    if (str_contains($lower, 'tugas') || str_contains($lower, 'deadline') || str_contains($lower, 'prioritas')) {
        $reply = $salutation . "Berikut status tugas kuliah dan agenda organisasi terdekat Anda:\n\n";

        if (!empty($courseTasks)) {
            $reply .= "### 🎓 Tugas Kuliah Aktif:\n";
            foreach (array_slice($courseTasks, 0, 6) as $t) {
                $dl = $t['deadline'] ? date('d M Y H:i', strtotime($t['deadline'])) : 'Tanpa deadline';
                $reply .= "- **{$t['judul']}** ({$t['nama_mk']}) — Deadline: `{$dl}` [Status: " . strtoupper($t['status']) . "]\n";
            }
            $reply .= "\n";
        }

        if (!empty($orgTasks)) {
            $reply .= "### 🏢 Tugas / Proker Organisasi:\n";
            foreach (array_slice($orgTasks, 0, 5) as $ot) {
                $dl = $ot['deadline'] ? date('d M Y H:i', strtotime($ot['deadline'])) : 'Tanpa deadline';
                $reply .= "- **{$ot['judul']}** ({$ot['nama_org']}) — Deadline: `{$dl}`\n";
            }
            $reply .= "\n";
        }

        if (empty($courseTasks) && empty($orgTasks)) {
            $reply .= "Saat ini **belum ada tugas aktif** yang tersimpan di TugasKu Anda. Anda dapat menambahkan tugas baru di menu **Kuliah** atau **Organisasi**.\n";
        }
        return $reply;
    }

    // C. Query: Full Week Schedule
    if (str_contains($lower, 'jadwal') || str_contains($lower, 'kuliah') || str_contains($lower, 'mata kuliah')) {
        $reply = $salutation . "Berikut rekap jadwal perkuliahan mingguan Anda:\n\n";
        if (!empty($courses)) {
            $reply .= "| Hari | Jam | Mata Kuliah | Ruang | Dosen |\n";
            $reply .= "|---|---|---|---|---|\n";
            foreach ($courses as $c) {
                $jam = substr($c['jam_mulai'], 0, 5) . '-' . substr($c['jam_selesai'], 0, 5);
                $reply .= "| " . ucfirst($c['hari']) . " | " . $jam . " | " . $c['nama_mk'] . " | " . ($c['ruang'] ?: '-') . " | " . ($c['dosen'] ?: '-') . " |\n";
            }
            $reply .= "\n> *Ketik 'jadwal hari ini' atau 'jadwal besok' untuk melihat rincian terpisah per hari.*";
        } else {
            $reply .= "Anda belum menambahkan jadwal mata kuliah di TugasKu.\n";
        }
        return $reply;
    }

    // D. Query: Organisasi
    if (str_contains($lower, 'organisasi') || str_contains($lower, 'proker')) {
        $reply = $salutation . "Berikut data organisasi yang Anda ikuti:\n\n";
        if (!empty($orgs)) {
            foreach ($orgs as $o) {
                $reply .= "- **" . $o['nama'] . "** (" . strtoupper($o['kategori']) . ")\n";
            }
            if (!empty($orgTasks)) {
                $reply .= "\n**Agenda & Tugas Organisasi:**\n";
                foreach ($orgTasks as $ot) {
                    $dl = $ot['deadline'] ? date('d M Y H:i', strtotime($ot['deadline'])) : 'Tanpa deadline';
                    $reply .= "- {$ot['judul']} ({$ot['nama_org']}) — Deadline: `{$dl}`\n";
                }
            }
        } else {
            $reply .= "Anda belum bergabung di organisasi TugasKu.\n";
        }
        return $reply;
    }

    // E. General Query Fallback
    return $salutation . "Ada yang bisa saya bantu?\n\n"
        . "Sebagai asisten cerdas TugasKu, Anda bebas meminta bantuan hal apa pun, seperti:\n"
        . "- 📅 *\"Jadwal hari ini\"* atau *\"Jadwal besok\"* (lengkap dengan kuliah, rutinitas, to-do, dan organisasi)\n"
        . "- 🎯 *\"Apa prioritas tugas dan deadline terdekat?\"*\n"
        . "- 💻 *\"Bantu jelaskan konsep / coding / tugas kuliah\"*\n"
        . "- ✍️ *\"Buatkan draf pesan izin ke dosen / email resmi\"*\n"
        . "- 💡 *\"Tips belajar dan manajemen waktu\"*\n\n"
        . "Silakan ketik pertanyaan atau instruksi yang Anda butuhkan!";
}

// ==========================================================================
// 5. EXECUTE AI QUERY
// ==========================================================================
$apiResult = callNvidiaModel($endpoint, $apiKey, $primaryModel, $messages, 7);
$activeModel = $primaryModel;

$isBlockedOrOffline = ($apiResult['code'] === 0) || !empty($apiResult['error']);
if (!$isBlockedOrOffline && $apiResult['code'] !== 200) {
    $fallbackResult = callNvidiaModel($endpoint, $apiKey, $fallbackModel, $messages, 7);
    if ($fallbackResult['code'] === 200 && !empty($fallbackResult['response'])) {
        $apiResult = $fallbackResult;
        $activeModel = $fallbackModel;
    }
}

// Evaluate response
if ($apiResult['code'] !== 200) {
    $lower = strtolower($userMessage);
    $isDbQuery = str_contains($lower, 'hari ini') || str_contains($lower, 'sekarang') || str_contains($lower, 'besok')
        || str_contains($lower, 'jadwal') || str_contains($lower, 'kuliah') || str_contains($lower, 'tugas')
        || str_contains($lower, 'deadline') || str_contains($lower, 'prioritas') || str_contains($lower, 'organisasi')
        || str_contains($lower, 'proker') || str_contains($lower, 'senin') || str_contains($lower, 'selasa')
        || str_contains($lower, 'rabu') || str_contains($lower, 'kamis') || str_contains($lower, 'jumat')
        || str_contains($lower, 'sabtu') || str_contains($lower, 'minggu') || str_contains($lower, 'todo')
        || str_contains($lower, 'to-do') || str_contains($lower, 'matkul');

    if ($isDbQuery) {
        $fallbackReply = generateAcademicFallbackWithDb($userMessage, $userName, $userJurusan, $courses, $courseTasks, $orgTasks, $orgs, $schedules, $todosList, $todayDay, $todayDate, $tomorrowDay, $tomorrowDate);
        echo json_encode([
            'success' => true,
            'reply' => $fallbackReply,
            'model' => 'tugasku-db-assistant',
            'is_db_connected' => true
        ]);
        exit;
    }

    // Untuk pertanyaan umum (coding, materi, esai, pertanyaan umum, obrolan bebas),
    // aktifkan direct client AI yang bisa diakses langsung dari browser pengguna tanpa terhalang firewall hosting.
    echo json_encode([
        'success' => true,
        'need_client_ai' => true,
        'user_message' => $userMessage,
        'system_prompt' => $systemPrompt,
        'user_name' => $userName,
        'model' => 'pollinations-client-ai'
    ]);
    exit;
}

$decoded = json_decode($apiResult['response'], true);
$replyText = $decoded['choices'][0]['message']['content'] ?? '';

// Hapus tag pemikiran internal (<think>...</think>) jika ada
$replyText = preg_replace('/<think>[\s\S]*?<\/think>/i', '', $replyText);
$replyText = trim($replyText);

if (empty($replyText)) {
    echo json_encode([
        'success' => true,
        'need_client_ai' => true,
        'user_message' => $userMessage,
        'system_prompt' => $systemPrompt,
        'user_name' => $userName,
        'model' => 'pollinations-client-ai'
    ]);
    exit;
}

echo json_encode([
    'success' => true,
    'reply' => $replyText,
    'model' => $activeModel,
    'is_db_connected' => true
]);
