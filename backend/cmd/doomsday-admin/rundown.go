package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

func rundownList(ctx context.Context, q *sqlc.Queries) error {
	rows, err := q.ListRundownItems(ctx)
	if err != nil {
		return fmt.Errorf("ambil rundown: %w", err)
	}
	if len(rows) == 0 {
		fmt.Println("Rundown kosong, bagian Rundown tidak tampil di halaman undangan.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "urutan\twaktu\tjudul\thighlight")
	for _, r := range rows {
		mark := ""
		if r.Highlight {
			mark = "ya"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", r.SortOrder, r.TimeLabel, r.Title, mark)
	}
	return w.Flush()
}
