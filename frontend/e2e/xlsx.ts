import { inflateRawSync } from 'node:zlib'

// Teks semua file XML di dalam XLSX (arsip ZIP), cukup untuk memeriksa judul kolom dan isi sel di test.
// Dibaca lewat central directory, karena ukuran di header lokal bisa nol saat penulis memakai data descriptor.
export function xlsxText(zip: Buffer): string {
  const eocd = zip.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]))
  if (eocd < 0) {
    throw new Error('bukan arsip ZIP')
  }
  const entries = zip.readUInt16LE(eocd + 10)
  let p = zip.readUInt32LE(eocd + 16)
  const texts: string[] = []
  for (let i = 0; i < entries; i++) {
    const method = zip.readUInt16LE(p + 10)
    const compressed = zip.readUInt32LE(p + 20)
    const nameLength = zip.readUInt16LE(p + 28)
    const extraLength = zip.readUInt16LE(p + 30)
    const commentLength = zip.readUInt16LE(p + 32)
    const local = zip.readUInt32LE(p + 42)
    const name = zip.subarray(p + 46, p + 46 + nameLength).toString()
    if (name.endsWith('.xml')) {
      const start = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28)
      const data = zip.subarray(start, start + compressed)
      texts.push((method === 8 ? inflateRawSync(data) : data).toString('utf8'))
    }
    p += 46 + nameLength + extraLength + commentLength
  }
  return texts.join('\n')
}
