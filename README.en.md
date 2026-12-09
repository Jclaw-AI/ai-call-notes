<p align="center">
  <img src="docs/brand/hero.png" alt="ai-call-notes — A server you host yourself that turns call and meeting recordings into AI notes: decisions, to-dos, appointments and key numbers" width="100%">
</p>

<p align="center"><b>A server you host yourself that turns call and meeting recordings into AI notes: decisions, to-dos, appointments and key numbers</b></p>

<p align="center">
  <a href="https://github.com/Jclaw-AI/ai-call-notes/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/Jclaw-AI/ai-call-notes/ci.yml?branch=main&style=for-the-badge&label=CI&labelColor=0A0D14&color=00D2FF"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/License-Apache_2.0-2E5BFF?style=for-the-badge&labelColor=0A0D14"></a>
  <a href="https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes"><img alt="Powered by APIRouter" src="https://img.shields.io/badge/Powered_by-APIRouter-2E5BFF?style=for-the-badge&labelColor=0A0D14"></a>
  <a href="https://jclawai.net"><img alt="JClawAI" src="https://img.shields.io/badge/JClawAI-open_source-00D2FF?style=for-the-badge&labelColor=0A0D14"></a>
</p>

<p align="center"><a href="README.md">日本語</a> · <b>English</b> · <a href="#quick-start">Quick start</a> · <a href="https://jclawai.net">jclawai.net</a></p>


## What is this?

Feed it a recording of a call or meeting and it pulls out **decisions, to-dos, appointments and key numbers** into a note. Later, ask "What deadline did we agree on last week?" and it answers **only from your own notes**, showing which part of the conversation supports the answer.

- **Recording → a note you can act on**: not just a summary, but decisions, to-dos (with owner and due date), appointments (time and place), amounts and other numbers, and open questions. Every item carries the timestamp of the line that supports it; click to play from there.
- **Answers only from your notes**: answers use excerpts of your notes only and cite them as `[1]`, `[2]`. If nothing relevant exists, nothing is sent to the LLM.
- **Recording requires both people's consent**: in a LiveKit call room, recording starts only after both participants agree, and stops as soon as either withdraws or leaves. Each participant gets their own note.
- **Runs on your own server**: audio and notes stay on your server's disk (no database, plain JSON files). Start it with `docker compose up`.
- **Bring your own API**: any OpenAI-compatible API works for both the LLM and transcription. The LLM defaults to [APIRouter](https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes) (Powered by APIRouter).

It is extracted from the note pipeline of a calling app and made to run on its own.

## Quick start

Requirements: Docker with Compose v2.

### 1. Try it without keys (demo)

A fake AI API is used, so every recording yields the same sample note. Good for checking the UI and the flow.

```bash
git clone https://github.com/Jclaw-AI/ai-call-notes.git
cd ai-call-notes
docker compose -f compose.yaml -f compose.demo.yaml up --build
```

Open <http://localhost:8080>, then upload any audio file of your own (m4a, mp3, wav, …) or record in the browser under "Record / upload". No sample audio is included.

### 2. Use real APIs

```bash
cp .env.example .env
# set TRANSCRIBE_API_KEY and LLM_API_KEY in .env
docker compose up --build
```

**Configure the ASR (transcription) endpoint yourself (OpenAI or another compatible service).** APIRouter has no transcription models, so `TRANSCRIBE_BASE_URL` has no default (`.env.example` uses OpenAI as an example). The LLM defaults to APIRouter; get a key at [APIRouter](https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes).

### 3. Two-person call rooms (optional)

```bash
# set LIVEKIT_API_SECRET in .env to 32+ characters (e.g. openssl rand -hex 24)
docker compose -f compose.yaml -f compose.livekit.yaml up --build
```

