// Jam tayang selalu ditampilkan dalam WIB, termasuk untuk pengunjung di zona lain, karena itu jam yang berlaku di bioskop.
const TIME_ZONE = 'Asia/Jakarta'

const dateFormat = new Intl.DateTimeFormat('id-ID', {
  timeZone: TIME_ZONE,
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})

const timeFormat = new Intl.DateTimeFormat('id-ID', {
  timeZone: TIME_ZONE,
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
})

function parse(iso: string | null): Date | null {
  if (iso === null) {
    return null
  }
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? null : d
}

// "Jumat, 18 Desember 2026". Null bila jadwal belum diisi admin, supaya pemanggil menampilkan "Menyusul".
export function formatDateWIB(iso: string | null): string | null {
  const d = parse(iso)
  return d ? dateFormat.format(d) : null
}

// "19.00 WIB".
export function formatTimeWIB(iso: string | null): string | null {
  const d = parse(iso)
  return d ? `${timeFormat.format(d)} WIB` : null
}

const slashDate = new Intl.DateTimeFormat('en-GB', {
  timeZone: TIME_ZONE,
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
})

const slashDateShort = new Intl.DateTimeFormat('en-GB', {
  timeZone: TIME_ZONE,
  day: '2-digit',
  month: '2-digit',
  year: '2-digit',
})

// Kop surat undangan: "16/12/2026", atau "16/12/26" bila shortYear. Null bila jadwal belum diisi.
export function formatSlashDateWIB(iso: string | null, shortYear = false): string | null {
  const d = parse(iso)
  return d ? (shortYear ? slashDateShort : slashDate).format(d) : null
}

// Tanggal tanpa nama hari, untuk rentang yang sudah panjang: "16 Desember 2026".
const plainDate = new Intl.DateTimeFormat('id-ID', {
  timeZone: TIME_ZONE,
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})

// Jadwal tukar kartu. Tanda hubung biasa dengan spasi sebagai pemisah rentang.
// Sama hari: "16 Desember 2026, 19.00 - 20.00 WIB". Beda hari: "16 Desember 2026 19.00 - 17 Desember 2026 10.00 WIB".
// Hanya mulai: "16 Desember 2026, 19.00 WIB". Null kalau mulai belum diisi, supaya pemanggil menampilkan "SOON".
export function formatExchangeWIB(startIso: string | null, untilIso: string | null): string | null {
  const start = parse(startIso)
  if (!start) {
    return null
  }
  const startDate = plainDate.format(start)
  const startTime = timeFormat.format(start)
  const until = parse(untilIso)
  if (!until) {
    return `${startDate}, ${startTime} WIB`
  }
  const untilDate = plainDate.format(until)
  const untilTime = timeFormat.format(until)
  return startDate === untilDate
    ? `${startDate}, ${startTime} - ${untilTime} WIB`
    : `${startDate} ${startTime} - ${untilDate} ${untilTime} WIB`
}
