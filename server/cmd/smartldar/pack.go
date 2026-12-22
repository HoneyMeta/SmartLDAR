package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// packCmd manages standard packs:
//
//	smartldar pack list               the loaded packs (built-in and SMARTLDAR_DATA/packs)
//	smartldar pack verify DIR         check a pack folder: it loads, and whether it is signed
//	smartldar pack sign KEYFILE DIR   write DIR/pack.yaml.sig
//	smartldar pack keygen KEYFILE     create a signing key; prints the public key for TrustedKeys
func packCmd(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: smartldar pack list | verify DIR | sign KEYFILE DIR | keygen KEYFILE")
	}
	switch args[0] {
	case "list":
		lib, err := params.Load()
		if err != nil {
			return err
		}
		dir := os.Getenv("SMARTLDAR_DATA")
		if dir == "" {
			dir = "data"
		}
		_, problems := lib.LoadDir(filepath.Join(dir, "packs"))
		for _, p := range lib.Packs() {
			src := "built-in"
			if !p.Builtin {
				src = p.Source
				if p.Signed {
					src += " (signed)"
				}
			}
			fmt.Printf("%-12s %-8s %-6s v%-10s %s  [%s]\n", p.Key, p.Kind, p.Region, p.Version, p.Name, src)
			for _, s := range p.Standards {
				fmt.Printf("    %-22s %-9s %s %s\n", s.Key, s.Status, s.Code, s.Title)
			}
		}
		for _, e := range problems {
			fmt.Println("not loaded:", e)
		}
		return nil
	case "verify":
		if len(args) != 2 {
			return errors.New("usage: smartldar pack verify DIR")
		}
		lib, err := params.Load()
		if err != nil {
			return err
		}
		f := filepath.Join(args[1], "pack.yaml")
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		p, err := params.ParsePack(b)
		if err != nil {
			return err
		}
		if _, ok := lib.Pack(p.Key); ok {
			return fmt.Errorf("pack %s is already built in", p.Key)
		}
		if err := lib.AddPack(p); err != nil {
			return err
		}
		signed := false
		if sig, err := os.ReadFile(f + ".sig"); err == nil {
			signed = params.VerifyPack(b, sig)
		}
		fmt.Printf("ok: %s %s, %d standards, %d pending, signed=%v\n", p.Key, p.Name, len(p.Standards), len(p.Pending), signed)
		return nil
	case "sign":
		if len(args) != 3 {
			return errors.New("usage: smartldar pack sign KEYFILE DIR")
		}
		k, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(k)))
		if err != nil {
			return errors.New("key file: not base64")
		}
		f := filepath.Join(args[2], "pack.yaml")
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := params.ParsePack(b); err != nil {
			return err
		}
		sig, err := params.SignPack(seed, b)
		if err != nil {
			return err
		}
		if err := os.WriteFile(f+".sig", sig, 0o644); err != nil {
			return err
		}
		fmt.Println("signed", f)
		return nil
	case "keygen":
		if len(args) != 2 {
			return errors.New("usage: smartldar pack keygen KEYFILE")
		}
		if _, err := os.Stat(args[1]); err == nil {
			return fmt.Errorf("%s exists", args[1])
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		if err := os.WriteFile(args[1], []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0o600); err != nil {
			return err
		}
		fmt.Println("public key (add to params.TrustedKeys):", base64.StdEncoding.EncodeToString(pub))
		return nil
	}
	return fmt.Errorf("unknown pack command %q", args[0])
}
