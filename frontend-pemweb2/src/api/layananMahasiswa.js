import klien from './klien'
import { backend } from './konfigurasiBackend'

export async function ambilDaftarMahasiswa(parameter) {
  const params = {
    cari: parameter.cari,
    per_halaman: parameter.perHalaman,
  }

  params[backend.parameterHalaman] = parameter.halaman

  const respons = await klien.get('/mahasiswa', { params: params })
  const isi = respons.data

  return {
    data: isi.data || [],
    meta: isi.meta ? backend.bacaMeta(isi.meta) : null,
  }
}

export async function ambilDetailMahasiswa(id) {
  const respons = await klien.get(`/mahasiswa/${id}`)

  return respons.data
}

export async function simpanMahasiswa(data) {
  const respons = await klien.post('/mahasiswa', data)

  return respons.data
}

export async function hapusMahasiswa(id) {
  const respons = await klien.delete(`/mahasiswa/${id}`)

  return respons.data
}