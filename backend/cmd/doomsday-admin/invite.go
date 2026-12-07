package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
)

// splitFlag mengambil --<name> dari mana saja di argumen, karena paket flag berhenti di argumen pertama yang
// bukan flag, padahal nama akun biasanya ditulis sebelum flag.
func splitFlag(args []string, name string) (rest []string, value string, err error) {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--"+name || a == "-"+name:
			if i+1 >= len(args) {
				return nil, "", errUsage
			}
			value = args[i+1]
			i++
		case strings.HasPrefix(a, "--"+name+"="):
			value = strings.TrimPrefix(a, "--"+name+"=")
		default:
			rest = append(rest, a)
		}
	}
	return rest, value, nil
}

// inviteCmd menangani "invite ..." dan juga "vip ..." (alias lama), yang memanggilnya dengan tier vip.
func inviteCmd(ctx context.Context, svc *invite.Service, args []string, forced sqlc.InviteTier) error {
	args, rawTier, err := splitFlag(args, "tier")
	if err != nil {
		return errUsage
	}
	args, batchName, err := splitFlag(args, "batch")
	if err != nil || len(args) == 0 {
		return errUsage
	}
	var tier sqlc.InviteTier
	switch {
	case forced != "" && rawTier != "":
		return errors.New("perintah vip selalu memakai daftar VIP, tanpa --tier. Pakai: doomsday-admin invite")
	case forced != "":
		tier = forced
	case rawTier != "":
		t, ok := invite.ParseTier(rawTier)
		if !ok {
			return fmt.Errorf("--tier harus regular atau vip, didapat %q", rawTier)
		}
		tier = t
	}

	switch args[0] {
	case "list":
		if len(args) != 1 {
			return errUsage
		}
		return inviteList(ctx, svc, tier)
	case "add":
		if len(args) < 2 {
			return errUsage
		}
		if tier == "" {
			return errors.New("sebutkan daftarnya: --tier regular atau --tier vip")
		}
		if batchName == "" {
			return errors.New(`sebutkan batch-nya: --batch "Batch 1". Lihat daftarnya dengan: doomsday-admin batch list`)
		}
		batch, err := svc.BatchByName(ctx, batchName)
		if err != nil {
			return err
		}
		return inviteAdd(ctx, svc, tier, batch, args[1:])
	case "on", "off":
		if len(args) != 2 {
			return errUsage
		}
		id, err := svc.ByName(ctx, args[1])
		if err != nil {
			return err
		}
		acc, err := svc.SetActive(ctx, id, args[0] == "on")
		if err != nil {
			return err
		}
		fmt.Printf("%s (%s) sekarang %s.\n", acc.Name, invite.Label(acc.Tier), activeLabel(acc.Active))
		if !acc.Active {
			fmt.Println("Kalau nama ini sudah dipakai registrasi, registrasinya tetap berlaku. Cek dengan: doomsday-admin invite list")
		}
		return nil
	case "move":
		if len(args) != 2 || tier == "" || forced != "" {
			return errUsage
		}
		id, err := svc.ByName(ctx, args[1])
		if err != nil {
			return err
		}
		acc, err := svc.Move(ctx, id, tier)
		if err != nil {
			return err
		}
		fmt.Printf("%s sekarang di daftar %s.\n", acc.Name, invite.Label(acc.Tier))
		return nil
	case "move-batch":
		if len(args) != 3 || forced != "" {
			return errUsage
		}
		id, err := svc.ByName(ctx, args[1])
		if err != nil {
			return err
		}
		batch, err := svc.BatchByName(ctx, args[2])
		if err != nil {
			return err
		}
		acc, err := svc.MoveBatch(ctx, id, batch.ID)
		if err != nil {
			return err
		}
		fmt.Printf("%s sekarang di batch %s.\n", acc.Name, batch.Name)
		return nil
	default:
		return errUsage
	}
}

// Tier kosong berarti semua daftar.
func inviteList(ctx context.Context, svc *invite.Service, tier sqlc.InviteTier) error {
	accounts, err := svc.List(ctx)
	if err != nil {
		return err
	}
	shown, active := 0, 0
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "nama akun\tdaftar\tbatch\tstatus\tdipakai")
	for _, a := range accounts {
		if tier != "" && a.Tier != tier {
			continue
		}
		shown++
		if a.Active {
			active++
		}
		used := a.RegistrationCode
		if used == "" {
			used = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", a.Name, invite.Label(a.Tier), a.BatchName, activeLabel(a.Active), used)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Printf("\n%d nama, %d aktif.\n", shown, active)
	return nil
}

func inviteAdd(ctx context.Context, svc *invite.Service, tier sqlc.InviteTier, batch sqlc.InviteBatch, names []string) error {
	rep, err := svc.Add(ctx, tier, batch.ID, names)
	if err != nil {
		return err
	}
	fmt.Printf("Daftar %s, batch %s.\n", invite.Label(tier), batch.Name)
	printGroup("ditambah", rep.Added)
	printGroup("diaktifkan lagi", rep.Reactivated)
	printGroup("sudah ada", rep.Existing)
	for _, r := range rep.Rejected {
		fmt.Printf("ditolak: %q, %s\n", r.Name, r.Message)
	}
	return nil
}

func printGroup(label string, names []string) {
	if len(names) > 0 {
		fmt.Printf("%s: %s\n", label, strings.Join(names, ", "))
	}
}

func activeLabel(active bool) string {
	if active {
		return "aktif"
	}
	return "nonaktif"
}
