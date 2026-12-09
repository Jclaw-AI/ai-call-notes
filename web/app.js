"use strict";

// ai-call-notes demo page. Vanilla JS; server data is always rendered as text.

const LIVEKIT_CLIENT = "https://cdn.jsdelivr.net/npm/livekit-client@2.22.4/dist/livekit-client.umd.min.js";

const T = {
  ja: {
    "tab.notes": "ノート", "tab.new": "録音・アップロード", "tab.room": "通話ルーム", "tab.ask": "質問する",
    "notes.empty": "まだノートがありません。「録音・アップロード」から始めてください。",
    "new.upload": "音声ファイルをアップロード", "new.uploadHint": "m4a / mp3 / wav / webm / ogg など。会議や通話の録音を選んでください。",
    "new.language": "ノートの言語", "new.submit": "ノートを作る", "new.record": "ブラウザで録音",
    "new.recordHint": "マイクで録音して、そのままノートにします。相手がいる場合は、録音することを必ず伝えて同意をもらってください。",
    "new.recStart": "録音開始", "new.recStop": "停止してノートを作る",
    "room.title": "2 人の通話を録音してノートにする",
    "room.hint": "ルームを作って招待リンクを相手に送ります。2 人とも「録音に同意」したときだけ録音が始まり、どちらかが取り消すと止まります。ノートは参加者ごとに作られます。",
    "room.titlePh": "打ち合わせ名", "room.create": "ルームを作る", "room.invite": "招待リンク", "room.copy": "コピー",
    "room.namePh": "あなたの名前", "room.join": "参加する（マイクを使います）", "room.consent": "録音に同意する",
    "room.withdraw": "同意を取り消す（録音停止）", "room.leave": "退出",
    "ask.title": "ノートに質問する", "ask.hint": "あなたのノートの中だけから答えます。答えには出典が付きます。",
    "ask.ph": "例：先週決まった納期は？", "ask.submit": "質問",
    "foot.text": "セルフホスト型の AI 通話・会議ノート",
    "login.title": "アクセストークン", "login.hint": "サーバーの ACCESS_TOKEN を入力してください。", "login.submit": "続ける",
    status: { pending: "待機中", transcribing: "文字起こし中", summarizing: "整理中", ready: "完了", failed: "失敗" },
    errors: {
      not_configured: "API が未設定です（.env を確認してください）", provider_error: "API の呼び出しに失敗しました", invalid_output: "AI の出力を読み取れませんでした",
      no_speech: "音声から言葉を認識できませんでした", audio_gone: "音声ファイルがありません", invalid_audio: "音声ファイルを読み取れませんでした",
      room_full: "ルームは満員です（2 人まで）", room_closed: "このルームでは録音が始まっているか、終了しています", not_found: "見つかりません",
      recorder_unavailable: "録音ボットが接続できませんでした", no_audio: "録音された音声がありませんでした", unauthorized: "アクセストークンが違います",
      no_sources: "ノートの中に関連する内容が見つかりませんでした",
    },
    s: {
      decisions: "決定事項", tasks: "ToDo", appointments: "約束・予定", figures: "数字", questions: "未確認・宿題", summary: "要約",
      transcript: "文字起こし", audio: "録音", regenerate: "この言語で作り直す", delete: "削除", confirmDelete: "このノートと音声を削除しますか？",
      me: "自分", peer: "相手", both: "双方", unknown: "", speaker: "話者", source: "出典", uploading: "アップロード中…",
      queued: "受け付けました。数十秒〜数分でノートができます。", owner: "担当", due: "期限", translation: "訳",
      waiting: "相手の参加を待っています", waitingConsent: "2 人の同意を待っています（録音していません）",
      recording: "● 録音中", stopped: "録音を終了しました。ノートを作成しています…", noteReady: "あなたのノートを開く",
      consented: "同意済み", notConsented: "未同意", left: "退出", you: "（あなた）", micDenied: "マイクを使えません",
      needAsr: "文字起こし API が未設定です。.env の TRANSCRIBE_BASE_URL と TRANSCRIBE_API_KEY を設定してください（OpenAI など）。",
      needLlm: "LLM の API キーが未設定です。", getKey: "APIRouter でキーを取得", copied: "コピーしました",
      seconds: "秒", minutes: "分", empty: "（なし）",
    },
  },
  en: {
    "tab.notes": "Notes", "tab.new": "Record / upload", "tab.room": "Call room", "tab.ask": "Ask",
    "notes.empty": "No notes yet. Start from “Record / upload”.",
    "new.upload": "Upload an audio file", "new.uploadHint": "m4a, mp3, wav, webm, ogg… Pick a meeting or call recording.",
    "new.language": "Note language", "new.submit": "Create note", "new.record": "Record in the browser",
    "new.recordHint": "Record with your microphone and turn it into a note. If others are present, tell them and get their consent first.",
    "new.recStart": "Start recording", "new.recStop": "Stop and create note",
    "room.title": "Record a two-person call into notes",
    "room.hint": "Create a room and send the invite link. Recording starts only when both people agree, and stops as soon as either withdraws. Each participant gets their own note.",
    "room.titlePh": "Meeting name", "room.create": "Create room", "room.invite": "Invite link", "room.copy": "Copy",
    "room.namePh": "Your name", "room.join": "Join (uses your microphone)", "room.consent": "I agree to record",
    "room.withdraw": "Withdraw consent (stop)", "room.leave": "Leave",
    "ask.title": "Ask your notes", "ask.hint": "Answers come only from your notes, with sources.",
    "ask.ph": "e.g. What deadline did we agree on last week?", "ask.submit": "Ask",
    "foot.text": "AI notes for calls and meetings, on your own server",
    "login.title": "Access token", "login.hint": "Enter the server's ACCESS_TOKEN.", "login.submit": "Continue",
    status: { pending: "Queued", transcribing: "Transcribing", summarizing: "Analysing", ready: "Ready", failed: "Failed" },
    errors: {
      not_configured: "API not configured (check .env)", provider_error: "The API call failed", invalid_output: "Could not read the AI output",
      no_speech: "No speech was recognized", audio_gone: "The audio file is missing", invalid_audio: "Could not read the audio file",
      room_full: "The room is full (2 people)", room_closed: "Recording already started or ended in this room", not_found: "Not found",
      recorder_unavailable: "The recorder could not join", no_audio: "No audio was recorded", unauthorized: "Wrong access token",
      no_sources: "Nothing related was found in your notes",
    },
    s: {
      decisions: "Decisions", tasks: "To-dos", appointments: "Appointments", figures: "Key numbers", questions: "Open questions", summary: "Summary",
      transcript: "Transcript", audio: "Recording", regenerate: "Regenerate in this language", delete: "Delete", confirmDelete: "Delete this note and its audio?",
      me: "me", peer: "them", both: "both", unknown: "", speaker: "Speaker", source: "source", uploading: "Uploading…",
      queued: "Received. The note will be ready in a minute or two.", owner: "owner", due: "due", translation: "translation",
      waiting: "Waiting for the other person", waitingConsent: "Waiting for both to agree (not recording)",
      recording: "● Recording", stopped: "Recording ended. Creating notes…", noteReady: "Open your note",
      consented: "agreed", notConsented: "not yet", left: "left", you: " (you)", micDenied: "Microphone unavailable",
      needAsr: "Transcription API is not configured. Set TRANSCRIBE_BASE_URL and TRANSCRIBE_API_KEY in .env (OpenAI or another compatible service).",
      needLlm: "The LLM API key is not configured.", getKey: "Get a key at APIRouter", copied: "Copied",
      seconds: "s", minutes: "min", empty: "(none)",
    },
  },
};

