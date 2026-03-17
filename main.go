package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/djherbis/times"
)

// Config memorizza tutti i parametri passati dall'utente
type Config struct {
	Dir           string
	Numbered      bool
	ShowParent    bool
	MaxDepth      int
	ShowSize      bool
	SizeUnit      string
	ShowDate      bool
	ShowCount     bool
	MakeLinks     bool
	IncludeHidden bool
	TargetExts    []string
	Exclude       []string
	MinSize       int64
	MaxSize       int64
	SortOrder     string
}

// Row rappresenta una riga della nostra tabella
type Row struct {
	Name       string
	AbsPath    string
	Parent     string
	Size       int64
	Count      int
	IsDir      bool
	ModTime    time.Time
	CreateTime time.Time
	HasBirth   bool
}

func main() {
	cfg := parseArgs()
	reader := bufio.NewReader(os.Stdin)

	if cfg.Dir == "" {
		fmt.Print("Inserisci la directory da analizzare: ")
		dir, _ := reader.ReadString('\n')
		cfg.Dir = strings.TrimSpace(dir)
	}
	cfg.Dir = filepath.Clean(cfg.Dir)

	fmt.Println("dove salvare il file? (directory di default: Desktop)")
	savePath, _ := reader.ReadString('\n')
	savePath = strings.TrimSpace(savePath)

	if savePath == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			savePath = filepath.Join(home, "Desktop")
		} else {
			savePath = "."
		}
	}

	rows := scanDirectory(cfg)
	sortRows(rows, cfg)
	generateMarkdown(cfg, rows, savePath)

	fmt.Println("Done")
}

func printHelp() {
	helpText := `DTOTAB - Directory To Table (v1.0) - Torino - Marzo 2026
Genera report in formato Markdown esplorando il tuo file system.

USO COMPLETO:
  dtotab [directory_da_analizzare] [modificatori]

MODIFICATORI DI COLONNA (Cosa mostrare):
  -N          Aggiunge una colonna con la numerazione delle righe.
  -P[n]       Mostra la cartella genitore. Esplora le sottocartelle fino alla profondità 'n' (es. -P2). Se usato da solo (-P) esplora solo il primo livello.
  -S[unità]   Mostra la dimensione dei file. Unità supportate: b, k, m, g (es. -Sk per Kilobytes). Default: MB.
  -D          Mostra due colonne con Data di Creazione e Data di Ultima Modifica.
  --Count     Se la riga è una cartella, mostra quanti elementi (file/sottocartelle) contiene.
  --Link      Formatta il nome del file come un link Markdown cliccabile (Percorso Assoluto).

FILTRI E RICERCA (Cosa includere/escludere):
  -T[ext]     Include solo i file con le estensioni specificate, separate da virgola (es. -Tjpg,md,txt).
  -E[nome]    esclude file, cartelle o estensioni specifiche (es. -E.DS_Store,node_modules).
  -Min[val]   Mostra solo i file più grandi del valore indicato (es. -Min500M, -Min2G).
  -Max[val]   Mostra solo i file più piccoli del valore indicato (es. -Max10M).
  --Hidden    Forza l'inclusione di file e cartelle nascoste (che iniziano con il punto).

ORDINAMENTO (Come mostrare i risultati):
  -Oa         Ordina alfabeticamente (ormai default ma ho paura di rompere tutto togliendolo).
  -Os         Ordina per dimensione, dal più grande al più piccolo.
  -ODm        Ordina per data di modifica, dal più recente al più vecchio.
  -ODc        Ordina per data di creazione, dal più recente al più vecchio.

COMANDI UTILI:
  -Help       Sei qui.
  -Ciao       Mostra la versione del programma e il link alla repository.`

	fmt.Println(helpText)
}

