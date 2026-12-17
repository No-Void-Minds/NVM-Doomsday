import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import ProductCard from '@/components/ProductCard.vue'
import RetailReleases from '@/components/RetailReleases.vue'
import RundownPanel from '@/components/RundownPanel.vue'
import type { Product } from '@/lib/catalog'

const product = (over: Partial<Product> = {}): Product => ({
  slug: 'doom',
  name: 'Doom',
  variant: 'Charcoal - OVZ',
  image: '/products/retail-v2-doom-front.webp',
  has_link: true,
  ...over,
})

describe('ProductCard', () => {
  it('dengan link: anchor ke /go/{slug} di tab baru, nama menyebut Shopee', () => {
    const w = mount(ProductCard, { props: { product: product() } })
    const a = w.get('a')
    expect(a.attributes('href')).toBe('/go/doom')
    expect(a.attributes('target')).toBe('_blank')
    expect(a.attributes('rel')).toBe('noopener')
    expect(a.text()).toBe('DoomCharcoal - OVZdi Shopee')
    expect(w.find('svg').exists()).toBe(true)
    expect(a.text()).not.toContain('Coming soon')
  })

  it('link TikTok Shop: nama menyebut TikTok Shop', () => {
    const a = mount(ProductCard, {
      props: { product: product({ platform: 'tiktok' }) },
    }).get('a')
    expect(a.text()).toBe('DoomCharcoal - OVZdi TikTok Shop')
  })

  it('tanpa link: bukan link, hanya nama dan warna', () => {
    const w = mount(ProductCard, {
      props: { product: product({ has_link: false }) },
    })
    expect(w.find('a').exists()).toBe(false)
    expect(w.text()).toBe('DoomCharcoal - OVZ')
  })

  it('tanpa sisi belakang: satu gambar, tanpa tombol dan penanda', () => {
    const w = mount(ProductCard, { props: { product: product() } })
    expect(w.findAll('img')).toHaveLength(1)
    expect(w.find('button').exists()).toBe(false)
    expect(w.find('[data-side-dots]').exists()).toBe(false)
  })
})

describe('ProductCard dengan sisi belakang', () => {
  const witch = product({
    slug: 'witch',
    name: 'Witch',
    image_back: '/products/retail-v2-witch-back.webp',
  })
  const alts = (w: ReturnType<typeof mount>) => w.findAll('img').map((i) => i.attributes('alt'))
  const active = (w: ReturnType<typeof mount>) => w.get('[aria-current="true"]').text()

  let observed: ((entries: { isIntersecting: boolean }[]) => void) | undefined
  const stubObserver = () =>
    vi.stubGlobal(
      'IntersectionObserver',
      class {
        constructor(cb: typeof observed) {
          observed = cb
        }
        observe() {}
        disconnect() {}
      },
    )
  const stubMedia = (matching: string) =>
    vi.stubGlobal('matchMedia', (q: string) => ({
      matches: q === matching,
      addEventListener() {},
      removeEventListener() {},
    }))

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    observed = undefined
  })

  it('gambar belakang lazy dengan ukuran dicadangkan, alt dan penanda ikut sisi aktif', async () => {
    const w = mount(ProductCard, { props: { product: witch, priority: true } })
    const [front, backImg] = w.findAll('img')
    expect(backImg!.attributes('src')).toBe('/products/retail-v2-witch-back.webp')
    expect(backImg!.attributes('loading')).toBe('lazy')
    expect(front!.attributes('loading')).toBe('eager')
    expect(backImg!.attributes('width')).toBe('520')
    expect(w.get('[data-side-dots]').attributes('aria-live')).toBe('off')
    expect(alts(w)).toEqual(['Witch tampak depan', ''])
    expect(active(w)).toBe('Depan')
    // Nama tombol hanya dari alt gambar aktif, penanda tidak ikut terbaca.
    expect(w.get('button').find('[data-side-dots]').exists()).toBe(false)

    // Ketuk gambar menukar sisi, ketuk lagi kembali.
    await w.get('button').trigger('click')
    expect(alts(w)).toEqual(['', 'Witch tampak belakang'])
    expect(active(w)).toBe('Belakang')
    await w.get('button').trigger('click')
    expect(alts(w)).toEqual(['Witch tampak depan', ''])
  })

  it('dengan link: ketuk gambar menukar sisi, link tetap di teks', async () => {
    const w = mount(ProductCard, { props: { product: witch } })
    expect(w.get('a').text()).toBe('WitchCharcoal - OVZdi Shopee')
    expect(w.get('a').find('img').exists()).toBe(false)
    await w.get('button').trigger('click')
    expect(active(w)).toBe('Belakang')
  })

  it('layar sentuh: berganti tiap 3 detik hanya saat terlihat', async () => {
    vi.useFakeTimers()
    stubObserver()
    stubMedia('tidak ada')
    const w = mount(ProductCard, { props: { product: witch } })
    vi.advanceTimersByTime(10000)
    await w.vm.$nextTick()
    expect(active(w)).toBe('Depan')

    observed!([{ isIntersecting: true }])
    vi.advanceTimersByTime(6000)
    await w.vm.$nextTick()
    expect(active(w)).toBe('Belakang')
    vi.advanceTimersByTime(3000)
    await w.vm.$nextTick()
    expect(active(w)).toBe('Depan')

    observed!([{ isIntersecting: false }])
    vi.advanceTimersByTime(10000)
    await w.vm.$nextTick()
    expect(active(w)).toBe('Depan')
  })

  it('gerak dikurangi: tidak berganti otomatis, ketuk tetap bisa', async () => {
    vi.useFakeTimers()
    stubObserver()
    stubMedia('(prefers-reduced-motion: reduce)')
    const w = mount(ProductCard, { props: { product: witch } })
    observed!([{ isIntersecting: true }])
    vi.advanceTimersByTime(20000)
    await w.vm.$nextTick()
    expect(active(w)).toBe('Depan')
    await w.get('button').trigger('click')
    expect(active(w)).toBe('Belakang')
  })

  it('mouse: hover menampilkan belakang, keluar kembali ke depan, tanpa giliran otomatis', async () => {
    stubObserver()
    stubMedia('(hover: hover) and (pointer: fine)')
    const w = mount(ProductCard, { props: { product: witch } })
    expect(observed).toBeUndefined()
    await w.trigger('pointerenter', { pointerType: 'mouse' })
    expect(active(w)).toBe('Belakang')
    await w.trigger('pointerleave', { pointerType: 'mouse' })
    expect(active(w)).toBe('Depan')
  })
})

