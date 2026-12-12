# WhatsUp

A native WhatsApp desktop client for Linux: Go with [whatsmeow](https://github.com/tulir/whatsmeow)
for the protocol and Qt 6 / QtQuick (through [miqt](https://github.com/mappu/miqt)) for the UI.
No Electron, no web view.

It links to your phone like WhatsApp Web does: scan the QR code under
*Settings → Linked devices → Link a device*.

## Features

- Chats and groups with history sync, replies, reactions, edits, deletes and forwarding
- WhatsApp formatting (`*bold*`, `_italic_`, `~strike~`, code, quotes, lists), plus `**`/`__`/`~~`
- Emoji picker and `:name` completion
- Photos, videos and documents inline: image viewer with zoom, video player, PDF, text and
  video previews; copy images to the clipboard; "Open with…" and "Save as…"
- Link previews, YouTube included. Incoming links only show the preview the sender attached,
  so nobody learns your IP address by sending a link; your own links are fetched
- Contact and group info with shared media, avatars, notifications and a tray icon
- Message sound, per-chat mutes synced with the phone, and a local "mute all" switch. Put a
  WAV file at `~/.local/share/whatsup/message.wav` to use your own sound
- Start a chat by typing a phone number into the search, in any common notation; numbers
  without a country code are taken as national to your own
- `/np` sends what [Melody](https://github.com/carnager/melody-music) is playing
- `/music` (or the music button in the composer) sends live badges from a public
  [musicdiary](https://github.com/carnager/musicdiary) profile: now playing, recent tracks,
  top charts, stats, micro pill and album collages, with live preview and theme/period options
- `/image` generates a picture from one of your image skills: a folder in `~/Skills` with a
  `SKILL.md` (instructions) and reference images. It uses your ChatGPT or Google plan through
  the [Codex](https://github.com/openai/codex) or Antigravity CLI if installed, or the OpenAI /
  Gemini API with `OPENAI_API_KEY` / `GEMINI_API_KEY` (or `~/.config/whatsup/openai.key` /
  `gemini.key`). It runs in the background with a small progress card
- Pictures open full-window before sending, with crop, pencil, arrow, text and blur. Edits are
  applied to the full-size picture when it is sent; blurred areas are destroyed, not covered
- Native file dialogs through xdg-desktop-portal

## Install

Arch Linux: `whatsup-git` from the [mooned repository](https://repo.mooned.de), or
`cd packaging/arch && makepkg -si`.

From source (Go, Qt 6 base/declarative/multimedia with headers, a C++ compiler):

    make
    sudo make install

Optional at runtime: `ffmpeg` (video previews), `pdftoppm` from poppler (PDF previews),
`xdg-desktop-portal` (file dialogs).

Data lives in `~/.local/share/whatsup` (session and message store) and media in
`~/.cache/whatsup`.

## License

MIT