func parseArgs() Config {
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(arg, "-help") {
			printHelp()
			os.Exit(0)
		}
		if strings.EqualFold(arg, "-ciao") {
			fmt.Println("dtotab versione 1.0 - Digita 'dtotab -Help' per la documentazione interna")
			fmt.Println("oppure leggi il manuale completo qui: 👉 https://github.com/2gintonic/dtotab/blob/main/README.md")
			os.Exit(0)
		}
	}

	cfg := Config{
		MaxDepth:  0,
		SizeUnit:  "MB",
		SortOrder: "a",
	}

	args := os.Args[1:]
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			cfg.Dir = arg
			continue
		}

		if strings.EqualFold(arg, "--Count") {
			cfg.ShowCount = true
			continue
		}
		if strings.EqualFold(arg, "--Link") {
			cfg.MakeLinks = true
			continue
		}
		if strings.EqualFold(arg, "--Hidden") {
			cfg.IncludeHidden = true
			continue
		}

		if strings.HasPrefix(strings.ToUpper(arg), "-MIN") {
			cfg.MinSize = parseBytes(arg[4:])
			continue
		}
		if strings.HasPrefix(strings.ToUpper(arg), "-MAX") {
			cfg.MaxSize = parseBytes(arg[4:])
			continue
		}

		flag := arg[1:]
		if strings.HasPrefix(flag, "O") {
			cfg.SortOrder = flag[1:]
		} else if strings.HasPrefix(flag, "D") {
			cfg.ShowDate = true
		} else if strings.HasPrefix(flag, "T") {
			parts := strings.Split(flag[1:], ",")
			for _, p := range parts {
				ext := strings.TrimSpace(p)
				if ext != "" {
					if !strings.HasPrefix(ext, ".") {
						ext = "." + ext
					}
					cfg.TargetExts = append(cfg.TargetExts, strings.ToLower(ext))
				}
			}
		} else if strings.HasPrefix(flag, "E") {
			parts := strings.Split(flag[1:], ",")
			for _, p := range parts {
				if p != "" {
					cfg.Exclude = append(cfg.Exclude, strings.ToLower(strings.TrimSpace(p)))
				}
			}
		} else if strings.HasPrefix(flag, "P") {
			cfg.ShowParent = true
			cfg.MaxDepth = 1
			if len(flag) > 1 {
				if val, err := strconv.Atoi(flag[1:]); err == nil {
					cfg.MaxDepth = val
				}
			}
		} else if strings.HasPrefix(flag, "S") {
			cfg.ShowSize = true
			cfg.SizeUnit = "MB"
			if len(flag) > 1 {
				cfg.SizeUnit = strings.ToUpper(flag[1:])
			}
		} else if flag == "N" {
			cfg.Numbered = true
		}
	}
	return cfg
}

func parseBytes(s string) int64 {
	s = strings.ToUpper(strings.TrimSpace(s))
	multiplier := int64(1)
	if strings.HasSuffix(s, "G") || strings.HasSuffix(s, "GB") {
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimRight(s, "GB")
	} else if strings.HasSuffix(s, "M") || strings.HasSuffix(s, "MB") {
		multiplier = 1024 * 1024
		s = strings.TrimRight(s, "MB")
	} else if strings.HasSuffix(s, "K") || strings.HasSuffix(s, "KB") {
		multiplier = 1024
		s = strings.TrimRight(s, "KB")
	} else {
		s = strings.TrimRight(s, "B")
	}

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int64(val * float64(multiplier))
}

func isExcluded(name string, exts []string) bool {
	lowerName := strings.ToLower(name)
	lowerExt := strings.ToLower(filepath.Ext(name))
	for _, e := range exts {
		if lowerName == e || lowerExt == e {
			return true
		}
	}
	return false
}

func scanDirectory(cfg Config) []Row {
	var rows []Row

	filepath.WalkDir(cfg.Dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == cfg.Dir {
			return nil
		}

		if !cfg.IncludeHidden && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if len(cfg.Exclude) > 0 && isExcluded(d.Name(), cfg.Exclude) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// [NUOVO] Calcola il percorso assoluto per poterlo cliccare ovunque
		absPath, _ := filepath.Abs(path)

		relPath, err := filepath.Rel(cfg.Dir, path)
		if err != nil {
			return nil
		}
		parts := strings.Split(relPath, string(os.PathSeparator))
		depth := len(parts) - 1

		if depth > cfg.MaxDepth {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if len(cfg.TargetExts) > 0 {
			if d.IsDir() {
				return nil
			}
			fileExt := strings.ToLower(filepath.Ext(d.Name()))
			match := false
			for _, targetExt := range cfg.TargetExts {
				if fileExt == targetExt {
					match = true
					break
				}
			}
			if !match {
				return nil
			}
		}

		row := Row{
			Name:    d.Name(),
			AbsPath: filepath.ToSlash(absPath), // Converte eventuali \ di Windows in /
			IsDir:   d.IsDir(),
		}

		if cfg.ShowParent {
			if depth == 0 {
				row.Parent = string(os.PathSeparator)
			} else {
				row.Parent = parts[len(parts)-2]
			}
		}

		if cfg.ShowSize || cfg.MinSize > 0 || cfg.MaxSize > 0 || cfg.ShowCount || cfg.SortOrder == "s" {
			if d.IsDir() {
				row.Size, row.Count = getDirStats(path, cfg.IncludeHidden)
			} else {
				info, err := d.Info()
				if err == nil {
					row.Size = info.Size()
				}
			}
		}

		if cfg.MinSize > 0 && row.Size < cfg.MinSize {
			return nil
		}
		if cfg.MaxSize > 0 && row.Size > cfg.MaxSize {
			return nil
		}

		if cfg.ShowDate || cfg.SortOrder == "Dm" || cfg.SortOrder == "Dc" {
			info, err := d.Info()
			if err == nil {
				row.ModTime = info.ModTime()
			}
			t, err := times.Stat(path)
			if err == nil && t.HasBirthTime() {
				row.CreateTime = t.BirthTime()
				row.HasBirth = true
			}
		}

		rows = append(rows, row)
		return nil
	})

	return rows
}