let ui = (() => { try { return localStorage.getItem("acn.ui") || ""; } catch { return ""; } })() || (navigator.language.startsWith("ja") ? "ja" : "en");
const tr = (k) => T[ui][k] ?? k;
const st = (k) => T[ui].s[k] ?? k;
const errText = (code) => T[ui].errors[code] || code;
const $ = (id) => document.getElementById(id);

function el(tag, attrs = {}, ...children) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") e.className = v;
    else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else if (v !== undefined && v !== null && v !== false) e.setAttribute(k, v === true ? "" : v);
  }
  for (const c of children.flat()) if (c !== null && c !== undefined && c !== false) e.append(c instanceof Node ? c : document.createTextNode(String(c)));
  return e;
}

let config = null;
let current = null; // open note id
let pollTimer = null;

async function api(path, opts = {}) {
  const res = await fetch(path, { credentials: "same-origin", ...opts });
  if (res.status === 401) { await login(); return api(path, opts); }
  const body = res.status === 204 ? {} : await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(body.error || "error"), { code: body.error || "error" });
  return body;
}

function login() {
  return new Promise((resolve) => {
    const d = $("login");
    $("login-form").onsubmit = async (ev) => {
      ev.preventDefault();
      const res = await fetch("/api/session", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ token: $("login-token").value }) });
      if (res.ok) { d.close(); resolve(); } else { $("login-token").value = ""; }
    };
    if (!d.open) d.showModal();
  });
}

