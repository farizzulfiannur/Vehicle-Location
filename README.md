# Mochammad Fariz Zulfiannur
# Tracking Lokasi Kendaraan (Backend Application dengan Bahasa Pemrograman Golang)
Digunakan untuk tracking kendaraan(dengan data mock), memasukkan data lokasi kendaraan ke database PostgreSQL secara realtime, membuat API GET untuk melihat JSON API kendaraan dengan tracking waktu paling akhir, mengirim ke exchange kemudian queue di RabbitMQ saat kendaraan memasuki radius <= 50 meter dengan Golang, membaca queue dengan consumer Golang 

Repository ini menggabungkan tools MQTT - Rest API dengan framework Gin - PostgreSQL - RabbitMQ

**Cara Jalankan**:
1. Clone repository dengan git clone
2. Kemudian jalankan aplikasi dockernya 
3. Kemudian jalankan docker compose up --build 
4. Tunggu sampai semua proses berhasil
5. Jika proses sudah, dapat ctrl + c dulu untuk menghentikan docker composenya
5. Lihat ui Pgadmin di http://localhost:5050/ MASUK DENGAN USER : admin@gmail.com PASS : admin
buat connection dengan hostname db, user root, password : password
6. Buat database dengan nama : vehicle_fariz (nama dapat disesuaikan tetapi harus remake codingannya juga)
6. Lihat ui RabbitMQ http://localhost:15672 dengan user : guest pass : guest
7. Setelah configurasi dari postgresql dan rabbitmq telah selesai, jalankan lagi docker compose up --build

