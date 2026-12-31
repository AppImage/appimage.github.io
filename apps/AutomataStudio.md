---
layout: app

permalink: /AutomataStudio/
description: "An IDE for designing, simulating and analysing automata and formal languages."

icons:
  - AutomataStudio/icons/512x512/automatastudio.png

screenshots:
  - AutomataStudio/screenshot.png

authors:
  - name: "thethinkmachine"
    url: "https://github.com/thethinkmachine"

links:
  - type: GitHub
    url: thethinkmachine/AutomataStudio
  - type: Download
    url: https://github.com/thethinkmachine/AutomataStudio/releases

desktop:
  Desktop Entry:
    Name: AutomataStudio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: automatastudio
    StartupWMClass: AutomataStudio
    X-AppImage-Version: 4.1.6
    Comment: An IDE for designing, simulating and analysing automata and formal languages.
    MimeType: application/x-automatastudio+json
    Categories: Education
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"automatastudio","version":"4.1.6","description":"An IDE for designing, simulating and analysing automata and formal languages.","author":{"name":"Shreyan Chaubey","email":"shreyan.chaubey@gmail.com"},"main":"electron/main.cjs","bin":{"automata":"cli/automata.mjs"},"type":"module","dependencies":{"@solid-primitives/set":"^0.7.4","electron-updater":"^6.8.9","markdown-it":"^15.0.2","markdown-it-deflist":"^4.0.0","markdown-it-footnote":"^4.0.0","markdown-it-mark":"^4.0.0","markdown-it-sub":"^2.0.0","markdown-it-sup":"^2.0.0","solid-js":"^1.9.15","web-vitals":"6.2.3"}}
---