function applyI18n() {
  document.documentElement.lang = ui;
  document.querySelectorAll("[data-i18n]").forEach((e) => { e.textContent = tr(e.dataset.i18n); });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((e) => { e.placeholder = tr(e.dataset.i18nPlaceholder); });
  $("ui-lang").value = ui;
}

const langNames = { ja: "日本語", en: "English", zh: "简体中文", "zh-Hant": "繁體中文" };
function fillLangSelects() {
  document.querySelectorAll(".lang-select").forEach((s) => {
    s.replaceChildren(...config.languages.map((l) => el("option", { value: l }, langNames[l] || l)));
    s.value = config.language;
  });
}

function banner() {
  const b = $("banner");
  b.replaceChildren();
  if (!config.transcription_ready) b.append(el("div", {}, st("needAsr")));
  if (!config.llm_ready) b.append(el("div", {}, st("needLlm"), " ", el("a", { href: config.apirouter_signup, target: "_blank", rel: "noopener" }, st("getKey"))));
  b.hidden = b.childElementCount === 0;
}

function showTab(name) {
  document.querySelectorAll(".tab").forEach((s) => { s.hidden = s.id !== "tab-" + name; });
  document.querySelectorAll(".tabs button").forEach((b) => b.setAttribute("aria-selected", String(b.dataset.tab === name)));
  if (name === "notes") loadNotes();
}

const fmtTime = (ms) => { const s = Math.max(0, Math.floor(ms / 1000)); return String(Math.floor(s / 60)).padStart(2, "0") + ":" + String(s % 60).padStart(2, "0"); };
const fmtDate = (sec) => new Date(sec * 1000).toLocaleString(ui === "ja" ? "ja-JP" : "en-US", { dateStyle: "medium", timeStyle: "short" });
const working = (s) => s === "pending" || s === "transcribing" || s === "summarizing";

function chip(status) {
  const cls = status === "ready" ? "ready" : status === "failed" ? "failed" : "work";
  return el("span", { class: "chip " + cls }, T[ui].status[status] || status);
}

async function loadNotes() {
  const { notes } = await api("/api/notes");
  const list = $("note-list");
  list.replaceChildren(...notes.map((n) => el("li", {}, el("button", { "aria-current": String(n.id === current), onclick: () => openNote(n.id) },
    el("span", { class: "t" }, n.title || n.label || (n.peer_name ? n.name + " ↔ " + n.peer_name : "—")),
    el("span", { class: "h" }, n.status === "ready" ? (n.headline || "") : n.status === "failed" ? errText(n.error) : ""),
    el("span", {}, chip(n.status), el("span", { class: "chip" }, fmtDate(n.created_at)),
      n.open_tasks ? el("span", { class: "chip" }, st("tasks") + " " + n.open_tasks) : null)))));
  $("note-empty").hidden = notes.length > 0;
  clearTimeout(pollTimer);
  if (notes.some((n) => working(n.status))) pollTimer = setTimeout(() => { loadNotes(); if (current) openNote(current, true); }, 3000);
}

function seek(ms) {
  const a = document.querySelector("#note audio");
  if (!a || ms === undefined || ms === null) return;
  a.currentTime = ms / 1000;
  a.play().catch(() => {});
}

function srcBtn(ms) { return ms === undefined || ms === null ? null : el("button", { class: "src", title: st("source"), onclick: () => seek(ms) }, "▶ " + fmtTime(ms)); }
function ownerText(o) { return o && o !== "unknown" ? st(o) : ""; }

