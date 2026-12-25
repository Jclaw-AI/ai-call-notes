# Changelog

このプロジェクトの主な変更を記録します。形式は [Keep a Changelog](https://keepachangelog.com/ja/1.1.0/)、バージョンは [Semantic Versioning](https://semver.org/lang/ja/) に従います。

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### 変更 / Changed
- アプリと README の APIRouter へのリンクから紹介用パラメータ（`aff`）を削除 / Removed the referral parameter (`aff`) from APIRouter links in the app and README

## [0.1.0] - 2026-12-09

### 追加 / Added
- 最初の公開リリース / Initial public release
- 音声ファイルのアップロードとブラウザ録音から、決定事項・ToDo・約束・数字・未確認事項を含むノートを作成（根拠の発言時刻つき） / Notes with decisions, to-dos, appointments, key numbers and open questions from uploaded files or browser recordings, each item linked to its supporting timestamp
- ノートの中だけから出典つきで答える質問応答 / Question answering from your notes only, with cited sources
- LiveKit による 2 人通話ルーム：2 人の同意がそろったときだけ録音し、参加者ごとにノートを作成 / Two-person LiveKit call rooms that record only after both participants consent, with one note per participant
- OpenAI 互換の文字起こし API と LLM API を個別に設定可能（LLM の既定は APIRouter） / Separately configurable OpenAI-compatible transcription and LLM APIs (LLM defaults to APIRouter)
- ノート言語（日本語・英語・中国語）への文字起こしの翻訳 / Transcript translation into the note language (Japanese, English, Chinese)
- 日英のデモ Web ページ、`docker compose` 構成、キー不要のデモ用の偽 API / Japanese/English demo web page, `docker compose` setup and a fake API for keyless demos

[Unreleased]: https://github.com/Jclaw-AI/ai-call-notes/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/Jclaw-AI/ai-call-notes/releases/tag/v0.1.0
