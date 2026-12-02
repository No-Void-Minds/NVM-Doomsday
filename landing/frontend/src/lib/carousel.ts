// Logika indeks dan autoplay carousel, terpisah dari DOM supaya bisa diuji dengan fake timers.

export const wrap = (i: number, count: number) => ((i % count) + count) % count

// Alasan autoplay ditahan sementara. Selama ada satu saja, timer tidak jalan.
export type Hold = 'hover' | 'focus' | 'touch' | 'offscreen' | 'hidden'

export interface Autoplay {
  index(): number
  goTo(i: number): void
  next(): void
  prev(): void
  hold(reason: Hold): void
  release(reason: Hold): void
  setPaused(paused: boolean): void
  // Foto sudah berpindah karena digeser pengunjung: catat indeksnya tanpa onChange, supaya tidak ada
  // scroll balik yang melawan jari, dan mulai hitungan 5 detik dari sekarang.
  sync(i: number): void
  // Dipanggil saat pengunjung menggeser sendiri, supaya hitungan 5 detik mulai lagi dari sekarang.
  restart(): void
  stop(): void
}

export function createAutoplay(opts: {
  count: number
  interval: number
  // Gerak dikurangi: tidak pernah maju sendiri.
  enabled: boolean
  onChange: (index: number) => void
}): Autoplay {
  let current = 0
  let paused = false
  const holds = new Set<Hold>()
  let timer: ReturnType<typeof setTimeout> | null = null

  const clear = () => {
    if (timer !== null) {
      clearTimeout(timer)
      timer = null
    }
  }
  // Selalu jadwal ulang dari nol: lanjut 5 detik setelah interaksi selesai, bukan sisa hitungan lama.
  const schedule = () => {
    clear()
    if (!opts.enabled || paused || holds.size > 0) {
      return
    }
    timer = setTimeout(() => {
      set(current + 1)
      schedule()
    }, opts.interval)
  }
  const set = (i: number) => {
    const n = wrap(i, opts.count)
    if (n !== current) {
      current = n
      opts.onChange(n)
    }
  }

  schedule()
  return {
    index: () => current,
    goTo(i) {
      set(i)
      schedule()
    },
    next() {
      this.goTo(current + 1)
    },
    prev() {
      this.goTo(current - 1)
    },
    hold(reason) {
      holds.add(reason)
      clear()
    },
    release(reason) {
      if (holds.delete(reason)) {
        schedule()
      }
    },
    setPaused(p) {
      paused = p
      schedule()
    },
    sync(i) {
      current = wrap(i, opts.count)
      schedule()
    },
    restart: schedule,
    stop: clear,
  }
}
