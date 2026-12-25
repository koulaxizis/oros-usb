package main

// Spell-check dictionaries for the browser (orOS LANG-DL Λ5, Chris
// 2026-12-24: "οι ορθογράφοι του Chromium παίρνουν τα ίδια λεξικά").
// orOS's Settings › Language & search › Languages for your texts keeps
// the languages a person added in the page's localStorage ("oros-langs");
// the System extension reads that list and sends "dicts.set" with the
// codes whose spell checking was chosen. Chromium reads only its own
// .bdic format, so the catalogue (koulaxizis/oros-models
// languages/index.json, "spell.chromium") lists Chromium's own dictionary
// for each language, copied unchanged into oros-models and gzipped. Here:
//
//   - dicts.set downloads what is missing into ~/oros/data/dicts (only
//     from oros-models, only a path the catalogue names, kept only when
//     the size and SHA-256 match and the unpacked file is a BDic), under
//     every name a Chromium release may look for, and deletes the files
//     of a language taken off the list. Nothing downloaded is run.
//   - "oros-system dicts --profile DIR" (the user, from /etc/chromium.d/
//     zz-oros before each browser start, no network) copies them into the
//     profile's Dictionaries folder and adds their languages to Chromium's
//     own spell-check list (Default/Preferences spellcheck.dictionaries),
//     taking off the languages it added before and that are gone now. The
//     person can still untick one in the browser's settings; the policy's
//     Greek stays on. A change reaches the browser at its next start.

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	dictsMirror  = "https://koulaxizis.github.io/oros-models/"
	dictsHTTP    = &http.Client{Timeout: 10 * time.Minute}
	dictsCodeRe  = regexp.MustCompile(`^[a-z]{2,3}$`)
	dictsPathRe  = regexp.MustCompile(`^spell/[a-z]{2,3}/chromium/[A-Za-z0-9_-]+\.bdic\.gz$`)
	dictsNameRe  = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z]{2})?(-oxendict)?-\d{1,2}-\d{1,2}\.bdic$`)
	dictsTagRe   = regexp.MustCompile(`^[a-z]{2,3}(-[A-Z]{2})?$`)
	dictsMaxFile = int64(64 << 20)
)

func dictsDir(home string) string  { return filepath.Join(home, "oros", "data", "dicts") }
func dictsFile(home string) string { return filepath.Join(home, "oros", "data", "dicts.json") }

// dictsState is ~/oros/data/dicts.json: per language code its Chromium
// tag and the file names it holds in dictsDir; Gone are the tags and
// names of languages taken off, for the next profile pass to remove.
type dictsState struct {
	Langs map[string]dictsLang `json:"langs"`
	Gone  []dictsLang          `json:"gone,omitempty"`
}

type dictsLang struct {
	Tag   string   `json:"tag"`
	Names []string `json:"names"`
}

func readDictsState(home string) dictsState {
	s := dictsState{Langs: map[string]dictsLang{}}
	b, err := os.ReadFile(dictsFile(home))
	if err != nil || json.Unmarshal(b, &s) != nil || s.Langs == nil {
		return dictsState{Langs: map[string]dictsLang{}}
	}
	for c, l := range s.Langs {
		if !dictsCodeRe.MatchString(c) || !dictsLangOK(l) {
			delete(s.Langs, c)
		}
	}
	gone := s.Gone[:0]
	for _, l := range s.Gone {
		if dictsLangOK(l) {
			gone = append(gone, l)
		}
	}
	s.Gone = gone
	return s
}

func dictsLangOK(l dictsLang) bool {
	if !dictsTagRe.MatchString(l.Tag) {
		return false
	}
	for _, n := range l.Names {
		if !dictsNameRe.MatchString(n) {
			return false
		}
	}
	return true
}

func writeDictsState(home string, s dictsState) error {
	b, _ := json.Marshal(s)
	if err := os.MkdirAll(filepath.Dir(dictsFile(home)), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(dictsFile(home)+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(dictsFile(home)+".tmp", dictsFile(home))
}

// dictsTag is the language Chromium's spell-check list names: the code
// (its kSupportedSpellCheckerLanguages), Brazilian for Portuguese as the
// dictionary is.
func dictsTag(code, region string) string {
	if code == "pt" {
		return "pt-BR"
	}
	return code
}

// The catalogue's Chromium dictionary of one language.
type dictsEntry struct {
	Lang  string `json:"lang"`
	Files []struct {
		P     string   `json:"p"`
		Size  int64    `json:"size"`
		Sha   string   `json:"sha"`
		Names []string `json:"names"`
	} `json:"files"`
}

func dictsCatalog() (map[string]dictsEntry, error) {
	r, err := dictsHTTP.Get(dictsMirror + "languages/index.json")
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("catalogue: %s", r.Status)
	}
	var c struct {
		Languages []struct {
			Code  string `json:"code"`
			Parts struct {
				Spell *struct {
					Chromium *dictsEntry `json:"chromium"`
				} `json:"spell"`
			} `json:"parts"`
		} `json:"languages"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&c); err != nil {
		return nil, err
	}
	out := map[string]dictsEntry{}
	for _, l := range c.Languages {
		if !dictsCodeRe.MatchString(l.Code) || l.Parts.Spell == nil || l.Parts.Spell.Chromium == nil {
			continue
		}
		e := *l.Parts.Spell.Chromium
		ok := len(e.Files) > 0 && len(e.Files) <= 4
		for _, f := range e.Files {
			if !dictsPathRe.MatchString(f.P) || !strings.HasPrefix(f.P, "spell/"+l.Code+"/") || f.Size <= 0 || f.Size > dictsMaxFile ||
				len(f.Sha) != 64 || len(f.Names) == 0 || len(f.Names) > 3 {
				ok = false
			}
			for _, n := range f.Names {
				if !dictsNameRe.MatchString(n) {
					ok = false
				}
			}
		}
		if ok {
			out[l.Code] = e
		}
	}
	return out, nil
}

