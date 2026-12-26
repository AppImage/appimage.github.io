---
layout: app

permalink: /EDEXO/
description: "Journal-linked Elite Dangerous exobiology companion. Reads your local journal, merges scans and organic signals, and predicts the candidate species on a body from FSS/DSS telemetry alone — with payout ranges, first-footfall tracking, a system map and a species encyclopedia. Made by Bahuckel (CMDR FALrenica); reviewed and improved by Claude Code."
license: "PolyForm-Noncommercial-1.0.0"

icons:
  - EDEXO/icons/1024x1024/edexo-compare.png
screenshots:
- https://raw.githubusercontent.com/bahuckel/EDEXO/main/packaging/linux/edexo-main-window.jpg

authors:
  - name: "bahuckel"
    url: "https://github.com/bahuckel"

links:
  - type: GitHub
    url: bahuckel/EDEXO
  - type: Download
    url: https://github.com/bahuckel/EDEXO/releases

desktop:
  Desktop Entry:
    Name: EDExoCompare
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: edexo-compare
    StartupWMClass: EDExoCompare
    X-AppImage-Version: 1.4.8
    Comment: Journal-linked Elite Dangerous exobiology companion. Reads your local journal,
      merges scans and organic signals, and predicts the candidate species on a body
      from FSS/DSS telemetry alone — with payout ranges, first-footfall tracking, a
      system map and a species encyclopedia. Made by Bahuckel (CMDR FALrenica)
    Categories: Game
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"edexo-compare","private":true,"version":"1.4.8","description":"Journal-linked Elite Dangerous exobiology companion. Reads your local journal, merges scans and organic signals, and predicts the candidate species on a body from FSS/DSS telemetry alone — with payout ranges, first-footfall tracking, a system map and a species encyclopedia. Made by Bahuckel (CMDR FALrenica); reviewed and improved by Claude Code.","homepage":"https://bahuckel.com/projects/edexo-compare","repository":{"type":"git","url":"https://github.com/bahuckel/EDEXO.git"},"bugs":{"url":"https://github.com/bahuckel/EDEXO/issues"},"author":"Bahuckel (CMDR FALrenica)","license":"SEE LICENSE IN LICENSE","type":"module","main":"electron/main.cjs","engines":{"node":">=22"}}
---
