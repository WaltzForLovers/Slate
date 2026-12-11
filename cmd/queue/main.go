package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/WaltzForLovers/Slate/internal/apperr"
	"github.com/WaltzForLovers/Slate/internal/auth"
	"github.com/WaltzForLovers/Slate/internal/catalog"
	"github.com/WaltzForLovers/Slate/internal/httpapi"
	"github.com/WaltzForLovers/Slate/internal/queue"
	"github.com/WaltzForLovers/Slate/internal/storage"
	"github.com/WaltzForLovers/Slate/web"
)

func main() {
	log.SetFlags(0)
	addr := os.Getenv("SLATE_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	dbPath := os.Getenv("SLATE_DB")
	if dbPath == "" {
		exe, err := os.Executable()
		if err != nil {
			fmt.Fprintln(os.Stderr, apperr.Internal(err).Message)
			log.Printf("%v", err)
			os.Exit(1)
		}
		dbPath = filepath.Join(filepath.Dir(exe), "queue.db")
	}

	db, err := storage.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, apperr.From(err).Message)
		log.Printf("%v", err)
		os.Exit(1)
	}
	defer db.Close()

	catalogURL := os.Getenv("SLATE_CATALOG")
	if catalogURL == "" {
		catalogURL = "https://api.tvmaze.com"
	}
	handler := httpapi.New(
		auth.New(db),
		catalog.New(db, catalog.NewHTTPClient(catalogURL)).WithFilms(
			catalog.NewWikidata("https://www.wikidata.org", "https://en.wikipedia.org"),
		),
		queue.New(db),
		os.Stderr,
		web.Files,
	)
	ln, err := httpapi.Listen(addr)
	if err != nil {
		exit(err)
	}
	fmt.Printf("Slate работает: http://%s\n", addr)
	fmt.Println("Чтобы остановить, закройте это окно.")
	if err := httpapi.Serve(ln, handler); err != nil {
		exit(err)
	}
}

func exit(err error) {
	fmt.Fprintln(os.Stderr, apperr.From(err).Message)
	if apperr.From(err).Code == apperr.CodeInternal {
		log.Printf("%v", apperr.Cause(err))
	}
	os.Exit(1)
}