// dictsGet downloads one file and returns the unpacked dictionary, or an
// error: never a file whose size or SHA-256 differs, or that is no BDic.
func dictsGet(p string, size int64, sha string) ([]byte, error) {
	r, err := dictsHTTP.Get(dictsMirror + p)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", p, r.Status)
	}
	gz, err := io.ReadAll(io.LimitReader(r.Body, size+1))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(gz)
	if int64(len(gz)) != size || hex.EncodeToString(sum[:]) != sha {
		return nil, fmt.Errorf("%s: not the file the catalogue names", p)
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(zr, dictsMaxFile+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > dictsMaxFile || !bytes.HasPrefix(b, []byte("BDic")) {
		return nil, fmt.Errorf("%s: not a Chromium dictionary", p)
	}
	return b, nil
}

// dictsSet makes ~/oros/data/dicts hold the dictionaries of exactly these
// languages (the ones the catalogue has one for). The network is used
// only when something is missing.
func dictsSet(home string, codes []string) reply {
	want := map[string]bool{}
	for _, c := range codes {
		if dictsCodeRe.MatchString(c) && len(want) < 40 {
			want[c] = true
		}
	}
	s := readDictsState(home)
	dir := dictsDir(home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fail(err, "")
	}
	changed := false
	for c, l := range s.Langs {
		if want[c] {
			continue
		}
		for _, n := range l.Names {
			os.Remove(filepath.Join(dir, n))
		}
		s.Gone = append(dictsNotGone(s.Gone, l), l)
		delete(s.Langs, c)
		changed = true
	}
	var missing []string
	for c := range want {
		if l, ok := s.Langs[c]; ok && dictsHave(dir, l.Names) {
			continue
		}
		missing = append(missing, c)
	}
	sort.Strings(missing)
	var failed []string
	if len(missing) > 0 {
		cat, err := dictsCatalog()
		if err != nil {
			logf("dicts: %v", err)
			failed = missing
		} else {
			for _, c := range missing {
				e, ok := cat[c]
				if !ok {
					continue // no Chromium dictionary for this language (Arabic, Finnish …)
				}
				l, err := dictsFetch(dir, c, e)
				if err != nil {
					logf("dicts %s: %v", c, err)
					failed = append(failed, c)
					continue
				}
				s.Langs[c] = l
				s.Gone = dictsNotGone(s.Gone, l)
				changed = true
			}
		}
	}
	if changed {
		if err := writeDictsState(home, s); err != nil {
			return fail(err, "")
		}
	}
	have := []string{}
	for c := range s.Langs {
		have = append(have, c)
	}
	sort.Strings(have)
	res := reply{"ok": len(failed) == 0, "have": have}
	if len(failed) > 0 {
		res["failed"] = failed
		res["error"] = "download"
	}
	return res
}

func dictsHave(dir string, names []string) bool {
	if len(names) == 0 {
		return false
	}
	for _, n := range names {
		if fi, err := os.Stat(filepath.Join(dir, n)); err != nil || !fi.Mode().IsRegular() {
			return false
		}
	}
	return true
}

// dictsNotGone: a language added again is no longer to be removed.
func dictsNotGone(gone []dictsLang, l dictsLang) []dictsLang {
	out := gone[:0]
	for _, g := range gone {
		if g.Tag != l.Tag {
			out = append(out, g)
		}
	}
	return out
}

func dictsFetch(dir, code string, e dictsEntry) (dictsLang, error) {
	l := dictsLang{Tag: dictsTag(code, e.Lang)}
	for _, f := range e.Files {
		b, err := dictsGet(f.P, f.Size, f.Sha)
		if err != nil {
			return l, err
		}
		for _, n := range f.Names {
			tmp := filepath.Join(dir, "."+n+".tmp")
			if err := os.WriteFile(tmp, b, 0o644); err != nil {
				os.Remove(tmp)
				return l, err
			}
			if err := os.Rename(tmp, filepath.Join(dir, n)); err != nil {
				os.Remove(tmp)
				return l, err
			}
			l.Names = append(l.Names, n)
		}
	}
	return l, nil
}

// dictsProfile is "oros-system dicts --profile DIR": the dictionaries
// into DIR/Dictionaries and their languages into Chromium's list, before
// the browser starts on that profile. No network; a profile it cannot
// read is left alone.
func dictsProfile(home, udd string) error {
	s := readDictsState(home)
	if len(s.Langs) == 0 && len(s.Gone) == 0 {
		return nil
	}
	dd := filepath.Join(udd, "Dictionaries")
	if err := os.MkdirAll(dd, 0o700); err != nil {
		return err
	}
	keep := map[string]bool{}
	var add []string
	for _, l := range s.Langs {
		for _, n := range l.Names {
			keep[n] = true
			src := filepath.Join(dictsDir(home), n)
			if dictsSame(src, filepath.Join(dd, n)) {
				continue
			}
			if b, err := os.ReadFile(src); err == nil && bytes.HasPrefix(b, []byte("BDic")) {
				tmp := filepath.Join(dd, "."+n+".tmp")
				if os.WriteFile(tmp, b, 0o644) == nil {
					os.Rename(tmp, filepath.Join(dd, n))
				}
				os.Remove(tmp)
			}
		}
		add = append(add, l.Tag)
	}
	var drop []string
	for _, g := range s.Gone {
		for _, n := range g.Names {
			if !keep[n] {
				os.Remove(filepath.Join(dd, n))
			}
		}
		drop = append(drop, g.Tag)
	}
	// s.Langs is a map: the same order every time (the test saw both).
	sort.Strings(add)
	sort.Strings(drop)
	if err := dictsPrefs(filepath.Join(udd, "Default", "Preferences"), add, drop); err != nil {
		return err
	}
	return nil
}

func dictsSame(a, b string) bool {
	fa, err1 := os.Stat(a)
	fb, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && fb.Mode().IsRegular() && fa.Size() == fb.Size()
}

// dictsPrefs adds and takes languages off Chromium's spell-check list in
// a profile's Preferences, keeping every other setting as it is.
func dictsPrefs(file string, add, drop []string) error {
	prefs := map[string]any{}
	if b, err := os.ReadFile(file); err == nil {
		if json.Unmarshal(b, &prefs) != nil {
			return errors.New("Preferences: not JSON, left alone")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	sc, _ := prefs["spellcheck"].(map[string]any)
	if sc == nil {
		sc = map[string]any{}
	}
	var list []string
	if l, ok := sc["dictionaries"].([]any); ok {
		for _, v := range l {
			if s, ok := v.(string); ok {
				list = append(list, s)
			}
		}
	}
	out := []string{}
	seen := map[string]bool{}
	gone := map[string]bool{}
	for _, d := range drop {
		gone[d] = true
	}
	for _, d := range add {
		delete(gone, d)
	}
	for _, d := range list {
		if !gone[d] && !seen[d] {
			out = append(out, d)
			seen[d] = true
		}
	}
	for _, d := range add {
		if !seen[d] {
			out = append(out, d)
			seen[d] = true
		}
	}
	if len(out) == len(list) {
		same := true
		for i := range out {
			if out[i] != list[i] {
				same = false
			}
		}
		if same {
			return nil
		}
	}
	anyList := make([]any, len(out))
	for i, d := range out {
		anyList[i] = d
	}
	sc["dictionaries"] = anyList
	prefs["spellcheck"] = sc
	b, err := json.Marshal(prefs)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(file+".oros-tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(file+".oros-tmp", file)
}

func dictsMain(args []string) int {
	if len(args) != 2 || args[0] != "--profile" || args[1] == "" {
		fmt.Fprintln(os.Stderr, "usage: oros-system dicts --profile DIR")
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return 1
	}
	if err := dictsProfile(home, args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "dicts:", err)
		return 1
	}
	return 0
}
