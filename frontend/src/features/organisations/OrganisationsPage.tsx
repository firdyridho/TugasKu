import * as React from 'react';
import { Link } from 'react-router-dom';
import {
  Archive,
  CalendarDays,
  CheckSquare,
  Plus,
  Search,
  Users,
} from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import {
  ORG_TYPE_OPTIONS,
  useCreateOrganisation,
  useOrganisations,
  type OrgType,
} from '@/lib/api/organisations';
import { ApiError } from '@/lib/api/client';
import { cn } from '@/lib/utils';

const ORG_TYPE_LABELS: Record<OrgType, string> = {
  ukm: 'UKM',
  ormawa: 'Ormawa',
  community: 'Komunitas',
  other: 'Lainnya',
};

export function OrganisationsPage() {
  const [showArchived, setShowArchived] = React.useState(false);
  const [search, setSearch] = React.useState('');
  const [createOpen, setCreateOpen] = React.useState(false);

  const [name, setName] = React.useState('');
  const [orgType, setOrgType] = React.useState<OrgType>('community');
  const [description, setDescription] = React.useState('');

  const { data: orgs = [], isLoading } = useOrganisations(showArchived, search);
  const createOrg = useCreateOrganisation();

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      toast.error('Nama organisasi wajib diisi.');
      return;
    }
    try {
      await createOrg.mutateAsync({
        name: name.trim(),
        org_type: orgType,
        description: description.trim() || null,
      });
      toast.success('Organisasi berhasil ditambahkan.');
      setCreateOpen(false);
      setName('');
      setOrgType('community');
      setDescription('');
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal menambahkan organisasi.');
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-xs font-medium uppercase tracking-widest text-ink-secondary">
            Ruang Kegiatan
          </p>
          <h1 className="font-display text-3xl tracking-tight text-ink">Organisasi</h1>
          <p className="mt-1 text-sm text-ink-secondary">
            Kelola tugas kepanitiaan, notulensi rapat, AD/ART, dan agenda UKM, Ormawa, maupun komunitas.
          </p>
        </div>
        <Button onClick={() => setCreateOpen(true)} className="gap-2 self-start sm:self-auto">
          <Plus className="h-4 w-4" strokeWidth={1.75} />
          <span>Tambah Organisasi</span>
        </Button>
      </div>

      {/* Controls */}
      <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3.5 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative flex-1 sm:max-w-sm">
          <Search
            className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
            strokeWidth={1.75}
          />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Cari nama atau deskripsi organisasi..."
            className="pl-9"
          />
        </div>

        <Button
          type="button"
          variant={showArchived ? 'secondary' : 'outline'}
          size="sm"
          onClick={() => setShowArchived((v) => !v)}
          className="gap-1.5 self-start sm:self-auto"
        >
          <Archive className="h-3.5 w-3.5" strokeWidth={1.75} />
          <span>{showArchived ? 'Tampilkan Semua' : 'Hanya Aktif'}</span>
        </Button>
      </div>

      {isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {[1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-44 w-full rounded-xl" />
          ))}
        </div>
      ) : orgs.length === 0 ? (
        <Card className="border-dashed">
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <div className="flex h-12 w-12 items-center justify-center rounded-xl border border-subtle bg-elevated text-burgundy">
              <Users className="h-6 w-6" strokeWidth={1.5} />
            </div>
            <h2 className="mt-4 font-display text-xl text-ink">
              {search.trim() ? 'Organisasi tidak ditemukan' : 'Belum ada organisasi'}
            </h2>
            <p className="mt-1 max-w-md text-sm text-ink-secondary">
              {search.trim()
                ? 'Coba kata kunci lain untuk pencarian Anda.'
                : 'Tambahkan UKM, Himpunan, atau kepanitiaan Anda agar proker dan rapat tetap teratur.'}
            </p>
            {!search.trim() && (
              <Button onClick={() => setCreateOpen(true)} className="mt-4 gap-2">
                <Plus className="h-4 w-4" strokeWidth={1.75} />
                <span>Tambah Organisasi Pertama</span>
              </Button>
            )}
          </CardContent>
        </Card>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {orgs.map((org) => {
            const isIncomplete = !org.description?.trim();
            return (
              <Link key={org.id} to={`/organisations/${org.id}`} className="group block">
                <Card
                  className={cn(
                    'h-full transition-colors hover:border-burgundy/50',
                    org.archived_at && 'opacity-70',
                  )}
                >
                  <CardHeader className="pb-2">
                    <div className="flex items-center justify-between gap-2">
                      <Badge variant="outline" className="text-[11px]">
                        {ORG_TYPE_LABELS[org.org_type]}
                      </Badge>
                      {org.archived_at && (
                        <Badge variant="secondary" className="text-[11px]">
                          Arsip
                        </Badge>
                      )}
                    </div>
                    <CardTitle className="pt-1 font-display text-2xl font-normal text-ink group-hover:text-burgundy">
                      {org.name}
                    </CardTitle>
                  </CardHeader>

                  <CardContent className="space-y-3 text-sm">
                    {org.description ? (
                      <p className="line-clamp-2 text-xs leading-relaxed text-ink-secondary">
                        {org.description}
                      </p>
                    ) : (
                      <SoftIncompleteBadge show={isIncomplete} label="Deskripsi belum diisi" />
                    )}

                    <div className="flex flex-wrap items-center gap-1.5 pt-1">
                      <Badge variant="secondary" className="gap-1 font-mono text-xs tabular-nums">
                        <CheckSquare className="h-3 w-3" strokeWidth={1.75} />
                        <span>{org.active_tasks_count} tugas aktif</span>
                      </Badge>
                      <Badge variant="gold" className="gap-1 font-mono text-xs tabular-nums">
                        <CalendarDays className="h-3 w-3" strokeWidth={1.75} />
                        <span>{org.upcoming_agendas_count} agenda</span>
                      </Badge>
                    </div>

                    {org.next_agenda_title && (
                      <div className="rounded-lg border border-subtle bg-elevated px-3 py-2 text-xs">
                        <span className="text-ink-secondary">Agenda terdekat: </span>
                        <span className="font-medium text-ink">{org.next_agenda_title}</span>
                        {org.next_agenda_date && (
                          <span className="ml-1.5 font-mono text-[11px] text-burgundy tabular-nums">
                            ({org.next_agenda_date})
                          </span>
                        )}
                      </div>
                    )}
                  </CardContent>
                </Card>
              </Link>
            );
          })}
        </div>
      )}

      {/* Create Org Modal */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Tambah Organisasi
            </DialogTitle>
            <DialogDescription>
              Nama organisasi wajib diisi. Deskripsi peran atau divisi dapat dilengkapi nanti.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleCreate} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="org-name">Nama Organisasi *</Label>
              <Input
                id="org-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Contoh: Himpunan Mahasiswa Informatika"
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label>Jenis Organisasi</Label>
              <Select value={orgType} onValueChange={(v) => setOrgType(v as OrgType)}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {ORG_TYPE_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="org-desc">Deskripsi / Divisi Anda</Label>
              <Textarea
                id="org-desc"
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Contoh: Staf Divisi Ristek 2026/2027"
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createOrg.isPending}>
                {createOrg.isPending ? 'Menyimpan...' : 'Simpan Organisasi'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  );
}
