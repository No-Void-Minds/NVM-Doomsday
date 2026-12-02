export interface Product {
  slug: string
  category: 'limited' | 'retail'
  label: string
  name: string
  variant: string
  image: string
  // Link Shopee sendiri tidak dikirim backend. Browser selalu lewat /go/{slug}.
  has_link: boolean
}

export interface RundownItem {
  time: string
  title: string
}

export interface Catalog {
  products: Product[]
  rundown: RundownItem[]
}

export async function fetchCatalog(): Promise<Catalog> {
  const res = await fetch('/api/catalog', { headers: { Accept: 'application/json' } })
  if (!res.ok) {
    throw new Error(`katalog ${res.status}`)
  }
  return (await res.json()) as Catalog
}
