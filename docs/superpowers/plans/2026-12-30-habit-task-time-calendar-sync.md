# Habit ↔ Task Two-Way Sync, Time Windows & Calendar Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add optional `start_time`–`end_time` windows to both Habits and Tasks, optional two-way Habit ↔ Task linking with 3-state status sync (`Belum dikerjakan`, `Sedang`, `Selesai`), Calendar placement (timed grid vs *Seharian* all-day row), and direct quick-status toggling from Calendar views while preserving all existing Pleriva features and PRD design tokens.

**Architecture:** Extend `habits` (`start_time`, `end_time`) and `tasks` (`start_time`, `end_time`, `habit_id`), plus add `habit_daily_states` (`habit_id`, `state_date`, `status`) via migration `010_habit_task_sync_times.sql`. Implement a clean bidirectional sync service between `tasks` and `habits` (breaking recursion via direct SQLC queries), project time windows in `calendar/service.go`, and wire shadcn/ui + lucide-react controls across Habits, Tasks, and Calendar UI.

**Tech Stack:** Go Modular Monolith (`chi`, `pgx/v5`, `SQLC`, `goose`), PostgreSQL, React + TypeScript + Vite + Tailwind + `shadcn/ui` + `lucide-react`.

**Spec:** `RULES.md`, `docs/Pleriva_PRD_v1.1.md`, and user brainstorming approval (`2026-12-30`).

## Global Constraints
- `GOARCH=386` 32-bit safe (`int64` / `time.Time`), no Docker, SQL/Go/API `snake_case` English, UI Bahasa Indonesia, zero emojis.
- Preserve all existing features (`task_work_sessions`, measurable habit logs, rest/skip days, recurring rules) unchanged when time/link fields are left empty.
- Only commit/push on `staging` first, then merge/push to `main` after full backend + frontend verification passes.
