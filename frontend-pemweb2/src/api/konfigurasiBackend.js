const daftarBackend = {
  fiber: {
    nama: 'Fiber',
    baseURL: import.meta.env.VITE_API_FIBER,
    kolomKataSandi: 'kata_sandi',
    parameterHalaman: 'halaman',
    bacaMeta: (meta) => ({
      halaman: meta.halaman,
      totalHalaman: meta.total_halaman,
      total: meta.total,
    }),
  },
  laravel: {
    nama: 'Laravel',
    baseURL: import.meta.env.VITE_API_LARAVEL,
    kolomKataSandi: 'password',
    parameterHalaman: 'page',
    bacaMeta: (meta) => ({
      halaman: meta.current_page,
      totalHalaman: meta.last_page,
      total: meta.total,
    }),
  },
}

const namaBackend = import.meta.env.VITE_BACKEND === 'laravel' ? 'laravel' : 'fiber'

export const backend = daftarBackend[namaBackend]

export function normalisasiGalat(galat) {
  if (!galat.response) {
    return { pesan: 'Tidak dapat menghubungi server', galatField: {} }
  }

  const isi = galat.response.data || {}
  const galatField = {}

  if (Array.isArray(isi.galat)) {
    isi.galat.forEach((item) => {
      galatField[item.field] = item.pesan
    })
  }

  if (isi.errors && typeof isi.errors === 'object') {
    Object.keys(isi.errors).forEach((kunci) => {
      const nilai = isi.errors[kunci]

      galatField[kunci] = Array.isArray(nilai) ? nilai[0] : nilai
    })
  }

  return {
    pesan: isi.pesan || isi.message || 'Terjadi kesalahan',
    galatField: galatField,
  }
}