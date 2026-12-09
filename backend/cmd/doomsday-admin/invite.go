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
		return inviteAdd(ctx, svc, tier, args[1:])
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
	fmt.Fprintln(w, "nama akun\tdaftar\tstatus\tdipakai")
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
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", a.Name, invite.Label(a.Tier), activeLabel(a.Active), used)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Printf("\n%d nama, %d aktif.\n", shown, active)
	return nil
}

func inviteAdd(ctx context.Context, svc *invite.Service, tier sqlc.InviteTier, names []string) error {
	rep, err := svc.Add(ctx, tier, names)
	if err != nil {
		return err
	}
	fmt.Printf("Daftar %s.\n", invite.Label(tier))
	printGroup("ditambah", rep.Added)
	printGroup("diaktifkan lagi", rep.Reactivated)
	printGroup("sudah ada", rep.Existing)
	for _, r := range rep.Rejected {
		fmt.Printf("ditolak: %q, %s\n", r.Name, r.Message)
	}
	// Tetap ditambahkan. Pendaftar yang menulis tanpa titik atau garis bawah akan ditolak sebagai ambigu.
	for _, r := range rep.Similar {
		others := make([]string, len(r.Others))
		for i, o := range r.Others {
			others[i] = fmt.Sprintf("%q", o)
		}
		fmt.Printf("peringatan: %q mirip dengan %s\n", r.Name, strings.Join(others, ", "))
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
