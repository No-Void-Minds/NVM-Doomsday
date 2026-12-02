import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'

// Animasi desainer di public/media/anim/{name}.webp jalan sekali lalu diam di frame terakhir ({name}.png).
// Sebelum terlihat dipakai PNG transparan (opacity 0) supaya ruangnya sudah ada; WebP baru dipasang saat elemen
// pertama kali masuk layar, karena WebP animasi mulai berputar begitu dimuat.
export function useReveal(
  target: Ref<HTMLElement | null>,
  name: string,
  opts: { eager?: boolean; reducedMotion?: boolean } = {},
) {
  const still = `/media/anim/${name}.png`
  const animated = `/media/anim/${name}.webp`

  const noObserver = typeof IntersectionObserver === 'undefined'
  const immediate = opts.reducedMotion || opts.eager || noObserver
  const src = ref(opts.reducedMotion ? still : immediate ? animated : still)
  const shown = ref(immediate)

  let observer: IntersectionObserver | null = null
  onMounted(() => {
    if (immediate || !target.value) {
      return
    }
    observer = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        src.value = animated
        shown.value = true
        // Sekali saja: tidak diulang saat di-scroll kembali.
        observer?.disconnect()
        observer = null
      }
    })
    observer.observe(target.value)
  })
  onBeforeUnmount(() => observer?.disconnect())

  return { src, shown }
}