func getDirStats(path string, includeHidden bool) (int64, int) {
	var size int64
	var count int
	filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !includeHidden && strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		info, err := d.Info()
		if err == nil {
			size += info.Size()
			count++
		}
		return nil
	})
	return size, count
}

func sortRows(rows []Row, cfg Config) {
	sort.Slice(rows, func(i, j int) bool {
		switch cfg.SortOrder {
		case "s":
			return rows[i].Size > rows[j].Size
		case "Dm":
			return rows[i].ModTime.After(rows[j].ModTime)
		case "Dc":
			return rows[i].CreateTime.After(rows[j].CreateTime)
		case "a":
			fallthrough
		default:
			return strings.ToLower(rows[i].Name) < strings.ToLower(rows[j].Name)
		}
	})
}

func formatSize(sizeBytes int64, unit string) string {
	s := float64(sizeBytes)
	switch unit {
	case "B":
		return fmt.Sprintf("%.0f B", s)
	case "K", "KB":
		return fmt.Sprintf("%.2f KB", s/1024.0)
	case "M", "MB":
		return fmt.Sprintf("%.2f MB", s/(1024.0*1024.0))
	case "G", "GB":
		return fmt.Sprintf("%.2f GB", s/(1024.0*1024.0*1024.0))
	default:
		return fmt.Sprintf("%.2f MB", s/(1024.0*1024.0))
	}
}

func formatDate(t time.Time, hasTime bool) string {
	if !hasTime {
		return "N/A"
	}
	return t.Format("2006-01-02 15:04")
}

func generateMarkdown(cfg Config, rows []Row, savePath string) {
	dirName := filepath.Base(cfg.Dir)
	if dirName == "." || dirName == string(os.PathSeparator) {
		dirName = "root"
	}
	fileName := fmt.Sprintf("%s_dtotab.md", dirName)
	fullPath := filepath.Join(savePath, fileName)

	file, err := os.Create(fullPath)
	if err != nil {
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	var headers []string
	if cfg.Numbered {
		headers = append(headers, "#")
	}
	headers = append(headers, "Nome")
	if cfg.ShowParent {
		headers = append(headers, "Parent")
	}
	if cfg.ShowSize {
		headers = append(headers, "Size")
	}
	if cfg.ShowCount {
		headers = append(headers, "Items")
	}
	if cfg.ShowDate {
		headers = append(headers, "Creazione", "Ultima Modifica")
	}

	writer.WriteString("| " + strings.Join(headers, " | ") + " |\n")

	var separators []string
	for range headers {
		separators = append(separators, "---")
	}
	writer.WriteString("| " + strings.Join(separators, " | ") + " |\n")

	for i, row := range rows {
		var rowData []string
		if cfg.Numbered {
			rowData = append(rowData, strconv.Itoa(i+1))
		}

		nameCell := row.Name

		// [NUOVO] Formattazione corretta del link assoluto
		if cfg.MakeLinks {
			// Costruisce l'URL "file:///"
			u := &url.URL{
				Scheme: "file",
				Path:   row.AbsPath,
			}
			linkString := u.String()

			// url.URL a volte crea "file://" invece di "file:///" per i percorsi locali, forziamolo.
			if strings.HasPrefix(linkString, "file://") && !strings.HasPrefix(linkString, "file:///") {
				linkString = strings.Replace(linkString, "file://", "file:///", 1)
			}

			nameCell = fmt.Sprintf("[%s](%s)", row.Name, linkString)
		}

		if row.IsDir {
			nameCell = "**" + nameCell + "/**"
		}
		rowData = append(rowData, nameCell)

		if cfg.ShowParent {
			rowData = append(rowData, row.Parent)
		}

		if cfg.ShowSize {
			rowData = append(rowData, formatSize(row.Size, cfg.SizeUnit))
		}

		if cfg.ShowCount {
			if row.IsDir {
				rowData = append(rowData, strconv.Itoa(row.Count))
			} else {
				rowData = append(rowData, "-")
			}
		}

		if cfg.ShowDate {
			rowData = append(rowData, formatDate(row.CreateTime, row.HasBirth))
			rowData = append(rowData, formatDate(row.ModTime, true))
		}

		writer.WriteString("| " + strings.Join(rowData, " | ") + " |\n")
	}

	writer.Flush()
}