describe('RundownPanel', () => {
  it('kosong: SOON', () => {
    const w = mount(RundownPanel, { props: { items: [] } })
    expect(w.text()).toContain('SOON')
    expect(w.find('ol').exists()).toBe(false)
  })

  it('terisi: jam dan judul berurutan', () => {
    const w = mount(RundownPanel, {
      props: {
        items: [
          { time: '18.30', title: 'Open gate' },
          { time: '19.00', title: 'Screening' },
        ],
      },
    })
    const rows = w.findAll('li').map((li) => li.text())
    expect(rows).toEqual(['18.30Open gate', '19.00Screening'])
    expect(w.text()).not.toContain('SOON')
    // Tanpa field highlight tidak ada sorotan, baris terakhir pun tidak.
    expect(w.findAll('.text-accent')).toHaveLength(0)
  })

  it('highlight: hanya baris bertanda yang hijau, bukan baris terakhir', () => {
    const w = mount(RundownPanel, {
      props: {
        items: [
          { time: '15.00', title: 'Ticket exchange' },
          { time: '20.00', title: 'Witness Avengers: Doomsday', highlight: true },
          { time: '22.45', title: 'Gratitude speech' },
        ],
      },
    })
    const green = w.findAll('.text-accent')
    expect(green.map((g) => g.text())).toEqual(['Witness Avengers: Doomsday'])
    expect(green[0]!.classes()).toEqual(expect.arrayContaining(['text-2xl', 'font-bold']))
  })
})

describe('RetailReleases', () => {
  const products = [product(), product({ slug: 'mask', name: 'Mask', has_link: false })]

  it('View all mengganti marquee dengan grid, Show less mengembalikannya', async () => {
    const w = mount(RetailReleases, { props: { products } })
    const button = w.get('button')
    expect(button.text()).toBe('View all')
    expect(button.attributes('aria-expanded')).toBe('false')
    expect(w.find('[data-view="marquee"]').exists()).toBe(true)
    // Salinan kedua tersembunyi dari pembaca layar dan tidak bisa difokus.
    const copies = w.findAll('[data-view="marquee"] ul')
    expect(copies).toHaveLength(2)
    expect(copies[1]!.attributes('aria-hidden')).toBe('true')
    expect(copies[1]!.attributes()).toHaveProperty('inert')

    await button.trigger('click')
    expect(button.text()).toBe('Show less')
    expect(button.attributes('aria-expanded')).toBe('true')
    expect(w.find('[data-view="grid"]').exists()).toBe(true)
    expect(w.findAll('[data-view="grid"] li')).toHaveLength(2)

    await button.trigger('click')
    expect(button.attributes('aria-expanded')).toBe('false')
    expect(w.find('[data-view="marquee"]').exists()).toBe(true)
  })
})
