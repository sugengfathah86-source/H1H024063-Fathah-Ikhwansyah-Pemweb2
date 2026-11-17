import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { simpanMahasiswa } from '../api/layananMahasiswa'
import { ambilDaftarProgramStudi } from '../api/layananProgramStudi'
import { normalisasiGalat } from '../api/konfigurasiBackend'

const nilaiAwal = {
  program_studi_id: '',
  nim: '',
  nama: '',
  email: '',
  angkatan: '',
  ipk: '',
}

function PesanField({ pesan }) {
  if (!pesan) {
    return null
  }

  return <small style={{ color: 'crimson', display: 'block' }}>{pesan}</small>
}

export default function TambahMahasiswa() {
  const [form, setForm] = useState(nilaiAwal)
  const [daftarProdi, setDaftarProdi] = useState([])
  const [galatField, setGalatField] = useState({})
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMenyimpan, setSedangMenyimpan] = useState(false)

  const navigasi = useNavigate()

  useEffect(() => {
    let dibatalkan = false

    async function muatProdi() {
      try {
        const hasil = await ambilDaftarProgramStudi()

        if (dibatalkan === false) {
          setDaftarProdi(hasil)
        }
      } catch (galat) {
        if (dibatalkan === false) {
          setPesanGalat('Gagal memuat daftar program studi')
        }
      }
    }

    muatProdi()

    return () => {
      dibatalkan = true
    }
  }, [])

  function ubahField(nama, nilai) {
    setForm((lama) => ({ ...lama, [nama]: nilai }))
  }

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()

    setPesanGalat('')
    setGalatField({})
    setSedangMenyimpan(true)

    const data = {
      program_studi_id: Number(form.program_studi_id),
      nim: form.nim,
      nama: form.nama,
      email: form.email,
      angkatan: Number(form.angkatan),
      ipk: form.ipk === '' ? 0 : Number(form.ipk),
    }

    try {
      await simpanMahasiswa(data)

      navigasi('/mahasiswa')
    } catch (galat) {
      const hasil = normalisasiGalat(galat)

      setPesanGalat(hasil.pesan)
      setGalatField(hasil.galatField)
    } finally {
      setSedangMenyimpan(false)
    }
  }

  return (
    <div style={{ maxWidth: 480, margin: '40px auto' }}>
      <h1>Tambah Mahasiswa</h1>

      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}

      <form onSubmit={tanganiKirim} noValidate>
        <div style={{ marginBottom: 12 }}>
          <label htmlFor="program-studi">Program Studi</label>
          <select
            id="program-studi"
            value={form.program_studi_id}
            onChange={(peristiwa) => ubahField('program_studi_id', peristiwa.target.value)}
          >
            <option value="">Pilih program studi</option>
            {daftarProdi.map((prodi) => (
              <option key={prodi.id} value={prodi.id}>
                {prodi.nama}
              </option>
            ))}
          </select>
          <PesanField pesan={galatField.program_studi_id} />
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="nim">NIM</label>
          <input
            id="nim"
            value={form.nim}
            onChange={(peristiwa) => ubahField('nim', peristiwa.target.value)}
          />
          <PesanField pesan={galatField.nim} />
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="nama">Nama</label>
          <input
            id="nama"
            value={form.nama}
            onChange={(peristiwa) => ubahField('nama', peristiwa.target.value)}
          />
          <PesanField pesan={galatField.nama} />
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            value={form.email}
            onChange={(peristiwa) => ubahField('email', peristiwa.target.value)}
          />
          <PesanField pesan={galatField.email} />
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="angkatan">Angkatan</label>
          <input
            id="angkatan"
            type="number"
            value={form.angkatan}
            onChange={(peristiwa) => ubahField('angkatan', peristiwa.target.value)}
          />
          <PesanField pesan={galatField.angkatan} />
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="ipk">IPK</label>
          <input
            id="ipk"
            type="number"
            step="0.01"
            value={form.ipk}
            onChange={(peristiwa) => ubahField('ipk', peristiwa.target.value)}
          />
          <PesanField pesan={galatField.ipk} />
        </div>

        <button type="submit" disabled={sedangMenyimpan}>
          {sedangMenyimpan ? 'Menyimpan' : 'Simpan'}
        </button>

        <Link to="/mahasiswa" style={{ marginLeft: 12 }}>
          Batal
        </Link>
      </form>
    </div>
  )
}