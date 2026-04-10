# Project Overview

Project ini merupakan REST API sederhana yang dibangun menggunakan bahasa Go dan framework Fiber untuk mengelola data task

---

# Bug yang Ditemukan

1. **POST /tasks menghasilkan ID = 0**
   - Task yang dibuat tidak memiliki ID yang unik karena tidak ada mekanisme auto increment

2. **GET /tasks/:id mengembalikan status 200 untuk data yang tidak ada**
   - API tetap mengembalikan status sukses meskipun task tidak ditemukan

3. **DELETE /tasks/:id selalu mengembalikan sukses**
   - API tetap mengembalikan pesan "deleted" meskipun ID tidak ditemukan

4. **Tidak ada validasi input**
   - User dapat membuat task dengan title kosong

---

# Perbaikan yang Dilakukan

1. **Menambahkan Auto Increment ID**
   - Menambahkan variabel `nextID` untuk menghasilkan ID unik
   - Memperbaiki fungsi `AddTask` agar ID otomatis terisi

2. **Memperbaiki Response GET by ID**
   - Mengubah response menjadi `404 Not Found` jika task tidak ditemukan

3. **Memperbaiki Logika DELETE**
   - Mengubah fungsi `DeleteTask` agar mengembalikan nilai boolean
   - Handler akan mengecek apakah data berhasil dihapus atau tidak

4. **Menambahkan Validasi Input**
   - Menambahkan pengecekan agar title tidak kosong
   - Menambahkan response error jika input tidak valid

---

# Improvement yang Ditambahkan

### Input Validation

- Menambahkan validasi tambahan dimana:
  - Title tidak boleh kosong
  - Title minimal terdiri dari 3 karakter

Hal ini bertujuan untuk meningkatkan kualitas data yang masuk ke sistem

---

# Cara Menjalankan Project

```bash
go mod tidy
go run main.go
```
