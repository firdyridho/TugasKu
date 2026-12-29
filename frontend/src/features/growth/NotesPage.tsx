import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import {
  Archive,
  ArchiveRestore,
  ArrowRight,
  FileText,
  Pin,
  PinOff,
  Plus,
  Search,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Skeleton } from '@/components/ui/skeleton';
import { Switch } from '@/components/ui/switch';
import { useCategories } from '@/lib/api/categories';
import { ApiError } from '@/lib/api/client';
import {
  useArchiveNote,
  useCreateNote,
  useDeleteNote,
  useNotes,
  useUpdateNote,
  type NoteBlock,
  type NoteDTO,
} from '@/lib/api/notes';
import { cn } from '@/lib/utils';

function createInitialBlock(): NoteBlock {
  const id =
    typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
      ? crypto.randomUUID()
      : `blk_${Date.now()}`;
  return { id, type: 'paragraph', content: '' };
}

function getFirstBlockSnippet(blocks: NoteBlock[]): string {
  for (const block of blocks) {
    const text = block.content?.trim();
    if (!text) continue;
    const formatted =
      block.type === 'code'
        ? `Kode: ${text}`
        : block.type === 'quote'
          ? `"${text}"`
          : text;
    return formatted.length > 150 ? `${formatted.slice(0, 147)}...` : formatted;
  }
  return 'Catatan kosong — ketuk untuk mulai menulis blok.';
}

function formatUpdatedStamp(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(d);
}

