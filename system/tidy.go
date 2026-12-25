package main

// File automations (TIDY-1, Chris 2026-12-25: «να μπουν ως προτάσεις
// αυτοματισμού … στο ISO (κλειστά εξ ορισμού) και να τα προσαρμόζει ο
// καθένας»). Small jobs that keep the person's folders in order, all OFF
// until turned on in System › File automations:
//
//	downloads    new files in Downloads go into a folder of their kind
//	             inside Downloads (Documents, Pictures, Audio, Video,
//	             Archives, Programs, Other)
//	desktop      the same for the Desktop
//	receipts     a PDF in Downloads whose name has one of the words
//	             (invoice, receipt, τιμολόγιο, απόδειξη …) goes to
//	             Documents/<Invoices>/<YYYY-MM>
//	archive      files in Downloads' kind folders untouched for N days
//	             (90) go to Downloads/<Archive>/<year>/<kind>
//	checksum     a file with a .sha256 beside it in Downloads is checked
//	             once; the answer is in the list and the log
//	screenshots  Pictures/Screenshots/<file> → Pictures/Screenshots/<YYYY-MM>
//	renders      new audio files in a folder the person names are COPIED
//	             into Music/<Renders> (the folder orOS Drive and Studio see)
//
// Rules for every job: nothing is ever deleted or replaced (a taken name
// becomes "name (2).ext", the move uses RENAME_NOREPLACE); only plain files
// directly in the folder (or one level down for archive/checksum), never a
// link, a hidden file, a part-downloaded file or one changed in the last
// 3 minutes; at most 40 moves a run, so a synced folder's deletion brake
// (orOS Drive MaxDeletes 50) never trips; one log line a run, last 500
// lines. oros-tidy.timer (a systemd user timer, every 10 minutes) runs
// "oros-system tidy"; with every job off it reads one small file and ends.
// The settings are the signed-in user's (users.go): <data>/tidy.json.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const (
	tidyMaxMoves   = 40
	tidyRest       = 3 * time.Minute
	tidyLogLines   = 500
	tidyArchiveDef = 90
	tidyHashMax    = 8 << 30 // a checksum is read only for files up to 8 GB
)

var tidyJobs = []string{"downloads", "desktop", "receipts", "archive", "checksum", "screenshots", "renders"}

type tidyJob struct {
	On    bool     `json:"on"`
	Days  int      `json:"days,omitempty"`  // archive
	Words []string `json:"words,omitempty"` // receipts
	From  string   `json:"from,omitempty"`  // renders: a folder inside the home folder
}

type tidySettings struct {
	Ver  int                `json:"ver"`
	Lang string             `json:"lang,omitempty"`
	Jobs map[string]tidyJob `json:"jobs"`
}

var tidyDefWords = []string{"invoice", "receipt", "τιμολογιο", "αποδειξη", "παραστατικο", "rechnung"}

// Folder names in the person's language; English otherwise.
var tidyNames = map[string]map[string]string{
	"en": {"doc": "Documents", "img": "Pictures", "audio": "Audio", "video": "Video", "zip": "Archives", "app": "Programs", "other": "Other",
		"archive": "Archive", "invoices": "Invoices", "renders": "Renders"},
	"el": {"doc": "Έγγραφα", "img": "Εικόνες", "audio": "Ήχος", "video": "Βίντεο", "zip": "Συμπιεσμένα", "app": "Προγράμματα", "other": "Άλλα",
		"archive": "Αρχείο", "invoices": "Τιμολόγια", "renders": "Εξαγωγές"},
}

var tidyKinds = map[string]string{}

func init() {
	for kind, exts := range map[string]string{
		"doc":   "pdf doc docx odt rtf txt md xls xlsx ods csv ppt pptx odp epub",
		"img":   "jpg jpeg png gif webp heic heif bmp tif tiff svg avif psd raw cr2 nef dng",
		"audio": "mp3 wav flac m4a ogg opus aac aif aiff wma mid midi",
		"video": "mp4 mov mkv avi webm m4v wmv",
		"zip":   "zip rar 7z tar gz tgz bz2 xz zst iso",
		"app":   "exe msi msix apk appx appimage deb rpm flatpakref",
	} {
		for _, e := range strings.Fields(exts) {
			tidyKinds[e] = kind
		}
	}
}

