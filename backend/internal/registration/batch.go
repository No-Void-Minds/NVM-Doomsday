package registration

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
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

// InviteTimeError: nama sah tapi tidak ada batch yang sedang terbuka. Pesannya menyebut jamnya.
type InviteTimeError struct {
	State BatchState
	// Jam buka batch berikutnya (belum buka) atau jam tutup batch terakhir (sudah tutup). Nil kalau belum ada
	// batch berjadwal.
	At *time.Time
}

func (e *InviteTimeError) Error() string { return e.Message() }

func (e *InviteTimeError) Message() string {
	switch {
	case e.State == BatchClosed && e.At == nil:
		return "Batas konfirmasi sudah lewat. Hubungi admin NVM."
	case e.State == BatchClosed:
		return "Batas konfirmasi sudah lewat (" + timezone.Long(*e.At) + "). Hubungi admin NVM."
	case e.At == nil:
		return "Konfirmasi belum dibuka. Hubungi admin NVM untuk jadwalnya."
	}
	return "Konfirmasi dibuka lagi " + timezone.Long(*e.At) + "."
}

// checkSchedules dipakai CheckAccount dan Register: semua nama boleh mendaftar selama ada batch yang terbuka,
// batch mana pun. closesAt: batch terbuka yang tutup paling akhir, untuk baris "Konfirmasi sebelum ...".
// batchID: batch terbuka yang tutup paling awal, dicatat di registrasi untuk statistik.
func checkSchedules(all []Schedule, now time.Time) (batchID uuid.UUID, closesAt time.Time, err error) {
	st := ComputeInviteStatus(true, nil, all, now)
	switch st.State {
	case InviteNotOpen:
		return uuid.Nil, time.Time{}, &InviteTimeError{State: BatchNotOpen, At: st.OpensAt}
	case InviteExpired:
		// Belum ada batch berjadwal sama sekali: belum dibuka, bukan sudah lewat.
		if st.ClosesAt == nil {
			return uuid.Nil, time.Time{}, &InviteTimeError{State: BatchNotOpen}
		}
		return uuid.Nil, time.Time{}, &InviteTimeError{State: BatchClosed, At: st.ClosesAt}
	}
	var first *Schedule
	for i := range all {
		b := &all[i]
		if BatchStatus(b.OpensAt, b.ClosesAt, now) == BatchOpen && (first == nil || b.ClosesAt.Before(*first.ClosesAt)) {
			first = b
		}
	}
	return first.ID, *st.ClosesAt, nil
}

// schedules membaca semua jadwal batch, di dalam transaksi pendaftaran kalau q dari transaksi itu.
func schedules(ctx context.Context, q *sqlc.Queries) ([]Schedule, error) {
	rows, err := q.ListBatchSchedules(ctx)
	if err != nil {
		return nil, fmt.Errorf("ambil jadwal batch: %w", err)
	}
	all := make([]Schedule, len(rows))
	for i, r := range rows {
		all[i] = Schedule{ID: r.ID, OpensAt: r.OpensAt, ClosesAt: r.ClosesAt}
	}
	return all, nil
}
