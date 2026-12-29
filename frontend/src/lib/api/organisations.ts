import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';

export type OrgType = 'ukm' | 'ormawa' | 'community' | 'other';
export type AgendaType = 'meeting' | 'event' | 'deadline' | 'other';
export type AgendaStatus = 'planned' | 'completed' | 'cancelled';
export type OrgMaterialType = 'notulensi' | 'ad_art' | 'guide' | 'proposal' | 'other';

export const ORG_TYPE_OPTIONS: { value: OrgType; label: string }[] = [
  { value: 'ukm', label: 'UKM' },
  { value: 'ormawa', label: 'Ormawa' },
  { value: 'community', label: 'Komunitas' },
  { value: 'other', label: 'Lainnya' },
];

export const AGENDA_TYPE_OPTIONS: { value: AgendaType; label: string }[] = [
  { value: 'meeting', label: 'Rapat' },
  { value: 'event', label: 'Acara' },
  { value: 'deadline', label: 'Tenggat' },
  { value: 'other', label: 'Lainnya' },
];

export const ORG_MATERIAL_TYPE_OPTIONS: { value: OrgMaterialType; label: string }[] = [
  { value: 'notulensi', label: 'Notulensi Rapat' },
  { value: 'ad_art', label: 'AD / ART' },
  { value: 'guide', label: 'Panduan' },
  { value: 'proposal', label: 'Proposal' },
  { value: 'other', label: 'Lainnya' },
];

export interface OrganisationDTO {
  id: string;
  name: string;
  description: string | null;
  org_type: OrgType;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
  active_tasks_count: number;
  upcoming_agendas_count: number;
  planned_agendas_count: number;
  materials_count: number;
  next_agenda_title: string | null;
  next_agenda_date: string | null;
}

export interface OrgAgendaDTO {
  id: string;
  org_id: string;
  title: string;
  description: string | null;
  agenda_date: string;
  start_time: string | null;
  end_time: string | null;
  location: string | null;
  agenda_type: AgendaType;
  status: AgendaStatus;
  created_at: string;
  updated_at: string;
}

export interface OrgMaterialDTO {
  id: string;
  org_id: string;
  task_id: string | null;
  task_title: string | null;
  upload_id: string | null;
  upload_filename: string | null;
  upload_mime_type: string | null;
  upload_file_size: number | null;
  title: string;
  material_type: OrgMaterialType;
  material_date: string | null;
  content: string | null;
  link_url: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateOrganisationPayload {
  name: string;
  description?: string | null;
  org_type?: OrgType;
}

export type UpdateOrganisationPayload = Partial<CreateOrganisationPayload>;

export interface CreateOrgAgendaPayload {
  title: string;
  description?: string | null;
  agenda_date: string;
  start_time?: string | null;
  end_time?: string | null;
  location?: string | null;
  agenda_type?: AgendaType;
  status?: AgendaStatus;
}

export type UpdateOrgAgendaPayload = Partial<CreateOrgAgendaPayload>;

export interface CreateOrgMaterialPayload {
  task_id?: string | null;
  upload_id?: string | null;
  title: string;
  material_type?: OrgMaterialType;
  material_date?: string | null;
  content?: string | null;
  link_url?: string | null;
}

export type UpdateOrgMaterialPayload = Partial<CreateOrgMaterialPayload>;

export const ORGS_QUERY_KEY = ['organisations'] as const;

export function useOrganisations(includeArchived = false, search = '') {
  return useQuery<OrganisationDTO[]>({
    queryKey: [...ORGS_QUERY_KEY, { includeArchived, search }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (includeArchived) sp.set('archived', 'all');
      if (search.trim()) sp.set('search', search.trim());
      const qs = sp.toString();
      return apiRequest<OrganisationDTO[]>(`/organisations${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useOrganisationDetail(orgId: string | undefined) {
  return useQuery<OrganisationDTO>({
    queryKey: [...ORGS_QUERY_KEY, 'detail', orgId],
    queryFn: () => apiRequest<OrganisationDTO>(`/organisations/${orgId}`),
    enabled: Boolean(orgId),
  });
}

export function useCreateOrganisation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateOrganisationPayload) =>
      apiRequest<OrganisationDTO>('/organisations', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
    },
  });
}

export function useUpdateOrganisation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateOrganisationPayload }) =>
      apiRequest<OrganisationDTO>(`/organisations/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...ORGS_QUERY_KEY, 'detail', vars.id] });
    },
  });
}

export function useArchiveOrganisation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<OrganisationDTO>(`/organisations/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
    },
  });
}

export function useDeleteOrganisation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/organisations/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
    },
  });
}

export function useOrgAgendas(orgId: string | undefined, agendaType = '', status = '') {
  return useQuery<OrgAgendaDTO[]>({
    queryKey: [...ORGS_QUERY_KEY, 'agendas', orgId, { agendaType, status }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (agendaType) sp.set('agenda_type', agendaType);
      if (status) sp.set('status', status);
      const qs = sp.toString();
      return apiRequest<OrgAgendaDTO[]>(`/organisations/${orgId}/agendas${qs ? `?${qs}` : ''}`);
    },
    enabled: Boolean(orgId),
  });
}

export function useCreateOrgAgenda() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ orgId, data }: { orgId: string; data: CreateOrgAgendaPayload }) =>
      apiRequest<OrgAgendaDTO>(`/organisations/${orgId}/agendas`, {
        method: 'POST',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...ORGS_QUERY_KEY, 'agendas', vars.orgId] });
    },
  });
}

export function useUpdateOrgAgenda() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; orgId: string; data: UpdateOrgAgendaPayload }) =>
      apiRequest<OrgAgendaDTO>(`/org-agendas/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...ORGS_QUERY_KEY, 'agendas', vars.orgId] });
    },
  });
}

export function useDeleteOrgAgenda() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id }: { id: string; orgId: string }) =>
      apiRequest<{ deleted: boolean }>(`/org-agendas/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...ORGS_QUERY_KEY, 'agendas', vars.orgId] });
    },
  });
}

export function useOrgMaterials(orgId: string | undefined, materialType = '', search = '') {
  return useQuery<OrgMaterialDTO[]>({
    queryKey: [...ORGS_QUERY_KEY, 'materials', orgId, { materialType, search }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (materialType) sp.set('material_type', materialType);
      if (search.trim()) sp.set('search', search.trim());
      const qs = sp.toString();
      return apiRequest<OrgMaterialDTO[]>(`/organisations/${orgId}/materials${qs ? `?${qs}` : ''}`);
    },
    enabled: Boolean(orgId),
  });
}

export function useCreateOrgMaterial() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ orgId, data }: { orgId: string; data: CreateOrgMaterialPayload }) =>
      apiRequest<OrgMaterialDTO>(`/organisations/${orgId}/materials`, {
        method: 'POST',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...ORGS_QUERY_KEY, 'materials', vars.orgId] });
    },
  });
}

export function useUpdateOrgMaterial() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; orgId: string; data: UpdateOrgMaterialPayload }) =>
      apiRequest<OrgMaterialDTO>(`/org-materials/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...ORGS_QUERY_KEY, 'materials', vars.orgId] });
    },
  });
}

export function useDeleteOrgMaterial() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id }: { id: string; orgId: string }) =>
      apiRequest<{ deleted: boolean }>(`/org-materials/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ORGS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...ORGS_QUERY_KEY, 'materials', vars.orgId] });
    },
  });
}
