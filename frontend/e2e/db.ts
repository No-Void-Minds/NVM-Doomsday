import pg from 'pg'

import { testDatabaseUrls } from './env'

// Login sebagai doomsday_migrator, karena doomsday_app tidak punya izin DELETE atau TRUNCATE.
// testDatabaseUrls sudah menolak database yang tidak berakhiran _test.
export class TestDb {
  private readonly url = testDatabaseUrls().migrator

  async query<T extends pg.QueryResultRow = Record<string, unknown>>(
    sql: string,
    params: unknown[] = [],
  ): Promise<T[]> {
    const client = new pg.Client({ connectionString: this.url })
    await client.connect()
    try {
      return (await client.query<T>(sql, params)).rows
    } finally {
      await client.end()
    }
  }

  async count(sql: string, params: unknown[] = []): Promise<number> {
    const rows = await this.query<{ n: string }>(`SELECT (${sql}) AS n`, params)
    return Number(rows[0]?.n)
  }

  // Sama dengan testdb.Reset di backend: data peserta dan daftar undangan kosong, event_config kembali ke seed.
  async reset(): Promise<void> {
    await this.query('TRUNCATE attendees, registrations, invited_accounts')
    await this.query(`
      INSERT INTO event_config (id, title, film_title, max_guests_vip, is_open)
      VALUES (1, 'No Void Minds Doomsday', 'Avengers: Doomsday', 3, true)
      ON CONFLICT (id) DO UPDATE SET
        title = EXCLUDED.title, film_title = EXCLUDED.film_title,
        cinema_name = NULL, address = NULL, city = NULL, studio = NULL, gather_at = NULL, show_at = NULL, exchange_at = NULL, exchange_until = NULL, map_url = NULL,
        max_guests_vip = EXCLUDED.max_guests_vip, is_open = EXCLUDED.is_open,
        updated_at = now()`)
  }

  async setEvent(fields: {
    max_guests_vip?: number
    is_open?: boolean
    address?: string | null
    exchange_at?: string | null
    exchange_until?: string | null
    show_at?: string | null
    gather_at?: string | null
  }): Promise<void> {
    const entries = Object.entries(fields)
    const sets = entries.map(([k], i) => `${k} = $${i + 1}`).join(', ')
    await this.query(
      `UPDATE event_config SET ${sets} WHERE id = 1`,
      entries.map(([, v]) => v),
    )
  }

  // Kunci dibentuk seperti NormalizeAccount untuk nama ASCII biasa yang dipakai di test. Nama yang sudah ada
  // di daftar mana pun tidak diubah (ON CONFLICT DO NOTHING), sama seperti helper integration test backend.
  async invite(tier: 'regular' | 'vip', ...names: string[]): Promise<void> {
    for (const name of names) {
      await this.query(
        'INSERT INTO invited_accounts (account_name, account_key, tier) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING',
        [name, accountKey(name), tier],
      )
    }
  }

  addVip(...names: string[]): Promise<void> {
    return this.invite('vip', ...names)
  }

  addRegular(...names: string[]): Promise<void> {
    return this.invite('regular', ...names)
  }

  async setInviteActive(name: string, active: boolean): Promise<void> {
    await this.query('UPDATE invited_accounts SET is_active = $2 WHERE account_key = $1', [
      accountKey(name),
      active,
    ])
  }
}

export function accountKey(name: string): string {
  return name
    .trim()
    .replace(/^[@\s]+/, '')
    .trim()
    .toLowerCase()
}