Create a room in the "Call room" tab and send the invite link. Two browsers (tabs) on the same machine work as is. To join from another device, set `LIVEKIT_NODE_IP` and `LIVEKIT_PUBLIC_URL` to this machine's LAN address. Browsers allow the microphone only over HTTPS (except on `localhost`), so other devices and internet use need a reverse proxy serving the page and LiveKit over HTTPS / WSS.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `TRANSCRIBE_BASE_URL` | none (required) | Transcription API (OpenAI-compatible `/audio/transcriptions`), e.g. `https://api.openai.com/v1` |
| `TRANSCRIBE_MODEL` | `whisper-1` | Transcription model. Models without `verbose_json` fall back to `json` automatically |
| `TRANSCRIBE_API_KEY` | none (required) | Transcription API key |
| `TRANSCRIBE_LANGUAGE` | auto | Force a recognition language (`ja`, …) |
| `LLM_BASE_URL` | `https://apirouter.jp/v1` | LLM API (OpenAI-compatible `/chat/completions`) |
| `LLM_MODEL` | `claude-haiku-5-5` | Model for notes, translation and answers |
| `LLM_API_KEY` | none (required) | LLM API key |
| `NOTES_LANGUAGE` | `ja` | Default note language (`ja` / `en` / `zh` / `zh-Hant`). Transcripts in another language are translated |
| `NOTES_TIMEZONE` | `Asia/Tokyo` | Time zone for resolving "tomorrow 3 pm" and the like |
| `ACCESS_TOKEN` | none | Require a token. **Always set it when anyone else can reach the server** |
| `LIVEKIT_URL` etc. | none | Only for call rooms (see `.env.example`) |
| `PROVIDER_ALLOW_HTTP` | none | `1` allows plain-http API endpoints (for the demo fake API; https only otherwise) |

Data lives in the Docker volume `notes-data` (`/data` in the container). Without Docker, install Go 1.26 and ffmpeg and run `go run ./cmd/ai-call-notes` (`DATA_DIR` defaults to `./data`).

## How it works

1. ffmpeg converts the audio to 16 kHz mono Opus
2. The transcription API splits it into timestamped lines (rooms transcribe each speaker's track separately, so "me" and "them" are known)
3. The LLM returns decisions, to-dos, appointments, numbers and open questions as JSON, which is **strictly validated** — format, evidence timestamps and dates (invalid output is rejected and retried, never patched up)
4. Questions search your notes for relevant excerpts and send only those to the LLM, which answers with citations

## Privacy and consent

- Recorded audio and transcripts are **sent to the transcription and LLM APIs you configure**. Check each provider's terms and data handling. For questions, only the relevant note excerpts are sent to the LLM.
- For browser recording and uploads, tell the other people that you are recording and get their consent. Call rooms do not record until both people agree.
- Notes and audio are stored unencrypted on the server's disk. Disk encryption and backups are up to the operator.

## Disclaimer

- This software provides a mechanism for recording and processing. **Protecting the confidentiality of communications and obtaining the other party's consent to recording are the operator's responsibility.**
- **If you operate a public service with this software that carries other people's communications, you are responsible for any required procedures, such as notifications under telecommunications business laws (in Japan, the Telecommunications Business Act).**
- AI-generated notes can be wrong or incomplete. Check the recording or transcript before important decisions.
- This software is provided "as is" under the Apache-2.0 license, without warranty of any kind.

## Limitations (v0.1.0)

- Call rooms hold two people. Room state lives in memory; restarting the server ends rooms in progress (notes already created are kept).
- Uploaded recordings are not separated by speaker (to-do owners are often "unknown").
- 200 MB per file. There are no user accounts: one shared access token, for individuals and small teams.

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).
For questions and discussion, join the [JClawAI community](https://jclawai.net).

## License

[Apache-2.0](LICENSE)

---

<a href="https://jclawai.net">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logotype-dark-bg.svg">
    <img alt="JClawAI" src="docs/brand/logotype.svg" width="140">
  </picture>
</a>

Open source and community for AI builders in Japan. Powered by [APIRouter](https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes).
