import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  AlertCircle,
  Archive,
  ArchiveRestore,
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  Check,
  CheckCircle2,
  CheckSquare,
  Code2,
  Copy,
  Heading2,
  List,
  ListOrdered,
  Loader2,
  Minus,
  Pilcrow,
  Pin,
  PinOff,
  Quote,
  RefreshCw,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import { useCategories } from '@/lib/api/categories';
import { ApiError } from '@/lib/api/client';
import {
  useArchiveNote,
  useDeleteNote,
  useNoteDetail,
  useUpdateNote,
  type NoteBlock,
  type NoteBlockType,
} from '@/lib/api/notes';
import { cn } from '@/lib/utils';

type SaveState = 'idle' | 'pending' | 'saving' | 'saved' | 'error';

const BLOCK_TYPE_OPTIONS: { value: NoteBlockType; label: string; icon: typeof Pilcrow }[] = [
  { value: 'paragraph', label: 'Paragraf', icon: Pilcrow },
  { value: 'heading', label: 'Judul Bagian', icon: Heading2 },
  { value: 'bullet_list', label: 'Daftar Poin', icon: List },
  { value: 'numbered_list', label: 'Daftar Nomor', icon: ListOrdered },
  { value: 'checklist', label: 'Checklist', icon: CheckSquare },
  { value: 'quote', label: 'Kutipan', icon: Quote },
  { value: 'code', label: 'Blok Kode', icon: Code2 },
  { value: 'divider', label: 'Pemisah', icon: Minus },
];