export function NotesPage() {
  const navigate = useNavigate();

  const [categoryFilter, setCategoryFilter] = useState<string>('all');
  const [searchInput, setSearchInput] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');
  const [showArchived, setShowArchived] = useState(false);
  const [page, setPage] = useState(1);
  const [deleteTarget, setDeleteTarget] = useState<NoteDTO | null>(null);

  useEffect(() => {
    const t = window.setTimeout(() => {
      setDebouncedQuery(searchInput.trim());
      setPage(1);
    }, 250);
    return () => window.clearTimeout(t);
  }, [searchInput]);

  const { data: categories = [] } = useCategories(false);
  const { data: notesResp, isLoading } = useNotes({
    page,
    per_page: 24,
    archived: showArchived ? 'archived' : 'active',
    category_id: categoryFilter,
    q: debouncedQuery,
  });

  const createNote = useCreateNote();
  const updateNote = useUpdateNote();
  const archiveNote = useArchiveNote();
  const deleteNote = useDeleteNote();

  const notes = useMemo(() => notesResp?.data ?? [], [notesResp?.data]);
  const meta = notesResp?.meta;

  const pinnedNotes = useMemo(() => notes.filter((n) => n.is_pinned), [notes]);
  const otherNotes = useMemo(() => notes.filter((n) => !n.is_pinned), [notes]);

  const handleCreateQuickNote = async () => {
    const initialCategoryId =
      categoryFilter !== 'all' && categoryFilter !== 'uncategorized' ? categoryFilter : null;
    try {
      const created = await createNote.mutateAsync({
        title: 'Catatan Baru',
        category_id: initialCategoryId,
        content_blocks: [createInitialBlock()],
        is_pinned: false,
      });
      navigate(`/growth/notes/${created.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membuat catatan baru.');
    }
  };

  const handleTogglePin = async (note: NoteDTO) => {
    try {
      await updateNote.mutateAsync({
        id: note.id,
        data: { is_pinned: !note.is_pinned },
      });
      toast.success(!note.is_pinned ? 'Catatan disematkan.' : 'Semat catatan dilepas.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengubah status semat.');
    }
  };

  const handleArchiveToggle = async (note: NoteDTO) => {
    const nextArchived = !note.archived_at;
    try {
      await archiveNote.mutateAsync({ id: note.id, archived: nextArchived });
      toast.success(nextArchived ? 'Catatan dipindahkan ke arsip.' : 'Catatan dipulihkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengubah arsip catatan.');
    }
  };

  const handleDeleteConfirm = async () => {
    if (!deleteTarget) return;
    try {
      await deleteNote.mutateAsync(deleteTarget.id);
      toast.success('Catatan dihapus.');
      setDeleteTarget(null);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus catatan.');
    }
  };

  const renderNoteCard = (note: NoteDTO) => (
    <Card
      key={note.id}
      className={cn(
        'transition-colors hover:border-burgundy/35',
        note.archived_at && 'opacity-80',
      )}
    >
      <CardContent className="flex h-full flex-col justify-between gap-4 p-5">
        <div className="space-y-2.5">
          <div className="flex items-center justify-between gap-2">
            <div className="flex min-w-0 flex-wrap items-center gap-1.5">
              {note.category_name ? (
                <Badge variant="outline" className="gap-1.5 text-[11px]">
                  <span
                    className="h-2 w-2 shrink-0 rounded-full"
                    style={{ backgroundColor: note.category_color_hex ?? '#5B2633' }}
                  />
                  <span className="truncate">{note.category_name}</span>
                </Badge>
              ) : (
                <Badge variant="secondary" className="text-[11px]">
                  Tanpa Kategori
                </Badge>
              )}
              {note.is_pinned && (
                <Badge variant="outline" className="gap-1 border-burgundy/35 text-[11px] text-burgundy">
                  <Pin className="h-3 w-3" strokeWidth={1.75} />
                  Disematkan
                </Badge>
              )}
              {note.archived_at && (
                <Badge variant="outline" className="text-[11px] text-ink-secondary">
                  Arsip
                </Badge>
              )}
            </div>

            <span className="shrink-0 font-mono text-[11px] tabular-nums text-ink-secondary">
              {note.content_blocks.length} blok
            </span>
          </div>

          <Link
            to={`/growth/notes/${note.id}`}
            className="block text-base font-semibold text-ink transition-colors hover:text-burgundy"
          >
            {note.title}
          </Link>

          <p className="line-clamp-3 text-sm leading-relaxed text-ink-secondary">
            {getFirstBlockSnippet(note.content_blocks)}
          </p>
        </div>

        <div className="flex items-center justify-between border-t border-subtle pt-3">
          <div className="flex items-center gap-3">
            <Link
              to={`/growth/notes/${note.id}`}
              className="inline-flex items-center gap-1 text-xs font-semibold text-burgundy hover:underline"
            >
              <span>Buka</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
            <span className="font-mono text-[11px] tabular-nums text-ink-secondary">
              {formatUpdatedStamp(note.updated_at)}
            </span>
          </div>

          <div className="flex items-center gap-1">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className={cn(
                'h-8 px-2',
                note.is_pinned ? 'text-burgundy' : 'text-ink-secondary hover:text-ink',
              )}
              title={note.is_pinned ? 'Lepas semat' : 'Sematkan catatan'}
              onClick={() => handleTogglePin(note)}
            >
              {note.is_pinned ? (
                <PinOff className="h-4 w-4" strokeWidth={1.75} />
              ) : (
                <Pin className="h-4 w-4" strokeWidth={1.75} />
              )}
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="h-8 px-2 text-ink-secondary hover:text-ink"
              title={note.archived_at ? 'Pulihkan dari arsip' : 'Arsipkan'}
              onClick={() => handleArchiveToggle(note)}
            >
              {note.archived_at ? (
                <ArchiveRestore className="h-4 w-4" strokeWidth={1.75} />
              ) : (
                <Archive className="h-4 w-4" strokeWidth={1.75} />
              )}
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="h-8 px-2 text-ink-secondary hover:text-danger"
              title="Hapus catatan"
              onClick={() => setDeleteTarget(note)}
            >
              <Trash2 className="h-4 w-4" strokeWidth={1.75} />
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );

  return (
    <div className="space-y-6">
      {/* Header Editorial */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div className="min-w-0 flex-1 space-y-1">
          <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
            My Growth
          </p>
          <h1 className="font-display text-3xl tracking-tight text-ink sm:text-4xl">
            Catatan Pribadi
          </h1>
          <p className="max-w-xl text-sm text-ink-secondary">
            Ruang catatan bebas berbasis blok untuk ringkasan belajar, ide tulisan, dan rujukan cepat.
          </p>
        </div>

        <Button
          type="button"
          size="sm"
          className="shrink-0 gap-1.5 self-start whitespace-nowrap sm:self-auto"
          disabled={createNote.isPending}
          onClick={handleCreateQuickNote}
        >
          <Plus className="h-4 w-4" strokeWidth={1.75} />
          <span>{createNote.isPending ? 'Menyiapkan...' : 'Catatan Baru'}</span>
        </Button>
      </div>

      {/* Filter & Search Toolbar */}
      <div className="space-y-3">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="relative min-w-0 flex-1">
            <Search
              className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
              strokeWidth={1.75}
            />
            <Input
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              placeholder="Cari judul atau isi blok catatan..."
              className="pl-9"
            />
          </div>

          <div className="flex shrink-0 items-center justify-between gap-3 self-start rounded-full border border-subtle bg-surface px-3.5 py-2 sm:self-auto">
            <Label
              htmlFor="show-archived-notes"
              className="cursor-pointer whitespace-nowrap text-xs font-medium text-ink-secondary"
            >
              Arsip
            </Label>
            <Switch
              id="show-archived-notes"
              checked={showArchived}
              onCheckedChange={(checked) => {
                setShowArchived(checked);
                setPage(1);
              }}
            />
          </div>
        </div>

        {/* Horizontal Category Filter Pills */}
        <div className="no-scrollbar flex flex-nowrap items-center gap-1.5 overflow-x-auto pb-0.5 sm:flex-wrap sm:overflow-visible sm:pb-0">
          <button
            type="button"
            onClick={() => {
              setCategoryFilter('all');
              setPage(1);
            }}
            className={cn(
              'shrink-0 whitespace-nowrap rounded-full border px-3 py-1.5 text-xs font-medium transition-colors',
              categoryFilter === 'all'
                ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                : 'border-subtle bg-surface text-ink-secondary hover:bg-canvas hover:text-ink',
            )}
          >
            Semua
          </button>

          <button
            type="button"
            onClick={() => {
              setCategoryFilter('uncategorized');
              setPage(1);
            }}
            className={cn(
              'shrink-0 whitespace-nowrap rounded-full border px-3 py-1.5 text-xs font-medium transition-colors',
              categoryFilter === 'uncategorized'
                ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                : 'border-subtle bg-surface text-ink-secondary hover:bg-canvas hover:text-ink',
            )}
          >
            Tanpa Kategori
          </button>

          {categories.map((cat) => {
            const active = categoryFilter === cat.id;
            return (
              <button
                key={cat.id}
                type="button"
                onClick={() => {
                  setCategoryFilter(cat.id);
                  setPage(1);
                }}
                className={cn(
                  'inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full border px-3 py-1.5 text-xs font-medium transition-colors',
                  active
                    ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                    : 'border-subtle bg-surface text-ink-secondary hover:bg-canvas hover:text-ink',
                )}
              >
                <span
                  className="h-2 w-2 shrink-0 rounded-full"
                  style={{ backgroundColor: active ? '#FFFDF9' : cat.color_hex }}
                />
                <span>{cat.name}</span>
              </button>
            );
          })}
        </div>
      </div>

      {/* Notes Content */}
      {isLoading ? (
        <div className="grid gap-3 sm:grid-cols-2">
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-36 w-full" />
        </div>
      ) : notes.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-burgundy/[0.1] text-burgundy">
              <FileText className="h-5 w-5" strokeWidth={1.75} />
            </div>
            <h2 className="text-base font-semibold text-ink">
              {showArchived ? 'Belum ada catatan di arsip' : 'Belum ada catatan'}
            </h2>
            <p className="mt-1 max-w-md text-sm text-ink-secondary">
              {showArchived
                ? 'Catatan yang diarsipkan akan tersimpan rapi di sini.'
                : 'Mulai catat ringkasan bacaan, ide proyek, atau checklist pribadi dengan blok yang ringan.'}
            </p>
            {!showArchived && (
              <Button
                type="button"
                size="sm"
                className="mt-5 gap-1.5"
                disabled={createNote.isPending}
                onClick={handleCreateQuickNote}
              >
                <Plus className="h-4 w-4" strokeWidth={1.75} />
                <span>Buat Catatan Pertama</span>
              </Button>
            )}
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-6">
          {pinnedNotes.length > 0 && (
            <section className="space-y-3">
              <div className="flex items-center gap-2">
                <Pin className="h-3.5 w-3.5 text-burgundy" strokeWidth={1.75} />
                <h2 className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                  Disematkan ({pinnedNotes.length})
                </h2>
              </div>
              <div className="grid gap-3 sm:grid-cols-2">
                {pinnedNotes.map(renderNoteCard)}
              </div>
            </section>
          )}

          {otherNotes.length > 0 && (
            <section className="space-y-3">
              {pinnedNotes.length > 0 && (
                <h2 className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                  Catatan Lainnya ({otherNotes.length})
                </h2>
              )}
              <div className="grid gap-3 sm:grid-cols-2">
                {otherNotes.map(renderNoteCard)}
              </div>
            </section>
          )}

          {meta && meta.total_pages > 1 && (
            <div className="flex items-center justify-between border-t border-subtle pt-3">
              <p className="font-mono text-xs tabular-nums text-ink-secondary">
                Halaman {meta.page} dari {meta.total_pages} ({meta.total} catatan)
              </p>
              <div className="flex items-center gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                >
                  Sebelumnya
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={page >= meta.total_pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Berikutnya
                </Button>
              </div>
            </div>
          )}
        </div>
      )}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title="Hapus Catatan"
        description={`Catatan "${deleteTarget?.title ?? ''}" akan dihapus secara permanen dari ruang catatan Anda.`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteNote.isPending}
        onConfirm={handleDeleteConfirm}
      />
    </div>
  );
}
