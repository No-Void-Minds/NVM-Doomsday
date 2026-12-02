import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'

import { useReveal } from '@/lib/reveal'

// IntersectionObserver palsu: test sendiri yang memutuskan kapan elemen "masuk layar".
let trigger: (visible: boolean) => void = () => {}
const disconnect = vi.fn()
class FakeObserver {
  constructor(cb: (entries: { isIntersecting: boolean }[]) => void) {
    trigger = (visible) => cb([{ isIntersecting: visible }])
  }
  observe() {}
  disconnect = disconnect
}

function mountWith(opts: { eager?: boolean; reducedMotion?: boolean } = {}) {
  let state!: ReturnType<typeof useReveal>
  const Comp = defineComponent(() => {
    const el = ref<HTMLElement | null>(null)
    state = useReveal(el, 'heading-rundown', opts)
    return () => h('img', { ref: el })
  })
  const wrapper = mount(Comp)
  return { wrapper, state }
}

afterEach(() => {
  vi.unstubAllGlobals()
  disconnect.mockClear()
})

describe('useReveal', () => {
  it('PNG tersembunyi sampai terlihat, lalu WebP sekali saja', async () => {
    vi.stubGlobal('IntersectionObserver', FakeObserver)
    const { state } = mountWith()
    expect(state.src.value).toBe('/media/anim/heading-rundown.png')
    expect(state.shown.value).toBe(false)

    trigger(false)
    expect(state.shown.value).toBe(false)

    trigger(true)
    await nextTick()
    expect(state.src.value).toBe('/media/anim/heading-rundown.webp')
    expect(state.shown.value).toBe(true)
    expect(disconnect).toHaveBeenCalledOnce()
  })

  it('eager: langsung WebP tanpa menunggu terlihat', () => {
    vi.stubGlobal('IntersectionObserver', FakeObserver)
    const { state } = mountWith({ eager: true })
    expect(state.src.value).toBe('/media/anim/heading-rundown.webp')
    expect(state.shown.value).toBe(true)
  })

  it('gerak dikurangi: langsung PNG, terlihat, tanpa animasi', () => {
    vi.stubGlobal('IntersectionObserver', FakeObserver)
    for (const eager of [false, true]) {
      const { state } = mountWith({ eager, reducedMotion: true })
      expect(state.src.value).toBe('/media/anim/heading-rundown.png')
      expect(state.shown.value).toBe(true)
    }
  })

  it('tanpa IntersectionObserver: langsung WebP', () => {
    vi.stubGlobal('IntersectionObserver', undefined)
    const { state } = mountWith()
    expect(state.src.value).toBe('/media/anim/heading-rundown.webp')
    expect(state.shown.value).toBe(true)
  })

  it('observer dilepas saat komponen dilepas', () => {
    vi.stubGlobal('IntersectionObserver', FakeObserver)
    mountWith().wrapper.unmount()
    expect(disconnect).toHaveBeenCalledOnce()
  })
})
