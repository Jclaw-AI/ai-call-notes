<p align="center">
  <img src="docs/brand/hero.png" alt="ai-call-notes — 通話・会議の録音を、決定事項・ToDo・約束・数字の AI ノートに自動整理するセルフホスト型サーバー" width="100%">
</p>

<p align="center"><b>通話・会議の録音を、決定事項・ToDo・約束・数字の AI ノートに自動整理するセルフホスト型サーバー</b></p>

<p align="center">
  <a href="https://github.com/Jclaw-AI/ai-call-notes/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/Jclaw-AI/ai-call-notes/ci.yml?branch=main&style=for-the-badge&label=CI&labelColor=0A0D14&color=00D2FF"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/License-Apache_2.0-2E5BFF?style=for-the-badge&labelColor=0A0D14"></a>
  <a href="https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes"><img alt="Powered by APIRouter" src="https://img.shields.io/badge/Powered_by-APIRouter-2E5BFF?style=for-the-badge&labelColor=0A0D14"></a>
  <a href="https://jclawai.net"><img alt="JClawAI" src="https://img.shields.io/badge/JClawAI-open_source-00D2FF?style=for-the-badge&labelColor=0A0D14"></a>
</p>

<p align="center"><b>日本語</b> · <a href="README.en.md">English</a> · <a href="#クイックスタート">クイックスタート</a> · <a href="https://jclawai.net">jclawai.net</a></p>


## これは何？

通話や会議の録音を入れると、AI が **「決定事項・ToDo・約束・数字」** を拾い出してノートにします。あとから「先週決まった納期は？」と聞けば、**自分のノートの中だけから**答え、どの発言が根拠かを示します。

- **録音 → 使えるノート**：要約だけでなく、決定事項・ToDo（担当・期限つき）・約束（日時・場所）・金額などの数字・未確認事項を分けて出します。各項目には根拠になった発言の時刻が付き、クリックでその場所から再生できます。
- **ノートだけから答える質問応答**：答えは自分のノートの抜粋だけを使い、出典 `[1]` `[2]` を付けます。関係する記録がなければ LLM に何も送らずに「見つからない」と返します。
- **2 人の同意が前提の通話録音**：LiveKit の通話ルームでは、2 人とも「録音に同意」したときだけ録音が始まり、どちらかが取り消すか退出した時点で止まります。ノートは参加者それぞれに作られます。
- **セルフホスト**：音声・ノートは自分のサーバーのディスクに保存されます（データベース不要、JSON ファイル）。`docker compose up` で起動します。
- **API は差し替え可能**：LLM も文字起こしも OpenAI 互換 API ならどこでも使えます。LLM の既定は [APIRouter](https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes)（Powered by APIRouter）です。

ある通話アプリで使っていた仕組みを、単体で動くように切り出したものです。

## クイックスタート

必要なもの：Docker（Compose v2）。

### 1. まずはキーなしで試す（デモ）

偽の AI API を使うので、どんな音声でも同じサンプルノートが作られます。画面と流れの確認用です。

```bash
git clone https://github.com/Jclaw-AI/ai-call-notes.git
cd ai-call-notes
docker compose -f compose.yaml -f compose.demo.yaml up --build
```

<http://localhost:8080> を開き、「録音・アップロード」から手持ちの音声ファイル（m4a / mp3 / wav など）をアップロードするか、ブラウザで録音してください。サンプル音声は同梱していません。

### 2. 本番の API で使う

```bash
cp .env.example .env
# .env の TRANSCRIBE_API_KEY と LLM_API_KEY を設定
docker compose up --build
```

**ASR（文字起こし）の端点はご自身で設定してください（OpenAI など）。** APIRouter には文字起こしモデルがないため、`TRANSCRIBE_BASE_URL` に既定値はありません（`.env.example` では OpenAI を例にしています）。LLM は既定で APIRouter を使います。キーは [APIRouter](https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes) で取得できます。

### 3. 2 人の通話ルーム（任意）

```bash
# .env の LIVEKIT_API_SECRET に 32 文字以上の文字列を設定（例：openssl rand -hex 24）
docker compose -f compose.yaml -f compose.livekit.yaml up --build
```

「通話ルーム」タブでルームを作り、招待リンクを相手に送ります。同じマシンの 2 つのブラウザ（タブ）なら、そのまま試せます。別の端末から参加する場合は、`LIVEKIT_NODE_IP` と `LIVEKIT_PUBLIC_URL` をこのマシンの LAN アドレスにしてください。ブラウザのマイクは `localhost` 以外では HTTPS でしか使えないため、別の端末やインターネットから使うには、リバースプロキシで Web ページと LiveKit を HTTPS / WSS にする必要があります。

## 設定

