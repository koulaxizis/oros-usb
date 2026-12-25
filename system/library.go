package main

// LIB-1 (Chris 2026-12-25: «Τις βιβλιοθήκες μετέφερέ τες όλες εκτός και
// ρύθμισέ το να γίνεται έτσι εξ ορισμού, να συγχρονίζουν μόνο τα αρχεία
// του χρήστη»): downloaded libraries and offline content (Kiwix ZIM
// encyclopedias, packs, maps, models) live outside the folders orOS Drive
// mirrors (Desktop, Documents, Downloads, Pictures, Music, Videos), in
// ~/.local/share/oros-library/<kind>, so Drive sends only the person's own
// files. The local AI's models (~/.local/share/oros-ai), the tools
// (oros-tools) and Flathub's programs were outside already. Nothing that is
// already somewhere is moved or deleted.

import (
	"os"
	"path/filepath"
)

// libraryRel is the library folder under the home folder.
const libraryRel = ".local/share/oros-library"

// libraryKinds are its first folders.
var libraryKinds = []string{"kiwix", "maps", "packs"}

func libraryDir(home string) string { return filepath.Join(home, libraryRel) }

// libraryEnsure makes the folders (session start), so Kiwix Desktop's
// access to them (programFixes) has something to open.
func libraryEnsure(home string) {
	for _, k := range libraryKinds {
		if err := os.MkdirAll(filepath.Join(libraryDir(home), k), 0o755); err != nil {
			logf("library: %v", err)
			return
		}
	}
}