func tidyLang(s tidySettings) string {
	if _, ok := tidyNames[s.Lang]; ok {
		return s.Lang
	}
	if strings.HasPrefix(os.Getenv("LANG"), "el") {
		return "el"
	}
	return "en"
}

func tidyKindOf(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if k, ok := tidyKinds[ext]; ok {
		return k
	}
	return "other"
}

// tidyFold: lower case, no Greek accents, final sigma, for the word match.
func tidyFold(s string) string {
	r := strings.NewReplacer("ά", "α", "έ", "ε", "ή", "η", "ί", "ι", "ϊ", "ι", "ΐ", "ι", "ό", "ο", "ύ", "υ", "ϋ", "υ", "ΰ", "υ", "ώ", "ω", "ς", "σ")
	return r.Replace(strings.ToLower(s))
}

// tidySkip: names a job never moves (part downloads, hidden, system files).
func tidySkip(name string) bool {
	low := strings.ToLower(name)
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "~$") || low == "desktop.ini" || low == "thumbs.db" {
		return true
	}
	for _, ext := range []string{".crdownload", ".part", ".partial", ".tmp", ".download", ".opdownload", ".lnk", ".desktop"} {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	return false
}

// tidyFree: the first name in dir not taken, "name (2).ext" and on.
func tidyFree(dir, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; i < 1000; i++ {
		n := name
		if i > 1 {
			n = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		if _, err := os.Lstat(filepath.Join(dir, n)); errors.Is(err, os.ErrNotExist) {
			return n
		}
	}
	return ""
}

// tidyMove moves src into dir under its name (or a free one), never over a
// file: RENAME_NOREPLACE fails if the name appeared in between.
func tidyMove(src, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for try := 0; try < 3; try++ {
		n := tidyFree(dir, filepath.Base(src))
		if n == "" {
			return "", errors.New("no free name")
		}
		dst := filepath.Join(dir, n)
		err := unix.Renameat2(unix.AT_FDCWD, src, unix.AT_FDCWD, dst, unix.RENAME_NOREPLACE)
		if err == nil {
			return dst, nil
		}
		if !errors.Is(err, unix.EEXIST) {
			return "", err
		}
	}
	return "", errors.New("name kept being taken")
}

// tidyCopy copies src into dir (renders), never over a file (O_EXCL), and
// keeps the time so the copy is not "new" again.
func tidyCopy(src, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return "", err
	}
	n := tidyFree(dir, filepath.Base(src))
	if n == "" {
		return "", errors.New("no free name")
	}
	dst := filepath.Join(dir, n)
	out, err := os.OpenFile(dst+".oros-part", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		_ = os.Chtimes(dst+".oros-part", st.ModTime(), st.ModTime())
		err = unix.Renameat2(unix.AT_FDCWD, dst+".oros-part", unix.AT_FDCWD, dst, unix.RENAME_NOREPLACE)
	}
	if err != nil {
		_ = os.Remove(dst + ".oros-part") // only our own unfinished copy
		return "", err
	}
	return dst, nil
}

