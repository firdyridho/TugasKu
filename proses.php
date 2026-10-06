<?php
require_once __DIR__ . '/config.php';
requireLogin();

$userId = $_SESSION['user_id'];
$action = $_POST['action'] ?? ($_GET['action'] ?? '');

switch ($action) {
    case 'add_org':
        $nama = sanitize($_POST['nama'] ?? '');
        $kategori = sanitize($_POST['kategori'] ?? 'ukm');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $stmt = $conn->prepare('INSERT INTO organisations (nama, kategori, deskripsi, user_id) VALUES (?, ?, ?, ?)');
        $stmt->bind_param('sssi', $nama, $kategori, $deskripsi, $userId);
        if ($stmt->execute()) {
            flash('success', 'Organisasi berhasil dibuat.');
        } else {
            flash('error', 'Gagal membuat organisasi.');
        }
        redirect('/organisasi/');
        break;

    case 'edit_org':
        $id = (int)($_POST['id'] ?? 0);
        $nama = sanitize($_POST['nama'] ?? '');
        $kategori = sanitize($_POST['kategori'] ?? 'ukm');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $stmt = $conn->prepare('UPDATE organisations SET nama = ?, kategori = ?, deskripsi = ? WHERE id = ? AND user_id = ?');
        $stmt->bind_param('sssii', $nama, $kategori, $deskripsi, $id, $userId);
        if ($stmt->execute()) {
            flash('success', 'Organisasi berhasil diperbarui.');
        } else {
            flash('error', 'Gagal memperbarui organisasi.');
        }
        redirect('/organisasi/');
        break;

    case 'add_org_task':
        $orgId = (int)($_POST['org_id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $tempat = sanitize($_POST['tempat'] ?? '');
        $status = in_array($_POST['status'] ?? '', ['belum', 'progres', 'selesai']) ? $_POST['status'] : 'belum';

        $deadline = null;
        if (!empty($_POST['deadline'])) {
            $dlRaw = trim(str_replace('T', ' ', $_POST['deadline']));
            if (strlen($dlRaw) === 16) {
                $dlRaw .= ':00';
            }
            if (preg_match('/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}(?::\d{2})?$/', $dlRaw)) {
                $deadline = $dlRaw;
            }
        }

        if ($deadline === null) {
            $stmt = $conn->prepare('INSERT INTO org_tasks (org_id, judul, deskripsi, deadline, tempat_pengumpulan, status, user_id) VALUES (?, ?, ?, NULL, ?, ?, ?)');
            $stmt->bind_param('issssi', $orgId, $judul, $deskripsi, $tempat, $status, $userId);
        } else {
            $stmt = $conn->prepare('INSERT INTO org_tasks (org_id, judul, deskripsi, deadline, tempat_pengumpulan, status, user_id) VALUES (?, ?, ?, ?, ?, ?, ?)');
            $stmt->bind_param('isssssi', $orgId, $judul, $deskripsi, $deadline, $tempat, $status, $userId);
        }

        if ($stmt && $stmt->execute()) {
            flash('success', 'Tugas organisasi berhasil ditambahkan.');
        } else {
            flash('error', 'Gagal menambahkan tugas: ' . ($conn->error ?: 'Database error'));
        }
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        if (!empty($returnUrl) && str_starts_with($returnUrl, '/')) {
            redirect($returnUrl);
        } else {
            redirect('/organisasi/detail?id=' . $orgId);
        }
        break;

    case 'edit_org_task':
        $taskId = (int)($_POST['id'] ?? ($_POST['task_id'] ?? 0));
        $orgId = (int)($_POST['org_id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $tempat = sanitize($_POST['tempat'] ?? '');
        $status = in_array($_POST['status'] ?? '', ['belum', 'progres', 'selesai']) ? $_POST['status'] : 'belum';

        $deadline = null;
        if (!empty($_POST['deadline'])) {
            $dlRaw = trim(str_replace('T', ' ', $_POST['deadline']));
            if (strlen($dlRaw) === 16) {
                $dlRaw .= ':00';
            }
            if (preg_match('/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}(?::\d{2})?$/', $dlRaw)) {
                $deadline = $dlRaw;
            }
        }

        if ($deadline === null) {
            $stmt = $conn->prepare('UPDATE org_tasks SET judul = ?, deskripsi = ?, deadline = NULL, tempat_pengumpulan = ?, status = ? WHERE id = ? AND user_id = ?');
            $stmt->bind_param('ssssii', $judul, $deskripsi, $tempat, $status, $taskId, $userId);
        } else {
            $stmt = $conn->prepare('UPDATE org_tasks SET judul = ?, deskripsi = ?, deadline = ?, tempat_pengumpulan = ?, status = ? WHERE id = ? AND user_id = ?');
            $stmt->bind_param('sssssii', $judul, $deskripsi, $deadline, $tempat, $status, $taskId, $userId);
        }

        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        $targetRedirect = (!empty($returnUrl) && str_starts_with($returnUrl, '/')) ? $returnUrl : ($taskId > 0 ? '/tugas/detail?type=org&id=' . $taskId : '/organisasi/detail?id=' . $orgId);

        if ($stmt && $stmt->execute()) {
            flash('success', 'Tugas organisasi berhasil diperbarui.');
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => true, 'message' => 'Tugas organisasi berhasil diperbarui.', 'redirect' => $targetRedirect]);
                exit;
            }
        } else {
            $err = $conn->error ?: ($stmt ? $stmt->error : 'Database error');
            flash('error', 'Gagal memperbarui tugas: ' . $err);
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => false, 'message' => 'Gagal memperbarui tugas: ' . $err]);
                exit;
            }
        }

        redirect($targetRedirect);
        break;

    case 'add_course':
        $namaMk = sanitize($_POST['nama_mk'] ?? '');
        $dosen = sanitize($_POST['dosen'] ?? '');
        $hari = sanitize($_POST['hari'] ?? 'senin');
        $jamMulai = sanitize($_POST['jam_mulai'] ?? '08:00');
        $jamSelesai = sanitize($_POST['jam_selesai'] ?? '09:40');
        $ruang = sanitize($_POST['ruang'] ?? '');
        $kelas = sanitize($_POST['kelas'] ?? '');
        
        $stmt = $conn->prepare('INSERT INTO courses (nama_mk, dosen, hari, jam_mulai, jam_selesai, ruang, kelas, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)');
        $stmt->bind_param('sssssssi', $namaMk, $dosen, $hari, $jamMulai, $jamSelesai, $ruang, $kelas, $userId);
        if ($stmt->execute()) {
            flash('success', 'Mata kuliah berhasil ditambahkan.');
        } else {
            flash('error', 'Gagal menambahkan mata kuliah.');
        }
        redirect('/kuliah/');
        break;

    case 'edit_course':
        $id = (int)($_POST['id'] ?? 0);
        $namaMk = sanitize($_POST['nama_mk'] ?? '');
        $dosen = sanitize($_POST['dosen'] ?? '');
        $hari = sanitize($_POST['hari'] ?? 'senin');
        $jamMulai = sanitize($_POST['jam_mulai'] ?? '08:00');
        $jamSelesai = sanitize($_POST['jam_selesai'] ?? '09:40');
        $ruang = sanitize($_POST['ruang'] ?? '');
        $kelas = sanitize($_POST['kelas'] ?? '');

        $stmt = $conn->prepare('UPDATE courses SET nama_mk = ?, dosen = ?, hari = ?, jam_mulai = ?, jam_selesai = ?, ruang = ?, kelas = ? WHERE id = ? AND user_id = ?');
        $stmt->bind_param('sssssssii', $namaMk, $dosen, $hari, $jamMulai, $jamSelesai, $ruang, $kelas, $id, $userId);
        if ($stmt->execute()) {
            flash('success', 'Mata kuliah berhasil diperbarui.');
        } else {
            flash('error', 'Gagal memperbarui mata kuliah.');
        }
        redirect('/kuliah/');
        break;

    case 'delete_upload':
    case 'delete_materi':
        $uploadId = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));
        $tab = sanitize($_GET['tab'] ?? 'materi');

        if ($uploadId <= 0) {
            flash('error', 'ID Berkas / Materi tidak valid.');
            redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
            break;
        }

        $upload = $conn->query("SELECT * FROM uploads WHERE id = $uploadId AND user_id = $userId")->fetch_assoc();
        $deleted = false;
        $courseId = 0;
        $orgId = 0;

        if ($upload) {
            $courseId = !empty($_GET['course_id']) ? (int)$_GET['course_id'] : (int)($upload['course_id'] ?? 0);
            $orgId = !empty($_GET['org_id']) ? (int)$_GET['org_id'] : (int)($upload['org_id'] ?? 0);
            $filePath = __DIR__ . '/uploads/' . $upload['path_file'];
            if (!empty($upload['path_file']) && file_exists($filePath)) {
                @unlink($filePath);
            }
            $conn->query("DELETE FROM uploads WHERE id = $uploadId AND user_id = $userId");
            $deleted = true;
        } else {
            // Cek juga di tabel org_materials jika ID berasal dari notulensi organisasi
            $orgMat = $conn->query("SELECT * FROM org_materials WHERE id = $uploadId AND user_id = $userId")->fetch_assoc();
            if ($orgMat) {
                $orgId = (int)$orgMat['org_id'];
                $conn->query("DELETE FROM org_materials WHERE id = $uploadId AND user_id = $userId");
                $deleted = true;
            }
        }

        if ($deleted) {
            flash('success', 'Materi / berkas berhasil dihapus.');
        } else {
            flash('error', 'Materi / berkas tidak ditemukan atau sudah dihapus.');
            $courseId = (int)($_GET['course_id'] ?? 0);
            $orgId = (int)($_GET['org_id'] ?? 0);
        }

        $targetRedirect = '/dashboard/';
        if (!empty($returnUrl) && str_starts_with($returnUrl, '/')) {
            if (preg_match('/[?&]id=(?:0|&|$)/', $returnUrl)) {
                if ($courseId > 0) {
                    $targetRedirect = '/kuliah/detail?id=' . $courseId . '&tab=' . $tab;
                } elseif ($orgId > 0) {
                    $targetRedirect = '/organisasi/detail?id=' . $orgId . '&tab=materi';
                }
            } else {
                $targetRedirect = $returnUrl;
            }
        } elseif ($orgId > 0) {
            $targetRedirect = '/organisasi/detail?id=' . $orgId . '&tab=materi';
        } elseif ($courseId > 0) {
            $targetRedirect = '/kuliah/detail?id=' . $courseId . '&tab=' . $tab;
        }

        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        if ($isAjax) {
            header('Content-Type: application/json; charset=utf-8');
            echo json_encode([
                'success' => $deleted,
                'message' => $deleted ? 'Materi / berkas berhasil dihapus.' : 'Materi / berkas tidak ditemukan atau sudah dihapus.',
                'redirect' => $targetRedirect
            ]);
            exit;
        }

        redirect($targetRedirect);
        break;

    case 'add_course_task':
        $courseId = (int)($_POST['course_id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $tempat = sanitize($_POST['tempat'] ?? '');
        $status = in_array($_POST['status'] ?? '', ['belum', 'progres', 'selesai']) ? $_POST['status'] : 'belum';

        $deadline = null;
        if (!empty($_POST['deadline'])) {
            $dlRaw = trim(str_replace('T', ' ', $_POST['deadline']));
            if (strlen($dlRaw) === 16) {
                $dlRaw .= ':00';
            }
            if (preg_match('/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}(?::\d{2})?$/', $dlRaw)) {
                $deadline = $dlRaw;
            }
        }

        if ($deadline === null) {
            $stmt = $conn->prepare('INSERT INTO course_tasks (course_id, judul, deskripsi, deadline, tempat_pengumpulan, status, user_id) VALUES (?, ?, ?, NULL, ?, ?, ?)');
            $stmt->bind_param('issssi', $courseId, $judul, $deskripsi, $tempat, $status, $userId);
        } else {
            $stmt = $conn->prepare('INSERT INTO course_tasks (course_id, judul, deskripsi, deadline, tempat_pengumpulan, status, user_id) VALUES (?, ?, ?, ?, ?, ?, ?)');
            $stmt->bind_param('isssssi', $courseId, $judul, $deskripsi, $deadline, $tempat, $status, $userId);
        }

        if ($stmt && $stmt->execute()) {
            flash('success', 'Tugas kuliah berhasil ditambahkan.');
        } else {
            flash('error', 'Gagal menambahkan tugas kuliah: ' . ($conn->error ?: 'Database error'));
        }
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        if (!empty($returnUrl) && str_starts_with($returnUrl, '/')) {
            redirect($returnUrl);
        } else {
            redirect('/kuliah/detail?id=' . $courseId . '&tab=tugas');
        }
        break;

    case 'edit_course_task':
        $taskId = (int)($_POST['id'] ?? ($_POST['task_id'] ?? 0));
        $courseId = (int)($_POST['course_id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $tempat = sanitize($_POST['tempat'] ?? '');
        $status = in_array($_POST['status'] ?? '', ['belum', 'progres', 'selesai']) ? $_POST['status'] : 'belum';

        $deadline = null;
        if (!empty($_POST['deadline'])) {
            $dlRaw = trim(str_replace('T', ' ', $_POST['deadline']));
            if (strlen($dlRaw) === 16) {
                $dlRaw .= ':00';
            }
            if (preg_match('/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}(?::\d{2})?$/', $dlRaw)) {
                $deadline = $dlRaw;
            }
        }

        if ($deadline === null) {
            $stmt = $conn->prepare('UPDATE course_tasks SET judul = ?, deskripsi = ?, deadline = NULL, tempat_pengumpulan = ?, status = ? WHERE id = ? AND user_id = ?');
            $stmt->bind_param('ssssii', $judul, $deskripsi, $tempat, $status, $taskId, $userId);
        } else {
            $stmt = $conn->prepare('UPDATE course_tasks SET judul = ?, deskripsi = ?, deadline = ?, tempat_pengumpulan = ?, status = ? WHERE id = ? AND user_id = ?');
            $stmt->bind_param('sssssii', $judul, $deskripsi, $deadline, $tempat, $status, $taskId, $userId);
        }

        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        $targetRedirect = (!empty($returnUrl) && str_starts_with($returnUrl, '/')) ? $returnUrl : ($taskId > 0 ? '/tugas/detail?type=course&id=' . $taskId : '/kuliah/detail?id=' . $courseId . '&tab=tugas');

        if ($stmt && $stmt->execute()) {
            flash('success', 'Tugas kuliah berhasil diperbarui.');
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => true, 'message' => 'Tugas kuliah berhasil diperbarui.', 'redirect' => $targetRedirect]);
                exit;
            }
        } else {
            $err = $conn->error ?: ($stmt ? $stmt->error : 'Database error');
            flash('error', 'Gagal memperbarui tugas kuliah: ' . $err);
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => false, 'message' => 'Gagal memperbarui tugas kuliah: ' . $err]);
                exit;
            }
        }

        redirect($targetRedirect);
        break;

    case 'add_schedule':
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $hari = sanitize($_POST['hari'] ?? 'senin');
        $jamMulai = sanitize($_POST['jam_mulai'] ?? '08:00');
        $jamSelesai = sanitize($_POST['jam_selesai'] ?? '09:00');
        $tempat = sanitize($_POST['tempat'] ?? '');
        $tipe = sanitize($_POST['tipe'] ?? 'mandiri');
        $warna = sanitize($_POST['warna'] ?? '#6366f1');

        $stmt = $conn->prepare('INSERT INTO schedules (judul, deskripsi, hari, jam_mulai, jam_selesai, tempat, tipe, warna, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)');
        $stmt->bind_param('ssssssssi', $judul, $deskripsi, $hari, $jamMulai, $jamSelesai, $tempat, $tipe, $warna, $userId);
        if ($stmt->execute()) {
            flash('success', 'Jadwal berhasil ditambahkan.');
        } else {
            flash('error', 'Gagal menambahkan jadwal.');
        }
        redirect('/jadwal/?tab=rutin');
        break;

    case 'edit_schedule':
        $id = (int)($_POST['id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $hari = sanitize($_POST['hari'] ?? 'senin');
        $jamMulai = sanitize($_POST['jam_mulai'] ?? '08:00');
        $jamSelesai = sanitize($_POST['jam_selesai'] ?? '09:00');
        $tempat = sanitize($_POST['tempat'] ?? '');
        $tipe = sanitize($_POST['tipe'] ?? 'mandiri');
        $warna = sanitize($_POST['warna'] ?? '#6366f1');

        $stmt = $conn->prepare('UPDATE schedules SET judul = ?, deskripsi = ?, hari = ?, jam_mulai = ?, jam_selesai = ?, tempat = ?, tipe = ?, warna = ? WHERE id = ? AND user_id = ?');
        $stmt->bind_param('ssssssssii', $judul, $deskripsi, $hari, $jamMulai, $jamSelesai, $tempat, $tipe, $warna, $id, $userId);
        if ($stmt->execute()) {
            flash('success', 'Jadwal berhasil diperbarui.');
        } else {
            flash('error', 'Gagal memperbarui jadwal.');
        }
        redirect('/jadwal/?tab=rutin');
        break;

    case 'add_todo':
        $tanggal = sanitize($_POST['tanggal'] ?? date('Y-m-d'));
        $judul = sanitize($_POST['judul'] ?? '');
        $keterangan = sanitize($_POST['keterangan'] ?? '');
        $jam = !empty($_POST['jam']) ? sanitize($_POST['jam']) : null;
        $prioritas = in_array($_POST['prioritas'] ?? '', ['rendah', 'sedang', 'tinggi']) ? $_POST['prioritas'] : 'sedang';

        if (!empty($judul)) {
            $stmt = $conn->prepare('INSERT INTO schedule_todos (user_id, tanggal, judul, keterangan, jam, prioritas) VALUES (?, ?, ?, ?, ?, ?)');
            $stmt->bind_param('isssss', $userId, $tanggal, $judul, $keterangan, $jam, $prioritas);
            if ($stmt->execute()) {
                flash('success', 'To-Do berhasil ditambahkan.');
            } else {
                flash('error', 'Gagal menambahkan To-Do.');
            }
        } else {
            flash('error', 'Judul To-Do tidak boleh kosong.');
        }

        if (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') {
            header('Content-Type: application/json');
            echo json_encode(['success' => true]);
            exit;
        }

        redirect('/jadwal/?tab=todo&date=' . $tanggal);
        break;

    case 'edit_todo':
        $id = (int)($_POST['id'] ?? 0);
        $tanggal = sanitize($_POST['tanggal'] ?? date('Y-m-d'));
        $judul = sanitize($_POST['judul'] ?? '');
        $keterangan = sanitize($_POST['keterangan'] ?? '');
        $jam = !empty($_POST['jam']) ? sanitize($_POST['jam']) : null;
        $prioritas = in_array($_POST['prioritas'] ?? '', ['rendah', 'sedang', 'tinggi']) ? $_POST['prioritas'] : 'sedang';

        if (!empty($judul) && $id > 0) {
            $stmt = $conn->prepare('UPDATE schedule_todos SET tanggal = ?, judul = ?, keterangan = ?, jam = ?, prioritas = ? WHERE id = ? AND user_id = ?');
            $stmt->bind_param('sssssii', $tanggal, $judul, $keterangan, $jam, $prioritas, $id, $userId);
            if ($stmt->execute()) {
                flash('success', 'To-Do berhasil diperbarui.');
            } else {
                flash('error', 'Gagal memperbarui To-Do.');
            }
        } else {
            flash('error', 'Judul To-Do tidak boleh kosong.');
        }

        redirect('/jadwal/?tab=todo&date=' . $tanggal);
        break;

    case 'delete_todo':
        $id = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $tanggal = sanitize($_GET['date'] ?? ($_POST['date'] ?? date('Y-m-d')));

        if ($id > 0) {
            $stmt = $conn->prepare('DELETE FROM schedule_todos WHERE id = ? AND user_id = ?');
            $stmt->bind_param('ii', $id, $userId);
            if ($stmt->execute()) {
                flash('success', 'To-Do berhasil dihapus.');
            } else {
                flash('error', 'Gagal menghapus To-Do.');
            }
        }

        redirect('/jadwal/?tab=todo&date=' . $tanggal);
        break;

    case 'toggle_todo':
        $id = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $tanggal = sanitize($_GET['date'] ?? ($_POST['date'] ?? date('Y-m-d')));
        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_GET['ajax']);

        $newStatus = 0;
        $check = $conn->query("SELECT is_completed FROM schedule_todos WHERE id = $id AND user_id = $userId")->fetch_assoc();
        if ($check) {
            $newStatus = $check['is_completed'] ? 0 : 1;
            $conn->query("UPDATE schedule_todos SET is_completed = $newStatus WHERE id = $id AND user_id = $userId");
        }

        if ($isAjax) {
            header('Content-Type: application/json');
            echo json_encode(['success' => true, 'is_completed' => $newStatus]);
            exit;
        }

        redirect('/jadwal/?tab=todo&date=' . $tanggal);
        break;

    case 'copy_routine_to_todo':
        $scheduleId = (int)($_POST['schedule_id'] ?? 0);
        $tanggal = sanitize($_POST['tanggal'] ?? date('Y-m-d'));

        if ($scheduleId > 0) {
            $sched = $conn->query("SELECT * FROM schedules WHERE id = $scheduleId AND user_id = $userId")->fetch_assoc();
            if ($sched) {
                $judul = $sched['judul'];
                $ket = ($sched['deskripsi'] ? $sched['deskripsi'] . ' ' : '') . ($sched['tempat'] ? '(Lokasi: ' . $sched['tempat'] . ')' : '');
                $jam = $sched['jam_mulai'];
                $prio = 'sedang';
                $stmt = $conn->prepare('INSERT INTO schedule_todos (user_id, tanggal, judul, keterangan, jam, prioritas) VALUES (?, ?, ?, ?, ?, ?)');
                $stmt->bind_param('isssss', $userId, $tanggal, $judul, $ket, $jam, $prio);
                if ($stmt->execute()) {
                    flash('success', 'Kegiatan rutin berhasil disalin ke To-Do List.');
                }
            }
        }

        redirect('/jadwal/?tab=todo&date=' . $tanggal);
        break;

    case 'update_status':
        $type = $_GET['type'] ?? ($_POST['type'] ?? '');
        $taskId = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $newStatus = $_GET['status'] ?? ($_POST['status'] ?? '');
        $returnUrl = $_GET['return'] ?? ($_POST['return'] ?? '/dashboard/');

        if (!in_array($newStatus, ['belum', 'progres', 'selesai'])) {
            $newStatus = 'belum';
        }

        if ($type === 'org') {
            $stmt = $conn->prepare("UPDATE org_tasks SET status = ? WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sii', $newStatus, $taskId, $userId);
            $stmt->execute();
            flash('success', 'Status tugas organisasi berhasil diubah.');
        } elseif ($type === 'course') {
            $stmt = $conn->prepare("UPDATE course_tasks SET status = ? WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sii', $newStatus, $taskId, $userId);
            $stmt->execute();
            flash('success', 'Status tugas kuliah berhasil diubah.');
        }
        
        redirect($returnUrl);
        break;

    case 'update_profile':
        $nama    = trim($_POST['nama'] ?? '');
        $nim     = trim($_POST['nim'] ?? '');
        $jurusan = trim($_POST['jurusan'] ?? '');
        $angkatan = (int)($_POST['angkatan'] ?? date('Y'));

        if (empty($nama)) {
            flash('error', 'Nama lengkap tidak boleh kosong.');
            redirect('/setting/');
            break;
        }

        $stmt = $conn->prepare('UPDATE users SET nama = ?, nim = ?, jurusan = ?, angkatan = ? WHERE id = ?');
        $stmt->bind_param('sssii', $nama, $nim, $jurusan, $angkatan, $userId);
        if ($stmt->execute()) {
            flash('success', 'Profil berhasil diperbarui.');
        } else {
            flash('error', 'Gagal memperbarui profil.');
        }
        redirect('/setting/');
        break;

    case 'change_password':
        $pwOld     = $_POST['pw_old'] ?? '';
        $pwNew     = $_POST['pw_new'] ?? '';
        $pwConfirm = $_POST['pw_confirm'] ?? '';

        // Get current password
        $stmt = $conn->prepare('SELECT password FROM users WHERE id = ?');
        $stmt->bind_param('i', $userId);
        $stmt->execute();
        $row = $stmt->get_result()->fetch_assoc();

        if (!$row || !password_verify($pwOld, $row['password'])) {
            flash('error', 'Password lama tidak sesuai. Silakan periksa kembali.');
            redirect('/setting/#password');
            break;
        }

        if (strlen($pwNew) < 8) {
            flash('error', 'Password baru minimal 8 karakter.');
            redirect('/setting/#password');
            break;
        }

        if ($pwNew !== $pwConfirm) {
            flash('error', 'Konfirmasi password baru tidak cocok.');
            redirect('/setting/#password');
            break;
        }

        $hash = password_hash($pwNew, PASSWORD_DEFAULT);
        $stmt = $conn->prepare('UPDATE users SET password = ? WHERE id = ?');
        $stmt->bind_param('si', $hash, $userId);
        if ($stmt->execute()) {
            flash('success', 'Password berhasil diubah. Silakan login kembali jika diminta.');
        } else {
            flash('error', 'Gagal mengubah password.');
        }
        redirect('/setting/');
        break;

    case 'delete_course_task':
        $taskId = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $courseId = (int)($_GET['course_id'] ?? ($_POST['course_id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));

        if ($courseId <= 0 && $taskId > 0) {
            $tRow = $conn->query("SELECT course_id FROM course_tasks WHERE id = $taskId AND user_id = $userId")->fetch_assoc();
            if ($tRow) $courseId = (int)$tRow['course_id'];
        }

        // Bersihkan relasi uploads dan study_questions sebelum hapus tugas
        $conn->query("UPDATE uploads SET course_task_id = NULL WHERE course_task_id = $taskId AND user_id = $userId");
        $conn->query("DELETE FROM study_questions WHERE (course_task_id = $taskId OR (task_type = 'course' AND task_id = $taskId)) AND user_id = $userId");

        $stmt = $conn->prepare("DELETE FROM course_tasks WHERE id = ? AND user_id = ?");
        $stmt->bind_param('ii', $taskId, $userId);
        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        $targetRedirect = (!empty($returnUrl) && str_starts_with($returnUrl, '/') && !str_contains($returnUrl, '/tugas/detail')) ? $returnUrl : ('/kuliah/detail?id=' . $courseId . '&tab=tugas');

        if ($stmt->execute()) {
            flash('success', 'Tugas kuliah berhasil dihapus.');
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => true, 'message' => 'Tugas kuliah berhasil dihapus.', 'redirect' => $targetRedirect]);
                exit;
            }
        } else {
            flash('error', 'Gagal menghapus tugas kuliah.');
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => false, 'message' => 'Gagal menghapus tugas kuliah.']);
                exit;
            }
        }

        redirect($targetRedirect);
        break;

    case 'delete_org_task':
        $taskId = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $orgId = (int)($_GET['org_id'] ?? ($_POST['org_id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));

        if ($orgId <= 0 && $taskId > 0) {
            $tRow = $conn->query("SELECT org_id FROM org_tasks WHERE id = $taskId AND user_id = $userId")->fetch_assoc();
            if ($tRow) $orgId = (int)$tRow['org_id'];
        }

        // Bersihkan relasi uploads dan study_questions sebelum hapus tugas
        $conn->query("UPDATE uploads SET org_task_id = NULL WHERE org_task_id = $taskId AND user_id = $userId");
        $conn->query("DELETE FROM study_questions WHERE task_type = 'org' AND task_id = $taskId AND user_id = $userId");

        $stmt = $conn->prepare("DELETE FROM org_tasks WHERE id = ? AND user_id = ?");
        $stmt->bind_param('ii', $taskId, $userId);

        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        $targetRedirect = (!empty($returnUrl) && str_starts_with($returnUrl, '/') && !str_contains($returnUrl, '/tugas/detail')) ? $returnUrl : ('/organisasi/detail?id=' . $orgId . '&tab=tugas');

        if ($stmt->execute()) {
            flash('success', 'Tugas organisasi berhasil dihapus.');
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => true, 'message' => 'Tugas organisasi berhasil dihapus.', 'redirect' => $targetRedirect]);
                exit;
            }
        } else {
            flash('error', 'Gagal menghapus tugas organisasi.');
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => false, 'message' => 'Gagal menghapus tugas organisasi.']);
                exit;
            }
        }

        redirect($targetRedirect);
        break;

    case 'save_task_note':
        $type = sanitize($_POST['type'] ?? 'course');
        $taskId = (int)($_POST['id'] ?? 0);
        $catatan = sanitize($_POST['catatan'] ?? '');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        if ($type === 'org') {
            $stmt = $conn->prepare("UPDATE org_tasks SET catatan = ? WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sii', $catatan, $taskId, $userId);
            $stmt->execute();
            flash('success', 'Catatan tugas organisasi berhasil disimpan.');
        } else {
            $stmt = $conn->prepare("UPDATE course_tasks SET catatan = ? WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sii', $catatan, $taskId, $userId);
            $stmt->execute();
            flash('success', 'Catatan tugas kuliah berhasil disimpan.');
        }

        if (empty($returnUrl) || !str_starts_with($returnUrl, '/')) {
            $returnUrl = '/tugas/detail?type=' . $type . '&id=' . $taskId;
        }
        redirect($returnUrl);
        break;

    case 'save_upload_note':
        $id = (int)($_POST['id'] ?? 0);
        $catatan = sanitize($_POST['catatan'] ?? '');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '/dashboard/');

        $stmt = $conn->prepare("UPDATE uploads SET catatan = ? WHERE id = ? AND user_id = ?");
        $stmt->bind_param('sii', $catatan, $id, $userId);
        if ($stmt->execute()) {
            flash('success', 'Catatan berkas / materi berhasil disimpan.');
        } else {
            flash('error', 'Gagal memperbarui catatan berkas.');
        }

        if (!str_starts_with($returnUrl, '/')) {
            $returnUrl = '/dashboard/';
        }
        redirect($returnUrl);
        break;

    case 'add_question':
        $taskType = in_array($_POST['task_type'] ?? '', ['course', 'org', 'none']) ? $_POST['task_type'] : 'none';
        $taskId = !empty($_POST['task_id']) ? (int)$_POST['task_id'] : null;
        $courseId = !empty($_POST['course_id']) ? (int)$_POST['course_id'] : null;
        $orgId = !empty($_POST['org_id']) ? (int)$_POST['org_id'] : null;

        if (!empty($_POST['course_task_id'])) {
            $taskType = 'course';
            $taskId = (int)$_POST['course_task_id'];
        }

        // Paket ujian (UTS / UAS) yang dipilih pengguna
        $examId = !empty($_POST['exam_id']) ? (int)$_POST['exam_id'] : 0;
        $examCourseId = 0;
        if ($examId > 0) {
            $examRow = $conn->query("SELECT course_id FROM course_exams WHERE id = $examId AND user_id = $userId")->fetch_assoc();
            if ($examRow) {
                $examCourseId = (int)$examRow['course_id'];
                if (empty($courseId)) {
                    $courseId = $examCourseId;
                }
            } else {
                $examId = 0;
            }
        }
        if (empty($examId)) {
            $examId = null;
        }

        $pertanyaan = sanitize($_POST['pertanyaan'] ?? '');
        $jawaban = sanitize($_POST['jawaban'] ?? '');
        $catatan = sanitize($_POST['catatan'] ?? ($_POST['sumber'] ?? ''));
        $tingkat = in_array($_POST['tingkat_kesulitan'] ?? '', ['mudah', 'sedang', 'sulit']) ? $_POST['tingkat_kesulitan'] : 'sedang';
        $judul = sanitize($_POST['judul'] ?? '');
        $linkSoal = trim($_POST['link_soal'] ?? '');
        $linkJawaban = trim($_POST['link_jawaban'] ?? '');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        // Upload Direktori
        $uploadDir = __DIR__ . '/uploads/';
        if (!is_dir($uploadDir)) {
            @mkdir($uploadDir, 0755, true);
        }

        // Upload Berkas Soal
        $fileSoalName = null;
        $origFileSoal = null;
        if (isset($_FILES['file_soal']) && $_FILES['file_soal']['error'] === UPLOAD_ERR_OK) {
            $origFileSoal = sanitize($_FILES['file_soal']['name']);
            $ext = strtolower(pathinfo($origFileSoal, PATHINFO_EXTENSION));
            $safeBase = preg_replace('/[^a-z0-9_\-]/i', '_', pathinfo($origFileSoal, PATHINFO_FILENAME));
            $fileSoalName = 'soal_' . date('Ymd_His') . '_' . $userId . '_' . substr($safeBase, 0, 30) . '.' . $ext;
            @move_uploaded_file($_FILES['file_soal']['tmp_name'], $uploadDir . $fileSoalName);
        }

        // Upload Berkas Jawaban
        $fileJawabanName = null;
        $origFileJawaban = null;
        if (isset($_FILES['file_jawaban']) && $_FILES['file_jawaban']['error'] === UPLOAD_ERR_OK) {
            $origFileJawaban = sanitize($_FILES['file_jawaban']['name']);
            $ext = strtolower(pathinfo($origFileJawaban, PATHINFO_EXTENSION));
            $safeBase = preg_replace('/[^a-z0-9_\-]/i', '_', pathinfo($origFileJawaban, PATHINFO_FILENAME));
            $fileJawabanName = 'jawab_' . date('Ymd_His') . '_' . $userId . '_' . substr($safeBase, 0, 30) . '.' . $ext;
            @move_uploaded_file($_FILES['file_jawaban']['tmp_name'], $uploadDir . $fileJawabanName);
        }

        if (empty($judul)) {
            if (!empty($pertanyaan)) {
                $judul = mb_strimwidth(strip_tags($pertanyaan), 0, 50, '...');
            } elseif ($origFileSoal) {
                $judul = 'Soal: ' . $origFileSoal;
            } elseif ($origFileJawaban) {
                $judul = 'Jawaban: ' . $origFileJawaban;
            } else {
                $judul = 'Soal Latihan ' . date('d M Y');
            }
        }

        if (empty($pertanyaan) && empty($fileSoalName) && empty($linkSoal) && empty($fileJawabanName) && empty($linkJawaban)) {
            flash('error', 'Harap isi teks pertanyaan atau unggah file/tautan dokumen.');
            redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
            break;
        }

        $stmt = $conn->prepare("INSERT INTO study_questions 
            (user_id, course_id, org_id, task_type, task_id, judul, pertanyaan, file_soal, nama_file_soal, link_soal, jawaban, file_jawaban, nama_file_jawaban, link_jawaban, catatan, tingkat_kesulitan, exam_id) 
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)");
        $stmt->bind_param('iiisssssssssssssi', 
            $userId, $courseId, $orgId, $taskType, $taskId, $judul, $pertanyaan, 
            $fileSoalName, $origFileSoal, $linkSoal, 
            $jawaban, $fileJawabanName, $origFileJawaban, $linkJawaban, 
            $catatan, $tingkat, $examId);
        if ($stmt->execute()) {
            flash('success', 'Soal & jawaban berhasil disimpan.');
        } else {
            flash('error', 'Gagal menyimpan soal: ' . $conn->error);
        }

        if (empty($returnUrl) || !str_starts_with($returnUrl, '/')) {
            if ($taskType === 'course' && !empty($taskId) && $taskId > 0) {
                $returnUrl = '/tugas/detail?type=course&id=' . $taskId;
            } elseif (!empty($courseId) && $courseId > 0) {
                $returnUrl = '/kuliah/detail?id=' . $courseId . '&tab=files';
            } else {
                $returnUrl = '/dashboard/';
            }
        }
        redirect($returnUrl);
        break;

    case 'edit_question':
        $id = (int)($_POST['id'] ?? 0);
        $pertanyaan = sanitize($_POST['pertanyaan'] ?? '');
        $jawaban = sanitize($_POST['jawaban'] ?? '');
        $catatan = sanitize($_POST['catatan'] ?? ($_POST['sumber'] ?? ''));
        $tingkat = in_array($_POST['tingkat_kesulitan'] ?? '', ['mudah', 'sedang', 'sulit']) ? $_POST['tingkat_kesulitan'] : 'sedang';
        $judul = sanitize($_POST['judul'] ?? '');
        $linkSoal = trim($_POST['link_soal'] ?? '');
        $linkJawaban = trim($_POST['link_jawaban'] ?? '');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        // Support updating task link
        $hasTaskInput = isset($_POST['task_id']) || isset($_POST['course_task_id']);
        $taskId = !empty($_POST['course_task_id']) ? (int)$_POST['course_task_id'] : (!empty($_POST['task_id']) ? (int)$_POST['task_id'] : null);
        $taskType = !empty($taskId) ? sanitize($_POST['task_type'] ?? 'course') : 'none';

        if ($id <= 0) {
            flash('error', 'ID Soal tidak valid.');
            redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
            break;
        }

        // Ambil data existing
        $existingQ = $conn->query("SELECT * FROM study_questions WHERE id = $id AND user_id = $userId")->fetch_assoc();
        if (!$existingQ) {
            flash('error', 'Data soal tidak ditemukan.');
            redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
            break;
        }

        $uploadDir = __DIR__ . '/uploads/';
        if (!is_dir($uploadDir)) {
            @mkdir($uploadDir, 0755, true);
        }

        // Handle File Soal
        $fileSoalName = $existingQ['file_soal'];
        $origFileSoal = $existingQ['nama_file_soal'];
        if (!empty($_POST['hapus_file_soal'])) {
            $fileSoalName = null;
            $origFileSoal = null;
        }
        if (isset($_FILES['file_soal']) && $_FILES['file_soal']['error'] === UPLOAD_ERR_OK) {
            $origFileSoal = sanitize($_FILES['file_soal']['name']);
            $ext = strtolower(pathinfo($origFileSoal, PATHINFO_EXTENSION));
            $safeBase = preg_replace('/[^a-z0-9_\-]/i', '_', pathinfo($origFileSoal, PATHINFO_FILENAME));
            $fileSoalName = 'soal_' . date('Ymd_His') . '_' . $userId . '_' . substr($safeBase, 0, 30) . '.' . $ext;
            @move_uploaded_file($_FILES['file_soal']['tmp_name'], $uploadDir . $fileSoalName);
        }

        // Handle File Jawaban
        $fileJawabanName = $existingQ['file_jawaban'];
        $origFileJawaban = $existingQ['nama_file_jawaban'];
        if (!empty($_POST['hapus_file_jawaban'])) {
            $fileJawabanName = null;
            $origFileJawaban = null;
        }
        if (isset($_FILES['file_jawaban']) && $_FILES['file_jawaban']['error'] === UPLOAD_ERR_OK) {
            $origFileJawaban = sanitize($_FILES['file_jawaban']['name']);
            $ext = strtolower(pathinfo($origFileJawaban, PATHINFO_EXTENSION));
            $safeBase = preg_replace('/[^a-z0-9_\-]/i', '_', pathinfo($origFileJawaban, PATHINFO_FILENAME));
            $fileJawabanName = 'jawab_' . date('Ymd_His') . '_' . $userId . '_' . substr($safeBase, 0, 30) . '.' . $ext;
            @move_uploaded_file($_FILES['file_jawaban']['tmp_name'], $uploadDir . $fileJawabanName);
        }

        if (empty($judul)) {
            $judul = !empty($existingQ['judul']) ? $existingQ['judul'] : (!empty($pertanyaan) ? mb_strimwidth(strip_tags($pertanyaan), 0, 50, '...') : ($origFileSoal ?: 'Soal & Jawaban'));
        }

        if ($hasTaskInput) {
            $courseId = !empty($_POST['course_id']) ? (int)$_POST['course_id'] : (!empty($existingQ['course_id']) ? (int)$existingQ['course_id'] : null);
            $orgId = !empty($_POST['org_id']) ? (int)$_POST['org_id'] : (!empty($existingQ['org_id']) ? (int)$existingQ['org_id'] : null);

            if ($taskId === null || $taskId <= 0) {
                $stmt = $conn->prepare("UPDATE study_questions SET 
                    judul = ?, pertanyaan = ?, file_soal = ?, nama_file_soal = ?, link_soal = ?, 
                    jawaban = ?, file_jawaban = ?, nama_file_jawaban = ?, link_jawaban = ?, 
                    catatan = ?, tingkat_kesulitan = ?, task_type = 'none', task_id = NULL 
                    WHERE id = ? AND user_id = ?");
                $stmt->bind_param('sssssssssssii', 
                    $judul, $pertanyaan, $fileSoalName, $origFileSoal, $linkSoal, 
                    $jawaban, $fileJawabanName, $origFileJawaban, $linkJawaban, 
                    $catatan, $tingkat, 
                    $id, $userId);
            } else {
                $stmt = $conn->prepare("UPDATE study_questions SET 
                    judul = ?, pertanyaan = ?, file_soal = ?, nama_file_soal = ?, link_soal = ?, 
                    jawaban = ?, file_jawaban = ?, nama_file_jawaban = ?, link_jawaban = ?, 
                    catatan = ?, tingkat_kesulitan = ?, task_type = ?, task_id = ?, 
                    course_id = ?, org_id = ? 
                    WHERE id = ? AND user_id = ?");
                $stmt->bind_param('ssssssssssssiiiii', 
                    $judul, $pertanyaan, $fileSoalName, $origFileSoal, $linkSoal, 
                    $jawaban, $fileJawabanName, $origFileJawaban, $linkJawaban, 
                    $catatan, $tingkat, $taskType, $taskId, 
                    $courseId, $orgId, 
                    $id, $userId);
            }
        } else {
            $stmt = $conn->prepare("UPDATE study_questions SET 
                judul = ?, pertanyaan = ?, file_soal = ?, nama_file_soal = ?, link_soal = ?, 
                jawaban = ?, file_jawaban = ?, nama_file_jawaban = ?, link_jawaban = ?, 
                catatan = ?, tingkat_kesulitan = ? 
                WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sssssssssssii', 
                $judul, $pertanyaan, $fileSoalName, $origFileSoal, $linkSoal, 
                $jawaban, $fileJawabanName, $origFileJawaban, $linkJawaban, 
                $catatan, $tingkat, 
                $id, $userId);
        }

        // Perbarui paket ujian (UTS / UAS) jika field-nya dikirim dari modal
        if (isset($_POST['exam_id'])) {
            $examId = (int)$_POST['exam_id'];
            if ($examId > 0) {
                $examRow = $conn->query("SELECT course_id FROM course_exams WHERE id = $examId AND user_id = $userId")->fetch_assoc();
                if ($examRow) {
                    $examCourseId = (int)$examRow['course_id'];
                    $updExam = $conn->prepare("UPDATE study_questions SET exam_id = ?, course_id = COALESCE(course_id, ?) WHERE id = ? AND user_id = ?");
                    $updExam->bind_param('iiii', $examId, $examCourseId, $id, $userId);
                    $updExam->execute();
                }
            } else {
                $updExam = $conn->prepare("UPDATE study_questions SET exam_id = NULL WHERE id = ? AND user_id = ?");
                $updExam->bind_param('ii', $id, $userId);
                $updExam->execute();
            }
        }

        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        $rawRedirect = !empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/';
        $targetRedirect = (defined('BASE_URL') && BASE_URL !== '' && !str_starts_with($rawRedirect, BASE_URL)) ? (BASE_URL . $rawRedirect) : $rawRedirect;

        if ($stmt->execute()) {
            flash('success', 'Soal & jawaban berhasil diperbarui.');
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => true, 'message' => 'Soal & jawaban berhasil diperbarui.', 'redirect' => $targetRedirect]);
                exit;
            }
        } else {
            $err = $conn->error ?: $stmt->error;
            flash('error', 'Gagal memperbarui soal: ' . $err);
            if ($isAjax) {
                header('Content-Type: application/json; charset=utf-8');
                echo json_encode(['success' => false, 'message' => 'Gagal memperbarui soal: ' . $err]);
                exit;
            }
        }

        redirect($rawRedirect);
        break;

    case 'link_question_task':
        $id = (int)($_POST['id'] ?? 0);
        $taskId = !empty($_POST['task_id']) ? (int)$_POST['task_id'] : (!empty($_POST['course_task_id']) ? (int)$_POST['course_task_id'] : null);
        $taskType = !empty($taskId) ? sanitize($_POST['task_type'] ?? 'course') : 'none';
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        $targetRedirect = !empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/';

        if ($id > 0) {
            if ($taskId === null || $taskId <= 0) {
                $stmt = $conn->prepare("UPDATE study_questions SET task_type = 'none', task_id = NULL WHERE id = ? AND user_id = ?");
                $stmt->bind_param('ii', $id, $userId);
            } else {
                $stmt = $conn->prepare("UPDATE study_questions SET task_type = ?, task_id = ? WHERE id = ? AND user_id = ?");
                $stmt->bind_param('siii', $taskType, $taskId, $id, $userId);
            }
            if ($stmt->execute()) {
                $msg = $taskId ? 'Soal berhasil ditautkan ke tugas.' : 'Tautan tugas dilepas. Soal kini berstatus latihan mandiri.';
                flash('success', $msg);
                if ($isAjax) {
                    header('Content-Type: application/json; charset=utf-8');
                    echo json_encode(['success' => true, 'message' => $msg, 'redirect' => $targetRedirect]);
                    exit;
                }
            } else {
                $err = $conn->error ?: $stmt->error;
                flash('error', 'Gagal memperbarui tautan tugas: ' . $err);
                if ($isAjax) {
                    header('Content-Type: application/json; charset=utf-8');
                    echo json_encode(['success' => false, 'message' => 'Gagal memperbarui tautan tugas: ' . $err]);
                    exit;
                }
            }
        }
        redirect($targetRedirect);
        break;

    case 'link_upload_task':
        $id = (int)($_POST['id'] ?? 0);
        $courseTaskId = !empty($_POST['course_task_id']) ? (int)$_POST['course_task_id'] : null;
        $orgTaskId = !empty($_POST['org_task_id']) ? (int)$_POST['org_task_id'] : null;
        if (isset($_POST['task_link'])) {
            $tLink = trim($_POST['task_link']);
            if (empty($tLink)) {
                $courseTaskId = null;
                $orgTaskId = null;
            } elseif (str_starts_with($tLink, 'course_')) {
                $courseTaskId = (int)substr($tLink, 7);
                $orgTaskId = null;
            } elseif (str_starts_with($tLink, 'org_')) {
                $orgTaskId = (int)substr($tLink, 4);
                $courseTaskId = null;
            }
        }
        $catatan = isset($_POST['catatan']) ? sanitize($_POST['catatan']) : null;
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        if ($id > 0) {
            if ($catatan !== null) {
                $stmt = $conn->prepare("UPDATE uploads SET course_task_id = ?, org_task_id = ?, catatan = ? WHERE id = ? AND user_id = ?");
                $stmt->bind_param('iisii', $courseTaskId, $orgTaskId, $catatan, $id, $userId);
            } else {
                $stmt = $conn->prepare("UPDATE uploads SET course_task_id = ?, org_task_id = ? WHERE id = ? AND user_id = ?");
                $stmt->bind_param('iiii', $courseTaskId, $orgTaskId, $id, $userId);
            }
            if ($stmt->execute()) {
                if ($courseTaskId || $orgTaskId) {
                    flash('success', 'Materi/berkas berhasil ditautkan ke tugas.');
                } else {
                    flash('success', 'Tautan tugas dilepas. Berkas kini menjadi materi umum.');
                }
            } else {
                flash('error', 'Gagal memperbarui tautan berkas.');
            }
        }
        redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
        break;

    case 'edit_materi':
        $id = (int)($_POST['id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $catatan = sanitize($_POST['catatan'] ?? '');
        $linkUrl = trim($_POST['link_url'] ?? '');
        $courseTaskId = !empty($_POST['course_task_id']) ? (int)$_POST['course_task_id'] : null;
        $orgTaskId = !empty($_POST['org_task_id']) ? (int)$_POST['org_task_id'] : null;
        if (isset($_POST['task_link'])) {
            $tLink = trim($_POST['task_link']);
            if (empty($tLink)) {
                $courseTaskId = null;
                $orgTaskId = null;
            } elseif (str_starts_with($tLink, 'course_')) {
                $courseTaskId = (int)substr($tLink, 7);
                $orgTaskId = null;
            } elseif (str_starts_with($tLink, 'org_')) {
                $orgTaskId = (int)substr($tLink, 4);
                $courseTaskId = null;
            }
        }
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        if ($id <= 0 || empty($judul)) {
            flash('error', 'Judul materi wajib diisi.');
            redirect(!empty($returnUrl) ? $returnUrl : '/dashboard/');
            break;
        }

        $existing = $conn->query("SELECT * FROM uploads WHERE id = $id AND user_id = $userId")->fetch_assoc();
        if (!$existing) {
            flash('error', 'Materi tidak ditemukan.');
            redirect(!empty($returnUrl) ? $returnUrl : '/dashboard/');
            break;
        }

        if (!empty($linkUrl) && !preg_match('~^(?:f|ht)tps?://~i', $linkUrl)) {
            $linkUrl = 'https://' . $linkUrl;
        }

        $filePath = $existing['path_file'];
        $fileName = $existing['nama_file'];
        $fileSize = $existing['ukuran_file'];
        $mimeType = $existing['mime_type'];

        // Cek jika pengguna memilih hapus berkas fisik
        if (!empty($_POST['hapus_file'])) {
            if (!empty($filePath) && file_exists(__DIR__ . '/uploads/' . $filePath)) {
                @unlink(__DIR__ . '/uploads/' . $filePath);
            }
            $filePath = null;
            $fileName = null;
            $fileSize = 0;
            $mimeType = !empty($linkUrl) ? 'url' : null;
        }

        // Cek jika pengguna mengunggah berkas pengganti
        if (isset($_FILES['file']) && $_FILES['file']['error'] === UPLOAD_ERR_OK) {
            $uploadDir = __DIR__ . '/uploads/';
            if (!is_dir($uploadDir)) {
                @mkdir($uploadDir, 0755, true);
            }
            if (!empty($filePath) && file_exists($uploadDir . $filePath)) {
                @unlink($uploadDir . $filePath);
            }
            $origName = sanitize($_FILES['file']['name']);
            $fileSize = (int)$_FILES['file']['size'];
            $ext = strtolower(pathinfo($origName, PATHINFO_EXTENSION));
            $safeBase = preg_replace('/[^a-z0-9_\-]/i', '_', pathinfo($origName, PATHINFO_FILENAME));
            $savedName = 'materi_' . date('Ymd_His') . '_' . $userId . '_' . substr($safeBase, 0, 30) . '.' . $ext;
            
            if (@move_uploaded_file($_FILES['file']['tmp_name'], $uploadDir . $savedName)) {
                $filePath = $savedName;
                $fileName = $origName;
                $mimeType = function_exists('mime_content_type') ? @mime_content_type($uploadDir . $savedName) : 'application/octet-stream';
            }
        }

        if ($courseTaskId !== null) {
            $stmt = $conn->prepare("UPDATE uploads SET judul = ?, catatan = ?, link_url = ?, path_file = ?, nama_file = ?, ukuran_file = ?, mime_type = ?, course_task_id = ?, org_task_id = NULL WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sssssisiii', $judul, $catatan, $linkUrl, $filePath, $fileName, $fileSize, $mimeType, $courseTaskId, $id, $userId);
        } elseif ($orgTaskId !== null) {
            $stmt = $conn->prepare("UPDATE uploads SET judul = ?, catatan = ?, link_url = ?, path_file = ?, nama_file = ?, ukuran_file = ?, mime_type = ?, course_task_id = NULL, org_task_id = ? WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sssssisiii', $judul, $catatan, $linkUrl, $filePath, $fileName, $fileSize, $mimeType, $orgTaskId, $id, $userId);
        } else {
            $stmt = $conn->prepare("UPDATE uploads SET judul = ?, catatan = ?, link_url = ?, path_file = ?, nama_file = ?, ukuran_file = ?, mime_type = ?, course_task_id = NULL, org_task_id = NULL WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sssssisii', $judul, $catatan, $linkUrl, $filePath, $fileName, $fileSize, $mimeType, $id, $userId);
        }
        $updateSuccess = $stmt && $stmt->execute();
        if ($updateSuccess) {
            flash('success', 'Materi berhasil diperbarui.');
        } else {
            flash('error', 'Gagal memperbarui materi: ' . ($conn->error ?: ($stmt ? $stmt->error : 'Database error')));
        }

        if (isset($_POST['extra_links_text'])) {
            $rawLines = explode("\n", $_POST['extra_links_text']);
            $parsedExtra = [];
            foreach ($rawLines as $l) {
                $l = trim($l);
                if (empty($l)) continue;
                $parts = explode('|', $l, 2);
                if (count($parts) === 2) {
                    $eTitle = trim($parts[0]);
                    $eUrl = trim($parts[1]);
                } else {
                    $eUrl = $l;
                    $eTitle = parse_url($eUrl, PHP_URL_HOST) ?: 'Tautan Eksternal';
                }
                if (!preg_match('~^(?:f|ht)tps?://~i', $eUrl)) {
                    $eUrl = 'https://' . $eUrl;
                }
                $parsedExtra[] = [
                    'id' => uniqid('lnk_'),
                    'title' => $eTitle,
                    'url' => $eUrl,
                    'created_at' => date('Y-m-d H:i:s')
                ];
            }
            $jsonParsed = !empty($parsedExtra) ? json_encode($parsedExtra) : null;
            if ($jsonParsed !== null) {
                $stmtExtra = $conn->prepare("UPDATE uploads SET extra_links = ? WHERE id = ? AND user_id = ?");
                $stmtExtra->bind_param('sii', $jsonParsed, $id, $userId);
                $stmtExtra->execute();
            } else {
                $conn->query("UPDATE uploads SET extra_links = NULL WHERE id = $id AND user_id = $userId");
            }
        }

        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        // Paket ujian (UTS / UAS) untuk materi kuliah
        if (isset($_POST['exam_id'])) {
            $examId = (int)$_POST['exam_id'];
            $examCourseId = 0;
            if ($examId > 0) {
                $examRow = $conn->query("SELECT course_id FROM course_exams WHERE id = $examId AND user_id = $userId")->fetch_assoc();
                if ($examRow) {
                    $examCourseId = (int)$examRow['course_id'];
                } else {
                    $examId = 0;
                }
            }
            $existingCourseId = (int)($existing['course_id'] ?? 0);
            $isOrgMateri = !empty($existing['org_id']);
            if ($examId > 0 && $examCourseId > 0 && !$isOrgMateri && ($existingCourseId === 0 || $existingCourseId === $examCourseId)) {
                $updExam = $conn->prepare("UPDATE uploads SET exam_id = ?, course_id = COALESCE(course_id, ?) WHERE id = ? AND user_id = ?");
                $updExam->bind_param('iiii', $examId, $examCourseId, $id, $userId);
                $updExam->execute();
            } else {
                $updExam = $conn->prepare("UPDATE uploads SET exam_id = NULL WHERE id = ? AND user_id = ?");
                $updExam->bind_param('ii', $id, $userId);
                $updExam->execute();
            }
        }

        $targetRedirect = !empty($returnUrl) ? $returnUrl : '/materi/detail?id=' . $id;

        if ($isAjax) {
            header('Content-Type: application/json; charset=utf-8');
            echo json_encode([
                'success' => $updateSuccess,
                'message' => $updateSuccess ? 'Materi berhasil diperbarui.' : 'Gagal memperbarui materi.',
                'redirect' => $targetRedirect
            ]);
            exit;
        }

        redirect($targetRedirect);
        break;

    case 'save_materi_note':
        $id = (int)($_POST['id'] ?? 0);
        $catatan = sanitize($_POST['catatan'] ?? '');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        if ($id > 0) {
            $stmt = $conn->prepare("UPDATE uploads SET catatan = ? WHERE id = ? AND user_id = ?");
            $stmt->bind_param('sii', $catatan, $id, $userId);
            if ($stmt->execute()) {
                flash('success', 'Catatan materi berhasil disimpan.');
            } else {
                flash('error', 'Gagal menyimpan catatan.');
            }
        }
        if (isset($_POST['extra_links_text'])) {
            $rawLines = explode("\n", $_POST['extra_links_text']);
            $parsedExtra = [];
            foreach ($rawLines as $l) {
                $l = trim($l);
                if (empty($l)) continue;
                $parts = explode('|', $l, 2);
                if (count($parts) === 2) {
                    $eTitle = trim($parts[0]);
                    $eUrl = trim($parts[1]);
                } else {
                    $eUrl = $l;
                    $eTitle = parse_url($eUrl, PHP_URL_HOST) ?: 'Tautan Eksternal';
                }
                if (!preg_match('~^(?:f|ht)tps?://~i', $eUrl)) {
                    $eUrl = 'https://' . $eUrl;
                }
                $parsedExtra[] = [
                    'id' => uniqid('lnk_'),
                    'title' => $eTitle,
                    'url' => $eUrl,
                    'created_at' => date('Y-m-d H:i:s')
                ];
            }
            $jsonParsed = !empty($parsedExtra) ? json_encode($parsedExtra) : null;
            if ($jsonParsed !== null) {
                $stmtExtra = $conn->prepare("UPDATE uploads SET extra_links = ? WHERE id = ? AND user_id = ?");
                $stmtExtra->bind_param('sii', $jsonParsed, $id, $userId);
                $stmtExtra->execute();
            } else {
                $conn->query("UPDATE uploads SET extra_links = NULL WHERE id = $id AND user_id = $userId");
            }
        }

        redirect(!empty($returnUrl) ? $returnUrl : '/materi/detail?id=' . $id);
        break;

    case 'add_materi_extra_link':
        $id = (int)($_POST['id'] ?? 0);
        $linkTitle = sanitize($_POST['link_title'] ?? '');
        $linkUrl = trim($_POST['link_url'] ?? '');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        if ($id > 0 && !empty($linkUrl)) {
            if (!preg_match('~^(?:f|ht)tps?://~i', $linkUrl)) {
                $linkUrl = 'https://' . $linkUrl;
            }
            if (empty($linkTitle)) {
                $linkTitle = parse_url($linkUrl, PHP_URL_HOST) ?: 'Tautan Eksternal';
            }
            $existing = $conn->query("SELECT extra_links FROM uploads WHERE id = $id AND user_id = $userId")->fetch_assoc();
            if ($existing) {
                $extraLinks = !empty($existing['extra_links']) ? json_decode($existing['extra_links'], true) : [];
                if (!is_array($extraLinks)) $extraLinks = [];
                $extraLinks[] = [
                    'id' => uniqid('lnk_'),
                    'title' => $linkTitle,
                    'url' => $linkUrl,
                    'created_at' => date('Y-m-d H:i:s')
                ];
                $jsonLinks = json_encode($extraLinks);
                $stmt = $conn->prepare("UPDATE uploads SET extra_links = ? WHERE id = ? AND user_id = ?");
                $stmt->bind_param('sii', $jsonLinks, $id, $userId);
                $stmt->execute();
                flash('success', 'Tautan referensi berhasil ditambahkan.');
            }
        }
        if (isset($_POST['extra_links_text'])) {
            $rawLines = explode("\n", $_POST['extra_links_text']);
            $parsedExtra = [];
            foreach ($rawLines as $l) {
                $l = trim($l);
                if (empty($l)) continue;
                $parts = explode('|', $l, 2);
                if (count($parts) === 2) {
                    $eTitle = trim($parts[0]);
                    $eUrl = trim($parts[1]);
                } else {
                    $eUrl = $l;
                    $eTitle = parse_url($eUrl, PHP_URL_HOST) ?: 'Tautan Eksternal';
                }
                if (!preg_match('~^(?:f|ht)tps?://~i', $eUrl)) {
                    $eUrl = 'https://' . $eUrl;
                }
                $parsedExtra[] = [
                    'id' => uniqid('lnk_'),
                    'title' => $eTitle,
                    'url' => $eUrl,
                    'created_at' => date('Y-m-d H:i:s')
                ];
            }
            $jsonParsed = !empty($parsedExtra) ? json_encode($parsedExtra) : null;
            if ($jsonParsed !== null) {
                $stmtExtra = $conn->prepare("UPDATE uploads SET extra_links = ? WHERE id = ? AND user_id = ?");
                $stmtExtra->bind_param('sii', $jsonParsed, $id, $userId);
                $stmtExtra->execute();
            } else {
                $conn->query("UPDATE uploads SET extra_links = NULL WHERE id = $id AND user_id = $userId");
            }
        }

        redirect(!empty($returnUrl) ? $returnUrl : '/materi/detail?id=' . $id);
        break;

    case 'delete_materi_extra_link':
        $id = (int)($_POST['id'] ?? ($_GET['id'] ?? 0));
        $linkId = sanitize($_POST['link_id'] ?? ($_GET['link_id'] ?? ''));
        $returnUrl = cleanReturnUrl($_POST['return'] ?? ($_GET['return'] ?? ''));

        if ($id > 0 && !empty($linkId)) {
            $existing = $conn->query("SELECT extra_links FROM uploads WHERE id = $id AND user_id = $userId")->fetch_assoc();
            if ($existing && !empty($existing['extra_links'])) {
                $extraLinks = json_decode($existing['extra_links'], true);
                if (is_array($extraLinks)) {
                    $filtered = array_filter($extraLinks, fn($item) => ($item['id'] ?? '') !== $linkId);
                    $jsonLinks = json_encode(array_values($filtered));
                    $stmt = $conn->prepare("UPDATE uploads SET extra_links = ? WHERE id = ? AND user_id = ?");
                    $stmt->bind_param('sii', $jsonLinks, $id, $userId);
                    $stmt->execute();
                    flash('success', 'Tautan referensi berhasil dihapus.');
                }
            }
        }
        if (isset($_POST['extra_links_text'])) {
            $rawLines = explode("\n", $_POST['extra_links_text']);
            $parsedExtra = [];
            foreach ($rawLines as $l) {
                $l = trim($l);
                if (empty($l)) continue;
                $parts = explode('|', $l, 2);
                if (count($parts) === 2) {
                    $eTitle = trim($parts[0]);
                    $eUrl = trim($parts[1]);
                } else {
                    $eUrl = $l;
                    $eTitle = parse_url($eUrl, PHP_URL_HOST) ?: 'Tautan Eksternal';
                }
                if (!preg_match('~^(?:f|ht)tps?://~i', $eUrl)) {
                    $eUrl = 'https://' . $eUrl;
                }
                $parsedExtra[] = [
                    'id' => uniqid('lnk_'),
                    'title' => $eTitle,
                    'url' => $eUrl,
                    'created_at' => date('Y-m-d H:i:s')
                ];
            }
            $jsonParsed = !empty($parsedExtra) ? json_encode($parsedExtra) : null;
            if ($jsonParsed !== null) {
                $stmtExtra = $conn->prepare("UPDATE uploads SET extra_links = ? WHERE id = ? AND user_id = ?");
                $stmtExtra->bind_param('sii', $jsonParsed, $id, $userId);
                $stmtExtra->execute();
            } else {
                $conn->query("UPDATE uploads SET extra_links = NULL WHERE id = $id AND user_id = $userId");
            }
        }

        redirect(!empty($returnUrl) ? $returnUrl : '/materi/detail?id=' . $id);
        break;

    case 'delete_question':
        $id = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));
        $isAjax = (!empty($_SERVER['HTTP_X_REQUESTED_WITH']) && strtolower($_SERVER['HTTP_X_REQUESTED_WITH']) === 'xmlhttprequest') || isset($_POST['ajax']) || isset($_GET['ajax']);
        $targetRedirect = !empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/';

        if ($id > 0) {
            $stmt = $conn->prepare("DELETE FROM study_questions WHERE id = ? AND user_id = ?");
            $stmt->bind_param('ii', $id, $userId);
            if ($stmt->execute()) {
                flash('success', 'Soal & jawaban berhasil dihapus.');
                if ($isAjax) {
                    header('Content-Type: application/json; charset=utf-8');
                    echo json_encode(['success' => true, 'message' => 'Soal & jawaban berhasil dihapus.', 'redirect' => $targetRedirect]);
                    exit;
                }
            } else {
                flash('error', 'Gagal menghapus soal.');
                if ($isAjax) {
                    header('Content-Type: application/json; charset=utf-8');
                    echo json_encode(['success' => false, 'message' => 'Gagal menghapus soal.']);
                    exit;
                }
            }
        }

        redirect($targetRedirect);
        break;

    case 'add_org_material':
        $orgId = (int)($_POST['org_id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $tipe = in_array($_POST['tipe'] ?? '', ['notulensi', 'materi', 'panduan', 'dokumen', 'lainnya']) ? $_POST['tipe'] : 'notulensi';
        $konten = sanitize($_POST['konten'] ?? '');
        $linkUrl = trim($_POST['link_url'] ?? ($_POST['file_url'] ?? ''));
        $tanggal = !empty($_POST['tanggal']) ? sanitize($_POST['tanggal']) : date('Y-m-d');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        $orgCheck = $conn->query("SELECT id FROM organisations WHERE id = $orgId AND user_id = $userId")->fetch_assoc();
        if (!$orgCheck || empty($judul)) {
            flash('error', 'Judul materi / notulensi wajib diisi.');
            redirect('/organisasi/detail?id=' . $orgId . '&tab=materi');
            break;
        }

        if (!empty($linkUrl) && !preg_match('~^(?:f|ht)tps?://~i', $linkUrl)) {
            $linkUrl = 'https://' . $linkUrl;
        }

        $stmt = $conn->prepare("INSERT INTO org_materials (org_id, user_id, judul, tipe, konten, link_url, tanggal) VALUES (?, ?, ?, ?, ?, ?, ?)");
        $stmt->bind_param('iisssss', $orgId, $userId, $judul, $tipe, $konten, $linkUrl, $tanggal);
        if ($stmt->execute()) {
            flash('success', ucfirst($tipe) . ' organisasi berhasil disimpan.');
        } else {
            flash('error', 'Gagal menyimpan notulensi / materi.');
        }

        if (empty($returnUrl) || !str_starts_with($returnUrl, '/')) {
            $returnUrl = '/organisasi/detail?id=' . $orgId . '&tab=materi';
        }
        redirect($returnUrl);
        break;

    case 'edit_org_material':
        $id = (int)($_POST['id'] ?? 0);
        $orgId = (int)($_POST['org_id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $tipe = in_array($_POST['tipe'] ?? '', ['notulensi', 'materi', 'panduan', 'dokumen', 'lainnya']) ? $_POST['tipe'] : 'notulensi';
        $konten = sanitize($_POST['konten'] ?? '');
        $linkUrl = trim($_POST['link_url'] ?? ($_POST['file_url'] ?? ''));
        $tanggal = !empty($_POST['tanggal']) ? sanitize($_POST['tanggal']) : date('Y-m-d');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        if ($id <= 0 || empty($judul)) {
            flash('error', 'Data materi / notulensi tidak valid.');
            redirect('/organisasi/detail?id=' . $orgId . '&tab=materi');
            break;
        }

        if (!empty($linkUrl) && !preg_match('~^(?:f|ht)tps?://~i', $linkUrl)) {
            $linkUrl = 'https://' . $linkUrl;
        }

        $stmt = $conn->prepare("UPDATE org_materials SET judul = ?, tipe = ?, konten = ?, link_url = ?, tanggal = ? WHERE id = ? AND user_id = ?");
        $stmt->bind_param('sssssii', $judul, $tipe, $konten, $linkUrl, $tanggal, $id, $userId);
        if ($stmt->execute()) {
            flash('success', ucfirst($tipe) . ' berhasil diperbarui.');
        } else {
            flash('error', 'Gagal memperbarui notulensi / materi.');
        }

        if (empty($returnUrl) || !str_starts_with($returnUrl, '/')) {
            $returnUrl = '/organisasi/detail?id=' . $orgId . '&tab=materi';
        }
        redirect($returnUrl);
        break;

    case 'delete_org_material':
        $id = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $orgId = (int)($_GET['org_id'] ?? ($_POST['org_id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));

        if ($id > 0) {
            $deleted = false;
            $checkOm = $conn->query("SELECT id, org_id FROM org_materials WHERE id = $id AND user_id = $userId")->fetch_assoc();
            if ($checkOm) {
                if (!$orgId) $orgId = (int)$checkOm['org_id'];
                $conn->query("DELETE FROM org_materials WHERE id = $id AND user_id = $userId");
                $deleted = true;
            }
            if (!$deleted) {
                $checkUp = $conn->query("SELECT id, org_id, path_file FROM uploads WHERE id = $id AND user_id = $userId")->fetch_assoc();
                if ($checkUp) {
                    if (!$orgId) $orgId = (int)$checkUp['org_id'];
                    $filePath = __DIR__ . '/uploads/' . $checkUp['path_file'];
                    if (!empty($checkUp['path_file']) && file_exists($filePath)) {
                        @unlink($filePath);
                    }
                    $conn->query("DELETE FROM uploads WHERE id = $id AND user_id = $userId");
                    $deleted = true;
                }
            }

            if ($deleted) {
                flash('success', 'Materi / notulensi berhasil dihapus.');
            } else {
                flash('error', 'Data tidak ditemukan atau sudah dihapus.');
            }
        } else {
            flash('error', 'ID materi tidak valid.');
        }

        if (!empty($returnUrl) && str_starts_with($returnUrl, '/')) {
            redirect($returnUrl);
        } else {
            redirect('/organisasi/detail?id=' . $orgId . '&tab=materi');
        }
        break;

    case 'save_exam':
        $courseId = (int)($_POST['course_id'] ?? 0);
        $examId = (int)($_POST['id'] ?? 0);
        $tipe = in_array($_POST['tipe'] ?? '', ['uts', 'uas']) ? $_POST['tipe'] : 'uts';
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        $targetReturn = !empty($returnUrl) && str_starts_with($returnUrl, '/')
            ? $returnUrl
            : '/kuliah/detail?id=' . $courseId . '&tab=ujian';

        $courseCheck = $conn->query("SELECT id FROM courses WHERE id = $courseId AND user_id = $userId")->fetch_assoc();
        if (!$courseCheck || empty($judul)) {
            flash('error', 'Judul paket ujian wajib diisi.');
            redirect($targetReturn);
            break;
        }

        $tanggal = trim($_POST['tanggal'] ?? '');
        if (!empty($tanggal)) {
            $tanggal = str_replace('T', ' ', $tanggal);
            if (strlen($tanggal) === 16) {
                $tanggal .= ':00';
            }
            if (!preg_match('/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/', $tanggal)) {
                $tanggal = null;
            }
        } else {
            $tanggal = null;
        }

        if ($examId > 0) {
            $stmt = $conn->prepare("UPDATE course_exams SET judul = ?, tanggal = ?, deskripsi = ? WHERE id = ? AND course_id = ? AND user_id = ?");
            $stmt->bind_param('sssiii', $judul, $tanggal, $deskripsi, $examId, $courseId, $userId);
        } else {
            // UNIQUE (course_id, tipe) menjamin hanya 1 paket UTS & 1 paket UAS per kuliah
            $stmt = $conn->prepare("INSERT INTO course_exams (course_id, user_id, tipe, judul, tanggal, deskripsi) VALUES (?, ?, ?, ?, ?, ?)
                ON DUPLICATE KEY UPDATE judul = VALUES(judul), tanggal = VALUES(tanggal), deskripsi = VALUES(deskripsi)");
            $stmt->bind_param('iissss', $courseId, $userId, $tipe, $judul, $tanggal, $deskripsi);
        }

        if ($stmt && $stmt->execute()) {
            flash('success', 'Paket ' . strtoupper($tipe) . ' berhasil disimpan.');
        } else {
            flash('error', 'Gagal menyimpan paket ujian: ' . ($conn->error ?: ($stmt ? $stmt->error : 'Database error')));
        }
        redirect($targetReturn);
        break;

    case 'save_exam_links':
        $courseId = (int)($_POST['course_id'] ?? 0);
        $examId = (int)($_POST['exam_id'] ?? 0);
        $uploadIds = array_values(array_unique(array_filter(array_map('intval', (array)($_POST['upload_ids'] ?? [])))));
        $questionIds = array_values(array_unique(array_filter(array_map('intval', (array)($_POST['question_ids'] ?? [])))));
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        $targetReturn = !empty($returnUrl) && str_starts_with($returnUrl, '/')
            ? $returnUrl
            : '/kuliah/detail?id=' . $courseId . '&tab=ujian';

        $examCheck = $conn->query("SELECT id, tipe FROM course_exams WHERE id = $examId AND course_id = $courseId AND user_id = $userId")->fetch_assoc();
        if (!$examCheck) {
            flash('error', 'Paket ujian tidak ditemukan. Buat paketnya terlebih dahulu.');
            redirect($targetReturn);
            break;
        }

        // Lepaskan semua item yang sebelumnya berada di paket ini, lalu pasang kembali yang dicentang
        $conn->query("UPDATE uploads SET exam_id = NULL WHERE exam_id = $examId AND user_id = $userId");
        $conn->query("UPDATE study_questions SET exam_id = NULL WHERE exam_id = $examId AND user_id = $userId");

        $ok = true;
        if (!empty($uploadIds)) {
            $inList = implode(',', $uploadIds);
            $ok = $ok && (bool)$conn->query("UPDATE uploads SET exam_id = $examId, course_id = COALESCE(course_id, $courseId) WHERE user_id = $userId AND id IN ($inList)");
        }
        if (!empty($questionIds)) {
            $inList = implode(',', $questionIds);
            $ok = $ok && (bool)$conn->query("UPDATE study_questions SET exam_id = $examId, course_id = COALESCE(course_id, $courseId) WHERE user_id = $userId AND id IN ($inList)");
        }

        if ($ok) {
            $jmlMat = count($uploadIds);
            $jmlSoal = count($questionIds);
            flash('success', 'Isi paket ' . strtoupper($examCheck['tipe']) . ' diperbarui: ' . $jmlMat . ' materi & ' . $jmlSoal . ' soal latihan.');
        } else {
            flash('error', 'Gagal memperbarui isi paket ujian.');
        }
        redirect($targetReturn);
        break;

    case 'unlink_exam_item':
        $type = ($_GET['type'] ?? ($_POST['type'] ?? 'upload')) === 'question' ? 'question' : 'upload';
        $id = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));
        $targetReturn = !empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/';

        if ($id > 0) {
            if ($type === 'question') {
                $stmt = $conn->prepare("UPDATE study_questions SET exam_id = NULL WHERE id = ? AND user_id = ?");
            } else {
                $stmt = $conn->prepare("UPDATE uploads SET exam_id = NULL WHERE id = ? AND user_id = ?");
            }
            $stmt->bind_param('ii', $id, $userId);
            if ($stmt->execute()) {
                flash('success', 'Berhasil dilepas dari paket ujian.');
            } else {
                flash('error', 'Gagal melepas tautan paket ujian.');
            }
        }
        redirect($targetReturn);
        break;

    case 'add_org_agenda':
        $orgId = (int)($_POST['org_id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $tanggal = !empty($_POST['tanggal']) ? sanitize($_POST['tanggal']) : date('Y-m-d');
        $jamMulai = !empty($_POST['jam_mulai']) ? sanitize($_POST['jam_mulai']) : null;
        $jamSelesai = !empty($_POST['jam_selesai']) ? sanitize($_POST['jam_selesai']) : null;
        $tempat = sanitize($_POST['tempat'] ?? '');
        $tipe = in_array($_POST['tipe'] ?? '', ['rapat', 'kegiatan', 'deadline', 'lainnya']) ? $_POST['tipe'] : 'kegiatan';
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');
        $targetReturn = !empty($returnUrl) && str_starts_with($returnUrl, '/')
            ? $returnUrl
            : '/organisasi/detail?id=' . $orgId . '&tab=agenda';

        $orgCheck = $conn->query("SELECT id FROM organisations WHERE id = $orgId AND user_id = $userId")->fetch_assoc();
        if (!$orgCheck || empty($judul)) {
            flash('error', 'Judul agenda wajib diisi.');
            redirect($targetReturn);
            break;
        }

        $stmt = $conn->prepare("INSERT INTO org_agendas (org_id, user_id, judul, deskripsi, tanggal, jam_mulai, jam_selesai, tempat, tipe) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)");
        $stmt->bind_param('iisssssss', $orgId, $userId, $judul, $deskripsi, $tanggal, $jamMulai, $jamSelesai, $tempat, $tipe);
        if ($stmt->execute()) {
            flash('success', 'Agenda organisasi berhasil ditambahkan.');
        } else {
            flash('error', 'Gagal menyimpan agenda: ' . $conn->error);
        }
        redirect($targetReturn);
        break;

    case 'edit_org_agenda':
        $id = (int)($_POST['id'] ?? 0);
        $judul = sanitize($_POST['judul'] ?? '');
        $deskripsi = sanitize($_POST['deskripsi'] ?? '');
        $tanggal = !empty($_POST['tanggal']) ? sanitize($_POST['tanggal']) : date('Y-m-d');
        $jamMulai = !empty($_POST['jam_mulai']) ? sanitize($_POST['jam_mulai']) : null;
        $jamSelesai = !empty($_POST['jam_selesai']) ? sanitize($_POST['jam_selesai']) : null;
        $tempat = sanitize($_POST['tempat'] ?? '');
        $tipe = in_array($_POST['tipe'] ?? '', ['rapat', 'kegiatan', 'deadline', 'lainnya']) ? $_POST['tipe'] : 'kegiatan';
        $returnUrl = cleanReturnUrl($_POST['return'] ?? '');

        if ($id <= 0 || empty($judul)) {
            flash('error', 'Data agenda tidak valid.');
            redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
            break;
        }

        $stmt = $conn->prepare("UPDATE org_agendas SET judul = ?, deskripsi = ?, tanggal = ?, jam_mulai = ?, jam_selesai = ?, tempat = ?, tipe = ? WHERE id = ? AND user_id = ?");
        $stmt->bind_param('sssssssii', $judul, $deskripsi, $tanggal, $jamMulai, $jamSelesai, $tempat, $tipe, $id, $userId);
        if ($stmt->execute()) {
            flash('success', 'Agenda berhasil diperbarui.');
        } else {
            flash('error', 'Gagal memperbarui agenda.');
        }
        redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
        break;

    case 'delete_org_agenda':
        $id = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $orgId = (int)($_GET['org_id'] ?? ($_POST['org_id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));

        if ($id > 0) {
            $checkAg = $conn->query("SELECT id, org_id FROM org_agendas WHERE id = $id AND user_id = $userId")->fetch_assoc();
            if ($checkAg) {
                if (!$orgId) $orgId = (int)$checkAg['org_id'];
                $conn->query("DELETE FROM org_agendas WHERE id = $id AND user_id = $userId");
                flash('success', 'Agenda berhasil dihapus.');
            } else {
                flash('error', 'Agenda tidak ditemukan atau sudah dihapus.');
            }
        }
        if (!empty($returnUrl) && str_starts_with($returnUrl, '/')) {
            redirect($returnUrl);
        } else {
            redirect('/organisasi/detail?id=' . $orgId . '&tab=agenda');
        }
        break;

    case 'toggle_org_agenda':
        $id = (int)($_GET['id'] ?? ($_POST['id'] ?? 0));
        $returnUrl = cleanReturnUrl($_GET['return'] ?? ($_POST['return'] ?? ''));

        if ($id > 0) {
            $checkAg = $conn->query("SELECT id, org_id, status FROM org_agendas WHERE id = $id AND user_id = $userId")->fetch_assoc();
            if ($checkAg) {
                $newStatus = $checkAg['status'] === 'selesai' ? 'direncanakan' : 'selesai';
                $stmt = $conn->prepare("UPDATE org_agendas SET status = ? WHERE id = ? AND user_id = ?");
                $stmt->bind_param('sii', $newStatus, $id, $userId);
                if ($stmt->execute()) {
                    flash('success', $newStatus === 'selesai' ? 'Agenda ditandai selesai.' : 'Agenda dikembalikan ke direncanakan.');
                } else {
                    flash('error', 'Gagal memperbarui status agenda.');
                }
            } else {
                flash('error', 'Agenda tidak ditemukan.');
            }
        }
        redirect(!empty($returnUrl) && str_starts_with($returnUrl, '/') ? $returnUrl : '/dashboard/');
        break;

    default:
        redirect('/dashboard/');
}
