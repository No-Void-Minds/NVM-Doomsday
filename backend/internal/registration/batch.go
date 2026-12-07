package registration

import (
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/timezone"
)

type BatchState string

const (
	BatchNotOpen BatchState = "not_open"
	BatchOpen    BatchState = "open"
	BatchClosed  BatchState = "closed"
)

// BatchStatus: jadwal kosong dianggap belum buka. closes_at berarti tutup di akhir menit itu, jadi batch
// masih terbuka sampai detik terakhir menit tersebut (23:59 berarti sampai 23:59:59).
func BatchStatus(opensAt, closesAt *time.Time, now time.Time) BatchState {
	switch {
	case opensAt == nil || closesAt == nil || now.Before(*opensAt):
		return BatchNotOpen
	case !now.Before(closesAt.Add(time.Minute)):
		return BatchClosed
	}
	return BatchOpen
}

// InviteTimeError: nama sah tapi batch-nya belum buka atau sudah tutup. Pesannya menyebut jamnya.
type InviteTimeError struct {
	State BatchState
	// Jam buka (belum buka) atau jam tutup (sudah tutup). Nil kalau jadwal belum diisi admin.
	At *time.Time
}

func (e *InviteTimeError) Error() string { return e.Message() }

func (e *InviteTimeError) Message() string {
	switch {
	case e.State == BatchClosed:
		return "Batas konfirmasi undangan ini sudah lewat (" + timezone.Long(*e.At) + "). Hubungi admin NVM."
	case e.At == nil:
		return "Undangan kamu belum dibuka. Hubungi admin NVM untuk jadwalnya."
	}
	return "Undangan kamu dibuka " + timezone.Long(*e.At) + "."
}

// checkBatch dipakai CheckAccount dan Register, supaya keduanya membaca jadwal dengan aturan yang sama.
func checkBatch(opensAt, closesAt *time.Time, now time.Time) error {
	switch BatchStatus(opensAt, closesAt, now) {
	case BatchNotOpen:
		return &InviteTimeError{State: BatchNotOpen, At: opensAt}
	case BatchClosed:
		return &InviteTimeError{State: BatchClosed, At: closesAt}
	}
	return nil
}
