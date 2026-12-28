import * as React from 'react';
import { Archive, ArchiveRestore, Pencil, Plus, Sparkles, Tag, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import {
  CATEGORY_COLOR_PRESETS,
  SPIRITUAL_CATEGORY_PRESET,
  useArchiveCategory,
  useCategories,
  useCreateCategory,
  useDeleteCategory,
  useUpdateCategory,
  type CategoryDTO,
} from '@/lib/api/categories';
import { ApiError } from '@/lib/api/client';

export function CategoryManager() {
  const [showArchived, setShowArchived] = React.useState(false);
  const { data: categories = [], isLoading } = useCategories(showArchived);

  const createCategory = useCreateCategory();
  const updateCategory = useUpdateCategory();
  const archiveCategory = useArchiveCategory();
  const deleteCategory = useDeleteCategory();

  const [editingId, setEditingId] = React.useState<string | null>(null);
  const [name, setName] = React.useState('');
  const [colorHex, setColorHex] = React.useState('#7773A3');
  const [deleteTarget, setDeleteTarget] = React.useState<CategoryDTO | null>(null);

  const hasSpiritual = categories.some(
    (c) => c.name.trim().toLowerCase() === 'spiritual',
  );

  const resetForm = () => {
    setEditingId(null);
    setName('');
    setColorHex('#7773A3');
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      toast.error('Nama kategori wajib diisi.');
      return;
    }

    try {
      if (editingId) {
        await updateCategory.mutateAsync({
          id: editingId,
          name: name.trim(),
          color_hex: colorHex,
        });
        toast.success('Kategori berhasil diperbarui.');
      } else {
        await createCategory.mutateAsync({
          name: name.trim(),
          color_hex: colorHex,
        });
        toast.success('Kategori baru berhasil dibuat.');
      }
      resetForm();
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message);
      else toast.error('Gagal menyimpan kategori.');
    }
  };

  const handleAddSpiritual = async () => {
    try {
      await createCategory.mutateAsync(SPIRITUAL_CATEGORY_PRESET);
      toast.success('Kategori Spiritual (#94576D) ditambahkan.');
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message);
      else toast.error('Gagal menambahkan kategori Spiritual.');
    }
  };

  const handleStartEdit = (cat: CategoryDTO) => {
    setEditingId(cat.id);
    setName(cat.name);
    setColorHex(cat.color_hex);
  };

  const handleToggleArchive = async (cat: CategoryDTO) => {
    const nextArchived = !cat.archived_at;
    try {
      await archiveCategory.mutateAsync({ id: cat.id, archived: nextArchived });
      toast.success(
        nextArchived
          ? `Kategori "${cat.name}" diarsipkan.`
          : `Kategori "${cat.name}" dipulihkan.`,
      );
    } catch {
      toast.error('Gagal mengubah status arsip kategori.');
    }
  };

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return;
    try {
      await deleteCategory.mutateAsync(deleteTarget.id);
      toast.success('Kategori dihapus. Item terkait diubah menjadi Tanpa Kategori.');
      setDeleteTarget(null);
      if (editingId === deleteTarget.id) resetForm();
    } catch {
      toast.error('Gagal menghapus kategori.');
    }
  };

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
            <div>
              <CardTitle>{editingId ? 'Ubah Kategori' : 'Tambah Kategori Bidang Hidup'}</CardTitle>
              <CardDescription>
                Maksimal 1 kategori utama per tugas/item. Menghapus kategori otomatis memindahkan
                item lama ke Tanpa Kategori tanpa menghilangkan itemnya.
              </CardDescription>
            </div>
            {!hasSpiritual && !editingId && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={createCategory.isPending}
                onClick={() => void handleAddSpiritual()}
              >
                <Sparkles className="h-3.5 w-3.5 text-gold" strokeWidth={1.75} />
                <span>Tambah Spiritual (#94576D)</span>
              </Button>
            )}
          </div>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="cat_name">Nama Kategori</Label>
                <Input
                  id="cat_name"
                  placeholder="Contoh: Riset, Magang, Panitia..."
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="cat_color">Warna Hex</Label>
                <div className="flex items-center gap-2">
                  <input
                    type="color"
                    aria-label="Pemilih warna"
                    value={/^#[0-9A-Fa-f]{6}$/.test(colorHex) ? colorHex : '#7773A3'}
                    onChange={(e) => setColorHex(e.target.value.toUpperCase())}
                    className="h-10 w-12 cursor-pointer rounded-md border border-subtle bg-elevated p-1"
                  />
                  <Input
                    id="cat_color"
                    value={colorHex}
                    onChange={(e) => setColorHex(e.target.value.toUpperCase())}
                    className="font-mono uppercase"
                    maxLength={7}
                  />
                </div>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              {CATEGORY_COLOR_PRESETS.map((preset) => (
                <button
                  key={preset.hex}
                  type="button"
                  onClick={() => setColorHex(preset.hex)}
                  className="inline-flex items-center gap-1.5 rounded-full border border-subtle bg-canvas px-2.5 py-1 text-xs text-ink-secondary transition-colors hover:border-burgundy/50 hover:text-ink"
                >
                  <span
                    className="h-2.5 w-2.5 rounded-full"
                    style={{ backgroundColor: preset.hex }}
                  />
                  <span>{preset.label}</span>
                </button>
              ))}
            </div>

            <div className="flex justify-end gap-2">
              {editingId && (
                <Button type="button" variant="outline" onClick={resetForm}>
                  Batal Edit
                </Button>
              )}
              <Button
                type="submit"
                disabled={createCategory.isPending || updateCategory.isPending}
              >
                <Plus className="h-4 w-4" strokeWidth={1.75} />
                <span>{editingId ? 'Simpan Perubahan' : 'Buat Kategori'}</span>
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle className="flex items-center gap-2 text-base">
              <Tag className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
              <span>Daftar Kategori Anda</span>
            </CardTitle>
            <CardDescription>
              Arsip menjaga label kategori tetap tampil pada catatan lama tanpa muncul di pilihan
              buat item baru.
            </CardDescription>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setShowArchived((v) => !v)}
          >
            {showArchived ? 'Sembunyikan Arsip' : 'Tampilkan Arsip'}
          </Button>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="space-y-2">
              <Skeleton className="h-12 w-full" />
              <Skeleton className="h-12 w-full" />
            </div>
          ) : categories.length === 0 ? (
            <p className="text-sm text-ink-secondary">Belum ada kategori.</p>
          ) : (
            <div className="space-y-2">
              {categories.map((cat) => (
                <div
                  key={cat.id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-subtle bg-canvas px-4 py-3"
                >
                  <div className="flex items-center gap-3">
                    <span
                      className="h-4 w-4 shrink-0 rounded-full border border-subtle"
                      style={{ backgroundColor: cat.color_hex }}
                    />
                    <div>
                      <div className="flex items-center gap-2">
                        <span className="text-sm font-semibold text-ink">{cat.name}</span>
                        {cat.is_default && <Badge variant="secondary">Starter</Badge>}
                        {cat.archived_at && <Badge variant="outline">Diarsipkan</Badge>}
                      </div>
                      <span className="font-mono text-xs text-ink-secondary">{cat.color_hex}</span>
                    </div>
                  </div>

                  <div className="flex items-center gap-1">
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-ink-secondary hover:text-ink"
                      aria-label="Edit kategori"
                      onClick={() => handleStartEdit(cat)}
                    >
                      <Pencil className="h-4 w-4" strokeWidth={1.75} />
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-ink-secondary hover:text-ink"
                      aria-label={cat.archived_at ? 'Pulihkan kategori' : 'Arsipkan kategori'}
                      onClick={() => void handleToggleArchive(cat)}
                    >
                      {cat.archived_at ? (
                        <ArchiveRestore className="h-4 w-4" strokeWidth={1.75} />
                      ) : (
                        <Archive className="h-4 w-4" strokeWidth={1.75} />
                      )}
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-ink-secondary hover:text-danger"
                      aria-label="Hapus kategori"
                      onClick={() => setDeleteTarget(cat)}
                    >
                      <Trash2 className="h-4 w-4" strokeWidth={1.75} />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(v) => {
          if (!v) setDeleteTarget(null);
        }}
        title="Hapus Kategori"
        description={`Menghapus kategori "${deleteTarget?.name ?? ''}" akan mengubah tugas terkait menjadi Tanpa Kategori (Uncategorized). Lanjutkan?`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteCategory.isPending}
        onConfirm={handleConfirmDelete}
      />
    </div>
  );
}
