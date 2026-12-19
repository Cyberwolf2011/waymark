package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

func main() {
	log.SetOutput(os.Stdout)

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "--version", "-v":
			fmt.Printf("waymark-server %s\n", appVersion)
			return
		case "healthcheck":
			port := envOrDefault("PORT", "8080")
			client := &http.Client{Timeout: 3 * time.Second}
			resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
			if err != nil {
				os.Exit(1)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				os.Exit(1)
			}
			os.Exit(0)
		}
	}

	if len(os.Args) <= 1 {
		log.Printf("Waymark server v%s starting...", appVersion)
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	store, err := openStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer store.Close()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "invite":
			maxUses := 1
			if len(os.Args) > 2 {
				if n, err := strconv.Atoi(os.Args[2]); err == nil && n > 0 {
					maxUses = n
				}
			}
			inv, err := store.CreateInvite("cli", "", maxUses, false, nil)
			if err != nil {
				log.Fatalf("failed to create invite: %v", err)
			}
			fmt.Printf("Invite Code: %s (max_uses=%d)\n", inv.Code, inv.MaxUses)
			return

		case "users":
			users, err := store.ListAllUsers()
			if err != nil {
				log.Fatalf("failed to list users: %v", err)
			}
			if len(users) == 0 {
				fmt.Println("No users registered yet.")
				return
			}
			for _, u := range users {
				role := "user"
				if u.IsAdmin {
					role = "admin"
				}
				vault := "no-vault"
				if u.VaultSalt != "" {
					vault = "e2ee-vault"
				}
				fmt.Printf("%-20s  %-24s  [%-5s]  (%s)\n", u.Username, u.DisplayName, role, vault)
			}
			return

		case "backup":
			dest := filepath.Join(cfg.DataDir, "backup-"+time.Now().Format("20060102-150405")+".db")
			if len(os.Args) > 2 {
				dest = os.Args[2]
			}
			if err := store.BackupTo(dest); err != nil {
				log.Fatalf("backup failed: %v", err)
			}
			fmt.Printf("Backup written to: %s\n", dest)
			return

		case "reset-password":
			if len(os.Args) < 4 {
				log.Fatalf("usage: waymark-server reset-password <username> <new_password>")
			}
			username, newPass := os.Args[2], os.Args[3]
			if len(newPass) < 8 || len(newPass) > 128 {
				log.Fatalf("password must be 8-128 characters")
			}
			hash, err := hashPassword(newPass)
			if err != nil {
				log.Fatalf("hash failed: %v", err)
			}
			if err := store.ResetUserPassword(username, hash); err != nil {
				log.Fatalf("reset failed: %v", err)
			}
			fmt.Printf("Password updated for user %q\n", username)
			return

		default:
			log.Fatalf("unknown command %q (available: invite, users, backup, reset-password, healthcheck, version)", os.Args[1])
		}
	}

	code, created, err := store.EnsureBootstrapInvite(cfg.InitialInviteCode)
	if err != nil {
		log.Fatalf("bootstrap invite error: %v", err)
	}
	if code != "" {
		action := "Active"
		if created {
			action = "Created"
		}
		inviteFile := filepath.Join(cfg.DataDir, "START-INVITE-CODE.txt")
		_ = os.WriteFile(inviteFile, []byte(fmt.Sprintf(
			"Waymark Initial Setup\n=====================\nInitial Admin Invite Code (1 use): %s\n\nOpen the built-in Web Dashboard & Setup Wizard in your browser:\n  http://<SERVER-IP>:26841/\n  or https://<YOUR-DOMAIN>/\n\nThis file is automatically deleted once the first admin account is created.\n",
			code,
		)), 0o600)
		log.Printf("============================================================")
		log.Printf("%s INITIAL ADMIN INVITE CODE: %s", action, code)
		log.Printf("Saved to %s and available in the browser at /", inviteFile)
		log.Printf("============================================================")
	}

	userCount, _ := store.CountUsers()
	srv := newServer(cfg, store)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("Waymark server listening on :%s (data=%s, users=%d, trust_proxy=%v)",
			cfg.Port, cfg.DataDir, userCount, cfg.TrustProxy)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Printf("Shutting down Waymark server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	log.Printf("Waymark server stopped cleanly.")
}
