export interface Product {
  slug: string
  name: string
  variant: string
  image: string
  // Opsional: sisi belakang kaos. Tidak ada berarti kartu hanya menampilkan sisi depan.
  image_back?: string
  // Link toko sendiri tidak dikirim backend. Browser selalu lewat /go/{slug}.
  has_link: boolean
  // Toko tujuan link, untuk nama aksesibel kartu. Kosong kalau belum ada link.
  platform?: 'shopee' | 'tiktok' | ''
}

export interface RundownItem {
  time: string
  title: string
  // Baris yang disorot hijau. Backend menjamin paling banyak satu.
  highlight?: boolean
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