// tidyFiles: plain, settled files directly in dir, oldest first.
func tidyFiles(dir string, now time.Time) []os.DirEntry {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []os.DirEntry
	for _, e := range ents {
		if !e.Type().IsRegular() || tidySkip(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil || now.Sub(info.ModTime()) < tidyRest {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		a, _ := out[i].Info()
		b, _ := out[j].Info()
		return a.ModTime().Before(b.ModTime())
	})
	return out
}

type tidyRun struct {
	home, data string
	s          tidySettings
	names      map[string]string
	now        time.Time
	moves      int
	done       map[string]int
	notes      []string
	state      tidyState
}

// tidyState: what the run remembers (checksum answers, renders copied).
type tidyState struct {
	Sums    map[string]string `json:"sums,omitempty"`    // "<path>|<size>|<mtime>" → ok | bad | nohash
	Renders map[string]int64  `json:"renders,omitempty"` // "<path>|<size>" → mtime copied
}

func (r *tidyRun) room() bool { return r.moves < tidyMaxMoves }

func (r *tidyRun) count(job string, n int) {
	if n > 0 {
		r.done[job] += n
	}
}

// sortByKind: the downloads / desktop jobs.
func (r *tidyRun) sortByKind(job, dir string) {
	n := 0
	for _, e := range tidyFiles(dir, r.now) {
		if !r.room() {
			break
		}
		if _, err := tidyMove(filepath.Join(dir, e.Name()), filepath.Join(dir, r.names[tidyKindOf(e.Name())])); err == nil {
			r.moves++
			n++
		} else {
			r.notes = append(r.notes, job+": "+err.Error())
		}
	}
	r.count(job, n)
}

func (r *tidyRun) receipts(job tidyJob, dl string) {
	words := job.Words
	if len(words) == 0 {
		words = tidyDefWords
	}
	n := 0
	for _, dir := range []string{dl, filepath.Join(dl, r.names["doc"])} {
		for _, e := range tidyFiles(dir, r.now) {
			if !r.room() {
				break
			}
			if strings.ToLower(filepath.Ext(e.Name())) != ".pdf" {
				continue
			}
			f := tidyFold(e.Name())
			hit := false
			for _, w := range words {
				if w = tidyFold(strings.TrimSpace(w)); w != "" && strings.Contains(f, w) {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
			info, _ := e.Info()
			to := filepath.Join(r.home, "Documents", r.names["invoices"], info.ModTime().Format("2006-01"))
			if _, err := tidyMove(filepath.Join(dir, e.Name()), to); err == nil {
				r.moves++
				n++
			}
		}
	}
	r.count("receipts", n)
}

func (r *tidyRun) archive(job tidyJob, dl string) {
	days := job.Days
	if days < 7 || days > 3650 {
		days = tidyArchiveDef
	}
	n := 0
	for _, kind := range []string{"doc", "img", "audio", "video", "zip", "app", "other"} {
		dir := filepath.Join(dl, r.names[kind])
		for _, e := range tidyFiles(dir, r.now) {
			if !r.room() {
				break
			}
			info, _ := e.Info()
			if r.now.Sub(info.ModTime()) < time.Duration(days)*24*time.Hour {
				continue
			}
			to := filepath.Join(dl, r.names["archive"], info.ModTime().Format("2006"), r.names[kind])
			if _, err := tidyMove(filepath.Join(dir, e.Name()), to); err == nil {
				r.moves++
				n++
			}
		}
	}
	r.count("archive", n)
}

// tidySumFile reads "<hex>  name" (sha256sum) or a bare hex code.
func tidySumFile(p string) string {
	b, err := os.ReadFile(p)
	if err != nil || len(b) > 4096 {
		return ""
	}
	f := strings.Fields(string(b))
	if len(f) == 0 || len(f[0]) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(f[0]); err != nil {
		return ""
	}
	return strings.ToLower(f[0])
}

func (r *tidyRun) checksum(dl string) {
	if r.state.Sums == nil {
		r.state.Sums = map[string]string{}
	}
	dirs := []string{dl}
	for _, k := range []string{"doc", "zip", "app", "other"} {
		dirs = append(dirs, filepath.Join(dl, r.names[k]))
	}
	seen := map[string]bool{}
	n := 0
	for _, dir := range dirs {
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if !strings.HasSuffix(strings.ToLower(e.Name()), ".sha256") || !e.Type().IsRegular() {
				continue
			}
			target := filepath.Join(dir, strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
			info, err := os.Lstat(target)
			if err != nil || !info.Mode().IsRegular() || info.Size() > tidyHashMax || r.now.Sub(info.ModTime()) < tidyRest {
				continue
			}
			key := fmt.Sprintf("%s|%d|%d", target, info.Size(), info.ModTime().Unix())
			seen[key] = true
			if _, ok := r.state.Sums[key]; ok {
				continue
			}
			want := tidySumFile(filepath.Join(dir, e.Name()))
			res := "nohash"
			if want != "" {
				if got, err := tidyHash(target); err == nil {
					res = "bad"
					if got == want {
						res = "ok"
					}
				} else {
					continue
				}
			}
			r.state.Sums[key] = res
			r.notes = append(r.notes, "checksum "+res+": "+filepath.Base(target))
			n++
		}
	}
	for k := range r.state.Sums { // forget files that are gone or changed
		if !seen[k] {
			delete(r.state.Sums, k)
		}
	}
	r.count("checksum", n)
}

func tidyHash(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (r *tidyRun) screenshots() {
	dir := filepath.Join(r.home, "Pictures", "Screenshots")
	n := 0
	for _, e := range tidyFiles(dir, r.now) {
		if !r.room() {
			break
		}
		info, _ := e.Info()
		if _, err := tidyMove(filepath.Join(dir, e.Name()), filepath.Join(dir, info.ModTime().Format("2006-01"))); err == nil {
			r.moves++
			n++
		}
	}
	r.count("screenshots", n)
}

// tidyInHome: a folder the person named, inside their home folder only.
func tidyInHome(home, rel string) (string, bool) {
	rel = strings.TrimSpace(strings.TrimPrefix(rel, "~/"))
	if rel == "" || filepath.IsAbs(rel) {
		return "", false
	}
	p := filepath.Clean(filepath.Join(home, rel))
	if !strings.HasPrefix(p, filepath.Clean(home)+string(os.PathSeparator)) {
		return "", false
	}
	if st, err := os.Lstat(p); err != nil || !st.IsDir() {
		return "", false
	}
	return p, true
}

func (r *tidyRun) renders(job tidyJob) {
	from, ok := tidyInHome(r.home, job.From)
	if !ok {
		r.notes = append(r.notes, "renders: no folder")
		return
	}
	to := filepath.Join(r.home, "Music", r.names["renders"])
	if from == to {
		return
	}
	if r.state.Renders == nil {
		r.state.Renders = map[string]int64{}
	}
	n := 0
	for _, e := range tidyFiles(from, r.now) {
		if !r.room() {
			break
		}
		if tidyKindOf(e.Name()) != "audio" {
			continue
		}
		info, _ := e.Info()
		key := fmt.Sprintf("%s|%d", filepath.Join(from, e.Name()), info.Size())
		if r.state.Renders[key] == info.ModTime().Unix() {
			continue
		}
		if _, err := tidyCopy(filepath.Join(from, e.Name()), to); err == nil {
			r.state.Renders[key] = info.ModTime().Unix()
			r.moves++
			n++
		}
	}
	r.count("renders", n)
}

func tidyPaths(home string) (filesHomeDir, dataDir string) {
	dir, _ := signedInUser(home)
	return filesHome(home), dir
}

func readTidy(data string) tidySettings {
	var s tidySettings
	if b, err := os.ReadFile(filepath.Join(data, "tidy.json")); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	if s.Jobs == nil {
		s.Jobs = map[string]tidyJob{}
	}
	return s
}

func writeJSONFile(p string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// tidyOnce is one run of every job that is on. It returns what it did.
func tidyOnce(home, data string, now time.Time) map[string]int {
	s := readTidy(data)
	on := false
	for _, id := range tidyJobs {
		if s.Jobs[id].On {
			on = true
		}
	}
	if !on {
		return nil
	}
	r := &tidyRun{home: home, data: data, s: s, names: tidyNames[tidyLang(s)], now: now, done: map[string]int{}}
	if b, err := os.ReadFile(filepath.Join(data, "tidy-state.json")); err == nil {
		_ = json.Unmarshal(b, &r.state)
	}
	dl := filepath.Join(home, "Downloads")
	// Order: receipts before the kind sort (else they land in Documents first),
	// renders and checksum before anything moves files out of reach.
	if s.Jobs["checksum"].On {
		r.checksum(dl)
	}
	if s.Jobs["renders"].On {
		r.renders(s.Jobs["renders"])
	}
	if s.Jobs["receipts"].On {
		r.receipts(s.Jobs["receipts"], dl)
	}
	if s.Jobs["downloads"].On {
		r.sortByKind("downloads", dl)
	}
	if s.Jobs["desktop"].On {
		r.sortByKind("desktop", filepath.Join(home, "Desktop"))
	}
	if s.Jobs["screenshots"].On {
		r.screenshots()
	}
	if s.Jobs["archive"].On {
		r.archive(s.Jobs["archive"], dl)
	}
	_ = writeJSONFile(filepath.Join(data, "tidy-state.json"), r.state)
	tidyLog(data, now, r.done, r.notes)
	return r.done
}

func tidyLog(data string, now time.Time, done map[string]int, notes []string) {
	if len(done) == 0 && len(notes) == 0 {
		return // a run with nothing to do writes nothing
	}
	keys := make([]string, 0, len(done))
	for k := range done {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := []string{}
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, done[k]))
	}
	line := now.Format("2006-01-02 15:04") + " " + strings.Join(append(parts, notes...), "; ")
	p := filepath.Join(data, "tidy.log")
	var lines []string
	if f, err := os.Open(p); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		f.Close()
	}
	lines = append(lines, line)
	if len(lines) > tidyLogLines {
		lines = lines[len(lines)-tidyLogLines:]
	}
	_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

// ---- the System panel ----

func tidyGet() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	_, data := tidyPaths(home)
	s := readTidy(data)
	var log []string
	if b, err := os.ReadFile(filepath.Join(data, "tidy.log")); err == nil {
		all := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(all) > 20 {
			all = all[len(all)-20:]
		}
		log = all
	}
	jobs := map[string]tidyJob{}
	for _, id := range tidyJobs {
		j := s.Jobs[id]
		if id == "archive" && j.Days == 0 {
			j.Days = tidyArchiveDef
		}
		if id == "receipts" && len(j.Words) == 0 {
			j.Words = tidyDefWords
		}
		jobs[id] = j
	}
	return reply{"ok": true, "jobs": jobs, "order": tidyJobs, "log": log}
}

func tidySet(raw json.RawMessage, lang string) reply {
	var in map[string]tidyJob
	if err := json.Unmarshal(raw, &in); err != nil {
		return reply{"ok": false, "error": "bad settings"}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	_, data := tidyPaths(home)
	s := readTidy(data)
	s.Ver = 1
	if lang == "el" || lang == "en" {
		s.Lang = lang
	}
	for _, id := range tidyJobs {
		j, ok := in[id]
		if !ok {
			continue
		}
		c := tidyJob{On: j.On}
		if id == "archive" {
			c.Days = j.Days
			if c.Days < 7 || c.Days > 3650 {
				c.Days = tidyArchiveDef
			}
		}
		if id == "receipts" {
			for _, w := range j.Words {
				if w = strings.TrimSpace(w); w != "" && len(w) <= 40 && len(c.Words) < 20 {
					c.Words = append(c.Words, w)
				}
			}
		}
		if id == "renders" {
			from := strings.TrimSpace(j.From)
			if from != "" {
				if _, ok := tidyInHome(home, from); !ok {
					return reply{"ok": false, "error": "no-folder"}
				}
			}
			c.From = from
			if c.On && from == "" {
				return reply{"ok": false, "error": "no-folder"}
			}
		}
		s.Jobs[id] = c
	}
	if err := os.MkdirAll(data, 0o700); err != nil {
		return fail(err, "")
	}
	if err := writeJSONFile(filepath.Join(data, "tidy.json"), s); err != nil {
		return fail(err, "")
	}
	return tidyGet()
}

// tidyMain: "oros-system tidy" (the timer) and "oros-system tidy --now".
func tidyMain() {
	home, err := os.UserHomeDir()
	if err != nil {
		os.Exit(1)
	}
	fh, data := tidyPaths(home)
	done := tidyOnce(fh, data, time.Now())
	if len(os.Args) > 2 && os.Args[2] == "--now" {
		b, _ := json.Marshal(done)
		fmt.Println(string(b))
	}
}

// tidyNow: "Run now" in the panel, same run as the timer's.
func tidyNow() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	fh, data := tidyPaths(home)
	done := tidyOnce(fh, data, time.Now())
	r := tidyGet()
	r["done"] = done
	return r
}
