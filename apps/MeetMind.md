---
layout: app

permalink: /MeetMind/
description: "Records your computer's audio and microphone during online meetings, transcribes them and writes meeting notes."
license: "GPL-3.0"

icons:
  - MeetMind/icons/1024x1024/meetmind.png

screenshots:
  - MeetMind/screenshot.png

authors:
  - name: "aslahtp"
    url: "https://github.com/aslahtp"

links:
  - type: GitHub
    url: aslahtp/meetmind
  - type: Download
    url: https://github.com/aslahtp/meetmind/releases

desktop:
  Desktop Entry:
    Name: MeetMind
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: meetmind
    StartupWMClass: meetmind
    X-AppImage-Version: 4.20.0
    Comment: Records your computer's audio and microphone during online meetings, transcribes
      them and writes meeting notes.
    MimeType: x-scheme-handler/meetmind
    Categories: Office
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"meetmind","version":"4.20.0","description":"Open-source AI meeting notes app for Windows, macOS and Linux: record Google Meet and Zoom calls, transcribe with AssemblyAI, Google STT, Sarvam AI or Groq, summarize with Gemini, Groq or Claude, and sync to Notion.","homepage":"https://aslahtp.github.io/meetmind/","bugs":{"url":"https://github.com/aslahtp/meetmind/issues"},"license":"GPL-3.0-only","repository":{"type":"git","url":"https://github.com/aslahtp/meetmind.git"},"main":"dist/electron/entry.js","desktopName":"meetmind.desktop","packageManager":"pnpm@12.3.4","dependencies":{"@google-cloud/storage":"^9.0.0","@google/genai":"^3.6.1","@googleapis/calendar":"^20.1.0","@notionhq/client":"^2.3.0","assemblyai":"^4.43.4","electron-store":"^8.2.0","electron-updater":"^6.8.11","fluent-ffmpeg":"^2.1.3","google-auth-library":"^11.3.4","ical.js":"^2.2.1","koffi":"^3.3.6","lucide-react":"^1.66.0","partial-json":"^0.1.7","react-markdown":"^10.1.0","remark-gfm":"^4.0.1","remend":"^1.4.0","sql.js":"^1.15.2","uuid":"^14.0.0","ws":"^8.23.1"}}
---