function makeBlock(type: NoteBlockType = 'paragraph', content = ''): NoteBlock {
  const id =
    typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
      ? crypto.randomUUID()
      : `blk_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;

  const block: NoteBlock = {
    id,
    type,
    content: type === 'divider' ? '' : content,
  };
  if (type === 'checklist') {
    block.checked = false;
  }
  if (type === 'code') {
    block.language = 'plaintext';
  }
  return block;
}

function formatHHMM(isoString: string | Date): string {
  const date = typeof isoString === 'string' ? new Date(isoString) : isoString;
  if (Number.isNaN(date.getTime())) return '--:--';
  return new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(date);
}

function getNumberedListIndex(blocks: NoteBlock[], index: number): number {
  let num = 1;
  for (let i = index - 1; i >= 0; i--) {
    if (blocks[i]?.type === 'numbered_list') {
      num += 1;
    } else {
      break;
    }
  }
  return num;
}

export function NoteEditorPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const { data: note, isLoading, isError } = useNoteDetail(id);
  const { data: categories = [] } = useCategories(false);
  const updateNote = useUpdateNote();
  const archiveNote = useArchiveNote();
  const deleteNote = useDeleteNote();

  const [title, setTitle] = useState('');
  const [categoryId, setCategoryId] = useState<string | null>(null);
  const [isPinned, setIsPinned] = useState(false);
  const [blocks, setBlocks] = useState<NoteBlock[]>([]);
  const [saveState, setSaveState] = useState<SaveState>('idle');
  const [lastSavedTime, setLastSavedTime] = useState('');
  const [saveErrorText, setSaveErrorText] = useState('');
  const [copiedBlockId, setCopiedBlockId] = useState<string | null>(null);
  const [deleteOpen, setDeleteOpen] = useState(false);

  const hydratedIdRef = useRef<string | null>(null);
  const debounceTimerRef = useRef<number | null>(null);
  const blockInputRefs = useRef<Record<string, HTMLInputElement | HTMLTextAreaElement | null>>({});
  const latestPayloadRef = useRef<{
    title: string;
    category_id: string | null;
    is_pinned: boolean;
    content_blocks: NoteBlock[];
  } | null>(null);

  useEffect(() => {
    if (!note) return;
    if (hydratedIdRef.current !== note.id) {
      hydratedIdRef.current = note.id;
      setTitle(note.title);
      setCategoryId(note.category_id);
      setIsPinned(note.is_pinned);
      setBlocks(note.content_blocks.length > 0 ? note.content_blocks : [makeBlock('paragraph')]);
      setLastSavedTime(formatHHMM(note.updated_at));
      setSaveState('saved');
      setSaveErrorText('');
    }
  }, [note]);

  useEffect(() => {
    latestPayloadRef.current = {
      title,
      category_id: categoryId,
      is_pinned: isPinned,
      content_blocks: blocks,
    };
  }, [title, categoryId, isPinned, blocks]);

  const flushSave = useCallback(
    async (
      override?: Partial<{
        title: string;
        category_id: string | null;
        is_pinned: boolean;
        content_blocks: NoteBlock[];
      }>,
    ) => {
      if (!id || !latestPayloadRef.current) return;
      const payload = { ...latestPayloadRef.current, ...override };
      const cleanTitle = payload.title.trim();
      if (!cleanTitle) {
        setSaveState('error');
        setSaveErrorText('Judul catatan wajib diisi sebelum tersimpan.');
        return;
      }

      setSaveState('saving');
      setSaveErrorText('');

      try {
        const updated = await updateNote.mutateAsync({
          id,
          data: {
            title: cleanTitle,
            category_id: payload.category_id,
            is_pinned: payload.is_pinned,
            content_blocks: payload.content_blocks,
          },
        });
        setLastSavedTime(formatHHMM(updated.updated_at));
        setSaveState('saved');
      } catch (err) {
        setSaveState('error');
        setSaveErrorText(
          err instanceof ApiError ? err.message : 'Gagal menyimpan otomatis. Periksa koneksi Anda.',
        );
      }
    },
    [id, updateNote],
  );

  const scheduleAutoSave = useCallback(() => {
    setSaveState('pending');
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
    }
    debounceTimerRef.current = window.setTimeout(() => {
      debounceTimerRef.current = null;
      void flushSave();
    }, 1200);
  }, [flushSave]);

  useEffect(() => {
    return () => {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
      }
    };
  }, []);

  const focusBlockById = useCallback((blockId: string) => {
    window.requestAnimationFrame(() => {
      const el = blockInputRefs.current[blockId];
      if (el) {
        el.focus();
      }
    });
  }, []);

  const insertBlockAfter = useCallback(
    (index: number, type: NoteBlockType = 'paragraph') => {
      const next = makeBlock(type);
      setBlocks((prev) => {
        const copy = [...prev];
        copy.splice(index + 1, 0, next);
        return copy;
      });
      scheduleAutoSave();
      if (type !== 'divider') {
        focusBlockById(next.id);
      }
    },
    [focusBlockById, scheduleAutoSave],
  );

  const appendBlock = useCallback(
    (type: NoteBlockType) => {
      const next = makeBlock(type);
      setBlocks((prev) => [...prev, next]);
      scheduleAutoSave();
      if (type !== 'divider') {
        focusBlockById(next.id);
      }
    },
    [focusBlockById, scheduleAutoSave],
  );

  const updateBlockAt = useCallback(
    (blockId: string, updater: (b: NoteBlock) => NoteBlock) => {
      setBlocks((prev) => prev.map((b) => (b.id === blockId ? updater(b) : b)));
      scheduleAutoSave();
    },
    [scheduleAutoSave],
  );

  const changeBlockType = useCallback(
    (blockId: string, nextType: NoteBlockType) => {
      setBlocks((prev) =>
        prev.map((b) => {
          if (b.id !== blockId) return b;
          const updated: NoteBlock = {
            id: b.id,
            type: nextType,
            content: nextType === 'divider' ? '' : b.content,
          };
          if (nextType === 'checklist') {
            updated.checked = b.checked ?? false;
          }
          if (nextType === 'code') {
            updated.language = b.language ?? 'plaintext';
          }
          return updated;
        }),
      );
      scheduleAutoSave();
      if (nextType !== 'divider') {
        focusBlockById(blockId);
      }
    },
    [focusBlockById, scheduleAutoSave],
  );

  const moveBlock = useCallback(
    (index: number, direction: -1 | 1) => {
      const targetIndex = index + direction;
      if (targetIndex < 0 || targetIndex >= blocks.length) return;
      setBlocks((prev) => {
        const next = [...prev];
        const curr = next[index]!;
        next[index] = next[targetIndex]!;
        next[targetIndex] = curr;
        return next;
      });
      scheduleAutoSave();
    },
    [blocks.length, scheduleAutoSave],
  );

  const removeBlock = useCallback(
    (index: number) => {
      setBlocks((prev) => {
        if (prev.length <= 1) {
          const reset = makeBlock('paragraph');
          focusBlockById(reset.id);
          return [reset];
        }
        const fallback = prev[index - 1] ?? prev[index + 1];
        const next = prev.filter((_, idx) => idx !== index);
        if (fallback && fallback.type !== 'divider') {
          focusBlockById(fallback.id);
        }
        return next;
      });
      scheduleAutoSave();
    },
    [focusBlockById, scheduleAutoSave],
  );

  const handleBlockKeyDown = (
    e: React.KeyboardEvent<HTMLInputElement | HTMLTextAreaElement>,
    block: NoteBlock,
    index: number,
  ) => {
    if (block.type === 'code') {
      if (e.key === 'Backspace' && block.content === '' && blocks.length > 1) {
        e.preventDefault();
        removeBlock(index);
      }
      return;
    }

    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      if (
        (block.type === 'bullet_list' ||
          block.type === 'numbered_list' ||
          block.type === 'checklist') &&
        block.content.trim() === ''
      ) {
        changeBlockType(block.id, 'paragraph');
        return;
      }
      const nextType: NoteBlockType =
        block.type === 'bullet_list' ||
        block.type === 'numbered_list' ||
        block.type === 'checklist'
          ? block.type
          : 'paragraph';
      insertBlockAfter(index, nextType);
      return;
    }

    if (e.key === 'Backspace' && block.content === '' && blocks.length > 1) {
      e.preventDefault();
      removeBlock(index);
    }
  };

  const handleCategoryChange = async (value: string) => {
    const nextCat = value === 'none' ? null : value;
    setCategoryId(nextCat);
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
      debounceTimerRef.current = null;
    }
    await flushSave({ category_id: nextCat });
  };

  const handleTogglePin = async () => {
    const nextPinned = !isPinned;
    setIsPinned(nextPinned);
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
      debounceTimerRef.current = null;
    }
    await flushSave({ is_pinned: nextPinned });
  };

  const handleArchiveToggle = async () => {
    if (!note || !id) return;
    const nextArchived = !note.archived_at;
    try {
      await archiveNote.mutateAsync({ id, archived: nextArchived });
      toast.success(nextArchived ? 'Catatan dipindahkan ke arsip.' : 'Catatan dipulihkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengubah status arsip.');
    }
  };

  const handleDelete = async () => {
    if (!id) return;
    try {
      await deleteNote.mutateAsync(id);
      toast.success('Catatan dihapus.');
      setDeleteOpen(false);
      navigate('/growth/notes', { replace: true });
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus catatan.');
    }
  };

  const handleCopyCode = async (block: NoteBlock) => {
    try {
      await navigator.clipboard.writeText(block.content);
      setCopiedBlockId(block.id);
      window.setTimeout(() => setCopiedBlockId((cur) => (cur === block.id ? null : cur)), 1600);
    } catch {
      toast.error('Gagal menyalin kode.');
    }
  };

  if (isLoading) {
    return (
      <div className="mx-auto max-w-3xl space-y-5">
        <Skeleton className="h-8 w-44" />
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-72 w-full" />
      </div>
    );
  }

  if (isError || !note) {
    return (
      <Card className="mx-auto max-w-2xl">
        <CardContent className="space-y-4 py-12 text-center">
          <p className="text-base font-semibold text-ink">Catatan tidak ditemukan.</p>
          <p className="text-sm text-ink-secondary">
            Catatan mungkin sudah dihapus atau Anda tidak memiliki akses ke halaman ini.
          </p>
          <Button asChild variant="outline" size="sm">
            <Link to="/growth/notes">Kembali ke Daftar Catatan</Link>
          </Button>
        </CardContent>
      </Card>
    );
  }

  const activeCategory = categories.find((c) => c.id === categoryId) ?? null;

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      {/* Sticky Top Editor Header */}
      <div className="flex flex-col gap-3 border-b border-subtle pb-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-3">
          <Button asChild variant="ghost" size="sm" className="gap-1.5 px-2 text-ink-secondary">
            <Link to="/growth/notes">
              <ArrowLeft className="h-4 w-4" strokeWidth={1.75} />
              <span>Kembali</span>
            </Link>
          </Button>

          <div
            aria-live="polite"
            className="flex items-center gap-1.5 font-mono text-xs tabular-nums text-ink-secondary"
          >
            {saveState === 'saving' && (
              <>
                <Loader2 className="h-3.5 w-3.5 animate-spin text-burgundy" strokeWidth={1.75} />
                <span>Menyimpan...</span>
              </>
            )}
            {saveState === 'pending' && <span>Menunggu jeda ketik...</span>}
            {saveState === 'saved' && (
              <>
                <CheckCircle2 className="h-3.5 w-3.5 text-success" strokeWidth={1.75} />
                <span>Tersimpan {lastSavedTime}</span>
              </>
            )}
            {saveState === 'error' && (
              <div className="flex items-center gap-2 text-danger">
                <AlertCircle className="h-3.5 w-3.5 shrink-0" strokeWidth={1.75} />
                <span>{saveErrorText || 'Gagal menyimpan'}</span>
                <button
                  type="button"
                  onClick={() => void flushSave()}
                  className="inline-flex items-center gap-1 font-sans text-xs font-semibold underline hover:opacity-80"
                >
                  <RefreshCw className="h-3 w-3" strokeWidth={1.75} />
                  Coba Lagi
                </button>
              </div>
            )}
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="w-44">
            <Select value={categoryId ?? 'none'} onValueChange={(v) => void handleCategoryChange(v)}>
              <SelectTrigger className="h-9 text-xs">
                <SelectValue placeholder="Pilih kategori" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="none">Tanpa Kategori</SelectItem>
                {categories.map((cat) => (
                  <SelectItem key={cat.id} value={cat.id}>
                    {cat.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <Button
            type="button"
            variant={isPinned ? 'default' : 'outline'}
            size="sm"
            className="gap-1.5"
            onClick={() => void handleTogglePin()}
            disabled={updateNote.isPending}
          >
            {isPinned ? (
              <>
                <PinOff className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Lepas Semat</span>
              </>
            ) : (
              <>
                <Pin className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Sematkan</span>
              </>
            )}
          </Button>

          <Button
            type="button"
            variant="outline"
            size="sm"
            className="gap-1.5"
            onClick={() => void handleArchiveToggle()}
            disabled={archiveNote.isPending}
          >
            {note.archived_at ? (
              <>
                <ArchiveRestore className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Pulihkan</span>
              </>
            ) : (
              <>
                <Archive className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Arsipkan</span>
              </>
            )}
          </Button>

          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="text-ink-secondary hover:text-danger"
            aria-label="Hapus catatan"
            onClick={() => setDeleteOpen(true)}
          >
            <Trash2 className="h-4 w-4" strokeWidth={1.75} />
          </Button>
        </div>
      </div>

      {/* Note Title & Metadata */}
      <div className="space-y-3">
        <div className="flex flex-wrap items-center gap-2">
          {activeCategory ? (
            <Badge variant="outline" className="gap-1.5 text-[11px]">
              <span
                className="h-2 w-2 rounded-full"
                style={{ backgroundColor: activeCategory.color_hex }}
              />
              {activeCategory.name}
            </Badge>
          ) : (
            <Badge variant="secondary" className="text-[11px]">
              Tanpa Kategori
            </Badge>
          )}
          {note.archived_at && (
            <Badge variant="outline" className="text-[11px]">
              Terarsip
            </Badge>
          )}
        </div>

        <input
          type="text"
          value={title}
          onChange={(e) => {
            setTitle(e.target.value);
            scheduleAutoSave();
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault();
              if (blocks.length > 0 && blocks[0]!.type !== 'divider') {
                focusBlockById(blocks[0]!.id);
              } else {
                appendBlock('paragraph');
              }
            }
          }}
          placeholder="Judul catatan..."
          maxLength={200}
          aria-label="Judul catatan"
          className="w-full border-0 bg-transparent font-display text-3xl tracking-tight text-ink placeholder:text-ink-secondary/50 focus:outline-none sm:text-4xl"
        />
      </div>

      {/* Lightweight Block Editor Canvas */}
      <Card className="bg-surface">
        <CardContent className="space-y-3 p-4 sm:p-6">
          {blocks.map((block, index) => (
            <div
              key={block.id}
              className="group rounded-xl border border-transparent bg-canvas/40 p-2.5 transition-colors hover:border-subtle sm:p-3"
            >
              {/* Block Control Bar */}
              <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                <div className="w-36">
                  <Select
                    value={block.type}
                    onValueChange={(v) => changeBlockType(block.id, v as NoteBlockType)}
                  >
                    <SelectTrigger className="h-7 border-subtle bg-surface px-2 text-[11px] text-ink-secondary">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {BLOCK_TYPE_OPTIONS.map((opt) => (
                        <SelectItem key={opt.value} value={opt.value} className="text-xs">
                          {opt.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                <div className="flex items-center gap-1">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="h-7 px-1.5 text-ink-secondary"
                    disabled={index === 0}
                    title="Pindah ke atas"
                    onClick={() => moveBlock(index, -1)}
                  >
                    <ArrowUp className="h-3.5 w-3.5" strokeWidth={1.75} />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="h-7 px-1.5 text-ink-secondary"
                    disabled={index === blocks.length - 1}
                    title="Pindah ke bawah"
                    onClick={() => moveBlock(index, 1)}
                  >
                    <ArrowDown className="h-3.5 w-3.5" strokeWidth={1.75} />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="h-7 px-1.5 text-ink-secondary hover:text-danger"
                    title="Hapus blok"
                    onClick={() => removeBlock(index)}
                  >
                    <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                  </Button>
                </div>
              </div>

              {/* Block Body by Type */}
              {block.type === 'heading' && (
                <input
                  ref={(el) => {
                    blockInputRefs.current[block.id] = el;
                  }}
                  type="text"
                  value={block.content}
                  onChange={(e) =>
                    updateBlockAt(block.id, (b) => ({ ...b, content: e.target.value }))
                  }
                  onKeyDown={(e) => handleBlockKeyDown(e, block, index)}
                  placeholder="Subjudul bagian..."
                  className="w-full bg-transparent text-lg font-semibold text-ink placeholder:text-ink-secondary/60 focus:outline-none sm:text-xl"
                />
              )}

              {block.type === 'paragraph' && (
                <Textarea
                  ref={(el) => {
                    blockInputRefs.current[block.id] = el;
                  }}
                  value={block.content}
                  onChange={(e) =>
                    updateBlockAt(block.id, (b) => ({ ...b, content: e.target.value }))
                  }
                  onKeyDown={(e) => handleBlockKeyDown(e, block, index)}
                  placeholder="Tulis paragraf..."
                  rows={2}
                  className="min-h-[60px] resize-y border-0 bg-transparent px-0 py-1 text-sm leading-relaxed focus-visible:ring-0 focus-visible:ring-offset-0"
                />
              )}

              {block.type === 'bullet_list' && (
                <div className="flex items-start gap-2.5">
                  <span
                    aria-hidden="true"
                    className="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-burgundy"
                  />
                  <input
                    ref={(el) => {
                      blockInputRefs.current[block.id] = el;
                    }}
                    type="text"
                    value={block.content}
                    onChange={(e) =>
                      updateBlockAt(block.id, (b) => ({ ...b, content: e.target.value }))
                    }
                    onKeyDown={(e) => handleBlockKeyDown(e, block, index)}
                    placeholder="Poin daftar..."
                    className="w-full bg-transparent py-0.5 text-sm leading-relaxed text-ink placeholder:text-ink-secondary/60 focus:outline-none"
                  />
                </div>
              )}

              {block.type === 'numbered_list' && (
                <div className="flex items-start gap-2">
                  <span className="mt-0.5 w-6 shrink-0 font-mono text-xs font-semibold tabular-nums text-burgundy">
                    {getNumberedListIndex(blocks, index)}.
                  </span>
                  <input
                    ref={(el) => {
                      blockInputRefs.current[block.id] = el;
                    }}
                    type="text"
                    value={block.content}
                    onChange={(e) =>
                      updateBlockAt(block.id, (b) => ({ ...b, content: e.target.value }))
                    }
                    onKeyDown={(e) => handleBlockKeyDown(e, block, index)}
                    placeholder="Butir bernomor..."
                    className="w-full bg-transparent py-0.5 text-sm leading-relaxed text-ink placeholder:text-ink-secondary/60 focus:outline-none"
                  />
                </div>
              )}

              {block.type === 'checklist' && (
                <div className="flex items-start gap-2.5">
                  <button
                    type="button"
                    aria-label={block.checked ? 'Tandai belum selesai' : 'Tandai selesai'}
                    onClick={() =>
                      updateBlockAt(block.id, (b) => ({ ...b, checked: !b.checked }))
                    }
                    className={cn(
                      'mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded border transition-colors',
                      block.checked
                        ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                        : 'border-subtle bg-surface text-transparent hover:border-burgundy',
                    )}
                  >
                    <Check className="h-3.5 w-3.5" strokeWidth={2.2} />
                  </button>
                  <input
                    ref={(el) => {
                      blockInputRefs.current[block.id] = el;
                    }}
                    type="text"
                    value={block.content}
                    onChange={(e) =>
                      updateBlockAt(block.id, (b) => ({ ...b, content: e.target.value }))
                    }
                    onKeyDown={(e) => handleBlockKeyDown(e, block, index)}
                    placeholder="Item checklist catatan..."
                    className={cn(
                      'w-full bg-transparent py-0.5 text-sm leading-relaxed focus:outline-none',
                      block.checked
                        ? 'text-ink-secondary line-through'
                        : 'text-ink placeholder:text-ink-secondary/60',
                    )}
                  />
                </div>
              )}

              {block.type === 'quote' && (
                <div className="border-l-2 border-burgundy pl-3.5">
                  <Textarea
                    ref={(el) => {
                      blockInputRefs.current[block.id] = el;
                    }}
                    value={block.content}
                    onChange={(e) =>
                      updateBlockAt(block.id, (b) => ({ ...b, content: e.target.value }))
                    }
                    onKeyDown={(e) => handleBlockKeyDown(e, block, index)}
                    placeholder="Tuliskan kutipan atau catatan sorotan..."
                    rows={2}
                    className="min-h-[54px] resize-y border-0 bg-transparent px-0 py-1 text-sm italic leading-relaxed text-ink-secondary focus-visible:ring-0 focus-visible:ring-offset-0"
                  />
                </div>
              )}

              {block.type === 'code' && (
                <div className="space-y-2 rounded-lg border border-subtle bg-surface p-3">
                  <div className="flex items-center justify-between gap-2">
                    <Input
                      value={block.language ?? ''}
                      onChange={(e) =>
                        updateBlockAt(block.id, (b) => ({ ...b, language: e.target.value }))
                      }
                      placeholder="bahasa (mis. go, sql, ts)"
                      className="h-7 w-40 px-2 font-mono text-[11px]"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="h-7 gap-1 px-2 text-xs"
                      onClick={() => void handleCopyCode(block)}
                    >
                      {copiedBlockId === block.id ? (
                        <>
                          <Check className="h-3.5 w-3.5 text-success" strokeWidth={1.75} />
                          <span>Tersalin</span>
                        </>
                      ) : (
                        <>
                          <Copy className="h-3.5 w-3.5" strokeWidth={1.75} />
                          <span>Salin</span>
                        </>
                      )}
                    </Button>
                  </div>
                  <Textarea
                    ref={(el) => {
                      blockInputRefs.current[block.id] = el;
                    }}
                    value={block.content}
                    onChange={(e) =>
                      updateBlockAt(block.id, (b) => ({ ...b, content: e.target.value }))
                    }
                    onKeyDown={(e) => handleBlockKeyDown(e, block, index)}
                    placeholder="Tulis potongan kode di sini..."
                    rows={4}
                    spellCheck={false}
                    className="min-h-[96px] resize-y border-subtle bg-canvas/60 font-mono text-xs leading-relaxed sm:text-sm"
                  />
                </div>
              )}

              {block.type === 'divider' && (
                <div className="py-2">
                  <div className="h-px w-full bg-subtle" />
                </div>
              )}
            </div>
          ))}

          {/* Quick Add Block Bar */}
          <div className="border-t border-subtle pt-4">
            <p className="mb-2 text-[11px] font-semibold uppercase tracking-wider text-ink-secondary">
              Tambah Blok
            </p>
            <div className="flex flex-wrap gap-1.5">
              {BLOCK_TYPE_OPTIONS.map((opt) => {
                const Icon = opt.icon;
                return (
                  <Button
                    key={opt.value}
                    type="button"
                    variant="outline"
                    size="sm"
                    className="h-8 gap-1.5 px-2.5 text-xs"
                    onClick={() => appendBlock(opt.value)}
                  >
                    <Icon className="h-3.5 w-3.5" strokeWidth={1.75} />
                    <span>{opt.label}</span>
                  </Button>
                );
              })}
            </div>
          </div>
        </CardContent>
      </Card>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Hapus Catatan"
        description={`Catatan "${title || note.title}" akan dihapus secara permanen dari ruang catatan Anda.`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteNote.isPending}
        onConfirm={handleDelete}
      />
    </div>
  );
}
