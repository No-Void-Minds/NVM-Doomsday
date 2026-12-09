import { expect, test } from './fixtures'
import { loginAdmin, openAdminTab, openInvite } from './helpers'

test('admin mengubah judul baris rundown, halaman undangan menampilkan judul baru', async ({
  page,
}) => {
  await loginAdmin(page)
  await openAdminTab(page, 'Acara')
  const editor = page.getByRole('region', { name: 'Rundown' })
  const title = editor.getByLabel('Judul baris 2')
  await expect(title).toHaveValue('Enjoy the Fashion Showcase')
  await title.fill('Fashion Showcase by NVM')
  await editor.getByRole('button', { name: 'Simpan rundown' }).click()
  await expect(editor.getByText('Rundown tersimpan.')).toBeVisible()

  await openInvite(page)
  const rundown = page.getByRole('region', { name: 'Rundown' })
  await expect(rundown.getByRole('listitem').nth(1)).toHaveText(
    /^16\.00 WIB\s*Fashion Showcase by NVM$/,
  )
})
