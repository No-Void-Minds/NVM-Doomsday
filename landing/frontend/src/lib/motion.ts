import { onBeforeUnmount, ref } from 'vue'

// Ikut berubah kalau pengguna mengganti setelan sistem selagi halaman terbuka.
export function usePrefersReducedMotion() {
  const query =
    typeof window !== 'undefined' && window.matchMedia
      ? window.matchMedia('(prefers-reduced-motion: reduce)')
      : null
  const reduced = ref(query?.matches ?? false)
  const update = (e: MediaQueryListEvent) => (reduced.value = e.matches)
  query?.addEventListener('change', update)
  onBeforeUnmount(() => query?.removeEventListener('change', update))
  return reduced
}
