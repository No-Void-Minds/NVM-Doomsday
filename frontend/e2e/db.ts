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

  // Sama dengan testdb.Reset di backend: data peserta dan daftar undangan kosong, event_config dan rundown kembali
  // ke seed (migrasi 0003 dan 0018).
  async reset(): Promise<void> {
    await this.query('TRUNCATE attendees, registrations, invited_accounts, invite_batches')
    await this.query(`
      INSERT INTO event_config (id, title, film_title, max_guests_vip, is_open)
      VALUES (1, 'No Void Minds Doomsday', 'Avengers: Doomsday', 3, true)
      ON CONFLICT (id) DO UPDATE SET
        title = EXCLUDED.title, film_title = EXCLUDED.film_title,
        cinema_name = NULL, address = NULL, city = NULL, studio = NULL, gather_at = NULL, show_at = NULL, exchange_at = NULL, exchange_until = NULL, show_until = NULL, map_url = NULL,
        max_guests_vip = EXCLUDED.max_guests_vip, is_open = EXCLUDED.is_open,
        event_note = 'Free food & beverage for the first 100 people',
        updated_at = now()`)
    await this.query('TRUNCATE rundown_items')
    await this.query(`
      INSERT INTO rundown_items (sort_order, time_label, title, highlight) VALUES
      (1, '15.00 - 18.00 WIB', 'Ticket exchange and get the special package Doomsday Collection', false),
      (2, '16.00 WIB', 'Enjoy the Fashion Showcase', false),
      (3, '18.00 WIB', 'Witness Avengers: Doomsday', true)`)
    // Tanpa batch yang terbuka, amplop tanpa kode tersegel (expired). Batch uji yang selalu terbuka membuat
    // keadaan awal setiap test sama dengan undangan yang sedang dibuka. Test keadaan lain mengubah batch ini.
    await this.addBatch(TEST_BATCH, "now() - interval '1 day'", "now() + interval '30 days'")
  }

  async linkCode(batch: string): Promise<string> {
    const rows = await this.query<{ link_code: string }>(
      'SELECT link_code FROM invite_batches WHERE lower(name) = lower($1)',
      [batch],
    )
    return rows[0]?.link_code ?? ''
  }

  async setEvent(fields: {
    max_guests_vip?: number
    is_open?: boolean
    address?: string | null
    exchange_at?: string | null
    exchange_until?: string | null
    show_at?: string | null
    show_until?: string | null
    gather_at?: string | null
    event_note?: string | null
  }): Promise<void> {
    const entries = Object.entries(fields)
    const sets = entries.map(([k], i) => `${k} = $${i + 1}`).join(', ')
    await this.query(
      `UPDATE event_config SET ${sets} WHERE id = 1`,
      entries.map(([, v]) => v),
    )
  }

  // Jadwal batch dihitung dari jam database, karena backend yang memutuskan buka atau tutup dengan jam
  // nyata. Contoh: "now() - interval '1 day'". Null berarti jadwal kosong (belum buka).
  async addBatch(name: string, opensSql: string | null, closesSql: string | null): Promise<void> {
    await this.query(
      `INSERT INTO invite_batches (name, opens_at, closes_at)
       VALUES ($1, ${opensSql ?? 'NULL'}, ${closesSql ?? 'NULL'}) ON CONFLICT (lower(name)) DO NOTHING`,
      [name],
    )
  }

  async setBatch(name: string, opensSql: string | null, closesSql: string | null): Promise<void> {
    await this.query(
      `UPDATE invite_batches SET opens_at = ${opensSql ?? 'NULL'}, closes_at = ${closesSql ?? 'NULL'}
       WHERE lower(name) = lower($1)`,
      [name],
    )
  }

  // Kunci dibentuk seperti NormalizeAccount untuk nama ASCII biasa yang dipakai di test. Nama yang sudah ada
  // di daftar mana pun tidak diubah (ON CONFLICT DO NOTHING), sama seperti helper integration test backend.
  // Tanpa batch uji: untuk test yang mengatur jadwal batch sendiri.
  async addNames(tier: 'regular' | 'vip', ...names: string[]): Promise<void> {
    for (const name of names) {
      await this.query(
        `INSERT INTO invited_accounts (account_name, account_key, tier) VALUES ($1, $2, $3)
         ON CONFLICT DO NOTHING`,
        [name, accountKey(name), tier],
      )
    }
  }

  // Batch uji yang selalu terbuka ikut dibuat kalau belum ada, supaya nama itu langsung bisa mendaftar.
  async invite(tier: 'regular' | 'vip', ...names: string[]): Promise<void> {
    await this.addBatch(TEST_BATCH, "now() - interval '1 day'", "now() + interval '30 days'")
    await this.addNames(tier, ...names)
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

export const TEST_BATCH = 'Batch uji'

// Sama dengan NormalizeAccount untuk nama uji: NFKC, huruf kecil, lalu hanya huruf, angka, titik, dan garis
// bawah. Kunci lain ditolak CHECK migrasi 0016.
export function accountKey(name: string): string {
  return name
    .normalize('NFKC')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}._]/gu, '')
}