function section(title, items, render) {
  if (!items || items.length === 0) return [];
  return [el("h3", {}, title), el("ul", { class: "items" }, items.map(render))];
}

async function openNote(id, quiet) {
  current = id;
  const n = await api("/api/notes/" + encodeURIComponent(id));
  if (current !== id) return;
  const box = $("note");
  box.hidden = false;
  if (!quiet) document.querySelectorAll("#note-list button").forEach((b) => b.setAttribute("aria-current", "false"));
  const meta = [fmtDate(n.created_at), n.duration_s ? (n.duration_s < 60 ? n.duration_s + " " + st("seconds") : Math.round(n.duration_s / 60) + " " + st("minutes")) : "", n.name ? n.name + " ↔ " + n.peer_name : n.label].filter(Boolean).join(" · ");
  const parts = [el("h1", {}, n.title || n.label || "—"), el("div", { class: "meta" }, chip(n.status), " ", meta)];
  if (n.status === "failed") parts.push(el("p", { class: "status" }, errText(n.error)));
  if (n.headline) parts.push(el("p", { class: "headline" }, n.headline));
  if (n.playback) parts.push(el("audio", { controls: true, preload: "metadata", src: "/api/notes/" + encodeURIComponent(n.id) + "/audio" }));
  if (n.summary) parts.push(el("h3", {}, st("summary")), el("p", {}, n.summary));
  parts.push(...section(st("decisions"), n.decisions, (d) => el("li", {}, el("span", {}, d.text), srcBtn(d.evidence_ms))));
  parts.push(...section(st("tasks"), n.tasks, (t) => el("li", {},
    el("input", { type: "checkbox", checked: t.done, "aria-label": t.text, onchange: async (ev) => { await api(`/api/notes/${encodeURIComponent(n.id)}/tasks/${encodeURIComponent(t.id)}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ done: ev.target.checked }) }); loadNotes(); } }),
    el("span", {}, t.text, ownerText(t.owner) ? el("span", { class: "chip" }, st("owner") + ": " + ownerText(t.owner)) : null,
      t.due_text ? el("span", { class: "chip" }, st("due") + ": " + t.due_text + (t.due_date ? " (" + t.due_date + ")" : "")) : null),
    srcBtn(t.evidence_ms))));
  parts.push(...section(st("appointments"), n.appointments, (a) => el("li", {},
    el("span", {}, a.what, " — ", a.when_text, a.starts_at ? " (" + new Date(a.starts_at).toLocaleString(ui === "ja" ? "ja-JP" : "en-US") + ")" : "", a.place ? " @ " + a.place : ""), srcBtn(a.evidence_ms))));
  parts.push(...section(st("figures"), n.figures, (f) => el("li", {}, el("strong", {}, f.label), el("span", {}, f.value), srcBtn(f.evidence_ms))));
  parts.push(...section(st("questions"), n.open_questions, (q) => el("li", {}, el("span", {}, q.text, ownerText(q.owner) ? el("span", { class: "chip" }, ownerText(q.owner)) : null), srcBtn(q.evidence_ms))));
  if (n.transcript && n.transcript.length) {
    const label = (sp) => sp === "me" ? (n.name || st("me")) : sp === "peer" ? (n.peer_name || st("peer")) : "";
    parts.push(el("h3", {}, st("transcript")), el("div", { class: "transcript" }, n.transcript.map((s) => el("p", {},
      el("button", { class: "ts", onclick: () => seek(s.start_ms) }, fmtTime(s.start_ms)),
      label(s.speaker) ? el("span", { class: "sp" }, label(s.speaker)) : null, s.text,
      s.translation ? el("span", { class: "tr" }, s.translation) : null))));
  }
  if (!working(n.status)) {
    const sel = el("select", {}, config.languages.map((l) => el("option", { value: l }, langNames[l] || l)));
    sel.value = n.language;
    parts.push(el("div", { class: "actions" }, sel,
      el("button", { onclick: async () => { await api(`/api/notes/${encodeURIComponent(n.id)}/regenerate`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ language: sel.value }) }); loadNotes(); openNote(n.id); } }, st("regenerate")),
      el("button", { class: "danger", onclick: async () => { if (!confirm(st("confirmDelete"))) return; await api("/api/notes/" + encodeURIComponent(n.id), { method: "DELETE" }); current = null; box.hidden = true; loadNotes(); } }, st("delete"))));
  }
  box.replaceChildren(...parts);
}

// ---- upload / record ----

async function uploadBlob(blob, name, language) {
  $("new-status").textContent = st("uploading");
  const fd = new FormData();
  fd.append("language", language);
  fd.append("label", name);
  fd.append("started_at", String(Math.floor(Date.now() / 1000)));
  fd.append("audio", blob, name);
  try {
    const n = await api("/api/notes", { method: "POST", body: fd });
    $("new-status").textContent = st("queued");
    current = n.id;
    showTab("notes");
    openNote(n.id);
  } catch (e) {
    $("new-status").textContent = errText(e.code);
  }
}

$("upload-form").addEventListener("submit", (ev) => {
  ev.preventDefault();
  const f = $("upload-file").files[0];
  if (f) uploadBlob(f, f.name, $("upload-lang").value);
});

let recorder = null, recChunks = [], recStarted = 0, recTimer = null;
$("rec-start").addEventListener("click", async () => {
  let stream;
  try { stream = await navigator.mediaDevices.getUserMedia({ audio: true }); } catch { $("new-status").textContent = st("micDenied"); return; }
  recChunks = [];
  recorder = new MediaRecorder(stream);
  recorder.ondataavailable = (e) => { if (e.data.size) recChunks.push(e.data); };
  recorder.onstop = () => {
    stream.getTracks().forEach((t) => t.stop());
    clearInterval(recTimer);
    $("rec-time").hidden = true;
    const type = recorder.mimeType || "audio/webm";
    const ext = type.includes("mp4") ? "m4a" : type.includes("ogg") ? "ogg" : "webm";
    uploadBlob(new Blob(recChunks, { type }), "recording-" + new Date().toISOString().slice(0, 16).replace(/[:T]/g, "-") + "." + ext, $("upload-lang").value);
  };
  recorder.start(1000);
  recStarted = Date.now();
  $("rec-time").hidden = false;
  recTimer = setInterval(() => { $("rec-time").textContent = "● " + fmtTime(Date.now() - recStarted); }, 500);
  $("rec-start").disabled = true;
  $("rec-stop").disabled = false;
});
$("rec-stop").addEventListener("click", () => {
  if (recorder && recorder.state !== "inactive") recorder.stop();
  $("rec-start").disabled = false;
  $("rec-stop").disabled = true;
});

// ---- ask ----

$("ask-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const box = $("ask-answer");
  box.hidden = false;
  box.replaceChildren(el("p", { class: "status" }, "…"));
  try {
    const a = await api("/api/ask", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ question: $("ask-q").value, language: ui }) });
    if (a.error) { box.replaceChildren(el("p", {}, errText(a.error))); return; }
    box.replaceChildren(el("div", { class: "answer" }, el("p", {}, a.answer)),
      el("h3", {}, st("source")), el("ol", { class: "sources" }, a.sources.map((s) => el("li", {},
        el("button", { onclick: async () => { showTab("notes"); await openNote(s.note_id); seek(s.start_ms); } },
          (s.title || "—") + " · " + fmtDate(s.created_at) + (s.start_ms !== undefined ? " · " + fmtTime(s.start_ms) : "")),
        el("div", { class: "muted" }, s.excerpt)))));
  } catch (e) {
    box.replaceChildren(el("p", {}, errText(e.code)));
  }
});

// ---- rooms ----

let room = null; // {id, pid, lk}
function roomLink(id) { return location.origin + location.pathname + "?room=" + encodeURIComponent(id); }

$("room-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const v = await api("/api/rooms", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ title: $("room-title").value, language: $("room-lang").value }) });
  history.replaceState(null, "", "?room=" + encodeURIComponent(v.id));
  showJoin(v.id, v.title);
});

function showJoin(id, title) {
  $("room-create").hidden = true;
  $("room-join").hidden = false;
  $("room-name").textContent = title || "";
  $("room-link").textContent = roomLink(id);
  $("room-copy").onclick = async () => { await navigator.clipboard.writeText(roomLink(id)); $("room-copy").textContent = st("copied"); };
  $("join-form").onsubmit = (ev) => { ev.preventDefault(); joinRoom(id); };
}

function loadScript(src) {
  return new Promise((resolve, reject) => {
    if (window.LivekitClient) return resolve();
    const s = document.createElement("script");
    s.src = src; s.crossOrigin = "anonymous"; s.onload = resolve; s.onerror = reject;
    document.head.append(s);
  });
}

async function joinRoom(id) {
  try {
    await loadScript(LIVEKIT_CLIENT);
    const j = await api(`/api/rooms/${encodeURIComponent(id)}/join`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name: $("join-name").value }) });
    const lk = new LivekitClient.Room();
    lk.on(LivekitClient.RoomEvent.TrackSubscribed, (track) => {
      if (track.kind === "audio") document.body.append(Object.assign(track.attach(), { hidden: true }));
    });
    await lk.connect(j.url, j.token);
    await lk.localParticipant.setMicrophoneEnabled(true);
    room = { id, pid: j.participant_id, lk };
    $("room-join").hidden = true;
    $("room-live").hidden = false;
    $("live-name").textContent = j.room.title;
    renderRoom(j.room);
    pollRoom();
  } catch (e) {
    alert(errText(e.code || "error"));
  }
}

function renderRoom(v) {
  $("live-people").replaceChildren(...v.participants.map((p) => el("li", { class: "pill" },
    p.name + (p.me ? st("you") : "") + " · " + (p.left ? st("left") : p.consent ? st("consented") : st("notConsented")))));
  const me = v.participants.find((p) => p.me) || {};
  const state = $("live-state");
  state.className = "state " + v.state;
  state.textContent = v.state === "active" ? st("recording") : v.state === "stopped" ? st("stopped")
    : v.participants.length < 2 ? st("waiting") : st("waitingConsent");
  if (v.error) state.textContent += " — " + errText(v.error);
  $("consent-yes").hidden = v.state !== "none" || me.consent;
  $("consent-no").hidden = !(me.consent && v.state !== "stopped");
  $("live-note").replaceChildren(v.note_id ? el("button", { class: "primary", onclick: () => { showTab("notes"); openNote(v.note_id); } }, st("noteReady")) : "");
}

async function pollRoom() {
  if (!room) return;
  try {
    const v = await api(`/api/rooms/${encodeURIComponent(room.id)}`, { headers: { "X-Participant": room.pid } });
    renderRoom(v);
  } catch {}
  setTimeout(pollRoom, 2000);
}

async function consent(yes) {
  const v = await api(`/api/rooms/${encodeURIComponent(room.id)}/consent`, { method: "POST", headers: { "Content-Type": "application/json", "X-Participant": room.pid }, body: JSON.stringify({ consent: yes }) });
  renderRoom(v);
}
$("consent-yes").addEventListener("click", () => consent(true));
$("consent-no").addEventListener("click", () => consent(false));
$("room-leave").addEventListener("click", async () => {
  if (!room) return;
  await api(`/api/rooms/${encodeURIComponent(room.id)}/leave`, { method: "POST", headers: { "X-Participant": room.pid } }).catch(() => {});
  room.lk.disconnect();
  room = null;
  history.replaceState(null, "", location.pathname);
  $("room-live").hidden = true;
  $("room-create").hidden = false;
});
window.addEventListener("pagehide", () => {
  if (room) navigator.sendBeacon && fetch(`/api/rooms/${encodeURIComponent(room.id)}/leave`, { method: "POST", keepalive: true, headers: { "X-Participant": room.pid } });
});

// ---- start ----

document.querySelectorAll(".tabs button").forEach((b) => b.addEventListener("click", () => showTab(b.dataset.tab)));
$("ui-lang").addEventListener("change", (e) => {
  ui = e.target.value;
  try { localStorage.setItem("acn.ui", ui); } catch {}
  applyI18n();
  banner();
  loadNotes();
  if (current) openNote(current, true);
});

(async () => {
  applyI18n();
  config = await api("/api/config");
  fillLangSelects();
  banner();
  document.querySelector('[data-tab="room"]').hidden = !config.rooms;
  const roomID = new URLSearchParams(location.search).get("room");
  if (roomID && config.rooms) {
    showTab("room");
    showJoin(roomID, "");
  } else {
    showTab("notes");
  }
})();
