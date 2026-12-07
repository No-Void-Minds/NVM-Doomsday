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

const englishDate = new Intl.DateTimeFormat('en-GB', {
  timeZone: TIME_ZONE,
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})

// Amplop tersegel: "Friday, 18 December 2026, 19.00 WIB". Disusun dari bagian-bagiannya, karena koma setelah
// nama hari berbeda antar versi ICU.
export function formatEnglishWIB(iso: string | null): string | null {
  const d = parse(iso)
  if (!d) {
    return null
  }
  const part = (type: Intl.DateTimeFormatPartTypes) =>
    englishDate.formatToParts(d).find((p) => p.type === type)?.value ?? ''
  return `${part('weekday')}, ${part('day')} ${part('month')} ${part('year')}, ${timeFormat.format(d)} WIB`
}

// Batas konfirmasi batch: "Jumat, 18 Desember 2026 pukul 19.00 WIB", sama dengan timezone.Long di backend.
export function formatDeadlineWIB(iso: string | null): string | null {
  const d = parse(iso)
  return d ? `${dateFormat.format(d)} pukul ${timeFormat.format(d)} WIB` : null
}

// Isian tanggal dan jam di halaman admin selalu WIB, apa pun zona waktu komputer admin.
const isoDate = new Intl.DateTimeFormat('en-CA', {
  timeZone: TIME_ZONE,
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
})

// ISO dari server menjadi isian <input type="date"> dan <input type="time">: { date: "2026-12-10", time: "09:00" }.
export function toWIBInputs(iso: string | null): { date: string; time: string } {
  const d = parse(iso)
  return d
    ? { date: isoDate.format(d), time: timeFormat.format(d).replace('.', ':') }
    : { date: '', time: '' }
}

// Kebalikan toWIBInputs. Null kalau salah satu kosong, artinya jadwal dikosongkan.
export function fromWIBInputs(date: string, time: string): string | null {
  return date && time ? `${date}T${time}:00+07:00` : null
}

// Waktu acara: "18.00 - 23.00 WIB", atau "18.00 WIB" kalau akhir belum diisi. Akhir lewat tengah malam tetap
// ditulis jamnya saja ("18.00 - 01.00 WIB"), cukup jelas untuk acara malam. Null kalau mulai kosong.
export function formatTimeRangeWIB(
  startIso: string | null,
  untilIso: string | null,
): string | null {
  const start = parse(startIso)
  if (!start) {
    return null
  }
  const until = parse(untilIso)
  return until
    ? `${timeFormat.format(start)} - ${timeFormat.format(until)} WIB`
    : `${timeFormat.format(start)} WIB`
}

// Kartu akses dan rundown: "Rabu, 16 Desember 2026, 18.00 - 23.00 WIB". Null kalau mulai kosong.
export function formatScheduleWIB(startIso: string | null, untilIso: string | null): string | null {
  const range = formatTimeRangeWIB(startIso, untilIso)
  return range ? `${formatDateWIB(startIso)}, ${range}` : null
}

const dayName = new Intl.DateTimeFormat('id-ID', { timeZone: TIME_ZONE, weekday: 'long' })
const dayMonth = new Intl.DateTimeFormat('id-ID', {
  timeZone: TIME_ZONE,
  day: 'numeric',
  month: 'long',
})
const monthYear = new Intl.DateTimeFormat('id-ID', {
  timeZone: TIME_ZONE,
  month: 'long',
  year: 'numeric',
})

// Rentang tanggal batch di rundown. Bulan dan tahun sama: "Senin - Selasa, 7 - 8 Desember 2026", seperti
// rundown landing. Hari sama: satu tanggal. Selain itu kedua tanggal ditulis lengkap.
export function formatDateSpanWIB(startIso: string, endIso: string): string | null {
  const start = parse(startIso)
  const end = parse(endIso)
  if (!start || !end) {
    return null
  }
  const [a, b] = [dateFormat.format(start), dateFormat.format(end)]
  if (a === b) {
    return a
  }
  if (monthYear.format(start) !== monthYear.format(end)) {
    return `${a} - ${b}`
  }
  const day = (d: Date) => dayMonth.formatToParts(d).find((p) => p.type === 'day')?.value
  return `${dayName.format(start)} - ${dayName.format(end)}, ${day(start)} - ${day(end)} ${monthYear.format(end)}`
}
