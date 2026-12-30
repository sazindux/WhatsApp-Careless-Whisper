# WhatsApp Careless Whisper - RTT Probe Tool

This project is a specialized tool designed to measure the Round Trip Time (RTT) of WhatsApp messages by sending and monitoring reaction updates. It is built to replicate the results and methodology described in the research paper **"Careless Whisper: Stealthy User Tracking via WhatsApp RTT Analysis"**.

**⚠️ DISCLAIMER: This software is for EDUCATIONAL and RESEARCH purposes only. Do not use this tool for stalking, harassment, or any unauthorized surveillance. The authors and contributors are not responsible for any misuse of this software.**

## 📚 Inspiration & Credits

*   **Research Paper**: This project implements the probing mechanism described in [Careless Whisper: Stealthy User Tracking via WhatsApp RTT Analysis](https://arxiv.org/pdf/2411.11194).
*   **Original Library**: This repository is a fork of [whatsmeow](https://github.com/tulir/whatsmeow), a robust Go library for the WhatsApp web multidevice API.
*   **Contribution**: The core library remains largely unchanged. The custom probing logic and pairing tools were added in the `cmd/probe` and `cmd/pair` directories.

## 🚀 Features

*   **Automated Probing**: Continuously sends reaction updates to a specific message.
*   **Alternating Actions**: Toggles between adding (`ADD`) and removing (`REMOVE`) reactions to measure RTT for different protocol interactions.
*   **Precision Timing**: Records send timestamps and receipt timestamps with nanosecond precision.
*   **SQLite Storage**: Saves all probe data (Probe ID, Action, Message ID, Timestamps, Receipt Type) into a local SQLite database for easy analysis.
*   **Configurable**: Custom flags for target JID, probe rate, emoji, base message, and maximum runtime.

## 🛠️ Installation & Usage

### Prerequisites
*   [Go](https://go.dev/dl/) **1.24 or later** (matching `go.mod`)
*   A C compiler in your `PATH` — the SQLite driver (`mattn/go-sqlite3`) uses CGO:
    *   **Linux:** `gcc` (usually preinstalled)
    *   **macOS:** Xcode Command Line Tools (`xcode-select --install`)
    *   **Windows:** [MinGW-w64](https://www.mingw-w64.org/), e.g. via [MSYS2](https://www.msys2.org/) (`pacman -S mingw-w64-ucrt-x86_64-gcc`, then add `C:\msys64\ucrt64\bin` to your `PATH`)
*   A WhatsApp account (linked via QR code)

> 💡 **No Go/C compiler installed?** The [**Build binaries** workflow](https://github.com/sazindux/WhatsApp-Careless-Whisper/actions/workflows/build-binaries.yml) produces ready-to-run `pair` and `probe` binaries for Windows, Linux and macOS on every commit — open the latest run and download from its **Artifacts** section.

### 1. Build the Tools
Clone the repository and build the pairing and probing binaries.

**Windows (cmd.exe or PowerShell)** — the output name **must** end in `.exe`:

```bat
go build -o pair.exe ./cmd/pair
go build -o probe.exe ./cmd/probe
```

**macOS / Linux:**

```bash
go build -o pair ./cmd/pair
go build -o probe ./cmd/probe
```

> ⚠️ **Windows gotchas**
> *   `go build -o pair ./cmd/pair` (without `.exe`) creates an extension-less file that Windows refuses to execute — you'll get `'.' is not recognized as an internal or external command` or `'pair' is not recognized...`. Fix an existing build with `ren pair pair.exe`, or rebuild with the commands above.
> *   `chmod` does not exist on Windows and is not needed — `chmod +x` is a Linux/macOS command.
> *   If you omit `-o` entirely (`go build ./cmd/pair`), Go automatically names the output `pair.exe` on Windows.

### 2. Authenticate (Pairing)
Run the pairing tool to link your WhatsApp account. This creates a `client.db` file containing your session keys.

**Windows (cmd.exe):**

```bat
pair.exe -db client.db
```

**Windows (PowerShell):**

```powershell
.\pair.exe -db client.db
```

**macOS / Linux:**

```bash
./pair -db client.db
```

*   Scan the QR code that appears in your terminal using your WhatsApp mobile app (Settings > Linked Devices > Link a Device).
*   On Windows the tool enables ANSI/VT rendering automatically so the QR code displays in cmd.exe; if it still looks garbled, run it from [Windows Terminal](https://aka.ms/terminal).
*   Once paired, press `Ctrl+C` to exit the tool.

### 3. Run the Probe
Start the probe by specifying the target user and parameters.

**Windows (cmd.exe / PowerShell — single line, no `\` line continuations):**

```bat
probe.exe -db client.db -probe-db probes.db -to 1234567890@s.whatsapp.net -base-msg-id <EXISTING_MESSAGE_ID> -rate 1000 -max-runtime 6h
```

(In PowerShell, prefix the binary: `.\probe.exe ...`.)

**macOS / Linux:**

```bash
./probe \
  -db client.db \
  -probe-db probes.db \
  -to 1234567890@s.whatsapp.net \
  -base-msg-id <EXISTING_MESSAGE_ID> \
  -rate 1000 \
  -emoji "🙂" \
  -max-runtime 6h
```

> 💡 If typing the emoji into cmd.exe is awkward (code page issues), simply omit `-emoji` — it defaults to 🙂.

**Flags:**
*   `-db`: Path to the whatsmeow session database (default: `client.db`).
*   `-probe-db`: Path to the output database for measurements (default: `probes.db`).
*   `-to`: The target JID (e.g., `919xxxxxxxxx@s.whatsapp.net`).
*   `-base-msg-id`: (Optional) ID of an existing message to react to. If omitted, the tool will send a new "Hello World!" message to use as a base.
*   `-rate`: Interval between probes in milliseconds (default: `3000`).
*   `-emoji`: The emoji to use for reactions (default: `🙂`).
*   `-max-runtime`: Duration to run before stopping (e.g., `6h`, `30m`).

### 🩺 Troubleshooting (Windows)

| Error | Cause and fix |
| --- | --- |
| `'.' is not recognized as an internal or external command` | Unix syntax (`./pair`, `./path/to/pair`) doesn't work in cmd.exe. Use `pair.exe` (cmd.exe) or `.\pair.exe` (PowerShell) from the folder containing the binary. |
| `'pair' is not recognized as an internal or external command` | The binary doesn't exist yet (build it first — see step 1) or was built as `go build -o pair ...` without the `.exe` extension: run `go build -o pair.exe ./cmd/pair` or `ren pair pair.exe`. |
| `'chmod' is not recognized as an internal or external command` | `chmod` only exists on Linux/macOS. Windows doesn't need it — just run the built `.exe` directly. |
| `cgo: C compiler "gcc" not found in %PATH%` | Install MinGW-w64 (see [Prerequisites](#prerequisites)) and reopen the terminal, or download prebuilt binaries from the [Actions tab](https://github.com/sazindux/WhatsApp-Careless-Whisper/actions/workflows/build-binaries.yml). |
| QR code shows up as garbage blocks | Make sure you built the latest `pair.exe`, and run it from [Windows Terminal](https://aka.ms/terminal) if the legacy console still garbles it. |
| `database is locked` / SQLite errors | Don't run `pair.exe` and `probe.exe` on the same `client.db` at the same time — SQLite allows only one writer. |

### 4. Analyze Data
The results are stored in `probes.db`. You can inspect the data using any SQLite viewer or query it directly:

```sql
SELECT 
    probe_id, 
    action, 
    receipt_type, 
    (receipt_ts_ns - send_ts_ns) / 1000000.0 AS rtt_ms 
FROM probes;
```

## 📈 Replication Results

Despite implementing the probing mechanisms described in the original paper, I have not yet been able to replicate the distinct RTT patterns reported by the authors.

**Current Observations:**
*   **Uniform RTTs:** The Round Trip Time (RTT) measurements currently fall within a similar range regardless of the target user's actual status (e.g., online vs. offline but receivable).
*   **Non-Receivable Distinction:** The only significant deviation observed is when the message is strictly non-receivable (e.g., the user is completely unreachable), which results in a much longer RTT.

Further experimentation with different probing parameters and network configurations is needed to fully reproduce the paper's findings.

## 📂 Project Structure

*   `cmd/pair/`: Contains the code for the authentication/pairing tool.
*   `cmd/probe/`: Contains the main probing logic, RTT measurement, and database recording.
*   `client.db`: (Generated) Stores WhatsApp session data.
*   `probes.db`: (Generated) Stores the collected RTT measurement data.

---
*This project is a replication study based on the "Careless Whisper" paper.*
