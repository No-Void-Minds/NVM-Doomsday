package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Alamat situs publik untuk link batch. CLI tidak punya request, dan origin ini belum ada di konfigurasi.
const letterOrigin = "https://letter.novoidminds.com"

var stateLabel = map[registration.BatchState]string{
	registration.BatchNotOpen: "belum buka",
	registration.BatchOpen:    "terbuka",
	registration.BatchClosed:  "ditutup",
}

func batchCmd(ctx context.Context, svc *invite.Service, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "list":
		return batchList(ctx, svc)
	case len(args) == 2 && args[0] == "add":
		b, err := svc.CreateBatch(ctx, invite.BatchInput{Name: args[1]})
		if err != nil {
			return err
		}
		fmt.Printf("Batch %s dibuat, belum ada jadwal. Isi dengan: doomsday-admin batch set %q opens_at \"YYYY-MM-DD HH:MM\"\n", b.Name, b.Name)
		return nil
	case len(args) == 4 && args[0] == "set":
		return batchSet(ctx, svc, args[1], args[2], args[3])
	}
	return errUsage
}

func batchList(ctx context.Context, svc *invite.Service) error {
	batches, err := svc.ListBatches(ctx)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "batch\tbuka\ttutup\tstatus\tnama aktif\tregistrasi aktif\tlink")
	for _, b := range batches {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%d\t%s/?b=%s\n", b.Name, showTime(b.OpensAt), showTime(b.ClosesAt),
			stateLabel[b.State], b.ActiveNames, b.ActiveRegistrations, letterOrigin, b.LinkCode)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Println("\nJam tutup berlaku sampai akhir menitnya: 23:59 berarti sampai 23:59:59 WIB.")
	return nil
}

// Satu field per perintah, sama seperti event set. "-" mengosongkan jadwal, dan batch tanpa jadwal belum buka.
func batchSet(ctx context.Context, svc *invite.Service, name, field, value string) error {
	cur, err := svc.BatchByName(ctx, name)
	if err != nil {
		return err
	}
	in := invite.BatchInput{Name: cur.Name, OpensAt: cur.OpensAt, ClosesAt: cur.ClosesAt}
	var t *time.Time
	switch field {
	case "name":
		in.Name = value
	case "opens_at", "closes_at":
		if t, err = optionalTime(value); err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
		if field == "opens_at" {
			in.OpensAt = t
		} else {
			in.ClosesAt = t
		}
	default:
		return errors.New("field batch hanya name, opens_at, atau closes_at")
	}
	b, err := svc.UpdateBatch(ctx, cur.ID, in)
	if err != nil {
		return err
	}
	fmt.Printf("Batch %s: buka %s, tutup %s.\n", b.Name, showTime(b.OpensAt), showTime(b.ClosesAt))
	return nil
}