| 変数 | 既定値 | 説明 |
|---|---|---|
| `TRANSCRIBE_BASE_URL` | なし（必須） | 文字起こし API（OpenAI 互換 `/audio/transcriptions`）。例：`https://api.openai.com/v1` |
| `TRANSCRIBE_MODEL` | `whisper-1` | 文字起こしモデル。`verbose_json` に対応しないモデルは自動で `json` にフォールバック |
| `TRANSCRIBE_API_KEY` | なし（必須） | 文字起こし API のキー |
| `TRANSCRIBE_LANGUAGE` | 自動 | 認識言語を固定する場合（`ja` など） |
| `LLM_BASE_URL` | `https://apirouter.jp/v1` | LLM API（OpenAI 互換 `/chat/completions`） |
| `LLM_MODEL` | `claude-haiku-5-5` | ノート作成・翻訳・質問応答に使うモデル |
| `LLM_API_KEY` | なし（必須） | LLM API のキー |
| `NOTES_LANGUAGE` | `ja` | ノートの既定言語（`ja` / `en` / `zh` / `zh-Hant`）。録音と言語が違えば文字起こしも翻訳します |
| `NOTES_TIMEZONE` | `Asia/Tokyo` | 「明日 15 時」などを日時に直すときのタイムゾーン |
| `ACCESS_TOKEN` | なし | 設定するとアクセスにトークンが必要になります。**自分以外が届く場所では必ず設定** |
| `LIVEKIT_URL` ほか | なし | 通話ルームを使う場合のみ（`.env.example` 参照） |
| `PROVIDER_ALLOW_HTTP` | なし | `1` で http の API 端点を許可（デモの偽 API 用。通常は https のみ） |

データは Docker ボリューム `notes-data`（コンテナ内 `/data`）に保存されます。Docker を使わない場合は Go 1.26 と ffmpeg を入れて `go run ./cmd/ai-call-notes` で起動できます（`DATA_DIR` 既定は `./data`）。

## しくみ

1. 音声を ffmpeg で 16 kHz モノラル Opus に変換して保存
2. 文字起こし API で時刻つきの発言に分割（通話ルームは話者ごとのトラックを別々に文字起こしし、「自分 / 相手」を区別）
3. LLM に JSON 形式で決定事項・ToDo・約束・数字・未確認事項を出させ、**形式・根拠時刻・日付を厳しく検証**（不正な出力は捨てて再試行、勝手な補完はしない）
4. 質問は、ノートから関連する抜粋を探し、その抜粋だけを LLM に渡して出典つきで回答

## プライバシーと同意について

- 録音した音声と文字起こしは、**設定した文字起こし API と LLM API に送信されます**。各社の利用規約・データの扱いを確認してください。質問応答では、関連するノートの抜粋だけが LLM に送られます。
- ブラウザ録音・アップロードでは、録音することを相手に伝え、同意を得てから使ってください。通話ルームは 2 人の同意がそろうまで録音しない設計です。
- ノートと音声はサーバーのディスクに平文で保存されます。ディスクの暗号化やバックアップは運用側で行ってください。

## 免責事項

- 本ソフトウェアは録音とその処理の仕組みを提供するものです。**通信の秘密の保護、録音に関する相手方の同意の取得は、運用者の責任で行ってください。**
- 本ソフトウェアを使って**他人の通信を媒介するサービスを公開運用する場合、電気通信事業の届出など必要な手続きは運用者ご自身で行ってください。**
- AI が作るノートには誤りや抜けがありえます。重要な判断の前には必ず録音・文字起こしで確認してください。
- 本ソフトウェアは Apache-2.0 ライセンスのもと「現状のまま」提供され、いかなる保証もありません。

## 制限事項（v0.1.0）

- 通話ルームは 2 人まで。ルームの状態はメモリ上にあり、サーバーを再起動すると進行中のルームは終了します（作成済みのノートは残ります）。
- アップロードした録音は話者を区別しません（ToDo の担当は「不明」になりやすい）。
- 1 ファイル 200 MB まで。ユーザー管理はなく、1 つのアクセストークンを共有する個人・小規模チーム向けです。

## コントリビュート

Issue や Pull Request を歓迎します。[CONTRIBUTING.md](CONTRIBUTING.md) をご覧ください。
質問や雑談は [JClawAI コミュニティ](https://jclawai.net) へどうぞ。

## ライセンス

[Apache-2.0](LICENSE)

---

<a href="https://jclawai.net">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logotype-dark-bg.svg">
    <img alt="JClawAI" src="docs/brand/logotype.svg" width="140">
  </picture>
</a>

日本の AI ビルダーのための、オープンソースとコミュニティ。 Powered by [APIRouter](https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=readme&utm_campaign=ai-call-notes).
