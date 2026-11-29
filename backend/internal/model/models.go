package model

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Nama      string    `json:"nama" gorm:"size:100;not null"`
	Email     string    `json:"email" gorm:"size:100;uniqueIndex;not null"`
	Password  string    `json:"-" gorm:"size:255;not null"`
	Role      string    `json:"role" gorm:"size:20;not null;default:mahasiswa"`
	NIM       string    `json:"nim,omitempty" gorm:"size:30;column:nim"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Dosen struct {
	ID       uint      `json:"id" gorm:"primaryKey"`
	UserID   *uint     `json:"user_id,omitempty"`
	User     *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	NIP      string    `json:"nip" gorm:"size:30;uniqueIndex;not null;column:nip"`
	Nama     string    `json:"nama" gorm:"size:100;not null"`
	Jurusan  string    `json:"jurusan" gorm:"size:100"`
	Ruangan  string    `json:"ruangan" gorm:"size:50"`
	Minat    string    `json:"minat" gorm:"size:255"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Slot struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	DosenID   uint      `json:"dosen_id"`
	Dosen     Dosen     `json:"dosen" gorm:"foreignKey:DosenID"`
	Tanggal   string    `json:"tanggal" gorm:"size:10;not null"` // YYYY-MM-DD
	JamMulai  string    `json:"jam_mulai" gorm:"size:5;not null"` // HH:MM
	JamSelesai string   `json:"jam_selesai" gorm:"size:5;not null"`
	Kuota     int       `json:"kuota" gorm:"not null"`
	Tersisa   int       `json:"tersisa" gorm:"not null"`
	Lokasi    string    `json:"lokasi" gorm:"size:100"`
	Status    string    `json:"status" gorm:"size:20;default:buka"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Booking struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	SlotID       uint      `json:"slot_id"`
	Slot         Slot      `json:"slot" gorm:"foreignKey:SlotID"`
	MahasiswaID  uint      `json:"mahasiswa_id"`
	Mahasiswa    User      `json:"mahasiswa" gorm:"foreignKey:MahasiswaID"`
	Topik        string    `json:"topik" gorm:"size:150;not null"`
	Deskripsi    string    `json:"deskripsi" gorm:"type:text"`
	Status       string    `json:"status" gorm:"size:20;default:menunggu"`
	CatatanDosen string    `json:"catatan_dosen" gorm:"type:text"`
	NoAntrean    int       `json:"no_antrean"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Request DTOs dengan validasi
type RegisterRequest struct {
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	NIM      string `json:"nim" validate:"omitempty,max=30"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=1"`
}

type DosenRequest struct {
	NIP      string `json:"nip" validate:"required,min=3,max=30"`
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	Jurusan  string `json:"jurusan" validate:"omitempty,max=100"`
	Ruangan  string `json:"ruangan" validate:"omitempty,max=50"`
	Minat    string `json:"minat" validate:"omitempty,max=255"`
	UserID   *uint  `json:"user_id" validate:"omitempty"`
	Email    string `json:"email" validate:"omitempty,email,max=100"`
	Password string `json:"password" validate:"omitempty,min=8,max=72"`
}

type SlotRequest struct {
	DosenID    uint   `json:"dosen_id" validate:"omitempty"`
	Tanggal    string `json:"tanggal" validate:"required"`
	JamMulai   string `json:"jam_mulai" validate:"required"`
	JamSelesai string `json:"jam_selesai" validate:"required"`
	Kuota      int    `json:"kuota" validate:"required,min=1,max=50"`
	Lokasi     string `json:"lokasi" validate:"omitempty,max=100"`
	Status     string `json:"status" validate:"omitempty,oneof=buka tutup"`
}

type SlotUpdateRequest struct {
	DosenID    *uint   `json:"dosen_id" validate:"omitempty"`
	Tanggal    string  `json:"tanggal" validate:"omitempty"`
	JamMulai   string  `json:"jam_mulai" validate:"omitempty"`
	JamSelesai string  `json:"jam_selesai" validate:"omitempty"`
	Kuota      *int    `json:"kuota" validate:"omitempty,min=1,max=50"`
	Lokasi     *string `json:"lokasi" validate:"omitempty,max=100"`
	Status     string  `json:"status" validate:"omitempty,oneof=buka tutup"`
}

type BookingRequest struct {
	SlotID    uint   `json:"slot_id" validate:"required"`
	Topik     string `json:"topik" validate:"required,min=5,max=150"`
	Deskripsi string `json:"deskripsi" validate:"omitempty,max=2000"`
}

type BookingUpdateRequest struct {
	Topik     string `json:"topik" validate:"required,min=5,max=150"`
	Deskripsi string `json:"deskripsi" validate:"omitempty,max=2000"`
}

type CatatanRequest struct {
	CatatanDosen string `json:"catatan_dosen" validate:"required,min=3"`
}

type StatusRequest struct {
	Status string `json:"status" validate:"required,oneof=menunggu disetujui ditolak selesai dibatalkan"`
}
