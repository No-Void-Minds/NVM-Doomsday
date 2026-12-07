import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ProductCard from '@/components/ProductCard.vue'
import RetailReleases from '@/components/RetailReleases.vue'
import RundownPanel from '@/components/RundownPanel.vue'
import type { Product } from '@/lib/catalog'

const product = (over: Partial<Product> = {}): Product => ({
  slug: 'doom',
  category: 'retail',
  label: '',
  name: 'Doom',
  variant: 'Charcoal - OVZ',
  image: '/products/retail-doom.webp',
  has_link: true,
  ...over,
})

describe('ProductCard', () => {
  it('dengan link: anchor ke /go/{slug} di tab baru, nama menyebut Shopee', () => {
    const a = mount(ProductCard, { props: { product: product() } }).get('a')
    expect(a.attributes('href')).toBe('/go/doom')
    expect(a.attributes('target')).toBe('_blank')
    expect(a.attributes('rel')).toBe('noopener')
    expect(a.text()).toBe('DoomCharcoal - OVZdi Shopee')
    expect(a.find('svg').exists()).toBe(true)
    expect(a.text()).not.toContain('Coming soon')
  })

  it('link TikTok Shop: nama menyebut TikTok Shop', () => {
    const a = mount(ProductCard, {
      props: { product: product({ label: 'LIMITED', platform: 'tiktok' }) },
    }).get('a')
    expect(a.text()).toBe('LIMITEDDoomCharcoal - OVZdi TikTok Shop')
  })

  it('tanpa link: bukan link dan menampilkan Coming soon', () => {
    const w = mount(ProductCard, {
      props: { product: product({ has_link: false, label: 'LIMITED', category: 'limited' }) },
    })
    expect(w.find('a').exists()).toBe(false)
    expect(w.text()).toContain('LIMITED')
    expect(w.text()).toContain('Coming soon')
  })
})

describe('RundownPanel', () => {
  it('kosong: SOON', () => {
    const w = mount(RundownPanel, { props: { items: [] } })
    expect(w.text()).toContain('SOON')
    expect(w.find('ol').exists()).toBe(false)
  })

  it('terisi: jam, judul, dan keterangan opsional berurutan', () => {
    const w = mount(RundownPanel, {
      props: {
        items: [
          { time: '18.30', title: 'Open gate', description: 'Gate opens.' },
          { time: '19.00', title: 'Screening' },
        ],
      },
    })
    const rows = w.findAll('li').map((li) => li.text())
    expect(rows).toEqual(['18.30Open gateGate opens.', '19.00Screening'])
    expect(w.text()).not.toContain('SOON')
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
