import type {
  AdminSummary,
  ApiError,
  ApiResult,
  ErrorCode,
  EventDetails,
  EventInfo,
  FieldError,
  RegistrationRequest,
  RegistrationResult,
  AccountCheckResult,
  InviteAccount,
  InviteAddResult,
  InviteBatch,
  InviteTier,
  InviteStatus,
  BatchInput,
  CheckinResult,
  CheckinSummary,
  RundownItem,
} from './types'

// Lebih lama dari waktu wajar pendaftaran di jaringan seluler yang lemah, tapi cukup pendek supaya
// pendaftar tidak menunggu tanpa kepastian.
const TIMEOUT_MS = 15_000

const MESSAGES: Record<'network_error' | 'timeout' | 'internal_error' | 'rate_limited', string> = {
  network_error: 'Tidak bisa terhubung ke server. Periksa koneksi internetmu, lalu coba lagi.',
  timeout: 'Server terlalu lama menjawab. Coba lagi sebentar.',
  internal_error: 'Terjadi kesalahan di server. Coba lagi sebentar.',
  rate_limited: 'Terlalu banyak percobaan. Tunggu sebentar, lalu coba lagi.',
}

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'
  body?: string
  headers?: Record<string, string>
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<ApiResult<T>> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), TIMEOUT_MS)

  let res: Response
  try {
    res = await fetch(path, {
      method: options.method ?? 'GET',
      body: options.body,
      headers: { Accept: 'application/json', ...options.headers },
      signal: controller.signal,
    })
  } catch {
    const code = controller.signal.aborted ? 'timeout' : 'network_error'
    return failure(0, code, MESSAGES[code])
  } finally {
    clearTimeout(timer)
  }

  if (res.status === 204) {
    return { ok: true, status: 204, data: undefined as unknown as T }
  }

  const body: unknown = await res.json().catch(() => null)
  if (res.ok) {
    return body === null
      ? failure(res.status, 'internal_error', MESSAGES.internal_error)
      : { ok: true, status: res.status, data: body as T }
  }
  return { ok: false, status: res.status, error: toApiError(body, res.status) }
}

function sendJSON<T>(
  path: string,
  payload: unknown,
  method: 'POST' | 'PATCH' | 'PUT' = 'POST',
): Promise<ApiResult<T>> {
  return request<T>(path, {
    method,
    // Backend menolak kiriman yang bukan JSON (415), sebagai pengganti pemeriksaan CORS.
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
}

// Respons error yang bukan dari backend kita, misalnya halaman HTML dari proxy saat backend mati,
// tetap diubah ke bentuk ApiError supaya halaman cukup menangani satu bentuk.
function toApiError(body: unknown, status: number): ApiError {
  if (isRecord(body) && isRecord(body.error)) {
    const { code, message, fields } = body.error
    if (typeof code === 'string' && typeof message === 'string') {
      return {
        code: code as ErrorCode,
        message,
        fields: Array.isArray(fields) ? fields.filter(isFieldError) : [],
      }
    }
  }
  if (status === 429) {
    return { code: 'rate_limited', message: MESSAGES.rate_limited, fields: [] }
  }
  return { code: 'internal_error', message: MESSAGES.internal_error, fields: [] }
}

function failure<T>(status: number, code: ErrorCode, message: string): ApiResult<T> {
  return { ok: false, status, error: { code, message, fields: [] } }
}

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null
}

function isFieldError(v: unknown): v is FieldError {
  return isRecord(v) && typeof v.field === 'string' && typeof v.message === 'string'
}

export const api = {
  getEvent: () => request<EventInfo>('/api/event'),
  getRundown: () => request<{ items: RundownItem[] }>('/api/event-rundown'),
  inviteStatus: (linkCode: string | null) =>
    request<InviteStatus>(
      linkCode ? `/api/invite-status?b=${encodeURIComponent(linkCode)}` : '/api/invite-status',
    ),
  checkAccount: (accountName: string) =>
    sendJSON<AccountCheckResult>('/api/account-check', { account_name: accountName }),
  register: (req: RegistrationRequest) => sendJSON<RegistrationResult>('/api/registrations', req),
  lookupRegistration: (accountName: string, email: string) =>
    sendJSON<RegistrationResult>('/api/registrations/lookup', {
      account_name: accountName,
      email,
    }),
  adminLogin: (password: string) => sendJSON<void>('/api/admin/login', { password }),
  adminLogout: () => request<void>('/api/admin/logout', { method: 'POST' }),
  adminSession: () => request<void>('/api/admin/session'),
  adminSummary: () => request<AdminSummary>('/api/admin/summary'),
  adminInviteList: () => request<{ accounts: InviteAccount[] }>('/api/admin/invites'),
  adminInviteAdd: (tier: InviteTier, names: string[]) =>
    sendJSON<InviteAddResult>('/api/admin/invites', { tier, names }),
  adminInviteSetActive: (id: string, active: boolean) =>
    sendJSON<void>(`/api/admin/invites/${encodeURIComponent(id)}`, { is_active: active }, 'PATCH'),
  adminInviteMove: (id: string, tier: InviteTier) =>
    sendJSON<void>(`/api/admin/invites/${encodeURIComponent(id)}`, { tier }, 'PATCH'),
  adminBatchList: () => request<{ batches: InviteBatch[] }>('/api/admin/batches'),
  adminBatchCreate: (input: BatchInput) => sendJSON<{ id: string }>('/api/admin/batches', input),
  adminBatchUpdate: (id: string, input: BatchInput) =>
    sendJSON<void>(`/api/admin/batches/${encodeURIComponent(id)}`, input, 'PATCH'),
  adminRundown: () => request<{ items: RundownItem[] }>('/api/admin/rundown'),
  adminRundownSave: (items: RundownItem[]) =>
    sendJSON<{ items: RundownItem[] }>('/api/admin/rundown', { items }, 'PUT'),
  adminCheckinSearch: (q: string) =>
    request<{ results: CheckinResult[]; summary: CheckinSummary }>(
      `/api/admin/checkin?q=${encodeURIComponent(q)}`,
    ),
  adminCheckIn: (id: string) =>
    request<{ checked_in_at: string; already: boolean; summary: CheckinSummary }>(
      `/api/admin/registrations/${encodeURIComponent(id)}/checkin`,
      { method: 'POST' },
    ),
  adminUndoCheckIn: (id: string) =>
    request<void>(`/api/admin/registrations/${encodeURIComponent(id)}/checkin`, {
      method: 'DELETE',
    }),
  adminEventDetails: () => request<EventDetails>('/api/admin/event-details'),
  adminEventDetailsSave: (details: EventDetails) =>
    sendJSON<EventDetails>('/api/admin/event-details', details, 'PUT'),
}

// Unduhan memakai link biasa, bukan fetch, supaya browser menangani file dan nama dari Content-Disposition.
// Cookie admin ikut terkirim karena path-nya /api/admin.
export function exportUrl(format: 'csv' | 'xlsx'): string {
  return `/api/admin/export?format=${format}`
}
