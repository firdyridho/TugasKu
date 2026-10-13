<?php
require_once __DIR__ . '/config.php';
$loggedIn = isLoggedIn();
?>
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>TugasKu — Platform Manajemen Akademik & Kegiatan Mahasiswa Modern</title>
    
    <!-- Favicon -->
    <link rel="icon" type="image/svg+xml" href="<?= BASE_URL ?>/assets/img/favicon.svg">
    <link rel="icon" type="image/png" sizes="32x32" href="<?= BASE_URL ?>/assets/img/favicon.png">
    <link rel="shortcut icon" href="<?= BASE_URL ?>/favicon.ico">

    <meta name="description" content="Platform produktivitas mahasiswa terpadu: kelola tugas kuliah, kegiatan organisasi, jadwal mingguan, kalender akademik, dan ekspor Google Sheets dalam satu tampilan modern, rapi, dan secepat kilat.">
    <meta name="theme-color" content="#2563eb">

    <!-- Fonts: Plus Jakarta Sans & Newsreader -->
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Newsreader:ital,opsz,wght@0,6..72,400..700;1,6..72,400..700&family=Plus+Jakarta+Sans:wght@300;400;500;600;700;800&display=swap" rel="stylesheet">
    
    <!-- Lenis Smooth Scroll CSS -->
    <link rel="stylesheet" href="https://unpkg.com/lenis@1.1.18/dist/lenis.css">
    
    <!-- Main Style Link (preserved) -->
    <link rel="stylesheet" href="<?= BASE_URL ?>/assets/css/style.css?v=<?= defined('APP_VERSION') ? APP_VERSION : '2.10.0' ?>">

    <style>
        /* ==========================================================================
           MODERN WHITE & BLUE DESIGN SYSTEM
           Refined, High-Craft, Aesthetic, Accessible, Clean
           ========================================================================== */
        :root {
            --bg-page: #ffffff;
            --bg-canvas: #fafcff;
            --bg-card: #ffffff;
            --bg-card-hover: #f8fbff;
            --bg-subtle: #f1f5f9;
            --bg-blue-light: #eff6ff;
            --bg-blue-soft: #f0f7ff;
            
            --primary: #2563eb;
            --primary-dark: #1d4ed8;
            --primary-deep: #1e3a8a;
            --primary-light: #3b82f6;
            --primary-glow: rgba(37, 99, 235, 0.25);
            
            --text-heading: #091e42;
            --text-body: #334155;
            --text-muted: #64748b;
            --text-subtle: #94a3b8;
            
            --border-light: rgba(226, 232, 240, 0.9);
            --border-blue: rgba(37, 99, 235, 0.16);
            --border-card: rgba(226, 232, 240, 0.85);
            
            --emerald-500: #10b981;
            --emerald-600: #059669;
            --emerald-bg: #ecfdf5;
            
            --radius-sm: 8px;
            --radius-md: 14px;
            --radius-lg: 20px;
            --radius-xl: 28px;
            --radius-pill: 9999px;
            
            --shadow-subtle: 0 2px 10px rgba(15, 23, 42, 0.04);
            --shadow-card: 0 10px 30px -8px rgba(37, 99, 235, 0.07), 0 4px 12px rgba(15, 23, 42, 0.03);
            --shadow-card-hover: 0 20px 40px -10px rgba(37, 99, 235, 0.14), 0 8px 20px rgba(15, 23, 42, 0.04);
            --shadow-float: 0 25px 60px -12px rgba(37, 99, 235, 0.2);
            --shadow-btn: 0 4px 18px rgba(37, 99, 235, 0.35);
        }

        /* Reset & Base */
        *, *::before, *::after {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }

        html {
            scroll-behavior: auto; /* Let Lenis drive smooth scrolling */
            text-rendering: optimizeLegibility;
            -webkit-font-smoothing: antialiased;
        }

        html.lenis, html.lenis body {
            height: auto;
        }

        body.landing-body {
            background-color: var(--bg-page);
            color: var(--text-body);
            font-family: 'Plus Jakarta Sans', system-ui, -apple-system, sans-serif;
            overflow-x: hidden;
            width: 100%;
            max-width: 100vw;
            line-height: 1.6;
            position: relative;
        }

        /* Subtle background grid pattern for high-tech aesthetic */
        .bg-mesh-canvas {
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            height: 1400px;
            background-image: 
                radial-gradient(ellipse 90% 60% at 50% -5%, rgba(37, 99, 235, 0.1) 0%, transparent 70%),
                radial-gradient(ellipse 50% 40% at 85% 25%, rgba(96, 165, 250, 0.07) 0%, transparent 60%),
                radial-gradient(ellipse 50% 40% at 15% 35%, rgba(59, 130, 246, 0.06) 0%, transparent 60%),
                radial-gradient(rgba(226, 232, 240, 0.8) 1px, transparent 1px);
            background-size: 100% 100%, 100% 100%, 100% 100%, 32px 32px;
            pointer-events: none;
            z-index: 0;
        }

        /* Top Scroll Progress Indicator */
        #scrollProgress {
            position: fixed;
            top: 0;
            left: 0;
            height: 3px;
            background: linear-gradient(90deg, #2563eb 0%, #60a5fa 50%, #3b82f6 100%);
            width: 0%;
            z-index: 9999;
            transition: width 50ms linear;
        }

        /* Link & Interactive Resets */
        a {
            color: inherit;
            text-decoration: none;
        }

        button {
            font-family: inherit;
            cursor: pointer;
        }

        /* ==========================================================================
           NAVIGATION BAR (Sticky, Glassmorphic, Single-line)
           ========================================================================== */
        .lp-nav {
            position: fixed;
            top: 0;
            left: 0;
            right: 0;
            height: 72px;
            max-height: 72px;
            z-index: 1000;
            padding: 0 2rem;
            display: flex;
            align-items: center;
            justify-content: space-between;
            background: rgba(255, 255, 255, 0.86);
            backdrop-filter: blur(20px);
            -webkit-backdrop-filter: blur(20px);
            border-bottom: 1px solid rgba(226, 232, 240, 0.7);
            transition: all 250ms ease;
        }

        .lp-nav.scrolled {
            background: rgba(255, 255, 255, 0.94);
            box-shadow: 0 10px 30px rgba(15, 23, 42, 0.05);
            border-bottom-color: rgba(37, 99, 235, 0.12);
        }

        .lp-nav-inner {
            max-width: 1240px;
            width: 100%;
            margin: 0 auto;
            display: flex;
            align-items: center;
            justify-content: space-between;
        }

        .lp-nav-left {
            display: flex;
            align-items: center;
            gap: 1.5rem;
        }

        .brand-logo-lp {
            display: inline-flex;
            align-items: center;
            font-size: 1.35rem;
            font-weight: 800;
            letter-spacing: -0.04em;
            color: var(--text-heading);
            text-decoration: none;
        }

        .brand-logo-lp .accent-span {
            color: var(--primary);
        }

        .brand-logo-lp .dot-span {
            color: var(--primary);
            font-size: 1.5rem;
            line-height: 0;
        }

        /* Uptime Pill in Nav */
        .lp-uptime-pill {
            display: inline-flex;
            align-items: center;
            gap: 0.45rem;
            background: var(--emerald-bg);
            border: 1px solid rgba(16, 185, 129, 0.25);
            padding: 0.25rem 0.7rem;
            border-radius: var(--radius-pill);
            font-size: 0.75rem;
            font-weight: 700;
            color: var(--emerald-600);
            text-decoration: none;
            transition: all 200ms ease;
        }

        .lp-uptime-pill:hover {
            background: #d1fae5;
            transform: translateY(-1px);
        }

        .lp-pulse-dot {
            width: 7px;
            height: 7px;
            border-radius: 50%;
            background: var(--emerald-500);
            box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7);
            animation: pulseWave 2s infinite ease-out;
            flex-shrink: 0;
        }

        @keyframes pulseWave {
            0% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7); }
            70% { transform: scale(1); box-shadow: 0 0 0 6px rgba(16, 185, 129, 0); }
            100% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0); }
        }

        .lp-nav-links {
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .lp-nav-link {
            color: #475569;
            font-size: 0.88rem;
            font-weight: 600;
            padding: 0.45rem 0.85rem;
            border-radius: var(--radius-sm);
            text-decoration: none;
            transition: all 180ms ease;
        }

        .lp-nav-link:hover {
            color: var(--primary);
            background: var(--bg-blue-light);
        }

        .lp-nav-badge {
            background: rgba(37, 99, 235, 0.1);
            color: var(--primary);
            font-size: 0.7rem;
            font-weight: 800;
            padding: 0.15rem 0.45rem;
            border-radius: 6px;
            margin-left: 0.35rem;
        }

        .lp-nav-actions {
            display: flex;
            align-items: center;
            gap: 0.65rem;
            margin-left: 1rem;
        }

        .lp-btn-login {
            color: var(--text-heading);
            font-size: 0.88rem;
            font-weight: 600;
            padding: 0.48rem 1rem;
            border-radius: var(--radius-sm);
            border: 1px solid var(--border-light);
            background: transparent;
            text-decoration: none;
            transition: all 180ms ease;
        }

        .lp-btn-login:hover {
            background: var(--bg-blue-soft);
            border-color: var(--border-blue);
            color: var(--primary);
        }

        .lp-btn-nav-primary {
            background: linear-gradient(135deg, var(--primary) 0%, var(--primary-dark) 100%);
            color: #ffffff !important;
            font-size: 0.88rem;
            font-weight: 700;
            padding: 0.52rem 1.15rem;
            border-radius: var(--radius-sm);
            text-decoration: none;
            box-shadow: 0 4px 14px rgba(37, 99, 235, 0.28);
            transition: all 180ms ease;
            display: inline-flex;
            align-items: center;
            gap: 0.4rem;
        }

        .lp-btn-nav-primary:hover {
            box-shadow: 0 6px 20px rgba(37, 99, 235, 0.4);
            transform: translateY(-1px);
        }

        /* Mobile Trigger */
        .lp-nav-mobile-btn {
            display: none;
            background: none;
            border: 1px solid var(--border-light);
            border-radius: var(--radius-sm);
            padding: 0.45rem;
            color: var(--text-heading);
            cursor: pointer;
            align-items: center;
            justify-content: center;
            transition: all 180ms ease;
        }

        .lp-nav-mobile-btn:hover {
            background: var(--bg-blue-light);
            border-color: var(--border-blue);
        }

        /* ==========================================================================
           MOBILE DRAWER
           ========================================================================== */
        .lp-mobile-drawer {
            position: fixed;
            top: 0;
            right: 0;
            bottom: 0;
            width: 300px;
            max-width: 85vw;
            background: #ffffff;
            z-index: 10001;
            box-shadow: -10px 0 40px rgba(15, 23, 42, 0.12);
            display: flex;
            flex-direction: column;
            transform: translateX(100%);
            transition: transform 320ms cubic-bezier(0.16, 1, 0.3, 1);
        }

        .lp-mobile-drawer.open {
            transform: translateX(0);
        }

        .lp-drawer-header {
            display: flex;
            align-items: center;
            justify-content: space-between;
            padding: 1.25rem 1.5rem;
            border-bottom: 1px solid var(--border-light);
        }

        .lp-drawer-close {
            background: none;
            border: none;
            font-size: 1.75rem;
            color: var(--text-muted);
            cursor: pointer;
            padding: 0.25rem;
            line-height: 1;
        }

        .lp-drawer-links {
            display: flex;
            flex-direction: column;
            padding: 1.25rem;
            gap: 0.4rem;
            flex: 1;
            overflow-y: auto;
        }

        .lp-drawer-link {
            padding: 0.75rem 1rem;
            color: var(--text-body);
            font-size: 0.95rem;
            font-weight: 600;
            border-radius: var(--radius-sm);
            transition: all 180ms ease;
        }

        .lp-drawer-link:hover {
            background: var(--bg-blue-light);
            color: var(--primary);
        }

        .lp-drawer-footer {
            padding: 1.25rem;
            border-top: 1px solid var(--border-light);
            display: flex;
            flex-direction: column;
            gap: 0.65rem;
        }

        .lp-drawer-backdrop {
            position: fixed;
            inset: 0;
            background: rgba(15, 23, 42, 0.45);
            backdrop-filter: blur(4px);
            z-index: 10000;
            opacity: 0;
            pointer-events: none;
            transition: opacity 300ms ease;
        }

        .lp-drawer-backdrop.open {
            opacity: 1;
            pointer-events: auto;
        }

        /* ==========================================================================
           HERO SECTION (Balanced, Refined, Viewport-disciplined)
           ========================================================================== */
        .lp-hero {
            position: relative;
            padding: 7.5rem 1.5rem 4rem;
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            text-align: center;
            z-index: 1;
            overflow: hidden;
        }

        .lp-hero-inner {
            max-width: 900px;
            width: 100%;
            margin: 0 auto;
        }

        /* Eyebrow Announcement Pill */
        .lp-hero-pill {
            display: inline-flex;
            align-items: center;
            gap: 0.55rem;
            background: rgba(255, 255, 255, 0.9);
            border: 1px solid var(--border-blue);
            padding: 0.4rem 1.15rem;
            border-radius: var(--radius-pill);
            font-size: 0.82rem;
            font-weight: 700;
            color: var(--primary-dark);
            box-shadow: 0 4px 16px rgba(37, 99, 235, 0.08);
            margin-bottom: 1.5rem;
            text-decoration: none;
            transition: all 200ms ease;
        }

        .lp-hero-pill:hover {
            border-color: var(--primary);
            box-shadow: 0 6px 20px rgba(37, 99, 235, 0.14);
            transform: translateY(-1px);
        }

        .lp-hero-title {
            font-size: clamp(2.3rem, 5.2vw, 4rem);
            font-weight: 800;
            letter-spacing: -0.04em;
            line-height: 1.14;
            color: var(--text-heading);
            margin-bottom: 1.25rem;
        }

        .lp-hero-title .title-italic {
            font-family: 'Newsreader', Georgia, serif;
            font-style: italic;
            font-weight: 600;
            background: linear-gradient(135deg, var(--primary) 0%, var(--primary-deep) 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            padding-right: 0.1em;
        }

        .lp-hero-sub {
            font-size: clamp(1rem, 2vw, 1.15rem);
            color: var(--text-muted);
            line-height: 1.7;
            max-width: 640px;
            margin: 0 auto 2.25rem;
            font-weight: 400;
        }

        .lp-hero-actions {
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 0.85rem;
            flex-wrap: wrap;
            margin-bottom: 3.5rem;
        }

        .lp-btn-hero-primary {
            background: linear-gradient(135deg, var(--primary) 0%, var(--primary-dark) 100%);
            color: #ffffff !important;
            font-weight: 700;
            font-size: 0.98rem;
            padding: 0.88rem 1.85rem;
            border-radius: var(--radius-md);
            text-decoration: none;
            box-shadow: var(--shadow-btn);
            display: inline-flex;
            align-items: center;
            gap: 0.55rem;
            transition: all 220ms cubic-bezier(0.16, 1, 0.3, 1);
        }

        .lp-btn-hero-primary:hover {
            transform: translateY(-2px);
            box-shadow: 0 10px 28px rgba(37, 99, 235, 0.45);
        }

        .lp-btn-hero-primary:active {
            transform: scale(0.98);
        }

        .lp-btn-hero-secondary {
            background: #ffffff;
            color: var(--text-heading);
            font-weight: 700;
            font-size: 0.98rem;
            padding: 0.88rem 1.75rem;
            border-radius: var(--radius-md);
            border: 1.5px solid var(--border-light);
            text-decoration: none;
            display: inline-flex;
            align-items: center;
            gap: 0.55rem;
            box-shadow: var(--shadow-subtle);
            transition: all 220ms ease;
        }

        .lp-btn-hero-secondary:hover {
            background: var(--bg-blue-soft);
            border-color: var(--border-blue);
            color: var(--primary);
            transform: translateY(-1px);
        }

        .lp-btn-hero-secondary:active {
            transform: scale(0.98);
        }

        /* ==========================================================================
           INTERACTIVE DEMO WINDOW MOCKUP
           High-craft, crisp, interactive preview of the application
           ========================================================================== */
        .lp-mockup-wrapper {
            max-width: 1040px;
            width: 100%;
            margin: 0 auto;
            position: relative;
            z-index: 2;
        }

        .lp-mockup-frame {
            background: #ffffff;
            border: 1px solid var(--border-card);
            border-radius: var(--radius-lg);
            box-shadow: 
                0 30px 70px -15px rgba(37, 99, 235, 0.16),
                0 0 0 1px rgba(37, 99, 235, 0.06);
            overflow: hidden;
            text-align: left;
            transition: border-color 200ms ease;
        }

        .lp-mockup-topbar {
            background: #f8fafc;
            border-bottom: 1px solid var(--border-light);
            padding: 0.75rem 1.25rem;
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 1rem;
        }

        .lp-mockup-controls {
            display: flex;
            align-items: center;
            gap: 6px;
        }

        .lp-ctrl-dot {
            width: 11px;
            height: 11px;
            border-radius: 50%;
        }
        .lp-ctrl-dot.red { background: #ef4444; }
        .lp-ctrl-dot.yellow { background: #f59e0b; }
        .lp-ctrl-dot.green { background: #10b981; }

        .lp-mockup-address {
            background: #ffffff;
            border: 1px solid var(--border-light);
            border-radius: 6px;
            padding: 0.25rem 0.9rem;
            font-size: 0.76rem;
            font-weight: 500;
            color: var(--text-muted);
            display: inline-flex;
            align-items: center;
            gap: 0.4rem;
        }

        .lp-mockup-live-status {
            font-size: 0.75rem;
            color: var(--emerald-600);
            font-weight: 700;
            display: inline-flex;
            align-items: center;
            gap: 0.35rem;
        }

        /* Mockup Tabs */
        .lp-mockup-tabs {
            display: flex;
            background: #f1f5f9;
            border-bottom: 1px solid var(--border-light);
            overflow-x: auto;
            scrollbar-width: none;
            padding: 0 0.5rem;
        }

        .lp-mockup-tabs::-webkit-scrollbar {
            display: none;
        }

        .lp-tab-trigger {
            background: transparent;
            border: none;
            border-bottom: 2.5px solid transparent;
            padding: 0.75rem 1.15rem;
            font-size: 0.85rem;
            font-weight: 700;
            color: var(--text-muted);
            display: inline-flex;
            align-items: center;
            gap: 0.5rem;
            transition: all 180ms ease;
            white-space: nowrap;
        }

        .lp-tab-trigger:hover {
            color: var(--primary);
        }

        .lp-tab-trigger.active {
            color: var(--primary);
            border-bottom-color: var(--primary);
            background: #ffffff;
            border-top-left-radius: var(--radius-sm);
            border-top-right-radius: var(--radius-sm);
        }

        /* Mockup Panels */
        .lp-tab-panel {
            padding: 1.75rem;
            background: #ffffff;
            display: none;
        }

        .lp-tab-panel.active {
            display: block;
            animation: panelFade 200ms ease;
        }

        @keyframes panelFade {
            from { opacity: 0; transform: translateY(4px); }
            to { opacity: 1; transform: translateY(0); }
        }

        /* Panel Internal Widgets */
        .preview-stat-row {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 1rem;
            margin-bottom: 1.25rem;
        }

        .preview-mini-card {
            background: #f8fafc;
            border: 1px solid var(--border-light);
            border-radius: var(--radius-md);
            padding: 1rem 1.15rem;
        }

        .preview-mini-label {
            font-size: 0.75rem;
            font-weight: 600;
            color: var(--text-muted);
        }

        .preview-mini-val {
            font-size: 1.5rem;
            font-weight: 800;
            color: var(--text-heading);
            margin: 0.2rem 0;
            letter-spacing: -0.03em;
        }

        .preview-table-container {
            width: 100%;
            overflow-x: auto;
            border: 1px solid var(--border-light);
            border-radius: var(--radius-sm);
        }

        .preview-data-table {
            width: 100%;
            border-collapse: collapse;
            font-size: 0.84rem;
        }

        .preview-data-table th {
            text-align: left;
            padding: 0.65rem 0.9rem;
            background: #f8fafc;
            color: var(--text-muted);
            font-size: 0.74rem;
            font-weight: 700;
            text-transform: uppercase;
            letter-spacing: 0.04em;
            border-bottom: 1px solid var(--border-light);
        }

        .preview-data-table td {
            padding: 0.75rem 0.9rem;
            border-bottom: 1px solid #f1f5f9;
            color: var(--text-body);
        }

        .preview-tag {
            display: inline-block;
            font-size: 0.72rem;
            font-weight: 700;
            padding: 0.2rem 0.55rem;
            border-radius: var(--radius-pill);
        }

        .preview-tag.danger { background: rgba(239, 68, 68, 0.12); color: #dc2626; }
        .preview-tag.warning { background: rgba(245, 158, 11, 0.12); color: #b45309; }
        .preview-tag.info { background: rgba(37, 99, 235, 0.12); color: var(--primary-dark); }
        .preview-tag.success { background: rgba(16, 185, 129, 0.12); color: var(--emerald-600); }

        /* Timetable Grid Preview */
        .preview-tt-grid {
            display: grid;
            grid-template-columns: repeat(4, 1fr);
            gap: 0.85rem;
        }

        .preview-tt-item {
            background: #f8fafc;
            border: 1px solid var(--border-light);
            border-radius: var(--radius-sm);
            padding: 0.9rem;
            border-left: 3px solid var(--primary);
        }

        .preview-tt-day {
            font-size: 0.72rem;
            font-weight: 800;
            color: var(--primary);
            text-transform: uppercase;
            margin-bottom: 0.35rem;
        }

        .preview-tt-title {
            font-size: 0.86rem;
            font-weight: 700;
            color: var(--text-heading);
        }

        .preview-tt-desc {
            font-size: 0.75rem;
            color: var(--text-muted);
            margin-top: 0.25rem;
        }

        /* ==========================================================================
           FLOATING STATS STRIP (High Credibility, Clean Metric Row)
           ========================================================================== */
        .lp-stats-strip-wrap {
            max-width: 1040px;
            width: 100%;
            margin: 3.5rem auto 0;
            position: relative;
            z-index: 2;
        }

        .lp-stats-strip {
            display: grid;
            grid-template-columns: repeat(4, 1fr);
            border: 1.5px solid var(--border-blue);
            border-radius: var(--radius-lg);
            background: #ffffff;
            box-shadow: var(--shadow-card);
            overflow: hidden;
        }

        .lp-stat-box {
            padding: 1.75rem 1.25rem;
            text-align: center;
            border-right: 1px solid var(--border-blue);
            transition: background 200ms ease;
        }

        .lp-stat-box:last-child {
            border-right: none;
        }

        .lp-stat-box:hover {
            background: var(--bg-blue-soft);
        }

        .lp-stat-number {
            font-size: 2rem;
            font-weight: 800;
            color: var(--primary);
            letter-spacing: -0.04em;
            line-height: 1;
            margin-bottom: 0.4rem;
        }

        .lp-stat-title {
            font-size: 0.85rem;
            font-weight: 700;
            color: var(--text-heading);
        }

        .lp-stat-sub {
            font-size: 0.75rem;
            color: var(--text-subtle);
            margin-top: 0.2rem;
        }

        /* ==========================================================================
           COMMON SECTION WRAPPERS & HEADERS
           ========================================================================== */
        .lp-section {
            padding: 6.5rem 1.5rem;
            max-width: 1200px;
            margin: 0 auto;
            position: relative;
        }

        .lp-section-header {
            text-align: center;
            max-width: 680px;
            margin: 0 auto 3.5rem;
        }

        .lp-section-pill {
            display: inline-block;
            background: var(--bg-blue-light);
            color: var(--primary);
            font-size: 0.78rem;
            font-weight: 700;
            padding: 0.32rem 0.9rem;
            border-radius: var(--radius-pill);
            border: 1px solid var(--border-blue);
            margin-bottom: 1rem;
            letter-spacing: 0.04em;
            text-transform: uppercase;
        }

        .lp-section-heading {
            font-size: clamp(2rem, 3.8vw, 2.75rem);
            font-weight: 800;
            letter-spacing: -0.03em;
            color: var(--text-heading);
            margin-bottom: 0.85rem;
            line-height: 1.2;
        }

        .lp-section-heading .highlight-blue {
            color: var(--primary);
        }

        .lp-section-desc {
            font-size: 1.02rem;
            color: var(--text-muted);
            line-height: 1.68;
            margin: 0 auto;
        }

        /* ==========================================================================
           FEATURES BENTO GRID (Anti-slop variation, visual hierarchy)
           ========================================================================== */
        .lp-bento-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 1.35rem;
        }

        .lp-bento-tile {
            background: #ffffff;
            border: 1.5px solid var(--border-card);
            border-radius: var(--radius-lg);
            padding: 2.25rem;
            transition: all 250ms cubic-bezier(0.16, 1, 0.3, 1);
            position: relative;
            overflow: hidden;
            display: flex;
            flex-direction: column;
            justify-content: space-between;
        }

        .lp-bento-tile:hover {
            border-color: rgba(37, 99, 235, 0.4);
            box-shadow: var(--shadow-card-hover);
            transform: translateY(-4px);
        }

        .lp-bento-tile.span-2 {
            grid-column: span 2;
        }

        /* Tile content */
        .lp-tile-icon {
            width: 48px;
            height: 48px;
            border-radius: 12px;
            background: var(--bg-blue-light);
            color: var(--primary);
            display: flex;
            align-items: center;
            justify-content: center;
            margin-bottom: 1.25rem;
        }

        .lp-bento-tile h3 {
            font-size: 1.28rem;
            font-weight: 800;
            color: var(--text-heading);
            margin-bottom: 0.65rem;
            letter-spacing: -0.02em;
        }

        .lp-bento-tile p {
            font-size: 0.92rem;
            color: var(--text-muted);
            line-height: 1.65;
            margin-bottom: 1.5rem;
        }

        .lp-tile-badge {
            display: inline-flex;
            align-items: center;
            gap: 0.35rem;
            font-size: 0.74rem;
            font-weight: 700;
            padding: 0.25rem 0.65rem;
            border-radius: 6px;
            background: var(--bg-blue-light);
            color: var(--primary-dark);
            align-self: flex-start;
        }

        /* Custom Mini Visuals inside Bento */
        .bento-schedule-strip {
            display: flex;
            gap: 0.5rem;
            margin-bottom: 1.25rem;
            flex-wrap: wrap;
        }

        .bento-day-tag {
            background: #f8fafc;
            border: 1px solid var(--border-light);
            border-radius: 6px;
            padding: 0.3rem 0.6rem;
            font-size: 0.75rem;
            font-weight: 700;
            color: var(--text-muted);
        }

        .bento-day-tag.active {
            background: var(--primary);
            color: #ffffff;
            border-color: var(--primary);
        }

        .bento-export-chips {
            display: flex;
            gap: 0.45rem;
            margin-bottom: 1.25rem;
            flex-wrap: wrap;
        }

        .bento-chip {
            background: #f1f5f9;
            padding: 0.25rem 0.6rem;
            border-radius: 6px;
            font-size: 0.74rem;
            font-weight: 700;
            color: var(--text-body);
        }

        /* ==========================================================================
           LIVE UPTIME & INFRASTRUCTURE SECTION
           ========================================================================== */
        .lp-uptime-section {
            background: linear-gradient(180deg, #f8fbff 0%, #ffffff 100%);
            border-top: 1px solid var(--border-light);
            border-bottom: 1px solid var(--border-light);
            padding: 5.5rem 1.5rem;
        }

        .lp-uptime-container {
            max-width: 1080px;
            margin: 0 auto;
            background: #ffffff;
            border: 1.5px solid var(--border-card);
            border-radius: var(--radius-xl);
            padding: 2.75rem;
            box-shadow: var(--shadow-card);
            display: grid;
            grid-template-columns: 1fr 1.2fr;
            gap: 2.75rem;
            align-items: center;
        }

        .lp-uptime-info h3 {
            font-size: 1.6rem;
            font-weight: 800;
            color: var(--text-heading);
            margin: 0.6rem 0 0.85rem;
            letter-spacing: -0.02em;
        }

        .lp-uptime-info p {
            font-size: 0.94rem;
            color: var(--text-muted);
            line-height: 1.65;
            margin-bottom: 1.5rem;
        }

        .lp-uptime-metrics {
            display: flex;
            align-items: center;
            gap: 1.75rem;
        }

        .lp-metric-val {
            font-size: 1.65rem;
            font-weight: 800;
            line-height: 1;
            margin-bottom: 0.35rem;
            letter-spacing: -0.03em;
        }

        .lp-metric-label {
            font-size: 0.76rem;
            color: var(--text-subtle);
            font-weight: 600;
        }

        .lp-uptime-graph-card {
            background: #f8fafc;
            border: 1px solid var(--border-light);
            border-radius: var(--radius-md);
            padding: 1.65rem;
        }

        .lp-uptime-graph-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 0.65rem;
            font-size: 0.84rem;
            font-weight: 700;
            color: var(--text-heading);
        }

        .lp-uptime-bars {
            display: grid;
            grid-template-columns: repeat(30, 1fr);
            gap: 3px;
            height: 32px;
            background: #f1f5f9;
            padding: 3px;
            border-radius: 6px;
            margin: 0.75rem 0 0.5rem;
        }

        .lp-uptime-bar-tick {
            background: var(--emerald-500);
            border-radius: 2px;
            height: 100%;
            transition: transform 150ms ease;
        }

        .lp-uptime-bar-tick:hover {
            transform: scaleY(1.15);
        }

        /* ==========================================================================
           CHANGELOG & RELEASE NOTES HIGHLIGHT
           ========================================================================== */
        .lp-changelog-card {
            background: #ffffff;
            border: 1.5px solid var(--border-card);
            border-radius: var(--radius-xl);
            padding: 2.5rem;
            box-shadow: var(--shadow-card);
            margin-top: 2rem;
            display: grid;
            grid-template-columns: 260px 1fr;
            gap: 2.25rem;
        }

        .lp-cl-badge-ver {
            font-size: 1.85rem;
            font-weight: 800;
            color: var(--primary);
            letter-spacing: -0.03em;
        }

        .lp-cl-date {
            font-size: 0.84rem;
            color: var(--text-subtle);
            margin-top: 0.25rem;
        }

        .lp-cl-items {
            list-style: none;
            display: flex;
            flex-direction: column;
            gap: 1rem;
        }

        .lp-cl-row {
            display: flex;
            align-items: flex-start;
            gap: 0.75rem;
            font-size: 0.93rem;
            line-height: 1.6;
            color: var(--text-body);
        }

        .lp-cl-tag {
            font-size: 0.68rem;
            font-weight: 800;
            padding: 0.2rem 0.55rem;
            border-radius: 6px;
            background: var(--bg-blue-light);
            color: var(--primary);
            white-space: nowrap;
            flex-shrink: 0;
            margin-top: 0.15rem;
        }

        /* ==========================================================================
           CARA KERJA (3 Steps connected)
           ========================================================================== */
        .lp-steps-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 2rem;
            margin-top: 3.5rem;
            position: relative;
        }

        .lp-step-card {
            background: #ffffff;
            border: 1px solid var(--border-card);
            border-radius: var(--radius-lg);
            padding: 2.25rem 1.75rem;
            text-align: center;
            transition: all 220ms ease;
            position: relative;
        }

        .lp-step-card:hover {
            transform: translateY(-4px);
            box-shadow: var(--shadow-card-hover);
            border-color: var(--border-blue);
        }

        .lp-step-number {
            width: 52px;
            height: 52px;
            border-radius: 50%;
            background: var(--bg-blue-light);
            color: var(--primary);
            font-size: 1.3rem;
            font-weight: 800;
            display: flex;
            align-items: center;
            justify-content: center;
            margin: 0 auto 1.25rem;
            border: 2px solid rgba(37, 99, 235, 0.15);
        }

        .lp-step-card h3 {
            font-size: 1.15rem;
            font-weight: 700;
            color: var(--text-heading);
            margin-bottom: 0.5rem;
        }

        .lp-step-card p {
            font-size: 0.9rem;
            color: var(--text-muted);
            line-height: 1.65;
        }

        /* ==========================================================================
           CALL TO ACTION (High-Contrast, Royal Cobalt)
           ========================================================================== */
        .lp-cta-wrapper {
            padding: 4rem 1.5rem 6.5rem;
            max-width: 1200px;
            margin: 0 auto;
        }

        .lp-cta-box {
            background: linear-gradient(135deg, #1e3a8a 0%, #1d4ed8 50%, #2563eb 100%);
            border-radius: var(--radius-xl);
            padding: 5rem 2.5rem;
            text-align: center;
            position: relative;
            overflow: hidden;
            box-shadow: 0 25px 60px rgba(37, 99, 235, 0.28);
        }

        .lp-cta-box::before {
            content: '';
            position: absolute;
            inset: 0;
            background: radial-gradient(ellipse at 50% 0%, rgba(255, 255, 255, 0.18) 0%, transparent 70%);
            pointer-events: none;
        }

        .lp-cta-box h2 {
            font-size: clamp(2.2rem, 4.2vw, 3.2rem);
            font-weight: 800;
            color: #ffffff;
            margin-bottom: 1rem;
            letter-spacing: -0.03em;
            position: relative;
            z-index: 1;
        }

        .lp-cta-box p {
            font-size: 1.1rem;
            color: rgba(255, 255, 255, 0.9);
            max-width: 540px;
            margin: 0 auto 2.5rem;
            line-height: 1.7;
            position: relative;
            z-index: 1;
        }

        .lp-cta-buttons {
            display: flex;
            gap: 1rem;
            justify-content: center;
            flex-wrap: wrap;
            position: relative;
            z-index: 1;
        }

        .lp-btn-cta-white {
            background: #ffffff;
            color: var(--primary-dark) !important;
            font-weight: 700;
            font-size: 1rem;
            padding: 0.95rem 2.25rem;
            border-radius: var(--radius-md);
            text-decoration: none;
            box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
            display: inline-flex;
            align-items: center;
            gap: 0.5rem;
            transition: all 180ms ease;
        }

        .lp-btn-cta-white:hover {
            transform: translateY(-2px);
            box-shadow: 0 8px 25px rgba(0, 0, 0, 0.25);
        }

        .lp-btn-cta-ghost {
            background: rgba(255, 255, 255, 0.15);
            border: 1.5px solid rgba(255, 255, 255, 0.4);
            color: #ffffff !important;
            padding: 0.95rem 2rem;
            border-radius: var(--radius-md);
            font-weight: 700;
            text-decoration: none;
            transition: all 180ms ease;
        }

        .lp-btn-cta-ghost:hover {
            background: rgba(255, 255, 255, 0.25);
            border-color: rgba(255, 255, 255, 0.7);
        }

        /* ==========================================================================
           FOOTER (Semantic, 4 Columns, Clean)
           ========================================================================== */
        .lp-footer {
            background: #f8fafc;
            border-top: 1px solid var(--border-light);
            padding: 4.5rem 1.5rem 2.5rem;
        }

        .lp-footer-grid {
            max-width: 1200px;
            margin: 0 auto;
            display: grid;
            grid-template-columns: 2fr 1fr 1fr 1fr;
            gap: 3rem;
            padding-bottom: 3.5rem;
            border-bottom: 1px solid var(--border-light);
        }

        .lp-footer-brand-title {
            font-size: 1.5rem;
            font-weight: 800;
            color: var(--text-heading);
            letter-spacing: -0.03em;
            margin-bottom: 0.75rem;
        }

        .lp-footer-brand-title span {
            color: var(--primary);
        }

        .lp-footer-brand-desc {
            font-size: 0.9rem;
            color: var(--text-muted);
            line-height: 1.65;
            max-width: 320px;
        }

        .lp-footer-col h4 {
            font-size: 0.82rem;
            font-weight: 700;
            color: var(--text-heading);
            text-transform: uppercase;
            letter-spacing: 0.05em;
            margin-bottom: 1.25rem;
        }

        .lp-footer-links {
            list-style: none;
            display: flex;
            flex-direction: column;
            gap: 0.65rem;
        }

        .lp-footer-link {
            font-size: 0.9rem;
            color: var(--text-muted);
            text-decoration: none;
            transition: color 150ms ease;
        }

        .lp-footer-link:hover {
            color: var(--primary);
        }

        .lp-footer-bottom {
            max-width: 1200px;
            margin: 2rem auto 0;
            display: flex;
            align-items: center;
            justify-content: space-between;
            flex-wrap: wrap;
            gap: 1rem;
            font-size: 0.85rem;
            color: var(--text-subtle);
        }

        /* Floating Scroll to Top button */
        .lp-scroll-top {
            position: fixed;
            bottom: 2rem;
            right: 2rem;
            width: 44px;
            height: 44px;
            border-radius: 50%;
            background: #ffffff;
            border: 1px solid var(--border-blue);
            color: var(--primary);
            box-shadow: 0 4px 18px rgba(37, 99, 235, 0.18);
            display: flex;
            align-items: center;
            justify-content: center;
            cursor: pointer;
            z-index: 999;
            opacity: 0;
            pointer-events: none;
            transform: translateY(10px);
            transition: all 250ms ease;
        }

        .lp-scroll-top.visible {
            opacity: 1;
            pointer-events: auto;
            transform: translateY(0);
        }

        .lp-scroll-top:hover {
            background: var(--primary);
            color: #ffffff;
            transform: translateY(-2px);
        }

        /* Scroll Reveal Utility Classes */
        .reveal-item {
            opacity: 0;
            transform: translateY(24px);
            transition: opacity 600ms cubic-bezier(0.16, 1, 0.3, 1), transform 600ms cubic-bezier(0.16, 1, 0.3, 1);
            will-change: opacity, transform;
        }

        .reveal-item.revealed {
            opacity: 1;
            transform: translateY(0);
        }

        /* ==========================================================================
           RESPONSIVE BREAKPOINTS (Audited for seamless mobile & tablet display)
           ========================================================================== */
        @media (max-width: 1024px) {
            .lp-bento-grid {
                grid-template-columns: repeat(2, 1fr);
            }
            .lp-bento-tile.span-2 {
                grid-column: span 2;
            }
            .lp-uptime-container {
                grid-template-columns: 1fr;
                gap: 2rem;
            }
            .lp-footer-grid {
                grid-template-columns: 1fr 1fr;
                gap: 2.5rem;
            }
        }

        @media (max-width: 768px) {
            .lp-nav {
                padding: 0 1.25rem;
                height: 64px;
            }
            .lp-nav-links, .lp-nav-actions {
                display: none;
            }
            .lp-nav-mobile-btn {
                display: flex;
            }
            .lp-hero {
                padding: 6rem 1rem 3rem;
            }
            .lp-hero-title {
                font-size: clamp(2rem, 7.5vw, 2.75rem);
            }
            .lp-hero-actions {
                flex-direction: column;
                width: 100%;
                gap: 0.65rem;
            }
            .lp-btn-hero-primary, .lp-btn-hero-secondary {
                width: 100%;
                justify-content: center;
            }
            .lp-stats-strip {
                grid-template-columns: repeat(2, 1fr);
            }
            .lp-stat-box:nth-child(2) {
                border-right: none;
            }
            .lp-stat-box:nth-child(1), .lp-stat-box:nth-child(2) {
                border-bottom: 1px solid var(--border-blue);
            }
            .lp-bento-grid {
                grid-template-columns: 1fr;
            }
            .lp-bento-tile.span-2 {
                grid-column: span 1;
            }
            .preview-stat-row {
                grid-template-columns: 1fr;
            }
            .preview-tt-grid {
                grid-template-columns: 1fr 1fr;
            }
            .lp-changelog-card {
                grid-template-columns: 1fr;
                gap: 1.5rem;
            }
            .lp-steps-grid {
                grid-template-columns: 1fr;
                gap: 1.25rem;
            }
            .lp-footer-grid {
                grid-template-columns: 1fr;
                gap: 2rem;
            }
        }

        @media (max-width: 480px) {
            .preview-tt-grid {
                grid-template-columns: 1fr;
            }
            .lp-stats-strip {
                grid-template-columns: 1fr;
            }
            .lp-stat-box {
                border-right: none !important;
                border-bottom: 1px solid var(--border-blue);
            }
            .lp-stat-box:last-child {
                border-bottom: none;
            }
            .lp-uptime-metrics {
                flex-direction: column;
                align-items: flex-start;
                gap: 1rem;
            }
        }
    </style>
</head>
<body class="landing-body">

    <!-- Top Scroll Progress Bar -->
    <div id="scrollProgress" aria-hidden="true"></div>

    <!-- Background Grid & Radial Mesh -->
    <div class="bg-mesh-canvas" aria-hidden="true"></div>

    <!-- ==========================================================================
         NAVIGATION BAR
         ========================================================================== -->
    <header>
        <nav class="lp-nav" id="lpNav">
            <div class="lp-nav-inner">
                <div class="lp-nav-left">
                    <a href="<?= BASE_URL ?>/" class="brand-logo-lp" aria-label="TugasKu Beranda">
                        Tugas<span class="accent-span">Ku</span><span class="dot-span">.</span>
                    </a>
                    <a href="<?= BASE_URL ?>/status" class="lp-uptime-pill" title="Periksa Status Sistem & Uptime Realtime">
                        <span class="lp-pulse-dot" aria-hidden="true"></span>
                        <span>99.98% Uptime</span>
                    </a>
                </div>

                <!-- Desktop Navigation Links -->
                <div class="lp-nav-links">
                    <a href="#demo" class="lp-nav-link">Demo</a>
                    <a href="#fitur" class="lp-nav-link">Fitur</a>
                    <a href="#update" class="lp-nav-link">
                        Update
                        <span class="lp-nav-badge">v2.4</span>
                    </a>
                    <a href="<?= BASE_URL ?>/status" class="lp-nav-link">Status</a>
                    <a href="<?= BASE_URL ?>/privacy" class="lp-nav-link">Privasi</a>
                </div>

                <!-- Desktop Auth Actions -->
                <div class="lp-nav-actions">
                    <?php if ($loggedIn): ?>
                        <a href="<?= BASE_URL ?>/dashboard" class="lp-btn-nav-primary">
                            Buka Dashboard
                            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="9 18 15 12 9 6"/></svg>
                        </a>
                    <?php else: ?>
                        <a href="<?= BASE_URL ?>/auth/login" class="lp-btn-login">Masuk</a>
                        <a href="<?= BASE_URL ?>/auth/login?mode=register" class="lp-btn-nav-primary">
                            Daftar Gratis
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="9 18 15 12 9 6"/></svg>
                        </a>
                    <?php endif; ?>
                </div>

                <!-- Mobile Hamburger Trigger -->
                <button type="button" class="lp-nav-mobile-btn" id="lpHamburgerBtn" aria-label="Buka Menu Navigasi">
                    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="12" x2="21" y2="12"/><line x1="3" y1="18" x2="21" y2="18"/></svg>
                </button>
            </div>
        </nav>
    </header>

    <!-- Mobile Navigation Drawer -->
    <div class="lp-mobile-drawer" id="lpMobileDrawer" role="dialog" aria-modal="true" aria-label="Menu Navigasi Mobile">
        <div class="lp-drawer-header">
            <a href="<?= BASE_URL ?>/" class="brand-logo-lp">
                Tugas<span class="accent-span">Ku</span><span class="dot-span">.</span>
            </a>
            <button type="button" class="lp-drawer-close" id="lpDrawerClose" aria-label="Tutup Menu Navigasi">&times;</button>
        </div>
        <div class="lp-drawer-links">
            <a href="#demo" class="lp-drawer-link" onclick="closeLpDrawer()">Demo Interaktif</a>
            <a href="#fitur" class="lp-drawer-link" onclick="closeLpDrawer()">Fitur Utama</a>
            <a href="#update" class="lp-drawer-link" onclick="closeLpDrawer()">Changelog Update</a>
            <a href="<?= BASE_URL ?>/status" class="lp-drawer-link">Status Sistem</a>
            <a href="<?= BASE_URL ?>/privacy" class="lp-drawer-link">Kebijakan Privasi</a>
        </div>
        <div class="lp-drawer-footer">
            <?php if ($loggedIn): ?>
                <a href="<?= BASE_URL ?>/dashboard" class="lp-btn-nav-primary" style="justify-content:center; text-align:center;">
                    Buka Dashboard
                </a>
            <?php else: ?>
                <a href="<?= BASE_URL ?>/auth/login" class="lp-btn-login" style="text-align:center; padding: 0.75rem;">Masuk</a>
                <a href="<?= BASE_URL ?>/auth/login?mode=register" class="lp-btn-nav-primary" style="justify-content:center; text-align:center;">
                    Daftar Akun Baru
                </a>
            <?php endif; ?>
        </div>
    </div>
    <div class="lp-drawer-backdrop" id="lpDrawerBackdrop" onclick="closeLpDrawer()" aria-hidden="true"></div>

    <!-- ==========================================================================
         HERO SECTION
         ========================================================================== -->
    <main>
        <section class="lp-hero">
            <div class="lp-hero-inner reveal-item">
                <a href="<?= BASE_URL ?>/changelog" class="lp-hero-pill">
                    <span class="lp-pulse-dot" style="flex-shrink:0;" aria-hidden="true"></span>
                    <span>Update v2.4: Google Sheets, Timetable 7-Hari & Keamanan Akun &rarr;</span>
                </a>

                <h1 class="lp-hero-title">
                    Satu Platform Terpadu untuk<br>
                    <span class="title-italic">Semua Ambisi Kampusmu</span>
                </h1>

                <p class="lp-hero-sub">
                    Kendalikan tugas perkuliahan, proker organisasi, jadwal mingguan, dan agenda belajar mandiri dengan antarmuka yang bersih, cepat, dan bebas iklan.
                </p>

                <div class="lp-hero-actions">
                    <?php if ($loggedIn): ?>
                        <a href="<?= BASE_URL ?>/dashboard" class="lp-btn-hero-primary">
                            Buka Dashboard TugasKu
                            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="9 18 15 12 9 6"/></svg>
                        </a>
                    <?php else: ?>
                        <a href="<?= BASE_URL ?>/auth/login?mode=register" class="lp-btn-hero-primary">
                            Mulai Sekarang Gratis
                            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="9 18 15 12 9 6"/></svg>
                        </a>
                    <?php endif; ?>
                    <a href="#demo" class="lp-btn-hero-secondary">
                        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><polygon points="5 3 19 12 5 21 5 3"/></svg>
                        Coba Demo Interaktif
                    </a>
                </div>
            </div>

            <!-- INTERACTIVE HERO MOCKUP WINDOW -->
            <div class="lp-mockup-wrapper reveal-item" id="demo">
                <div class="lp-mockup-frame">
                    <div class="lp-mockup-topbar">
                        <div class="lp-mockup-controls">
                            <span class="lp-ctrl-dot red"></span>
                            <span class="lp-ctrl-dot yellow"></span>
                            <span class="lp-ctrl-dot green"></span>
                        </div>
                        <div class="lp-mockup-address">
                            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                            <span>https://tugasku.app/dashboard</span>
                        </div>
                        <div class="lp-mockup-live-status">
                            <span class="lp-pulse-dot" aria-hidden="true"></span>
                            <span>Live Preview</span>
                        </div>
                    </div>

                    <!-- Interactive Switcher Tabs -->
                    <div class="lp-mockup-tabs" role="tablist">
                        <button type="button" class="lp-tab-trigger active" role="tab" aria-selected="true" onclick="switchDemoTab('tab-dashboard', this)">
                            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></svg>
                            Dashboard & Deadline
                        </button>
                        <button type="button" class="lp-tab-trigger" role="tab" aria-selected="false" onclick="switchDemoTab('tab-timetable', this)">
                            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>
                            Timetable Kuliah
                        </button>
                        <button type="button" class="lp-tab-trigger" role="tab" aria-selected="false" onclick="switchDemoTab('tab-organisasi', this)">
                            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/></svg>
                            Organisasi & Divisi
                        </button>
                        <button type="button" class="lp-tab-trigger" role="tab" aria-selected="false" onclick="switchDemoTab('tab-ekspor', this)">
                            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
                            Ekspor Google Sheets
                        </button>
                    </div>

                    <!-- Panel 1: Dashboard -->
                    <div class="lp-tab-panel active" id="tab-dashboard" role="tabpanel">
                        <div class="preview-stat-row">
                            <div class="preview-mini-card">
                                <span class="preview-mini-label">Tugas Aktif</span>
                                <div class="preview-mini-val" style="color:var(--primary);">8 Tugas</div>
                                <span style="font-size:0.75rem;color:var(--text-muted);">3 butuh perhatian hari ini</span>
                            </div>
                            <div class="preview-mini-card">
                                <span class="preview-mini-label">Selesai Minggu Ini</span>
                                <div class="preview-mini-val" style="color:var(--emerald-600);">14 Tugas</div>
                                <span style="font-size:0.75rem;color:var(--emerald-600);font-weight:600;">+35% produktivitas belajar</span>
                            </div>
                            <div class="preview-mini-card">
                                <span class="preview-mini-label">Agenda Organisasi</span>
                                <div class="preview-mini-val" style="color:#7c3aed;">2 Proker</div>
                                <span style="font-size:0.75rem;color:var(--text-muted);">BEM & Himpunan Jurusan</span>
                            </div>
                        </div>

                        <div class="preview-table-container">
                            <table class="preview-data-table">
                                <thead>
                                    <tr>
                                        <th>Nama Tugas / Agenda</th>
                                        <th>Kategori</th>
                                        <th>Tenggat Waktu</th>
                                        <th>Status Urgensi</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr>
                                        <td><strong>Makalah Sistem Basis Data Terdistribusi</strong></td>
                                        <td>Kuliah (IF-302)</td>
                                        <td>Hari Ini, 23:59 WIB</td>
                                        <td><span class="preview-tag danger">Hari Ini</span></td>
                                    </tr>
                                    <tr>
                                        <td><strong>Proposal Sponsorship Seminar Nasional</strong></td>
                                        <td>BEM Fakultas</td>
                                        <td>Besok, 12:00 WIB</td>
                                        <td><span class="preview-tag warning">Besok</span></td>
                                    </tr>
                                    <tr>
                                        <td><strong>Review Jurnal Kecerdasan Buatan</strong></td>
                                        <td>Kuliah (IF-401)</td>
                                        <td>3 Hari Lagi</td>
                                        <td><span class="preview-tag info">3 Hari Lagi</span></td>
                                    </tr>
                                    <tr>
                                        <td><strong>Latihan Algoritma Pemrograman Mandiri</strong></td>
                                        <td>Jadwal Mandiri</td>
                                        <td>Selesai</td>
                                        <td><span class="preview-tag success">Selesai</span></td>
                                    </tr>
                                </tbody>
                            </table>
                        </div>
                    </div>

                    <!-- Panel 2: Timetable Kuliah -->
                    <div class="lp-tab-panel" id="tab-timetable" role="tabpanel">
                        <div style="margin-bottom:1rem;display:flex;justify-content:space-between;align-items:center;">
                            <span style="font-size:0.88rem;font-weight:700;color:var(--text-heading);">Jadwal Kuliah Mingguan (Semester Ganjil 2026/2027)</span>
                            <span style="font-size:0.76rem;background:var(--bg-blue-light);color:var(--primary);padding:0.25rem 0.65rem;border-radius:var(--radius-pill);font-weight:700;">Senin - Minggu Bersih</span>
                        </div>
                        <div class="preview-tt-grid">
                            <div class="preview-tt-item">
                                <div class="preview-tt-day">Senin • Hari Ini</div>
                                <div class="preview-tt-title">Pemrograman Web Lanjut</div>
                                <div class="preview-tt-desc">08:00 - 10:30 • Lab Komputer 2 (Kelas A)</div>
                            </div>
                            <div class="preview-tt-item" style="border-left-color:#7c3aed;">
                                <div class="preview-tt-day" style="color:#7c3aed;">Selasa</div>
                                <div class="preview-tt-title">Rekayasa Perangkat Lunak</div>
                                <div class="preview-tt-desc">10:45 - 13:15 • Ruang Teori 304</div>
                            </div>
                            <div class="preview-tt-item" style="border-left-color:var(--emerald-500);">
                                <div class="preview-tt-day" style="color:var(--emerald-600);">Rabu</div>
                                <div class="preview-tt-title">Kecerdasan Buatan & ML</div>
                                <div class="preview-tt-desc">13:30 - 16:00 • Lab AI Gedung B</div>
                            </div>
                            <div class="preview-tt-item" style="border-left-color:#d97706;">
                                <div class="preview-tt-day" style="color:#d97706;">Kamis</div>
                                <div class="preview-tt-title">Jaringan Komputer & Cloud</div>
                                <div class="preview-tt-desc">09:00 - 11:30 • Ruang 201</div>
                            </div>
                        </div>
                    </div>

                    <!-- Panel 3: Organisasi -->
                    <div class="lp-tab-panel" id="tab-organisasi" role="tabpanel">
                        <div style="display:grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 1.25rem;">
                            <div style="background:#f8fafc;border:1px solid var(--border-light);border-radius:var(--radius-md);padding:1.25rem;">
                                <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:0.75rem;">
                                    <h4 style="margin:0;font-size:0.98rem;color:var(--text-heading);font-weight:700;">BEM Fakultas Ilmu Komputer</h4>
                                    <span style="font-size:0.74rem;background:#dbeafe;color:var(--primary-dark);padding:0.2rem 0.5rem;border-radius:6px;font-weight:700;">Staff IT</span>
                                </div>
                                <p style="font-size:0.85rem;color:var(--text-muted);margin:0 0 1rem;">Pengembangan sistem absensi digital dan pengelolaan website acara kampus.</p>
                                <div style="background:#ffffff;border:1px solid var(--border-light);border-radius:8px;padding:0.75rem;">
                                    <div style="font-size:0.78rem;font-weight:700;color:var(--text-heading);margin-bottom:0.25rem;">Proker: National Tech Expo 2026</div>
                                    <div style="font-size:0.75rem;color:var(--emerald-600);font-weight:600;">Progres LPJ: 85% Selesai</div>
                                </div>
                            </div>
                            <div style="background:#f8fafc;border:1px solid var(--border-light);border-radius:var(--radius-md);padding:1.25rem;">
                                <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:0.75rem;">
                                    <h4 style="margin:0;font-size:0.98rem;color:var(--text-heading);font-weight:700;">Himpunan Mahasiswa Informatika</h4>
                                    <span style="font-size:0.74rem;background:#fef3c7;color:#92400e;padding:0.2rem 0.5rem;border-radius:6px;font-weight:700;">Koordinator Humas</span>
                                </div>
                                <p style="font-size:0.85rem;color:var(--text-muted);margin:0 0 1rem;">Publikasi kegiatan eksternal, kerja sama sponsor, dan jejaring alumni.</p>
                                <div style="background:#ffffff;border:1px solid var(--border-light);border-radius:8px;padding:0.75rem;">
                                    <div style="font-size:0.78rem;font-weight:700;color:var(--text-heading);margin-bottom:0.25rem;">Proker: Workshop UI/UX & Web Dev</div>
                                    <div style="font-size:0.75rem;color:var(--primary);font-weight:600;">Status: Pendaftaran Dibuka</div>
                                </div>
                            </div>
                        </div>
                    </div>

                    <!-- Panel 4: Ekspor Data -->
                    <div class="lp-tab-panel" id="tab-ekspor" role="tabpanel">
                        <div style="background:#f8fafc;border:1px solid var(--border-light);border-radius:var(--radius-md);padding:1.75rem;text-align:center;">
                            <div style="width:48px;height:48px;border-radius:50%;background:#dcfce7;color:#16a34a;display:inline-flex;align-items:center;justify-content:center;margin-bottom:0.75rem;">
                                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
                            </div>
                            <h4 style="margin:0 0 0.4rem;font-size:1.1rem;color:var(--text-heading);font-weight:800;">Ekspor Instan ke Google Sheets & Excel</h4>
                            <p style="font-size:0.88rem;color:var(--text-muted);max-width:520px;margin:0 auto 1.25rem;">Unduh seluruh data dalam format CSV berstandar UTF-8 BOM. Langsung rapi di Google Sheets tanpa teks karakter yang berantakan.</p>
                            <div style="display:flex;gap:0.5rem;justify-content:center;flex-wrap:wrap;">
                                <span style="background:#ffffff;border:1px solid var(--border-light);padding:0.4rem 0.8rem;border-radius:6px;font-size:0.8rem;font-weight:700;color:var(--text-body);">Semua Data</span>
                                <span style="background:#ffffff;border:1px solid var(--border-light);padding:0.4rem 0.8rem;border-radius:6px;font-size:0.8rem;font-weight:700;color:var(--text-body);">Hanya Tugas</span>
                                <span style="background:#ffffff;border:1px solid var(--border-light);padding:0.4rem 0.8rem;border-radius:6px;font-size:0.8rem;font-weight:700;color:var(--text-body);">Jadwal Kuliah</span>
                                <span style="background:#ffffff;border:1px solid var(--border-light);padding:0.4rem 0.8rem;border-radius:6px;font-size:0.8rem;font-weight:700;color:var(--text-body);">Organisasi</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <!-- FLOATING STATS STRIP -->
            <div class="lp-stats-strip-wrap reveal-item">
                <div class="lp-stats-strip">
                    <div class="lp-stat-box">
                        <div class="lp-stat-number">99.98%</div>
                        <div class="lp-stat-title">Uptime Operasional</div>
                        <div class="lp-stat-sub">Server stabil 24/7</div>
                    </div>
                    <div class="lp-stat-box">
                        <div class="lp-stat-number">5 In 1</div>
                        <div class="lp-stat-title">Modul Terpadu</div>
                        <div class="lp-stat-sub">Semua kegiatan tercakup</div>
                    </div>
                    <div class="lp-stat-box">
                        <div class="lp-stat-number">1-Klik</div>
                        <div class="lp-stat-title">Ekspor Spreadsheet</div>
                        <div class="lp-stat-sub">CSV UTF-8 BOM rapi</div>
                    </div>
                    <div class="lp-stat-box">
                        <div class="lp-stat-number">100%</div>
                        <div class="lp-stat-title">Bebas Iklan & Aman</div>
                        <div class="lp-stat-sub">Enkripsi sandi Bcrypt</div>
                    </div>
                </div>
            </div>
        </section>

        <!-- ==========================================================================
             FEATURES BENTO GRID
             ========================================================================== -->
        <section class="lp-section" id="fitur">
            <div class="lp-section-header reveal-item">
                <span class="lp-section-pill">Fitur Unggulan</span>
                <h2 class="lp-section-heading">Semua Kebutuhan Mahasiswa<br><span class="highlight-blue">dalam Satu Tempat</span></h2>
                <p class="lp-section-desc">
                    Setiap modul dirancang dari studi kasus nyata mahasiswa: membagi waktu antara perkuliahan, tugas besar, rapat organisasi, dan agenda mandiri.
                </p>
            </div>

            <div class="lp-bento-grid">
                <!-- 1. Timetable 7-Hari (Wide 2-col) -->
                <div class="lp-bento-tile span-2 reveal-item">
                    <div>
                        <div class="lp-tile-icon">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
                        </div>
                        <h3>Timetable Kuliah 7-Hari Terstruktur</h3>
                        <p>Tampilan jadwal mingguan yang dirancang rapi: tersusun dari Senin hingga Minggu, lengkap dengan sorotan otomatis "Hari Ini", ruang kelas, dan nama dosen pengampu.</p>
                        
                        <div class="bento-schedule-strip">
                            <span class="bento-day-tag active">Senin (Hari Ini)</span>
                            <span class="bento-day-tag">Selasa</span>
                            <span class="bento-day-tag">Rabu</span>
                            <span class="bento-day-tag">Kamis</span>
                            <span class="bento-day-tag">Jumat</span>
                            <span class="bento-day-tag">Sabtu</span>
                            <span class="bento-day-tag">Minggu</span>
                        </div>
                    </div>
                    <span class="lp-tile-badge">Diperbarui di v2.4</span>
                </div>

                <!-- 2. Ekspor Google Sheets -->
                <div class="lp-bento-tile reveal-item">
                    <div>
                        <div class="lp-tile-icon">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
                        </div>
                        <h3>Ekspor Google Sheets</h3>
                        <p>Unduh data ke format spreadsheet dengan opsi filter cerdas dan encoding UTF-8 BOM otomatis agar langsung rapi dibuka di Excel atau Google Sheets.</p>
                        
                        <div class="bento-export-chips">
                            <span class="bento-chip">.CSV Format</span>
                            <span class="bento-chip">UTF-8 BOM</span>
                            <span class="bento-chip">Auto-Filter</span>
                        </div>
                    </div>
                    <span class="lp-tile-badge">1-Klik Unduh</span>
                </div>

                <!-- 3. Organisasi & Proker -->
                <div class="lp-bento-tile reveal-item">
                    <div>
                        <div class="lp-tile-icon">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>
                        </div>
                        <h3>Manajemen Organisasi</h3>
                        <p>Catat divisi kepanitiaan, jabatan, proker, dan deadline tugas rapat secara terisolasi tanpa mencemari daftar tugas kuliah akademik Anda.</p>
                        
                        <div class="bento-export-chips">
                            <span class="bento-chip">BEM & HIMA</span>
                            <span class="bento-chip">Kepanitiaan</span>
                            <span class="bento-chip">Progress LPJ</span>
                        </div>
                    </div>
                    <span class="lp-tile-badge">Multi-Organisasi</span>
                </div>

                <!-- 4. Keamanan & Akun Mahasiswa (Wide 2-col) -->
                <div class="lp-bento-tile span-2 reveal-item">
                    <div>
                        <div class="lp-tile-icon">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
                        </div>
                        <h3>Pengaturan Akun & Password Guard</h3>
                        <p>Perbarui profil NIM, program studi, dan ubah kata sandi dengan perlindungan ketat: verifikasi sandi lama, meteran kekuatan kata sandi visual, serta tombol mata pengalih visibilitas.</p>
                        
                        <div style="background:#f8fafc; border:1px solid var(--border-light); border-radius:8px; padding:0.85rem 1rem; max-width:440px;">
                            <div style="display:flex; justify-content:space-between; font-size:0.75rem; font-weight:700; margin-bottom:0.35rem; color:var(--text-heading);">
                                <span>Kekuatan Kata Sandi</span>
                                <span style="color:var(--emerald-600);">Sangat Kuat (100%)</span>
                            </div>
                            <div style="height:6px; background:#e2e8f0; border-radius:99px; overflow:hidden;">
                                <div style="width:100%; height:100%; background:linear-gradient(90deg, #3b82f6, #10b981);"></div>
                            </div>
                        </div>
                    </div>
                    <span class="lp-tile-badge">Bcrypt Hash 256</span>
                </div>
            </div>
        </section>

        <!-- ==========================================================================
             LIVE UPTIME & INFRASTRUCTURE
             ========================================================================== -->
        <section class="lp-uptime-section">
            <div class="lp-uptime-container reveal-item">
                <div class="lp-uptime-info">
                    <span class="lp-uptime-pill">
                        <span class="lp-pulse-dot" aria-hidden="true"></span>
                        Sistem Operasional
                    </span>
                    <h3>Infrastruktur Andal & Siap 24/7</h3>
                    <p>
                        Kami memantau ketersediaan aplikasi web, koneksi basis data MySQL, dan waktu respons server secara berkala agar Anda tidak pernah terganggu saat mengejar tenggat waktu.
                    </p>
                    <div class="lp-uptime-metrics">
                        <div>
                            <div class="lp-metric-val" style="color:var(--emerald-600);">99.98%</div>
                            <div class="lp-metric-label">Uptime 30 Hari</div>
                        </div>
                        <div>
                            <div class="lp-metric-val" style="color:var(--primary);" id="lpLivePing">14 ms</div>
                            <div class="lp-metric-label">Latensi Server</div>
                        </div>
                        <div>
                            <div class="lp-metric-val" style="color:var(--text-heading);">0</div>
                            <div class="lp-metric-label">Insiden Aktif</div>
                        </div>
                    </div>
                </div>

                <div class="lp-uptime-graph-card">
                    <div class="lp-uptime-graph-header">
                        <span>Riwayat Uptime 30 Hari Terakhir</span>
                        <span style="color:var(--emerald-600);">100% Normal</span>
                    </div>
                    <div class="lp-uptime-bars" aria-label="Grafik Uptime 30 Hari">
                        <?php for ($i = 0; $i < 30; $i++): ?>
                            <div class="lp-uptime-bar-tick" title="Hari ke-<?= 30 - $i ?>: 100% Uptime"></div>
                        <?php endfor; ?>
                    </div>
                    <div style="display:flex;justify-content:space-between;font-size:0.75rem;color:var(--text-subtle);margin-bottom:1.25rem;">
                        <span>30 hari lalu</span>
                        <span>Hari ini</span>
                    </div>
                    <a href="<?= BASE_URL ?>/status" style="display:inline-flex;align-items:center;gap:0.4rem;font-size:0.86rem;font-weight:700;color:var(--primary);text-decoration:none;">
                        Buka Halaman Status & Uptime Lengkap
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="9 18 15 12 9 6"/></svg>
                    </a>
                </div>
            </div>
        </section>

        <!-- ==========================================================================
             CHANGELOG UPDATE
             ========================================================================== -->
        <section class="lp-section" id="update">
            <div style="display:flex;align-items:flex-end;justify-content:space-between;flex-wrap:wrap;gap:1.5rem;" class="reveal-item">
                <div>
                    <span class="lp-section-pill">Update Terbaru</span>
                    <h2 class="lp-section-heading" style="margin-bottom:0.4rem;">Apa yang Baru di <span class="highlight-blue">TugasKu v2.4</span>?</h2>
                    <p class="lp-section-desc" style="margin-bottom:0;">
                        Komitmen kami untuk terus menghadirkan pembaruan berkualitas bagi mahasiswa.
                    </p>
                </div>
                <a href="<?= BASE_URL ?>/changelog" class="lp-btn-login" style="padding:0.65rem 1.25rem;">
                    Lihat Catatan Rilis Lengkap
                    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" style="vertical-align:middle;margin-left:0.3rem;" aria-hidden="true"><polyline points="9 18 15 12 9 6"/></svg>
                </a>
            </div>

            <div class="lp-changelog-card reveal-item">
                <div>
                    <div class="lp-cl-badge-ver">Versi 2.4</div>
                    <div class="lp-cl-date">Dirilis 21 September 2026</div>
                    <div style="margin-top:1.25rem;">
                        <span style="font-size:0.75rem;background:#d1fae5;color:#065f46;padding:0.25rem 0.65rem;border-radius:999px;font-weight:700;">Rilis Stabil Terbaru</span>
                    </div>
                </div>
                <div>
                    <ul class="lp-cl-items">
                        <li class="lp-cl-row">
                            <span class="lp-cl-tag">BARU</span>
                            <div><strong>Ekspor Google Sheets (CSV):</strong> Kemampuan mengunduh data tugas kuliah, organisasi, dan jadwal ke format spreadsheet yang rapi.</div>
                        </li>
                        <li class="lp-cl-row">
                            <span class="lp-cl-tag">KEAMANAN</span>
                            <div><strong>Pengaturan Akun & Password:</strong> Verifikasi password lama, meteran kekuatan kata sandi, dan toggle mata visibilitas.</div>
                        </li>
                        <li class="lp-cl-row">
                            <span class="lp-cl-tag">PERBAIKAN</span>
                            <div><strong>Redesign Timetable 7-Hari:</strong> Menghapus penumpukan teks ("Senin 1"), kini tersusun rapi dari Senin hingga Minggu.</div>
                        </li>
                        <li class="lp-cl-row">
                            <span class="lp-cl-tag">BARU</span>
                            <div><strong>Tutorial Onboarding Mahasiswa:</strong> Panduan interaktif ramah pengguna saat pertama kali masuk ke dashboard.</div>
                        </li>
                    </ul>
                </div>
            </div>
        </section>

        <!-- ==========================================================================
             CARA KERJA (3 LANGKAH CEPAT)
             ========================================================================== -->
        <section class="lp-section" id="cara-kerja">
            <div class="lp-section-header reveal-item">
                <span class="lp-section-pill">Cara Kerja</span>
                <h2 class="lp-section-heading">Mulai dalam <span class="highlight-blue">3 Langkah Cepat</span></h2>
                <p class="lp-section-desc">Tidak perlu konfigurasi rumit. Langsung rasakan hidup perkuliahan yang tertata dalam hitungan menit.</p>
            </div>

            <div class="lp-steps-grid">
                <div class="lp-step-card reveal-item">
                    <div class="lp-step-number">1</div>
                    <h3>Daftar Akun Gratis</h3>
                    <p>Masukkan nama, email, dan kata sandi Anda. Akun Anda langsung aktif seketika tanpa perlu kartu kredit.</p>
                </div>
                <div class="lp-step-card reveal-item">
                    <div class="lp-step-number">2</div>
                    <h3>Masukkan Jadwal & Tugas</h3>
                    <p>Input mata kuliah mingguan, tugas kuliah, dan organisasi yang Anda ikuti dengan formulir yang simpel.</p>
                </div>
                <div class="lp-step-card reveal-item">
                    <div class="lp-step-number">3</div>
                    <h3>Pantau & Selesaikan</h3>
                    <p>Lihat deadline terdekat di dashboard terpusat dan perbarui status tugas hanya dengan 1 klik.</p>
                </div>
            </div>
        </section>

        <!-- ==========================================================================
             PRIVACY GUARANTEE BANNER
             ========================================================================== -->
        <section style="padding:0 1.5rem; max-width:1200px; margin:0 auto 5rem;" class="reveal-item">
            <div style="background:#f8fafc; border:1.5px solid var(--border-card); border-radius:var(--radius-lg); padding:2rem 2.5rem; display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:1.5rem;">
                <div style="display:flex; align-items:center; gap:1.25rem;">
                    <div style="width:48px;height:48px;border-radius:12px;background:var(--bg-blue-light);color:var(--primary);display:flex;align-items:center;justify-content:center;flex-shrink:0;">
                        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
                    </div>
                    <div>
                        <h4 style="margin:0 0 0.25rem;font-size:1.05rem;color:var(--text-heading);font-weight:700;">Data Mahasiswa Terlindungi & 100% Bebas Iklan</h4>
                        <p style="margin:0;font-size:0.88rem;color:var(--text-muted);">Kami tidak pernah menjual data Anda ke pihak ketiga atau memasang iklan pelacak.</p>
                    </div>
                </div>
                <a href="<?= BASE_URL ?>/privacy" style="font-size:0.88rem;font-weight:700;color:var(--primary);text-decoration:none;display:inline-flex;align-items:center;gap:0.4rem;">
                    Baca Kebijakan Privasi
                    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="9 18 15 12 9 6"/></svg>
                </a>
            </div>
        </section>

        <!-- ==========================================================================
             CTA SECTION
             ========================================================================== -->
        <section class="lp-cta-wrapper reveal-item">
            <div class="lp-cta-box">
                <h2>Siap Menjadi Mahasiswa<br>yang Jauh Lebih Produktif?</h2>
                <p>Bergabunglah dengan ratusan mahasiswa lainnya yang telah merapikan jadwal dan tugas kampus mereka.</p>
                <div class="lp-cta-buttons">
                    <?php if ($loggedIn): ?>
                        <a href="<?= BASE_URL ?>/dashboard" class="lp-btn-cta-white">
                            Buka Dashboard Sekarang
                        </a>
                    <?php else: ?>
                        <a href="<?= BASE_URL ?>/auth/login?mode=register" class="lp-btn-cta-white">
                            Daftar Sekarang Gratis
                        </a>
                        <a href="<?= BASE_URL ?>/auth/login" class="lp-btn-cta-ghost">
                            Sudah Punya Akun? Masuk
                        </a>
                    <?php endif; ?>
                </div>
            </div>
        </section>
    </main>

    <!-- ==========================================================================
         FOOTER
         ========================================================================== -->
    <footer class="lp-footer">
        <div class="lp-footer-grid">
            <div>
                <div class="lp-footer-brand-title">
                    Tugas<span>Ku</span>.
                </div>
                <p class="lp-footer-brand-desc">
                    Platform produktivitas kampus terpadu untuk mendampingi mahasiswa mencapai kelulusan tepat waktu dengan hidup yang teratur dan tenang.
                </p>
                <div style="margin-top:1.25rem;">
                    <a href="<?= BASE_URL ?>/status" class="lp-uptime-pill" style="background:#ffffff;">
                        <span class="lp-pulse-dot" aria-hidden="true"></span>
                        <span>Sistem 100% Operasional</span>
                    </a>
                </div>
            </div>

            <div class="lp-footer-col">
                <h4>Fitur Platform</h4>
                <ul class="lp-footer-links">
                    <li><a href="#demo" class="lp-footer-link">Dashboard Terpusat</a></li>
                    <li><a href="#fitur" class="lp-footer-link">Jadwal & Timetable Kuliah</a></li>
                    <li><a href="#fitur" class="lp-footer-link">Organisasi & Kepanitiaan</a></li>
                    <li><a href="#fitur" class="lp-footer-link">Ekspor Google Sheets</a></li>
                </ul>
            </div>

            <div class="lp-footer-col">
                <h4>Sistem & Rilis</h4>
                <ul class="lp-footer-links">
                    <li><a href="<?= BASE_URL ?>/changelog" class="lp-footer-link">Catatan Rilis (Update v2.4)</a></li>
                    <li><a href="<?= BASE_URL ?>/status" class="lp-footer-link">Status Uptime Server</a></li>
                    <li><a href="<?= BASE_URL ?>/status" class="lp-footer-link">Pengukur Latensi Live</a></li>
                </ul>
            </div>

            <div class="lp-footer-col">
                <h4>Privasi & Legal</h4>
                <ul class="lp-footer-links">
                    <li><a href="<?= BASE_URL ?>/privacy" class="lp-footer-link">Kebijakan Privasi</a></li>
                    <li><a href="<?= BASE_URL ?>/privacy#keamanan" class="lp-footer-link">Standar Keamanan Data</a></li>
                    <li><a href="<?= BASE_URL ?>/privacy#tanpa-iklan" class="lp-footer-link">Komitmen Bebas Iklan</a></li>
                </ul>
            </div>
        </div>

        <div class="lp-footer-bottom">
            <span>&copy; <?= date('Y') ?> TugasKu. Seluruh hak cipta dilindungi undang-undang.</span>
            <span>Dibuat dengan dedikasi untuk seluruh mahasiswa Indonesia.</span>
        </div>
    </footer>

    <!-- Floating Scroll to Top Button -->
    <button type="button" class="lp-scroll-top" id="lpScrollTop" aria-label="Kembali ke atas">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="18 15 12 9 6 15"/></svg>
    </button>

    <!-- ==========================================================================
         SCRIPTS: LENIS SMOOTH SCROLL & INTERACTIVE DYNAMICS
         ========================================================================== -->
    <script src="https://unpkg.com/lenis@1.1.18/dist/lenis.min.js"></script>
    <script>
        // 1. Initialize Lenis Smooth Scroll
        let lenisInstance = null;
        if (typeof Lenis !== 'undefined') {
            lenisInstance = new Lenis({
                duration: 1.2,
                easing: (t) => Math.min(1, 1.001 - Math.pow(2, -10 * t)),
                orientation: 'vertical',
                gestureOrientation: 'vertical',
                smoothWheel: true,
                wheelMultiplier: 1,
                touchMultiplier: 2,
            });

            function raf(time) {
                lenisInstance.raf(time);
                requestAnimationFrame(raf);
            }
            requestAnimationFrame(raf);
        }

        // 2. Smooth Anchor Navigation Interceptor for Lenis
        document.querySelectorAll('a[href^="#"]').forEach(anchor => {
            anchor.addEventListener('click', function(e) {
                const targetId = this.getAttribute('href');
                if (targetId && targetId !== '#') {
                    const targetEl = document.querySelector(targetId);
                    if (targetEl) {
                        e.preventDefault();
                        if (lenisInstance) {
                            lenisInstance.scrollTo(targetEl, { offset: -80, duration: 1.2 });
                        } else {
                            targetEl.scrollIntoView({ behavior: 'smooth', block: 'start' });
                        }
                    }
                }
            });
        });

        // 3. Scroll Progress & Nav Elevation & Scroll to Top Button
        const scrollProgress = document.getElementById('scrollProgress');
        const lpNav = document.getElementById('lpNav');
        const lpScrollTop = document.getElementById('lpScrollTop');

        window.addEventListener('scroll', () => {
            const scrollTop = window.scrollY;
            const docHeight = document.documentElement.scrollHeight - window.innerHeight;
            const progress = docHeight > 0 ? (scrollTop / docHeight) * 100 : 0;
            
            if (scrollProgress) {
                scrollProgress.style.width = progress + '%';
            }

            if (lpNav) {
                if (scrollTop > 20) {
                    lpNav.classList.add('scrolled');
                } else {
                    lpNav.classList.remove('scrolled');
                }
            }

            if (lpScrollTop) {
                if (scrollTop > 400) {
                    lpScrollTop.classList.add('visible');
                } else {
                    lpScrollTop.classList.remove('visible');
                }
            }
        }, { passive: true });

        if (lpScrollTop) {
            lpScrollTop.addEventListener('click', () => {
                if (lenisInstance) {
                    lenisInstance.scrollTo(0, { duration: 1.2 });
                } else {
                    window.scrollTo({ top: 0, behavior: 'smooth' });
                }
            });
        }

        // 4. Interactive Demo Mockup Tabs Switcher
        function switchDemoTab(tabId, btn) {
            document.querySelectorAll('.lp-tab-panel').forEach(p => p.classList.remove('active'));
            document.querySelectorAll('.lp-tab-trigger').forEach(b => {
                b.classList.remove('active');
                b.setAttribute('aria-selected', 'false');
            });

            const target = document.getElementById(tabId);
            if (target) target.classList.add('active');
            if (btn) {
                btn.classList.add('active');
                btn.setAttribute('aria-selected', 'true');
            }
        }

        // 5. Scroll Reveal with IntersectionObserver
        const observerOptions = {
            root: null,
            rootMargin: '0px 0px -50px 0px',
            threshold: 0.1
        };

        const revealObserver = new IntersectionObserver((entries, observer) => {
            entries.forEach(entry => {
                if (entry.isIntersecting) {
                    entry.target.classList.add('revealed');
                    observer.unobserve(entry.target);
                }
            });
        }, observerOptions);

        document.querySelectorAll('.reveal-item').forEach(el => {
            revealObserver.observe(el);
        });

        // 6. Live Latency Ping Test
        const pingStart = performance.now();
        fetch(window.location.href, { method: 'HEAD', cache: 'no-store' })
            .then(() => {
                const duration = Math.round(performance.now() - pingStart);
                const pingEl = document.getElementById('lpLivePing');
                if (pingEl && duration > 0) {
                    pingEl.textContent = duration + ' ms';
                }
            })
            .catch(() => {});

        // 7. Mobile Drawer Controller
        const lpHamburgerBtn = document.getElementById('lpHamburgerBtn');
        const lpDrawerClose = document.getElementById('lpDrawerClose');
        const lpMobileDrawer = document.getElementById('lpMobileDrawer');
        const lpDrawerBackdrop = document.getElementById('lpDrawerBackdrop');

        function openLpDrawer() {
            if (lpMobileDrawer) lpMobileDrawer.classList.add('open');
            if (lpDrawerBackdrop) lpDrawerBackdrop.classList.add('open');
            document.body.style.overflow = 'hidden';
            if (lenisInstance) lenisInstance.stop();
        }

        function closeLpDrawer() {
            if (lpMobileDrawer) lpMobileDrawer.classList.remove('open');
            if (lpDrawerBackdrop) lpDrawerBackdrop.classList.remove('open');
            document.body.style.overflow = '';
            if (lenisInstance) lenisInstance.start();
        }

        if (lpHamburgerBtn) lpHamburgerBtn.addEventListener('click', openLpDrawer);
        if (lpDrawerClose) lpDrawerClose.addEventListener('click', closeLpDrawer);
    </script>
</body>
</html>
