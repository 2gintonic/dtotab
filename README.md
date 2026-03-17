# dtotab (Directory To Table)

**dtotab** è uno strumento a riga di comando che legge il contenudo della directory indicata dall'utente e ne riporta il contenuto in una tabella in formato Markdown. 

## Installazione Globale (Consigliata)

### Metodo 1: Tramite Go
Se hai Go installato sul tuo sistema, l'installazione richiede un solo comando. Go scaricherà, compilerà e posizionerà automaticamente l'eseguibile nel tuo PATH:

```bash
go install github.com/2gintonic/dtotab@latest
```
### ! Nota per utenti macOS/Linux !
Per utilizzare il tuo tool dtotab dal terminale, devi assicurarti che la directory sopra sia inclusa nella variabile d'ambiente PATH del tuo sistema.

Per aggiungere la directory al PATH, esegui il seguente comando e riavvia il terminale:

```bash
echo 'export PATH=$PATH:$HOME/go/bin' >> ~/.zshrc
source ~/.zshrc

---

### Metodo 2: macOS e Linux
Scarica il file binario corretto per il tuo sistema dalla sezione **Releases** di GitHub. 

macOS (Intel): `dtotab-darwin-amd64`
macOS (Apple Silicon M1/M2/M3): `dtotab-darwin-arm64`
Linux (64-bit): `dtotab-linux-amd64`
Linux (ARM64, es. Raspberry Pi): `dtotab-linux-arm64`
Windows (64-bit): `dtotab-windows-amd64.exe`

Poi, apri il terminale nella cartella in cui hai scaricato il file ed esegui questi comandi:

1. Rendi il file eseguibile (sostituisci il nome del file con quello scaricato, es. `dtotab-darwin-arm64`):
```bash
chmod +x dtotab-darwin-arm64
```

2. Sposta il file nella cartella di sistema dei binari e rinominalo in `dtotab`:
```bash
sudo mv dtotab-darwin-arm64 /usr/local/bin/dtotab
```

3. **(Solo per utenti macOS)** Rimuovi il blocco di sicurezza di Apple (Gatekeeper) per i file scaricati da internet:
```bash
sudo xattr -d com.apple.quarantine /usr/local/bin/dtotab
```

Ora puoi digitare `dtotab` da qualsiasi directory nel tuo terminale.

---

### Metodo 3: Windows
Scarica il file `dtotab-windows-amd64.exe` dalla sezione **Releases**.

1. Crea una cartella dedicata ai tuoi tool da riga di comando (es. `C:\ToolCLI\`) e sposta il file scaricato al suo interno, rinominandolo semplicemente in `dtotab.exe`.
2. Apri il menu Start, cerca **"Variabili d'ambiente"** e clicca su "Modifica le variabili di ambiente di sistema".
3. Clicca sul pulsante **"Variabili d'ambiente..."** in basso a destra.
4. Nella finestra inferiore (Variabili di sistema), cerca la variabile chiamata **`Path`**, selezionala e clicca su **Modifica**.
5. Clicca su **Nuovo** e incolla il percorso della cartella che hai creato (es. `C:\ToolCLI\`).
6. Premi OK su tutte le finestre per salvare.

Ora puoi aprire il Prompt dei Comandi o PowerShell da qualsiasi cartella e digitare `dtotab`.

---

### Troubleshooting

- Errore: "comando non trovato" (command not found): Questo significa che la cartella dove èinstallato dtotab non è nel PATH del tuo sistema. Verifica di aver seguito correttamente i passaggi per aggiungere la cartella al PATH (Metodo 2) o, se hai usato go install, assicurati che ~/go/bin (o %USERPROFILE%\ \bin su Windows) sia nel tuo PATH.
- Errore su macOS: "non può essere aperto perché proviene da uno sviluppatore non identificato": Se hai saltato il passaggio xattr, il sistema blocca l'esecuzione. Apri le Impostazioni di Sistema > Privacy e Sicurezza e dovresti vedere un messaggio relativo a dtotab con un pulsante "Apri lo stesso". In alternativa, esegui il comando xattr fornito nelle istruzioni.

## Utilizzo

Sintassi di base:

```bash
dtotab [directory_da_analizzare] [modificatori...]
```

*(Se non specifichi la directory, il programma te la chiederà in modo interattivo, così come ti chiederà dove salvare il file generato).*

### Guida
* `-Help` : Mostra l'elenco completo dei modificatori disponibili.

### Modificatori di Colonna
Decidi quali informazioni mostrare nella tabella:
* `-N` : Aggiunge una colonna con la numerazione delle righe.
* `-P[n]` : Mostra la cartella genitore. Esplora fino alla profondità `n` (es. `-P2`). Usato da solo (`-P`) esplora solo il primo livello.
* `-S[unità]` : Mostra la dimensione dei file. Supporta `b`, `k`, `m`, `g` (es. `-Sk` per Kilobytes). Default: MB.
* `-D` : Mostra Data di Creazione e Data di Ultima Modifica.
* `--Count` : Se la riga è una cartella, mostra quanti elementi contiene.
* `--Link` : Formatta il nome del file come un link Markdown cliccabile (usa percorsi assoluti, perfetto per Obsidian).

### Filtri e Ricerca
* `-T[ext]` : Include SOLO i file con le estensioni specificate (es. `-Tjpg,md,txt`).
* `-E[nome]` : ESCLUDE file, cartelle o estensioni (es. `-E.DS_Store,node_modules`).
* `-Min[val]` / `-Max[val]` : Filtra i file per dimensione (es. `-Min500M`, `-Max2G`).
* `--Hidden` : Forza l'inclusione di file e cartelle nascoste.

### Ordinamento
* `-Oa` : Ordina alfabeticamente (Default).
* `-Os` : Ordina per dimensione (dal più grande al più piccolo).
* `-ODm` : Ordina per data di modifica (dal più recente).
* `-ODc` : Ordina per data di creazione (dal più recente).

## Esempi Pratici

**1. Analisi base di un server o NAS:**
```bash
dtotab /Mio/NAS/Documenti -N -P2 -S
```

**2. Trovare i file video più pesanti per fare pulizia:**
```bash
dtotab . -Tmkv,mp4 -Min1G -Os
```

**3. Creare un indice per il tuo Vault di Obsidian:**
```bash
dtotab /Mio/Vault -Tmd -ODm --Link -D
```

---
*Torino - Marzo 2026*
